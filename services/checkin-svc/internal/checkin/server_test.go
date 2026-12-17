package checkin

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
	"github.com/UnknowUser0/golan-event/services/checkin-svc/migrations"
)

var (
	master = []byte("0123456789abcdef0123456789abcdef")
	org    = uuid.NewString()
)

type fakeEvents struct{ eventv1.EventServiceClient }

func (fakeEvents) GetEvent(_ context.Context, r *eventv1.GetEventRequest, _ ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	return &eventv1.GetEventResponse{Event: &eventv1.Event{Id: r.Id, OrganizationId: org}}, nil
}

// fakeOrgs: "gate" is check-in staff, everyone else is a stranger.
type fakeOrgs struct {
	orgv1.OrganizerServiceClient
	calls atomic.Int32
}

func (f *fakeOrgs) CheckMembership(_ context.Context, r *orgv1.CheckMembershipRequest, _ ...grpc.CallOption) (*orgv1.CheckMembershipResponse, error) {
	f.calls.Add(1)
	return &orgv1.CheckMembershipResponse{Member: r.UserId == "gate" && r.OrganizationId == org}, nil
}

func as(user string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: user})
}

type world struct {
	s      *Server
	orgs   *fakeOrgs
	now    time.Time
	pushes atomic.Int32
}

func newWorld(t *testing.T) *world {
	w := &world{orgs: &fakeOrgs{}, now: time.Unix(1_800_000_000, 0)}
	w.s = &Server{DB: pgtest.Pool(t, migrations.FS), Events: fakeEvents{}, Orgs: w.orgs, QRKey: master,
		RealtimeKey: master, Now: func() time.Time { return w.now },
		Publish: func(context.Context, string, any) error { w.pushes.Add(1); return nil }}
	return w
}

func record(msg proto.Message) *kgo.Record {
	b, _ := proto.Marshal(msg)
	return &kgo.Record{Value: b, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(msg))}}}
}

// ticket feeds one ticket into the gate copy and returns its change event.
func (w *world) ticket(t *testing.T, event string, st ticketv1.TicketStatus, version int64) *ticketv1.TicketChanged {
	t.Helper()
	ev := &ticketv1.TicketChanged{TicketId: uuid.NewString(), EventId: event, OrganizationId: org, TierName: "Reguler",
		HolderName: "Ana", Code: "GLN-AAAA-BBBB", Status: st, Version: version}
	if err := w.s.HandleTicket(context.Background(), record(ev)); err != nil {
		t.Fatal(err)
	}
	return ev
}

func (w *world) qr(tk *ticketv1.TicketChanged) string {
	return ticketqr.Payload(ticketqr.Key(master, tk.TicketId, tk.Code), tk.TicketId, w.now)
}

func (w *world) scan(t *testing.T, event, payload string) *checkinv1.ScanResponse {
	t.Helper()
	r, err := w.s.Scan(as("gate"), &checkinv1.ScanRequest{EventId: event, Payload: payload, DeviceId: "Pintu A"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestScanRules(t *testing.T) {
	w := newWorld(t)
	ev, other := uuid.NewString(), uuid.NewString()
	ok := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)
	shot := w.qr(ok) // a screenshot taken now

	if r := w.scan(t, ev, w.qr(ok)); r.Result != checkinv1.ScanResult_SCAN_RESULT_ADMITTED || r.Ticket.GetHolderName() != "Ana" {
		t.Fatalf("first scan: %v", r)
	}
	w.now = w.now.Add(10 * time.Second)
	if r := w.scan(t, ev, w.qr(ok)); r.Result != checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED ||
		!r.FirstCheckedInAt.AsTime().Equal(time.Unix(1_800_000_000, 0)) {
		t.Fatalf("second scan: %v", r)
	}

	fresh := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)
	w.now = w.now.Add(2 * time.Minute)
	stale := ticketqr.Payload(ticketqr.Key(master, fresh.TicketId, fresh.Code), fresh.TicketId, w.now.Add(-2*time.Minute))
	cases := []struct {
		name, payload string
		want          checkinv1.ScanResult
	}{
		{"screenshot", stale, checkinv1.ScanResult_SCAN_RESULT_EXPIRED_QR},
		{"old screenshot of a used ticket", shot, checkinv1.ScanResult_SCAN_RESULT_EXPIRED_QR},
		{"junk", "hello", checkinv1.ScanResult_SCAN_RESULT_INVALID},
		{"unknown ticket", ticketqr.Payload(master, uuid.NewString(), w.now), checkinv1.ScanResult_SCAN_RESULT_INVALID},
		{"forged", ticketqr.Payload([]byte("wrong-key-wrong-key-wrong-key-xx"), fresh.TicketId, w.now), checkinv1.ScanResult_SCAN_RESULT_INVALID},
		{"other event", w.qr(w.ticket(t, other, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)), checkinv1.ScanResult_SCAN_RESULT_WRONG_EVENT},
		{"refunded", w.qr(w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VOID, 2)), checkinv1.ScanResult_SCAN_RESULT_VOID},
		{"transferring", w.qr(w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING, 2)), checkinv1.ScanResult_SCAN_RESULT_TRANSFER_PENDING},
	}
	for _, c := range cases {
		if r := w.scan(t, ev, c.payload); r.Result != c.want {
			t.Errorf("%s: %v want %v", c.name, r.Result, c.want)
		}
	}

	// After a transfer the gate copy has a new code: the old holder's QR dies.
	moved := proto.Clone(fresh).(*ticketv1.TicketChanged)
	moved.Code, moved.HolderName, moved.Version = "GLN-CCCC-DDDD", "Budi", 3
	oldQR := w.qr(fresh)
	if err := w.s.HandleTicket(context.Background(), record(moved)); err != nil {
		t.Fatal(err)
	}
	// A late, older copy must not undo the transfer.
	if err := w.s.HandleTicket(context.Background(), record(fresh)); err != nil {
		t.Fatal(err)
	}
	if r := w.scan(t, ev, oldQR); r.Result != checkinv1.ScanResult_SCAN_RESULT_INVALID {
		t.Fatalf("old holder's QR after transfer: %v", r.Result)
	}
	if r := w.scan(t, ev, w.qr(moved)); r.Result != checkinv1.ScanResult_SCAN_RESULT_ADMITTED || r.Ticket.HolderName != "Budi" {
		t.Fatalf("new holder: %v", r)
	}

	if _, err := w.s.Scan(as("stranger"), &checkinv1.ScanRequest{EventId: ev, Payload: w.qr(moved)}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("stranger scanned: %v", err)
	}
	// gate at the start, gate again once the clock passed a minute, stranger:
	// a dozen scans cost three lookups.
	if n := w.orgs.calls.Load(); n != 3 {
		t.Fatalf("membership asked %d times, want 3 (cached a minute)", n)
	}
	if w.pushes.Load() == 0 {
		t.Fatal("dashboard never told about scans")
	}

	var events int
	if err := w.s.DB.QueryRow(context.Background(), `SELECT count(*) FROM outbox WHERE topic = $1`, Topic).Scan(&events); err != nil || events != 2 {
		t.Fatalf("%d TicketCheckedIn staged, want 2 (%v)", events, err)
	}
}

// Ten gates scan the same ticket at the same instant: exactly one admits.
func TestConcurrentScansAdmitOnce(t *testing.T) {
	w := newWorld(t)
	ev := uuid.NewString()
	tk := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)
	w.s.access.Store("gate|"+ev, w.now.Add(time.Hour)) // skip the fake lookups under -race
	payload := w.qr(tk)
	var admitted, used atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := w.s.Scan(as("gate"), &checkinv1.ScanRequest{EventId: ev, Payload: payload})
			if err != nil {
				t.Error(err)
				return
			}
			switch r.Result {
			case checkinv1.ScanResult_SCAN_RESULT_ADMITTED:
				admitted.Add(1)
			case checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED:
				used.Add(1)
			}
		}()
	}
	wg.Wait()
	if admitted.Load() != 1 || used.Load() != 9 {
		t.Fatalf("admitted %d, already used %d", admitted.Load(), used.Load())
	}
}

func TestOfflineManifestSyncAndStats(t *testing.T) {
	w := newWorld(t)
	ev := uuid.NewString()
	a := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)
	b := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VALID, 1)
	void := w.ticket(t, ev, ticketv1.TicketStatus_TICKET_STATUS_VOID, 2)

	m, err := w.s.GetManifest(as("gate"), &checkinv1.GetManifestRequest{EventId: ev})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Tickets) != 2 {
		t.Fatalf("manifest has %d tickets, want the 2 valid ones", len(m.Tickets))
	}
	for _, mt := range m.Tickets {
		// The scanner verifies QRs offline with these keys.
		if string(mt.QrKey) != string(ticketqr.Key(master, mt.TicketId, mt.Code)) {
			t.Fatal("manifest key does not match ticket-svc's")
		}
	}

	// Gate A online admits ticket a; gate B, offline, let a and b in.
	if r := w.scan(t, ev, w.qr(a)); r.Result != checkinv1.ScanResult_SCAN_RESULT_ADMITTED {
		t.Fatal(r.Result)
	}
	early := w.now.Add(-time.Minute)
	sync := &checkinv1.SyncScansRequest{EventId: ev, DeviceId: "Pintu B", Scans: []*checkinv1.OfflineScan{
		{TicketId: a.TicketId, ScannedAt: timestamppb.New(early)},
		{TicketId: b.TicketId, ScannedAt: timestamppb.New(early)},
		{TicketId: void.TicketId, ScannedAt: timestamppb.New(early)},
		{TicketId: "not-a-uuid"},
		{TicketId: uuid.NewString(), ScannedAt: timestamppb.New(w.now.Add(time.Hour))},
	}}
	want := []checkinv1.ScanResult{checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED, checkinv1.ScanResult_SCAN_RESULT_ADMITTED,
		checkinv1.ScanResult_SCAN_RESULT_VOID, checkinv1.ScanResult_SCAN_RESULT_INVALID, checkinv1.ScanResult_SCAN_RESULT_INVALID}
	for round := range 2 { // a retried upload changes nothing
		r, err := w.s.SyncScans(as("gate"), sync)
		if err != nil {
			t.Fatal(err)
		}
		for i, res := range r.Results {
			wantI := want[i]
			if round == 1 && i == 1 {
				wantI = checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED
			}
			if res.Result != wantI {
				t.Errorf("round %d scan %d: %v want %v", round, i, res.Result, wantI)
			}
		}
		if !r.Results[1].FirstCheckedInAt.AsTime().Equal(early) {
			t.Fatalf("offline time not kept: %v", r.Results[1].FirstCheckedInAt.AsTime())
		}
	}

	st, err := w.s.GetStats(as("gate"), &checkinv1.GetStatsRequest{EventId: ev})
	if err != nil {
		t.Fatal(err)
	}
	if st.Tickets != 2 || st.CheckedIn != 2 || len(st.Tiers) != 1 || st.Rejected == 0 || len(st.Recent) == 0 ||
		st.RealtimeChannel != "gate:"+ev || st.RealtimeSubscriptionToken == "" || st.RealtimeToken == "" {
		t.Fatalf("stats: %v", st)
	}
	if st.Recent[0].DeviceId != "Pintu B" || !st.Recent[0].Offline {
		t.Fatalf("newest scan first: %v", st.Recent[0])
	}
	if _, err := w.s.GetManifest(as("stranger"), &checkinv1.GetManifestRequest{EventId: ev}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("stranger got the manifest: %v", err)
	}
}
