package order

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/admission"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/order-svc/migrations"
)

// --- fakes of the services the saga talks to ---

type fakeEvents struct {
	eventv1.EventServiceClient
	resp *eventv1.GetTierResponse
}

func (f *fakeEvents) GetTier(context.Context, *eventv1.GetTierRequest, ...grpc.CallOption) (*eventv1.GetTierResponse, error) {
	return proto.Clone(f.resp).(*eventv1.GetTierResponse), nil
}

func (f *fakeEvents) GetEvent(_ context.Context, r *eventv1.GetEventRequest, _ ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	return &eventv1.GetEventResponse{Event: &eventv1.Event{Id: r.Id, OrganizationId: f.resp.OrganizationId}}, nil
}

type fakeOrgs struct{ orgv1.OrganizerServiceClient }

func (fakeOrgs) CheckMembership(_ context.Context, r *orgv1.CheckMembershipRequest, _ ...grpc.CallOption) (*orgv1.CheckMembershipResponse, error) {
	return &orgv1.CheckMembershipResponse{Member: r.UserId == "owner"}, nil
}

type hold struct {
	qty   int32
	state string // held, confirmed, released
}

// fakeInventory keeps the same rules as inventory-svc: never more than
// capacity held+sold, idempotent per order.
type fakeInventory struct {
	inventoryv1.InventoryServiceClient
	mu    sync.Mutex
	holds map[string]*hold
}

func (f *fakeInventory) used() (n int32) {
	for _, h := range f.holds {
		if h.state != "released" {
			n += h.qty
		}
	}
	return n
}

func (f *fakeInventory) Reserve(_ context.Context, r *inventoryv1.ReserveRequest, _ ...grpc.CallOption) (*inventoryv1.ReserveResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h, ok := f.holds[r.OrderId]; ok && h.state != "released" {
		return &inventoryv1.ReserveResponse{}, nil
	}
	if f.used()+r.Quantity > r.Capacity {
		return nil, status.Error(codes.ResourceExhausted, "sold out")
	}
	f.holds[r.OrderId] = &hold{qty: r.Quantity, state: "held"}
	return &inventoryv1.ReserveResponse{}, nil
}

func (f *fakeInventory) Confirm(_ context.Context, r *inventoryv1.ConfirmRequest, _ ...grpc.CallOption) (*inventoryv1.ConfirmResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, ok := f.holds[r.OrderId]
	if !ok || h.state == "released" {
		return nil, status.Error(codes.FailedPrecondition, "hold was released")
	}
	h.state = "confirmed"
	return &inventoryv1.ConfirmResponse{}, nil
}

func (f *fakeInventory) Release(_ context.Context, r *inventoryv1.ReleaseRequest, _ ...grpc.CallOption) (*inventoryv1.ReleaseResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h, ok := f.holds[r.OrderId]; ok && (h.state == "held" || (h.state == "confirmed" && r.Refund)) {
		h.state = "released"
	}
	return &inventoryv1.ReleaseResponse{}, nil
}

type fakePayments struct {
	paymentv1.PaymentServiceClient
	paid map[string]bool
}

func (f *fakePayments) CreateCharge(_ context.Context, r *paymentv1.CreateChargeRequest, _ ...grpc.CallOption) (*paymentv1.CreateChargeResponse, error) {
	return &paymentv1.CreateChargeResponse{Charge: &paymentv1.Charge{OrderId: r.OrderId, QrString: "QR-" + r.OrderId, Amount: r.Amount}}, nil
}

func (f *fakePayments) SyncCharge(_ context.Context, r *paymentv1.SyncChargeRequest, _ ...grpc.CallOption) (*paymentv1.SyncChargeResponse, error) {
	st := paymentv1.ChargeStatus_CHARGE_STATUS_PENDING
	if f.paid[r.OrderId] {
		st = paymentv1.ChargeStatus_CHARGE_STATUS_PAID
	}
	return &paymentv1.SyncChargeResponse{Charge: &paymentv1.Charge{OrderId: r.OrderId, Status: st}}, nil
}

// --- rig ---

var admissionKey = []byte("test-admission-key-0123456789abcdef")

type rig struct {
	s    *Server
	ev   *fakeEvents
	inv  *fakeInventory
	pay  *fakePayments
	jobs []string
}

func setup(t *testing.T, price int64, quota, perAccount int32) *rig {
	t.Helper()
	r := &rig{
		ev: &fakeEvents{resp: &eventv1.GetTierResponse{
			Tier: &eventv1.Tier{Id: uuid.NewString(), EventId: uuid.NewString(), Name: "Reguler", Price: &commonv1.Money{Idr: price},
				Quota: quota, PerAccountLimit: perAccount},
			OrganizationId: uuid.NewString(), EventStatus: eventv1.EventStatus_EVENT_STATUS_PUBLISHED, EventTitle: "Konser Senja",
			EventStartsAt: timestamppb.New(time.Now().Add(48 * time.Hour)), EventEndsAt: timestamppb.New(time.Now().Add(50 * time.Hour)),
		}},
		inv: &fakeInventory{holds: map[string]*hold{}},
		pay: &fakePayments{paid: map[string]bool{}},
	}
	r.s = &Server{DB: pgtest.Pool(t, migrations.FS), Events: r.ev, Orgs: fakeOrgs{}, Users: fakeUsers{}, Inventory: r.inv, Payments: r.pay,
		TTL: 10 * time.Minute, AdmissionKey: admissionKey,
		Enqueue: func(_ context.Context, subject, _ string, _ proto.Message) error {
			r.jobs = append(r.jobs, subject)
			return nil
		}}
	if _, err := r.s.DB.Exec(context.Background(), `UPDATE platform_fee_history SET bps = 300, flat_idr = 1000`); err != nil {
		t.Fatal(err)
	}
	if err := r.s.LoadFee(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r
}

func as(user string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: user, Email: user + "@example.com", Name: user})
}

func (r *rig) buy(t *testing.T, user string, qty int32, promo string) (*orderv1.Order, error) {
	t.Helper()
	resp, err := r.s.CreateOrder(as(user), &orderv1.CreateOrderRequest{TierId: r.ev.resp.Tier.Id, Quantity: qty, PromoCode: promo,
		IdempotencyKey: uuid.NewString()})
	if err != nil {
		return nil, err
	}
	return resp.Order, nil
}

func (r *rig) events(t *testing.T) []string {
	rows, _ := r.s.DB.Query(context.Background(), `SELECT type FROM outbox ORDER BY id`)
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (r *rig) pay_(t *testing.T, o *orderv1.Order) {
	t.Helper()
	if err := r.s.onPaid(context.Background(), &paymentv1.PaymentSucceeded{OrderId: o.Id, Amount: o.Total, PaidAt: timestamppb.Now()}); err != nil {
		t.Fatal(err)
	}
}

func (r *rig) status(t *testing.T, id string) orderv1.OrderStatus {
	o, err := r.s.get(context.Background(), uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}
	return o.Status
}

// --- tests ---

func TestFee(t *testing.T) {
	f := Fee{BPS: 300, FlatIDR: 1000}
	for _, c := range []struct {
		qty        int32
		total, fee int64
	}{{2, 100_000, 2000 + 3000}, {1, 0, 0}, {5, 3000, 3000} /* capped at total */} {
		if got := f.For(c.qty, c.total); got != c.fee {
			t.Errorf("For(%d, %d) = %d, want %d", c.qty, c.total, got, c.fee)
		}
	}
}

type fakeUsers struct{ userv1.UserServiceClient }

func (fakeUsers) IsSuperAdmin(_ context.Context, r *userv1.IsSuperAdminRequest, _ ...grpc.CallOption) (*userv1.IsSuperAdminResponse, error) {
	return &userv1.IsSuperAdminResponse{SuperAdmin: r.UserId == "admin"}, nil
}
func (fakeUsers) HasPermission(_ context.Context, r *userv1.HasPermissionRequest, _ ...grpc.CallOption) (*userv1.HasPermissionResponse, error) {
	return &userv1.HasPermissionResponse{Allowed: r.UserId == "admin"}, nil
}


func TestPlatformFeeIsEditable(t *testing.T) {
	r := setup(t, 100_000, 100, 0)
	_, err := r.s.SetPlatformFee(as("buyer"), &orderv1.SetPlatformFeeRequest{Bps: 100})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-admin set the fee: %v", err)
	}
	if _, err := r.s.SetPlatformFee(as("admin"), &orderv1.SetPlatformFeeRequest{Bps: 10_001}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bps over 100%%: %v", err)
	}
	f, err := r.s.SetPlatformFee(as("admin"), &orderv1.SetPlatformFeeRequest{Bps: 200, Flat: &commonv1.Money{Idr: 500}})
	if err != nil || f.Fee.Bps != 200 || f.Fee.UpdatedBy != "admin" {
		t.Fatalf("set fee %v %v", f, err)
	}
	o, err := r.buy(t, "u1", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if o.PlatformFee.Idr != 2*500+200_000*200/10_000 {
		t.Fatalf("fee %d after the change", o.PlatformFee.Idr)
	}
	var audits int
	r.s.DB.QueryRow(context.Background(), `SELECT count(*) FROM outbox WHERE topic = 'audit.events'`).Scan(&audits)
	if audits != 1 {
		t.Fatalf("audit records %d, want 1", audits)
	}
}

func TestFreeOrderIsIssuedAtOnce(t *testing.T) {
	r := setup(t, 0, 100, 0)
	o, err := r.buy(t, "ana", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != orderv1.OrderStatus_ORDER_STATUS_ISSUED || o.Charge != nil || o.PlatformFee.Idr != 0 {
		t.Fatalf("free order: %v", o)
	}
	if ev := r.events(t); len(ev) != 1 || ev[0] != "golan.order.v1.OrderIssued" {
		t.Fatalf("events %v", ev)
	}
}

func TestPaidOrderFlowIsIdempotent(t *testing.T) {
	r := setup(t, 150_000, 100, 0)
	ctx := as("budi")
	req := &orderv1.CreateOrderRequest{TierId: r.ev.resp.Tier.Id, Quantity: 2, IdempotencyKey: "tap-0000001"}
	a, err := r.s.CreateOrder(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.s.CreateOrder(ctx, req) // double tap
	if err != nil || b.Order.Id != a.Order.Id {
		t.Fatalf("double tap made a second order: %v %v", b, err)
	}
	o := a.Order
	if o.Status != orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT || o.Charge.GetQrString() == "" || o.Total.Idr != 300_000 {
		t.Fatalf("pending order: %v", o)
	}
	if o.PlatformFee.Idr != 2*1000+300_000*300/10_000 {
		t.Fatalf("fee %d", o.PlatformFee.Idr)
	}
	r.pay_(t, o)
	r.pay_(t, o) // duplicate event
	if st := r.status(t, o.Id); st != orderv1.OrderStatus_ORDER_STATUS_ISSUED {
		t.Fatalf("status %v", st)
	}
	if ev := r.events(t); len(ev) != 1 {
		t.Fatalf("events %v, want one OrderIssued", ev)
	}
}

func TestPerAccountLimit(t *testing.T) {
	r := setup(t, 50_000, 100, 3)
	first, err := r.buy(t, "cici", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.buy(t, "cici", 2, ""); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("over the limit: %v", err)
	}
	if _, err := r.buy(t, "dodi", 3, ""); err != nil {
		t.Fatalf("another account blocked: %v", err)
	}
	if _, err := r.s.CancelOrder(as("cici"), &orderv1.CancelOrderRequest{Id: first.Id}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.buy(t, "cici", 3, ""); err != nil {
		t.Fatalf("limit not given back after cancel: %v", err)
	}
}

func TestLimitHoldsUnderConcurrency(t *testing.T) {
	r := setup(t, 50_000, 1000, 4)
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := int32(0)
	for range 20 {
		wg.Go(func() {
			if o, err := r.buy(t, "eko", 1, ""); err == nil {
				mu.Lock()
				got += o.Quantity
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if got != 4 {
		t.Fatalf("one account got %d tickets with a limit of 4", got)
	}
}

func TestPromoAndCompensation(t *testing.T) {
	r := setup(t, 100_000, 3, 0)
	owner := as("owner")
	_, err := r.s.CreatePromo(owner, &orderv1.CreatePromoRequest{EventId: r.ev.resp.Tier.EventId, Promo: &orderv1.Promo{
		Code: "hemat50", PercentBps: 5000, MaxUses: 1,
		StartsAt: timestamppb.New(time.Now().Add(-time.Hour)), EndsAt: timestamppb.New(time.Now().Add(time.Hour))}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.CreatePromo(as("stranger"), &orderv1.CreatePromoRequest{EventId: r.ev.resp.Tier.EventId,
		Promo: &orderv1.Promo{Code: "HACK", PercentBps: 10000, MaxUses: 99}}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-member created a promo: %v", err)
	}
	// Sold out: the promo use must come back.
	if _, err := r.buy(t, "fani", 4, "HEMAT50"); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("want sold out, got %v", err)
	}
	o, err := r.buy(t, "fani", 2, "hemat50")
	if err != nil {
		t.Fatalf("promo not given back after a failed order: %v", err)
	}
	if o.Discount.Idr != 100_000 || o.Total.Idr != 100_000 {
		t.Fatalf("discount %d total %d", o.Discount.Idr, o.Total.Idr)
	}
	if _, err := r.buy(t, "gita", 1, "HEMAT50"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("promo used past max_uses: %v", err)
	}
}

func TestQRISCeiling(t *testing.T) {
	r := setup(t, 2_500_000, 100, 0)
	if _, err := r.buy(t, "hadi", 5, ""); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Rp12.500.000 accepted: %v", err)
	}
}

func TestWaitingRoomNeedsAdmission(t *testing.T) {
	r := setup(t, 50_000, 100, 0)
	r.ev.resp.WaitingRoom = true
	if _, err := r.buy(t, "ina", 1, ""); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("no token: %v", err)
	}
	tok, _ := admission.Sign(admissionKey, r.ev.resp.Tier.EventId, "ina", time.Now().Add(time.Minute))
	stolen := &orderv1.CreateOrderRequest{TierId: r.ev.resp.Tier.Id, Quantity: 1, IdempotencyKey: uuid.NewString(), AdmissionToken: tok}
	if _, err := r.s.CreateOrder(as("joko"), stolen); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("another account used ina's token: %v", err)
	}
	stolen.IdempotencyKey = uuid.NewString()
	if _, err := r.s.CreateOrder(as("ina"), stolen); err != nil {
		t.Fatalf("own token refused: %v", err)
	}
}

func expireAll(t *testing.T, r *rig) {
	t.Helper()
	ctx := context.Background()
	if _, err := r.s.DB.Exec(ctx, `UPDATE orders SET expires_at = now() - interval '1 minute' WHERE status = 'pending_payment'`); err != nil {
		t.Fatal(err)
	}
	if err := r.s.sweepOnce(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestLatePayment(t *testing.T) {
	r := setup(t, 80_000, 2, 0)
	late, _ := r.buy(t, "kiki", 2, "")
	expireAll(t, r)
	if st := r.status(t, late.Id); st != orderv1.OrderStatus_ORDER_STATUS_EXPIRED {
		t.Fatalf("status %v, want expired", st)
	}
	// Seats are free again; paying late still gets the tickets.
	r.pay_(t, late)
	if st := r.status(t, late.Id); st != orderv1.OrderStatus_ORDER_STATUS_ISSUED {
		t.Fatalf("late payment with seats left: %v", st)
	}

	// Now with the seats taken by someone else: refund, never oversell.
	r2 := setup(t, 80_000, 2, 0)
	slow, _ := r2.buy(t, "lala", 2, "")
	expireAll(t, r2)
	fast, err := r2.buy(t, "mira", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	r2.pay_(t, fast)
	r2.pay_(t, slow)
	if st := r2.status(t, slow.Id); st != orderv1.OrderStatus_ORDER_STATUS_REFUND_PENDING {
		t.Fatalf("late payment on a sold-out tier: %v, want refund pending", st)
	}
	if r2.inv.used() != 2 {
		t.Fatalf("oversold: %d seats used of 2", r2.inv.used())
	}
	if n := len(r2.jobs); n == 0 || r2.jobs[n-1] != SubjectRefund {
		t.Fatalf("refund not queued: %v", r2.jobs)
	}
	if err := r2.s.onRefunded(context.Background(), &paymentv1.PaymentRefunded{OrderId: slow.Id, Amount: slow.Total}); err != nil {
		t.Fatal(err)
	}
	if st := r2.status(t, slow.Id); st != orderv1.OrderStatus_ORDER_STATUS_REFUNDED {
		t.Fatalf("status %v, want refunded", st)
	}
}

func TestSweepKeepsAPaidOrder(t *testing.T) {
	r := setup(t, 80_000, 10, 0)
	o, _ := r.buy(t, "nina", 1, "")
	r.pay.paid[o.Id] = true // paid at Midtrans, event not here yet
	expireAll(t, r)
	if st := r.status(t, o.Id); st != orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT {
		t.Fatalf("paid order was expired: %v", st)
	}
}

func TestRefundOfIssuedOrderFreesSeats(t *testing.T) {
	r := setup(t, 80_000, 1, 0)
	o, _ := r.buy(t, "oki", 1, "")
	r.pay_(t, o)
	if err := r.s.onRefunded(context.Background(), &paymentv1.PaymentRefunded{OrderId: o.Id, Amount: o.Total}); err != nil {
		t.Fatal(err)
	}
	if ev := r.events(t); len(ev) != 2 || ev[1] != "golan.order.v1.OrderRefunded" {
		t.Fatalf("events %v", ev)
	}
	if _, err := r.buy(t, "putri", 1, ""); err != nil {
		t.Fatalf("refunded seat not back on sale: %v", err)
	}
}

func TestOrganizerSalesView(t *testing.T) {
	r := setup(t, 0, 100, 0)
	for range 3 {
		if _, err := r.buy(t, "qori", 1, ""); err != nil {
			t.Fatal(err)
		}
	}
	page, err := r.s.ListEventOrders(as("owner"), &orderv1.ListEventOrdersRequest{EventId: r.ev.resp.Tier.EventId, PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Orders) != 2 || page.NextPageToken == "" || page.TicketsSold != 3 {
		t.Fatalf("page 1: %d orders, token %q, sold %d", len(page.Orders), page.NextPageToken, page.TicketsSold)
	}
	next, err := r.s.ListEventOrders(as("owner"), &orderv1.ListEventOrdersRequest{EventId: r.ev.resp.Tier.EventId, PageSize: 2, PageToken: page.NextPageToken})
	if err != nil || len(next.Orders) != 1 || next.NextPageToken != "" {
		t.Fatalf("page 2: %v %v", next, err)
	}
	if _, err := r.s.ListEventOrders(as("qori"), &orderv1.ListEventOrdersRequest{EventId: r.ev.resp.Tier.EventId}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("buyer saw the sales list: %v", err)
	}
}

func TestOrderPageGetsLiveStatus(t *testing.T) {
	r := setup(t, 150_000, 100, 0)
	var pushed []string
	r.s.RealtimeKey = []byte("test-realtime-key-0123456789abcdef")
	r.s.Publish = func(_ context.Context, ch string, data any) error {
		pushed = append(pushed, ch+" "+data.(map[string]string)["status"])
		return nil
	}
	o, err := r.buy(t, "budi", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.s.GetOrder(as("budi"), &orderv1.GetOrderRequest{Id: o.Id})
	if err != nil || got.RealtimeChannel != "order:"+o.Id || got.RealtimeToken == "" || got.RealtimeSubscriptionToken == "" {
		t.Fatalf("pending order must carry live-update tokens: %+v %v", got, err)
	}
	r.pay_(t, o)
	if want := "order:" + o.Id + " issued"; len(pushed) != 1 || pushed[0] != want {
		t.Fatalf("pushed %v, want [%s]", pushed, want)
	}
	if got, _ := r.s.GetOrder(as("budi"), &orderv1.GetOrderRequest{Id: o.Id}); got.RealtimeToken != "" {
		t.Fatal("a settled order has nothing to wait for")
	}
	// an expired order is pushed too
	o2, _ := r.buy(t, "ani", 1, "")
	r.s.abandon(context.Background(), uuid.MustParse(o2.Id), "expired")
	if len(pushed) != 2 || pushed[1] != "order:"+o2.Id+" expired" {
		t.Fatalf("pushed %v", pushed)
	}
}

func TestScheduledFeeAndHistory(t *testing.T) {
	r := setup(t, 100_000, 100, 0)
	ctx := context.Background()
	if _, err := r.s.SetPlatformFee(as("admin"), &orderv1.SetPlatformFeeRequest{Bps: 100, EffectiveFrom: timestamppb.New(time.Now().AddDate(2, 0, 0))}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("a date over a year ahead: %v", err)
	}
	later, err := r.s.SetPlatformFee(as("admin"), &orderv1.SetPlatformFeeRequest{Bps: 900, EffectiveFrom: timestamppb.New(time.Now().Add(48 * time.Hour))})
	if err != nil {
		t.Fatal(err)
	}
	o, err := r.buy(t, "u1", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if o.PlatformFee.Idr != 1000+100_000*300/10_000 {
		t.Fatalf("a scheduled fee changed today's fee: %d", o.PlatformFee.Idr)
	}
	g, err := r.s.GetPlatformFee(as("admin"), &orderv1.GetPlatformFeeRequest{})
	if err != nil || g.Fee.Bps != 300 || len(g.Fees) != 2 || g.Fees[0].Id != later.Fee.Id {
		t.Fatalf("history %v %v", g, err)
	}
	// Once its date passes the scheduled fee takes over, at the next refresh.
	if _, err := r.s.DB.Exec(ctx, `UPDATE platform_fee_history SET effective_from = now() WHERE id = $1`, later.Fee.Id); err != nil {
		t.Fatal(err)
	}
	if err := r.s.LoadFee(ctx); err != nil || r.s.fee.Load().BPS != 900 {
		t.Fatalf("scheduled fee not picked up: %v", err)
	}
	if _, err := r.s.CancelPlatformFee(as("admin"), &orderv1.CancelPlatformFeeRequest{Id: later.Fee.Id}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("cancelled a fee already in force: %v", err)
	}
	next, _ := r.s.SetPlatformFee(as("admin"), &orderv1.SetPlatformFeeRequest{Bps: 50, EffectiveFrom: timestamppb.New(time.Now().Add(time.Hour))})
	if _, err := r.s.CancelPlatformFee(as("buyer"), &orderv1.CancelPlatformFeeRequest{Id: next.Fee.Id}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-admin cancelled: %v", err)
	}
	if _, err := r.s.CancelPlatformFee(as("admin"), &orderv1.CancelPlatformFeeRequest{Id: next.Fee.Id}); err != nil {
		t.Fatal(err)
	}
}

func TestFinanceSummary(t *testing.T) {
	r := setup(t, 100_000, 100, 0)
	ctx := context.Background()
	if _, err := r.s.GetFinanceSummary(as("buyer"), &orderv1.GetFinanceSummaryRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-admin read finance: %v", err)
	}
	if _, err := r.s.GetFinanceSummary(as("admin"), &orderv1.GetFinanceSummaryRequest{Days: 5}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("odd period: %v", err)
	}
	paid, err := r.buy(t, "u1", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	r.pay_(t, paid)
	if _, err := r.buy(t, "u2", 1, ""); err != nil { // never paid
		t.Fatal(err)
	}
	g, err := r.s.GetFinanceSummary(as("admin"), &orderv1.GetFinanceSummaryRequest{Days: 7})
	if err != nil {
		t.Fatal(err)
	}
	if g.Totals.Gross.Idr != paid.Total.Idr || g.Totals.PlatformFee.Idr != paid.PlatformFee.Idr || g.Totals.Orders != 1 || g.Totals.Tickets != 2 {
		t.Fatalf("totals %v", g.Totals)
	}
	if len(g.Series) != 7 || g.Series[6].Gross.Idr != paid.Total.Idr || g.Series[0].Orders != 0 {
		t.Fatalf("series %v", g.Series)
	}
	if len(g.TopEvents) != 1 || g.TopEvents[0].Name != "Konser Senja" || len(g.TopOrganizations) != 1 || g.LifetimeFee.Idr != paid.PlatformFee.Idr {
		t.Fatalf("top %v %v %v", g.TopEvents, g.TopOrganizations, g.LifetimeFee)
	}
	if _, err := r.s.DB.Exec(ctx, `UPDATE orders SET status = 'refunded' WHERE id = $1`, paid.Id); err != nil {
		t.Fatal(err)
	}
	g, _ = r.s.GetFinanceSummary(as("admin"), &orderv1.GetFinanceSummaryRequest{Days: 7})
	if g.Totals.Gross.Idr != 0 || g.Totals.Refunded.Idr != paid.Total.Idr || g.Totals.Refunds != 1 || g.LifetimeFee.Idr != 0 {
		t.Fatalf("after refund %v", g.Totals)
	}
}
