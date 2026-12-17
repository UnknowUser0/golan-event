package ticket

import (
	"bytes"
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
	"github.com/UnknowUser0/golan-event/services/ticket-svc/migrations"
)

func record(msg proto.Message) *kgo.Record {
	b, _ := proto.Marshal(msg)
	return &kgo.Record{Value: b, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(msg))}}}
}

func as(user, email string, verified bool) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: user, Email: email, EmailVerified: verified, Name: user})
}

func issued(qty int32, startsIn time.Duration) *orderv1.OrderIssued {
	return &orderv1.OrderIssued{OrderId: uuid.NewString(), UserId: "ana", BuyerEmail: "Ana@Example.com", BuyerName: "Ana",
		EventId: uuid.NewString(), OrganizationId: uuid.NewString(), TierId: uuid.NewString(), EventTitle: "Konser", TierName: "VIP",
		Quantity: qty, Total: &commonv1.Money{Idr: 1}, EventStartsAt: timestamppb.New(time.Now().Add(startsIn)),
		EventEndsAt: timestamppb.New(time.Now().Add(startsIn + 2*time.Hour)), IssuedAt: timestamppb.Now()}
}

func mine(t *testing.T, s *Server, ctx context.Context) []*ticketv1.Ticket {
	t.Helper()
	r, err := s.ListMyTickets(ctx, &ticketv1.ListMyTicketsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return r.Tickets
}

func TestIssueIsIdempotentAndVoidOnRefund(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	ctx := context.Background()
	ev := issued(3, 24*time.Hour)
	for range 2 { // redelivered event
		if err := s.HandleOrder(ctx, record(ev)); err != nil {
			t.Fatal(err)
		}
	}
	got := mine(t, s, as("ana", "ana@example.com", true))
	if len(got) != 3 {
		t.Fatalf("%d tickets, want 3", len(got))
	}
	codeRe := regexp.MustCompile(`^GLN-[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}$`)
	for _, tk := range got {
		if !codeRe.MatchString(tk.Code) || tk.Status != ticketv1.TicketStatus_TICKET_STATUS_VALID {
			t.Fatalf("bad ticket %v", tk)
		}
	}
	if err := s.HandleOrder(ctx, record(&orderv1.OrderRefunded{OrderId: ev.OrderId})); err != nil {
		t.Fatal(err)
	}
	for _, tk := range mine(t, s, as("ana", "ana@example.com", true)) {
		if tk.Status != ticketv1.TicketStatus_TICKET_STATUS_VOID {
			t.Fatalf("ticket not void after refund: %v", tk.Status)
		}
	}
}

func TestTransfer(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	if err := s.HandleOrder(context.Background(), record(issued(1, 24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	ana, budi, mallory := as("ana", "ana@example.com", true), as("budi", "budi@example.com", true), as("mal", "budi@example.com", false)
	tk := mine(t, s, ana)[0]
	if _, err := s.TransferTicket(budi, &ticketv1.TransferTicketRequest{Id: tk.Id, RecipientEmail: "budi@example.com"}); status.Code(err) != codes.NotFound {
		t.Fatalf("non-holder started a transfer: %v", err)
	}
	if _, err := s.TransferTicket(ana, &ticketv1.TransferTicketRequest{Id: tk.Id, RecipientEmail: "BUDI@example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AcceptTransfer(mallory, &ticketv1.AcceptTransferRequest{Id: tk.Id}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unverified email accepted a transfer: %v", err)
	}
	in, err := s.ListIncomingTransfers(budi, &ticketv1.ListIncomingTransfersRequest{})
	if err != nil || len(in.Tickets) != 1 || in.Tickets[0].Code != "" {
		t.Fatalf("incoming: %v %v", in, err)
	}
	got, err := s.AcceptTransfer(budi, &ticketv1.AcceptTransferRequest{Id: tk.Id})
	if err != nil {
		t.Fatal(err)
	}
	if got.Ticket.HolderUserId != "budi" || got.Ticket.Code == tk.Code {
		t.Fatalf("after accept: holder %s, code changed %v", got.Ticket.HolderUserId, got.Ticket.Code != tk.Code)
	}
	if len(mine(t, s, ana)) != 0 {
		t.Fatal("old holder still has the ticket")
	}
	if _, err := s.AcceptTransfer(budi, &ticketv1.AcceptTransferRequest{Id: tk.Id}); status.Code(err) != codes.NotFound {
		t.Fatalf("accepted twice: %v", err)
	}
}

func TestTransferClosesAtEventStart(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	if err := s.HandleOrder(context.Background(), record(issued(1, -time.Minute))); err != nil {
		t.Fatal(err)
	}
	ana := as("ana", "ana@example.com", true)
	tk := mine(t, s, ana)[0]
	if _, err := s.TransferTicket(ana, &ticketv1.TransferTicketRequest{Id: tk.Id, RecipientEmail: "budi@example.com"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("transfer after start: %v", err)
	}
}

// outboxed returns the TicketChanged events staged so far, oldest first.
func outboxed(t *testing.T, s *Server) []*ticketv1.TicketChanged {
	t.Helper()
	rows, err := s.DB.Query(context.Background(), `SELECT payload FROM outbox WHERE topic = $1 ORDER BY id`, Topic)
	if err != nil {
		t.Fatal(err)
	}
	var out []*ticketv1.TicketChanged
	for _, b := range must(pgx.CollectRows(rows, pgx.RowTo[[]byte])) {
		var ev ticketv1.TicketChanged
		if err := proto.Unmarshal(b, &ev); err != nil {
			t.Fatal(err)
		}
		out = append(out, &ev)
	}
	return out
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestGateFeedQRKeyAndCheckin(t *testing.T) {
	master := []byte("0123456789abcdef0123456789abcdef")
	s := &Server{DB: pgtest.Pool(t, migrations.FS), QRKey: master, Now: time.Now}
	ctx := context.Background()
	if err := s.HandleOrder(ctx, record(issued(1, 24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	ana, budi := as("ana", "ana@example.com", true), as("budi", "budi@example.com", true)
	tk := mine(t, s, ana)[0]
	got, err := s.GetTicket(ana, &ticketv1.GetTicketRequest{Id: tk.Id})
	if err != nil || !bytes.Equal(got.QrKey, ticketqr.Key(master, tk.Id, tk.Code)) || got.ServerTime == nil {
		t.Fatalf("qr key: %v %x", err, got.GetQrKey())
	}
	// A transfer gives the ticket a new code, so a new QR key.
	must(s.TransferTicket(ana, &ticketv1.TransferTicketRequest{Id: tk.Id, RecipientEmail: "budi@example.com"}))
	if got, _ := s.GetTicket(ana, &ticketv1.GetTicketRequest{Id: tk.Id}); len(got.GetQrKey()) != 0 {
		t.Fatal("QR key handed out while a transfer waits")
	}
	acc := must(s.AcceptTransfer(budi, &ticketv1.AcceptTransferRequest{Id: tk.Id}))
	// The gate checks in budi; a redelivery changes nothing.
	in := record(&checkinv1.TicketCheckedIn{TicketId: tk.Id, EventId: tk.EventId, CheckedInAt: timestamppb.Now()})
	for range 2 {
		if err := s.HandleCheckin(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := s.GetTicket(budi, &ticketv1.GetTicketRequest{Id: tk.Id}); got.Ticket.Status != ticketv1.TicketStatus_TICKET_STATUS_USED || len(got.QrKey) != 0 {
		t.Fatalf("after check-in: %v", got)
	}
	evs := outboxed(t, s)
	want := []ticketv1.TicketStatus{ticketv1.TicketStatus_TICKET_STATUS_VALID, ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING,
		ticketv1.TicketStatus_TICKET_STATUS_VALID, ticketv1.TicketStatus_TICKET_STATUS_USED}
	if len(evs) != len(want) {
		t.Fatalf("%d events, want %d", len(evs), len(want))
	}
	for i, ev := range evs {
		if ev.Status != want[i] || ev.Version != int64(i+1) || ev.TicketId != tk.Id || ev.OrganizationId == "" {
			t.Fatalf("event %d: %v", i, ev)
		}
	}
	if evs[2].Code != acc.Ticket.Code || evs[2].HolderName != "budi" {
		t.Fatalf("transfer event carries old holder: %v", evs[2])
	}
}
