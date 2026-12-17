package ledger

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/ledger-svc/migrations"
)

type fakeOrgs struct{ orgv1.OrganizerServiceClient }

func (fakeOrgs) CheckMembership(_ context.Context, r *orgv1.CheckMembershipRequest, _ ...grpc.CallOption) (*orgv1.CheckMembershipResponse, error) {
	return &orgv1.CheckMembershipResponse{Member: r.UserId == "finance"}, nil
}

func rec(msg proto.Message) *kgo.Record {
	b, _ := proto.Marshal(msg)
	return &kgo.Record{Value: b, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(msg))}}}
}

func idr(v int64) *commonv1.Money { return &commonv1.Money{Idr: v} }

func TestBookingsBalanceAndAreIdempotent(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS), Orgs: fakeOrgs{}}
	ctx := context.Background()
	org := uuid.NewString()
	o1, o2 := uuid.NewString(), uuid.NewString()
	events := []proto.Message{
		&paymentv1.PaymentSucceeded{OrderId: o1, Amount: idr(100_000)},
		&orderv1.OrderIssued{OrderId: o1, OrganizationId: org, Total: idr(100_000), PlatformFee: idr(4_000)},
		// o2: the order event arrives before the payment event.
		&orderv1.OrderIssued{OrderId: o2, OrganizationId: org, Total: idr(50_000), PlatformFee: idr(2_500)},
		&paymentv1.PaymentSucceeded{OrderId: o2, Amount: idr(50_000)},
		&orderv1.OrderRefunded{OrderId: o2, OrganizationId: org, Total: idr(50_000), PlatformFee: idr(2_500)},
		&paymentv1.PaymentRefunded{OrderId: o2, Amount: idr(50_000)},
		&orderv1.OrderIssued{OrderId: uuid.NewString(), OrganizationId: org, Total: idr(0)}, // free
	}
	for range 2 { // every event delivered twice
		for _, ev := range events {
			if err := s.Handle(ctx, rec(ev)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if sum, err := s.Trial(ctx); err != nil || sum != 0 {
		t.Fatalf("trial balance %d, %v", sum, err)
	}
	fin := auth.WithClaims(ctx, auth.Claims{Sub: "finance"})
	b, err := s.GetBalance(fin, &ledgerv1.GetBalanceRequest{OrganizationId: org})
	if err != nil {
		t.Fatal(err)
	}
	if b.Pending.Idr != 96_000 || b.Available.Idr != 0 {
		t.Fatalf("pending %d available %d, want 96000/0", b.Pending.Idr, b.Available.Idr)
	}
	var suspense int64
	s.DB.QueryRow(ctx, `SELECT COALESCE(sum(amount), 0) FROM entries WHERE account = 'suspense'`).Scan(&suspense)
	if suspense != 0 {
		t.Fatalf("suspense %d, want 0 once all facts arrived", suspense)
	}
	page, err := s.ListEntries(fin, &ledgerv1.ListEntriesRequest{OrganizationId: org, PageSize: 2})
	if err != nil || len(page.Entries) != 2 || page.NextPageToken == "" {
		t.Fatalf("page: %v %v", page, err)
	}
	if _, err := s.GetBalance(auth.WithClaims(ctx, auth.Claims{Sub: "buyer"}), &ledgerv1.GetBalanceRequest{OrganizationId: org}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("outsider read the balance: %v", err)
	}
}

func TestUnbalancedAndEditsAreRefused(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	ctx := context.Background()
	if _, err := s.Book(ctx, Txn{Kind: "broken", Source: "x:1", Reference: "x"}, Leg{Account: "suspense", Amount: 10}, Leg{Account: "midtrans_clearing", Amount: -9}); err == nil {
		t.Fatal("unbalanced transaction accepted")
	}
	if _, err := s.Book(ctx, Txn{Kind: "ok", Source: "x:2", Reference: "x"}, Leg{Account: "suspense", Amount: 10}, Leg{Account: "midtrans_clearing", Amount: -10}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `UPDATE entries SET amount = 99`); err == nil {
		t.Fatal("ledger entry edited")
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM transactions`); err == nil {
		t.Fatal("ledger transaction deleted")
	}
}

// An event's money is pending until payout-svc releases it; sales and
// refunds after the release hit org_available; a payout takes it out.
func TestReleaseAndPayout(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS), Orgs: fakeOrgs{}}
	ctx := context.Background()
	org, ev, other := uuid.NewString(), uuid.NewString(), uuid.NewString()
	o1, o2, o3, o4 := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	steps := []proto.Message{
		&orderv1.OrderIssued{OrderId: o1, OrganizationId: org, EventId: ev, Total: idr(100_000), PlatformFee: idr(4_000)},
		&orderv1.OrderIssued{OrderId: o2, OrganizationId: org, EventId: ev, Total: idr(50_000), PlatformFee: idr(2_000)},
		&orderv1.OrderIssued{OrderId: o4, OrganizationId: org, EventId: other, Total: idr(30_000), PlatformFee: idr(1_000)},
		&orderv1.OrderRefunded{OrderId: o2, OrganizationId: org, EventId: ev, Total: idr(50_000), PlatformFee: idr(2_000)},
		&payoutv1.FundsReleased{EventId: ev, OrganizationId: org},
		// After the release: a late sale and a refund of the first order.
		&orderv1.OrderIssued{OrderId: o3, OrganizationId: org, EventId: ev, Total: idr(20_000), PlatformFee: idr(1_000)},
		&orderv1.OrderRefunded{OrderId: o1, OrganizationId: org, EventId: ev, Total: idr(100_000), PlatformFee: idr(4_000)},
		&payoutv1.PayoutCompleted{BatchId: "b1", OrganizationId: org, Amount: idr(10_000), ReferenceNo: "ref1"},
	}
	want := []struct{ released, pending int64 }{
		{0, 96_000}, {0, 144_000}, {0, 173_000}, {0, 125_000},
		{96_000, 29_000}, {115_000, 29_000}, {19_000, 29_000}, {19_000, 29_000},
	}
	fin := auth.WithClaims(ctx, auth.Claims{Sub: "finance"})
	for i, m := range steps {
		for range 2 { // redelivery books nothing
			if err := s.Handle(ctx, rec(m)); err != nil {
				t.Fatal(err)
			}
		}
		r, err := s.GetReleased(ctx, &ledgerv1.GetReleasedRequest{OrganizationId: org})
		if err != nil {
			t.Fatal(err)
		}
		b, err := s.GetBalance(fin, &ledgerv1.GetBalanceRequest{OrganizationId: org})
		if err != nil {
			t.Fatal(err)
		}
		if r.Released.Idr != want[i].released || b.Pending.Idr != want[i].pending {
			t.Fatalf("step %d: released %d pending %d, want %d %d", i, r.Released.Idr, b.Pending.Idr, want[i].released, want[i].pending)
		}
	}
	b, _ := s.GetBalance(fin, &ledgerv1.GetBalanceRequest{OrganizationId: org})
	if b.Available.Idr != 9_000 || b.PaidOut.Idr != 10_000 {
		t.Fatalf("available %d paid out %d, want 9000/10000", b.Available.Idr, b.PaidOut.Idr)
	}
	if sum, err := s.Trial(ctx); err != nil || sum != 0 {
		t.Fatalf("trial balance %d, %v", sum, err)
	}
}
