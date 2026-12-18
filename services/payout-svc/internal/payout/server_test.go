package payout

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/twmb/franz-go/pkg/kgo"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/payout-svc/internal/iris"
	"github.com/UnknowUser0/golan-event/services/payout-svc/migrations"
)

type fakeOrgs struct {
	orgv1.OrganizerServiceClient
	account string
}

func (fakeOrgs) CheckMembership(_ context.Context, r *orgv1.CheckMembershipRequest, _ ...grpc.CallOption) (*orgv1.CheckMembershipResponse, error) {
	return &orgv1.CheckMembershipResponse{Member: r.UserId == "finance"}, nil
}

func (fakeOrgs) GetPayoutAccount(context.Context, *orgv1.GetPayoutAccountRequest, ...grpc.CallOption) (*orgv1.GetPayoutAccountResponse, error) {
	return &orgv1.GetPayoutAccountResponse{Account: &orgv1.PayoutAccount{BankCode: "bca"}}, nil
}

func (f fakeOrgs) RevealPayoutAccount(context.Context, *orgv1.RevealPayoutAccountRequest, ...grpc.CallOption) (*orgv1.RevealPayoutAccountResponse, error) {
	return &orgv1.RevealPayoutAccountResponse{BankCode: "bca", AccountNumber: f.account, AccountHolder: "PT Contoh", AccountLast4: "7890"}, nil
}

type fakeUsers struct{ userv1.UserServiceClient }

func (fakeUsers) IsSuperAdmin(_ context.Context, r *userv1.IsSuperAdminRequest, _ ...grpc.CallOption) (*userv1.IsSuperAdminResponse, error) {
	return &userv1.IsSuperAdminResponse{SuperAdmin: r.UserId == "admin-a" || r.UserId == "admin-b"}, nil
}
func (fakeUsers) HasPermission(_ context.Context, r *userv1.HasPermissionRequest, _ ...grpc.CallOption) (*userv1.HasPermissionResponse, error) {
	return &userv1.HasPermissionResponse{Allowed: r.UserId == "admin-a" || r.UserId == "admin-b"}, nil
}


type fakeLedger struct {
	ledgerv1.LedgerServiceClient
	released atomic.Int64
}

func (l *fakeLedger) GetReleased(context.Context, *ledgerv1.GetReleasedRequest, ...grpc.CallOption) (*ledgerv1.GetReleasedResponse, error) {
	return &ledgerv1.GetReleasedResponse{Released: &commonv1.Money{Idr: l.released.Load()}}, nil
}

type fakeEvents struct{ eventv1.EventServiceClient }

func (fakeEvents) GetEvent(_ context.Context, r *eventv1.GetEventRequest, _ ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	return &eventv1.GetEventResponse{Event: &eventv1.Event{Id: r.Id, EndsAt: timestamppb.New(time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC))}}, nil
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time  { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) set(t time.Time) { c.mu.Lock(); defer c.mu.Unlock(); c.t = t }

var wib = time.FixedZone("WIB", 7*3600)

// setup wires a Server to a fresh schema and a fake Iris whose
// notifications reach the server's own webhook.
func setup(t *testing.T, account string) (*Server, *fakeLedger, *clock) {
	t.Helper()
	led, clk := &fakeLedger{}, &clock{t: time.Date(2027, 1, 2, 9, 0, 0, 0, wib)}
	s := &Server{DB: pgtest.Pool(t, migrations.FS), Orgs: fakeOrgs{account: account}, Users: fakeUsers{}, Ledger: led,
		Events: fakeEvents{}, NotifyKey: "notify-key", Now: clk.now}
	hook := httptest.NewServer(http.HandlerFunc(s.Webhook))
	t.Cleanup(hook.Close)
	fake := httptest.NewServer(&iris.Fake{CreatorKey: "creator", ApproverKey: "approver", NotifyKey: "notify-key", NotifyURL: hook.URL})
	t.Cleanup(fake.Close)
	s.Iris = &iris.Client{BaseURL: fake.URL, CreatorKey: "creator", ApproverKey: "approver", HTTP: fake.Client()}
	return s, led, clk
}

func as(user string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: user})
}

func idr(v int64) *commonv1.Money { return &commonv1.Money{Idr: v} }

func request(s *Server, org string, amount int64) (*payoutv1.Withdrawal, error) {
	r, err := s.RequestWithdrawal(as("finance"), &payoutv1.RequestWithdrawalRequest{OrganizationId: org, Amount: idr(amount)})
	return r.GetWithdrawal(), err
}

func wantCode(t *testing.T, err error, c codes.Code) {
	t.Helper()
	if status.Code(err) != c {
		t.Fatalf("got %v, want %v", err, c)
	}
}

func TestWithdrawalsAndBatchLifecycle(t *testing.T) {
	s, led, clk := setup(t, "1234567890")
	ctx := context.Background()
	org := uuid.NewString()
	led.released.Store(300_000)

	_, err := s.RequestWithdrawal(as("stranger"), &payoutv1.RequestWithdrawalRequest{OrganizationId: org, Amount: idr(100_000)})
	wantCode(t, err, codes.PermissionDenied)
	_, err = request(s, org, 10_000) // default minimum is Rp50.000
	wantCode(t, err, codes.InvalidArgument)
	_, err = request(s, org, 300_001)
	wantCode(t, err, codes.FailedPrecondition)

	// Ten concurrent requests for Rp50.000 against Rp300.000: exactly six fit.
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := request(s, org, 50_000); err == nil {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 6 {
		t.Fatalf("%d concurrent requests accepted, want 6", ok.Load())
	}
	ov, err := s.GetPayoutOverview(as("finance"), &payoutv1.GetPayoutOverviewRequest{OrganizationId: org})
	if err != nil {
		t.Fatal(err)
	}
	if ov.Withdrawable.Idr != 0 || ov.Reserved.Idr != 300_000 || ov.NextPayoutDate != "2027-01-05" {
		t.Fatalf("overview %v", ov)
	}
	// Cancel one, and its money is withdrawable again.
	if _, err := s.CancelWithdrawal(as("finance"), &payoutv1.CancelWithdrawalRequest{OrganizationId: org, WithdrawalId: ov.Withdrawals[0].Id}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CancelWithdrawal(as("finance"), &payoutv1.CancelWithdrawalRequest{OrganizationId: org, WithdrawalId: ov.Withdrawals[0].Id}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("cancelled twice: %v", err)
	}

	// Before the payout date nothing is built.
	clk.set(time.Date(2027, 1, 5, 9, 59, 0, 0, wib))
	if err := s.Build(ctx); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.ListBatches(as("admin-a"), &payoutv1.ListBatchesRequest{}); len(b.Batches) != 0 {
		t.Fatalf("built before the cutoff: %v", b.Batches)
	}
	// At the cutoff: a refund shrank the released money to Rp200.000, so
	// four of the five requests are paid now and one waits.
	led.released.Store(200_000)
	clk.set(time.Date(2027, 1, 5, 10, 0, 0, 0, wib))
	for range 2 { // a re-run builds nothing twice
		if err := s.Build(ctx); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.ListBatches(as("admin-a"), &payoutv1.ListBatchesRequest{})
	if err != nil || len(list.Batches) != 1 {
		t.Fatalf("batches %v %v", list, err)
	}
	b := list.Batches[0]
	if b.Amount.Idr != 200_000 || b.Withdrawals != 4 || b.Period != "2027-01" || b.Status != payoutv1.BatchStatus_BATCH_STATUS_PENDING_SUBMIT {
		t.Fatalf("batch %v", b)
	}
	_, err = s.ListBatches(as("finance"), &payoutv1.ListBatchesRequest{})
	wantCode(t, err, codes.PermissionDenied)

	// Maker submits, the same admin cannot approve, another admin does.
	sub, err := s.SubmitBatch(as("admin-a"), &payoutv1.SubmitBatchRequest{Id: b.Id})
	if err != nil || sub.Batch.Status != payoutv1.BatchStatus_BATCH_STATUS_AWAITING_APPROVAL || sub.Batch.ReferenceNo == "" || sub.Batch.AccountLast4 != "7890" {
		t.Fatalf("submit %v %v", sub, err)
	}
	_, err = s.SubmitBatch(as("admin-a"), &payoutv1.SubmitBatchRequest{Id: b.Id})
	wantCode(t, err, codes.FailedPrecondition)
	_, err = s.ApproveBatch(as("admin-a"), &payoutv1.ApproveBatchRequest{Id: b.Id})
	wantCode(t, err, codes.PermissionDenied)
	_, err = s.ApproveBatch(as("admin-b"), &payoutv1.ApproveBatchRequest{Id: b.Id, Otp: "12ab"})
	wantCode(t, err, codes.FailedPrecondition)
	if _, err := s.ApproveBatch(as("admin-b"), &payoutv1.ApproveBatchRequest{Id: b.Id}); err != nil {
		t.Fatal(err)
	}
	// The fake settles and notifies the webhook.
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, err := s.batch(ctx, s.DB, b.Id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == payoutv1.BatchStatus_BATCH_STATUS_COMPLETED {
			if got.ApproverId != "admin-b" || got.MakerId != "admin-a" {
				t.Fatalf("maker %q approver %q", got.MakerId, got.ApproverId)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("batch still %v", got.Status)
		}
		time.Sleep(100 * time.Millisecond)
	}
	var paid, waiting, completedEvents int
	s.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'paid'), count(*) FILTER (WHERE status = 'requested') FROM withdrawals`).Scan(&paid, &waiting)
	s.DB.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE type = $1`, string(proto.MessageName(&payoutv1.PayoutCompleted{}))).Scan(&completedEvents)
	if paid != 4 || waiting != 1 || completedEvents != 1 {
		t.Fatalf("paid %d waiting %d PayoutCompleted %d", paid, waiting, completedEvents)
	}
	// A late sync changes nothing; a forged notification is refused.
	if err := s.SyncAll(ctx); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.Webhook(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte(`{"reference_no":"x","status":"completed"}`))))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("forged notification: %d", rec.Code)
	}
}

func TestFailedAndRejectedBatchesFreeTheMoney(t *testing.T) {
	s, led, clk := setup(t, "0000000000") // the fake fails this account
	ctx := context.Background()
	led.released.Store(500_000)
	org := uuid.NewString()
	if _, err := request(s, org, 100_000); err != nil {
		t.Fatal(err)
	}
	clk.set(time.Date(2027, 1, 5, 10, 0, 0, 0, wib))
	if err := s.Build(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListBatches(as("admin-a"), &payoutv1.ListBatchesRequest{})
	id := list.Batches[0].Id
	if _, err := s.SubmitBatch(as("admin-a"), &payoutv1.SubmitBatchRequest{Id: id}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApproveBatch(as("admin-b"), &payoutv1.ApproveBatchRequest{Id: id}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, _ := s.batch(ctx, s.DB, id)
		if b.Status == payoutv1.BatchStatus_BATCH_STATUS_FAILED {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("batch still %v", b.Status)
		}
		time.Sleep(100 * time.Millisecond)
	}
	ov, _ := s.GetPayoutOverview(as("finance"), &payoutv1.GetPayoutOverviewRequest{OrganizationId: org})
	if ov.Withdrawable.Idr != 500_000 || ov.Withdrawals[0].Status != payoutv1.WithdrawalStatus_WITHDRAWAL_STATUS_FAILED {
		t.Fatalf("after a failed payout: %v", ov)
	}
	// This month's batch is used up, so a new request goes to February.
	if ov.NextPayoutDate != "2027-02-05" {
		t.Fatalf("next payout %s", ov.NextPayoutDate)
	}

	// A batch rejected before submission never reaches Midtrans.
	org2 := uuid.NewString()
	clk.set(time.Date(2027, 1, 20, 9, 0, 0, 0, wib))
	if _, err := request(s, org2, 60_000); err != nil {
		t.Fatal(err)
	}
	clk.set(time.Date(2027, 2, 5, 10, 0, 0, 0, wib))
	if err := s.Build(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListBatches(as("admin-a"), &payoutv1.ListBatchesRequest{Status: payoutv1.BatchStatus_BATCH_STATUS_PENDING_SUBMIT})
	if len(list.Batches) != 1 {
		t.Fatalf("pending batches %v", list.Batches)
	}
	_, err := s.RejectBatch(as("admin-b"), &payoutv1.RejectBatchRequest{Id: list.Batches[0].Id})
	wantCode(t, err, codes.InvalidArgument)
	r, err := s.RejectBatch(as("admin-b"), &payoutv1.RejectBatchRequest{Id: list.Batches[0].Id, Reason: "rekening diragukan"})
	if err != nil || r.Batch.Status != payoutv1.BatchStatus_BATCH_STATUS_REJECTED {
		t.Fatalf("reject %v %v", r, err)
	}
}

func TestPolicies(t *testing.T) {
	s, _, _ := setup(t, "1234567890")
	org := uuid.NewString()
	l, err := s.ListPayoutPolicies(as("admin-a"), &payoutv1.ListPayoutPoliciesRequest{})
	if err != nil || len(l.Overrides) != 0 || l.DefaultPolicy.PayoutDayOfMonth != 5 || l.DefaultPolicy.CutoffTime != "10:00" {
		t.Fatalf("seeded default %v %v", l, err)
	}
	_, err = s.SetPayoutPolicy(as("finance"), &payoutv1.SetPayoutPolicyRequest{Policy: l.DefaultPolicy})
	wantCode(t, err, codes.PermissionDenied)
	bad := proto.Clone(l.DefaultPolicy).(*payoutv1.PayoutPolicy)
	bad.PayoutDayOfMonth = 31
	_, err = s.SetPayoutPolicy(as("admin-a"), &payoutv1.SetPayoutPolicyRequest{Policy: bad})
	wantCode(t, err, codes.InvalidArgument)
	o := proto.Clone(l.DefaultPolicy).(*payoutv1.PayoutPolicy)
	o.OrganizationId, o.PayoutDayOfMonth, o.MinWithdrawalAmount = org, 20, idr(10_000)
	if _, err := s.SetPayoutPolicy(as("admin-a"), &payoutv1.SetPayoutPolicyRequest{Policy: o}); err != nil {
		t.Fatal(err)
	}
	ov, err := s.GetPayoutOverview(as("finance"), &payoutv1.GetPayoutOverviewRequest{OrganizationId: org})
	if err != nil || ov.Policy.PayoutDayOfMonth != 20 || ov.NextPayoutDate != "2027-01-20" {
		t.Fatalf("override %v %v", ov, err)
	}
	if _, err := s.DeletePayoutPolicy(as("admin-a"), &payoutv1.DeletePayoutPolicyRequest{OrganizationId: org}); err != nil {
		t.Fatal(err)
	}
	ov, _ = s.GetPayoutOverview(as("finance"), &payoutv1.GetPayoutOverviewRequest{OrganizationId: org})
	if ov.Policy.PayoutDayOfMonth != 5 {
		t.Fatalf("still overridden: %v", ov.Policy)
	}
}

func record(msg proto.Message) *kgo.Record {
	b, _ := proto.Marshal(msg)
	return &kgo.Record{Value: b, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(msg))}}}
}

func TestReleaseAfterHold(t *testing.T) {
	s, _, clk := setup(t, "1234567890")
	ctx := context.Background()
	org, ev, hidden := uuid.NewString(), uuid.NewString(), uuid.NewString()
	ends := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, e := range []string{ev, hidden} {
		if err := s.Handle(ctx, record(&orderv1.OrderIssued{OrderId: uuid.NewString(), EventId: e, OrganizationId: org,
			Total: idr(100_000), EventEndsAt: timestamppb.New(ends)})); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Handle(ctx, record(&eventv1.EventChanged{EventId: hidden, OrganizationId: org, Status: eventv1.EventStatus_EVENT_STATUS_HIDDEN})); err != nil {
		t.Fatal(err)
	}
	released := func() (n int) {
		s.DB.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE type = $1`, string(proto.MessageName(&payoutv1.FundsReleased{}))).Scan(&n)
		return
	}
	clk.set(ends.Add(7*24*time.Hour - time.Minute)) // default hold: 7 days
	if err := s.Release(ctx); err != nil || released() != 0 {
		t.Fatalf("released early: %d %v", released(), err)
	}
	clk.set(ends.Add(7 * 24 * time.Hour))
	for range 2 {
		if err := s.Release(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if released() != 1 {
		t.Fatalf("FundsReleased %d, want 1 (the hidden event stays frozen)", released())
	}
	// Restoring the hidden event refreshes its end (fake: Jan 10) and unfreezes it.
	if err := s.Handle(ctx, record(&eventv1.EventChanged{EventId: hidden, OrganizationId: org, Status: eventv1.EventStatus_EVENT_STATUS_PUBLISHED})); err != nil {
		t.Fatal(err)
	}
	if err := s.Release(ctx); err != nil || released() != 1 {
		t.Fatalf("released before its new end: %d %v", released(), err)
	}
	clk.set(time.Date(2027, 1, 17, 12, 0, 0, 0, time.UTC))
	if err := s.Release(ctx); err != nil || released() != 2 {
		t.Fatalf("FundsReleased %d %v, want 2", released(), err)
	}
}
