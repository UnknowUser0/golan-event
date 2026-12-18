package notify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
)

func fake(t *testing.T) (*Fake, *Novu) {
	f := &Fake{Key: "test-key"}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &Novu{URL: srv.URL, Key: "test-key", HTTP: srv.Client()}
}

func TestProvisionIsIdempotent(t *testing.T) {
	f, n := fake(t)
	ctx := context.Background()
	smtp := Integration{Identifier: "golan-smtp", Name: "SMTP", ProviderID: "nodemailer", Channel: "email", Credentials: map[string]any{"host": "mail"}}
	for i := 0; i < 2; i++ { // second run updates instead of creating
		if err := n.Provision(ctx, []Integration{smtp}, "env-prod"); err != nil {
			t.Fatal(err)
		}
	}
	wfs, _ := Workflows()
	if len(f.Workflows) != len(wfs) || len(wfs) < 3 {
		t.Fatalf("workflows in novu %d, in repo %d", len(f.Workflows), len(wfs))
	}
	if f.Synced["order-issued"] != "env-prod" {
		t.Fatalf("not synced: %v", f.Synced)
	}
	if len(f.Integrations) != 1 || f.Integrations[0]["providerId"] != "nodemailer" {
		t.Fatalf("integrations %v", f.Integrations)
	}
	bad := &Novu{URL: n.URL, Key: "wrong", HTTP: n.HTTP}
	if err := bad.Provision(ctx, nil, ""); httpStatus(err) != http.StatusUnauthorized {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestSendRetriesAndDedupes(t *testing.T) {
	f, n := fake(t)
	ctx := context.Background()
	if err := n.Provision(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}
	j, _ := job("order-issued", "tx-1", "user-1", "a@b.test", "Ana Lestari", map[string]any{"eventTitle": "X"})
	f.FailTriggers = 1
	if err := n.Send(ctx, j); err == nil || errors.Is(err, jobs.Permanent) {
		t.Fatalf("503 must retry: %v", err)
	}
	for i := 0; i < 2; i++ { // redelivery after success is a 409: fine
		if err := n.Send(ctx, j); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.Triggers) != 1 {
		t.Fatalf("%d triggers", len(f.Triggers))
	}
	to := f.Triggers[0]["to"].(map[string]any)
	if to["firstName"] != "Ana" || to["email"] != "a@b.test" {
		t.Fatalf("to %v", to)
	}
	j.WorkflowId = "nope"
	if err := n.Send(ctx, j); !errors.Is(err, jobs.Permanent) {
		t.Fatalf("unknown workflow must drop the job: %v", err)
	}
}

type events struct {
	eventv1.EventServiceClient
	err error
}

func (e events) GetEvent(context.Context, *eventv1.GetEventRequest, ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	if e.err != nil {
		return nil, e.err
	}
	// 12:00 UTC is 20.00 in Makassar (WITA, +8).
	return &eventv1.GetEventResponse{Event: &eventv1.Event{Timezone: "Asia/Makassar",
		StartsAt: timestamppb.New(time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC))}}, nil
}

func record(m proto.Message, at time.Time) *kgo.Record {
	b, _ := proto.Marshal(m)
	return &kgo.Record{Value: b, Timestamp: at, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(m))}}}
}

func TestFacts(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	var got []*notificationv1.SendJob
	f := &Facts{Events: events{}, WebOrigin: "https://golan.test", Now: func() time.Time { return now },
		Enqueue: func(_ context.Context, id string, j *notificationv1.SendJob) error {
			if id != j.GetTransactionId() {
				t.Fatalf("dedupe id %q != transaction id %q", id, j.GetTransactionId())
			}
			got = append(got, j)
			return nil
		}}
	ctx := context.Background()
	issued := &orderv1.OrderIssued{OrderId: "o1", UserId: "u1", BuyerEmail: "a@b.test", BuyerName: "Ana Lestari", EventId: "e1",
		EventTitle: "Konser", TierName: "VIP", Quantity: 2, Total: &commonv1.Money{Idr: 1_500_000}}
	steps := []*kgo.Record{
		record(issued, now),
		record(issued, now.Add(-25*time.Hour)), // too old: skipped
		record(&orderv1.OrderRefunded{OrderId: "o1", UserId: "u1", BuyerEmail: "a@b.test", BuyerName: "Ana", EventTitle: "Konser", Total: &commonv1.Money{Idr: 1_500_000}}, now),
		record(&orderv1.OrderRefunded{OrderId: "old"}, now), // no email: skipped
		record(&ticketv1.TicketChanged{TicketId: "t1", Status: ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING, TransferToEmail: "c@d.test",
			HolderName: "Ana", EventTitle: "Konser", Version: 3}, now),
		record(&ticketv1.TicketChanged{TicketId: "t1", Status: ticketv1.TicketStatus_TICKET_STATUS_VALID, Version: 4}, now), // not a transfer
	}
	for _, r := range steps {
		if err := f.Handle(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(got) != 3 {
		t.Fatalf("%d jobs: %v", len(got), got)
	}
	p := got[0].GetPayload().AsMap()
	if got[0].GetWorkflowId() != "order-issued" || got[0].GetSubscriberId() != "u1" || got[0].GetFirstName() != "Ana" ||
		p["total"] != "Rp1.500.000" || p["when"] != "Sabtu, 19 Desember 2026, 20.00 WITA" || p["ticketsUrl"] != "https://golan.test/tiket" {
		t.Fatalf("issued job %v", got[0])
	}
	if got[1].GetWorkflowId() != "order-refunded" || got[1].GetPayload().AsMap()["orderUrl"] != "https://golan.test/pesanan/o1" {
		t.Fatalf("refund job %v", got[1])
	}
	if got[2].GetSubscriberId() != "email:c@d.test" || got[2].GetTransactionId() != "ticket-transfer-t1-3" {
		t.Fatalf("transfer job %v", got[2])
	}

	f.Events = events{err: status.Error(codes.Unavailable, "down")}
	if err := f.Handle(ctx, steps[0]); err == nil {
		t.Fatal("event-svc down must retry the fact")
	}
	f.Events = events{err: status.Error(codes.NotFound, "gone")}
	got = nil
	if err := f.Handle(ctx, steps[0]); err != nil || got[0].GetPayload().AsMap()["when"] != "" {
		t.Fatalf("gone event: %v %v", err, got)
	}
}

func TestEventReminder(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	var got []*notificationv1.SendJob
	f := &Facts{Events: events{}, WebOrigin: "https://golan.test", Now: func() time.Time { return now },
		Enqueue: func(_ context.Context, _ string, j *notificationv1.SendJob) error { got = append(got, j); return nil }}
	rem := func(kind, email string) *kgo.Record {
		return record(&eventv1.EventReminder{EventId: "e1", UserId: "u1", Email: email, Name: "Ana Lestari", Kind: kind, EventTitle: "Konser", At: timestamppb.New(now)}, now)
	}
	for _, r := range []*kgo.Record{rem("war_soon", "a@b.test"), rem("low_stock", "a@b.test"), rem("day_before", "a@b.test"), rem("other", "a@b.test"), rem("war_soon", "")} {
		if err := f.Handle(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	if len(got) != 3 { // unknown kind and missing email are skipped
		t.Fatalf("%d jobs: %v", len(got), got)
	}
	p := got[0].GetPayload().AsMap()
	if got[0].GetWorkflowId() != "event-reminder" || got[0].GetTransactionId() != "event-reminder-war_soon-e1-u1" || p["eventUrl"] != "https://golan.test/acara/e1" {
		t.Fatalf("war_soon job %v", got[0])
	}
}

func TestRupiah(t *testing.T) {
	for in, want := range map[int64]string{0: "Rp0", 999: "Rp999", 1000: "Rp1.000", 150000: "Rp150.000", 12345678: "Rp12.345.678"} {
		if got := rupiah(in); got != want {
			t.Errorf("rupiah(%d) = %q, want %q", in, got, want)
		}
	}
	if price(0) != "Gratis" {
		t.Error("free order")
	}
}
