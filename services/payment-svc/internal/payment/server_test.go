package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/payment-svc/internal/midtrans"
	"github.com/UnknowUser0/golan-event/services/payment-svc/migrations"
)

const key = "test-server-key"

type rig struct {
	s    *Server
	fake *midtrans.Fake
	mt   *httptest.Server
	hook *httptest.Server
}

func setup(t *testing.T) *rig {
	t.Helper()
	db := pgtest.Pool(t, migrations.FS)
	fake := &midtrans.Fake{ServerKey: key}
	mt := httptest.NewServer(fake)
	t.Cleanup(mt.Close)
	s := &Server{DB: db, MT: &midtrans.Client{BaseURL: mt.URL, ServerKey: key, Acquirer: "gopay", HTTP: mt.Client()}}
	hook := httptest.NewServer(http.HandlerFunc(s.Webhook))
	t.Cleanup(hook.Close)
	fake.WebhookURL = hook.URL
	return &rig{s, fake, mt, hook}
}

func (r *rig) charge(t *testing.T, amount int64) string {
	t.Helper()
	id := uuid.NewString()
	resp, err := r.s.CreateCharge(context.Background(), &paymentv1.CreateChargeRequest{
		OrderId: id, Amount: &commonv1.Money{Idr: amount}, ExpiresAt: timestamppb.New(time.Now().Add(10 * time.Minute))})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Charge.QrString == "" || resp.Charge.Status != paymentv1.ChargeStatus_CHARGE_STATUS_PENDING {
		t.Fatalf("charge not pending with QR: %v", resp.Charge)
	}
	return id
}

func (r *rig) sim(t *testing.T, what, id string) int {
	t.Helper()
	resp, err := http.Post(r.mt.URL+"/_sim/"+what+"/"+id, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func (r *rig) status(t *testing.T, id string) string {
	var st string
	if err := r.s.DB.QueryRow(context.Background(), `SELECT status FROM charges WHERE order_id = $1`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

func (r *rig) events(t *testing.T) []string {
	rows, _ := r.s.DB.Query(context.Background(), `SELECT type FROM outbox ORDER BY id`)
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPaidWebhookIsAppliedOnce(t *testing.T) {
	r := setup(t)
	id := r.charge(t, 50_000)
	if code := r.sim(t, "pay", id); code != 200 {
		t.Fatalf("webhook answered %d", code)
	}
	for range 3 { // Midtrans retries and duplicates notifications
		if code := r.sim(t, "notify", id); code != 200 {
			t.Fatalf("duplicate webhook answered %d", code)
		}
	}
	if st := r.status(t, id); st != "paid" {
		t.Fatalf("status %s, want paid", st)
	}
	if ev := r.events(t); len(ev) != 1 {
		t.Fatalf("events %v, want exactly one PaymentSucceeded", ev)
	}
}

func TestForgedWebhookIsRejected(t *testing.T) {
	r := setup(t)
	id := r.charge(t, 50_000)
	for name, body := range map[string]midtrans.Status{
		"wrong signature": {OrderID: id, StatusCode: "200", GrossAmount: "50000.00", TransactionStatus: "settlement", SignatureKey: "00"},
		"signed with another key": {OrderID: id, StatusCode: "200", GrossAmount: "50000.00", TransactionStatus: "settlement",
			SignatureKey: midtrans.Signature(id, "200", "50000.00", "attacker-key")},
		"random": {OrderID: uuid.NewString(), SignatureKey: "x"},
	} {
		b, _ := json.Marshal(body)
		resp, err := http.Post(r.hook.URL, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: answered %d, want 401", name, resp.StatusCode)
		}
	}
	// A correctly signed body that lies about the status is still not
	// trusted: the status API says pending, so nothing changes.
	b, _ := json.Marshal(midtrans.Status{OrderID: id, StatusCode: "200", GrossAmount: "50000.00", TransactionStatus: "settlement",
		SignatureKey: midtrans.Signature(id, "200", "50000.00", key)})
	resp, _ := http.Post(r.hook.URL, "application/json", bytes.NewReader(b))
	resp.Body.Close()
	if st := r.status(t, id); st != "pending" {
		t.Fatalf("status %s after a lying webhook, want pending", st)
	}
	if ev := r.events(t); len(ev) != 0 {
		t.Fatalf("events %v, want none", ev)
	}
}

func TestLatePaymentAfterExpiryStillCounts(t *testing.T) {
	r := setup(t)
	id := r.charge(t, 75_000)
	// The order gave up on the charge (sweeper) before the buyer paid.
	if _, err := r.s.DB.Exec(context.Background(), `UPDATE charges SET status = 'expired' WHERE order_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	r.sim(t, "pay", id)
	if st := r.status(t, id); st != "paid" {
		t.Fatalf("status %s, want paid: money arrived and order-svc must decide issue or refund", st)
	}
	if ev := r.events(t); len(ev) != 1 {
		t.Fatalf("events %v, want one PaymentSucceeded", ev)
	}
}

func TestRefundHappensExactlyOnce(t *testing.T) {
	r := setup(t)
	id := r.charge(t, 20_000)
	r.sim(t, "pay", id)
	ctx := context.Background()
	for range 3 { // a retried job must not refund twice
		if err := r.s.Refund(ctx, &paymentv1.RefundJob{OrderId: id, Reason: "sold out after late payment"}); err != nil {
			t.Fatal(err)
		}
	}
	if n := r.fake.Refunds[id]; n != 1 {
		t.Fatalf("refunds at Midtrans %d, want 1", n)
	}
	if st := r.status(t, id); st != "refunded" {
		t.Fatalf("status %s, want refunded", st)
	}
	if ev := r.events(t); len(ev) != 2 {
		t.Fatalf("events %v, want PaymentSucceeded + PaymentRefunded", ev)
	}
}

func TestCreateChargeIsIdempotentAndBounded(t *testing.T) {
	r := setup(t)
	ctx := context.Background()
	id := uuid.NewString()
	req := &paymentv1.CreateChargeRequest{OrderId: id, Amount: &commonv1.Money{Idr: 10_000}, ExpiresAt: timestamppb.New(time.Now().Add(10 * time.Minute))}
	a, err := r.s.CreateCharge(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.s.CreateCharge(ctx, req)
	if err != nil || a.Charge.QrString != b.Charge.QrString {
		t.Fatalf("repeat gave %v, %v", b, err)
	}
	req = &paymentv1.CreateChargeRequest{OrderId: uuid.NewString(), Amount: &commonv1.Money{Idr: midtrans.MaxAmount + 1}, ExpiresAt: req.ExpiresAt}
	if _, err := r.s.CreateCharge(ctx, req); err == nil {
		t.Fatal("charge above Rp10.000.000 accepted")
	}
}

func TestCancelAndReconcile(t *testing.T) {
	r := setup(t)
	ctx := context.Background()
	unpaid := r.charge(t, 30_000)
	if err := r.s.Cancel(ctx, &paymentv1.CancelJob{OrderId: unpaid}); err != nil {
		t.Fatal(err)
	}
	if st := r.status(t, unpaid); st != "cancelled" {
		t.Fatalf("status %s, want cancelled", st)
	}
	// Paid at Midtrans but the webhook never reached us.
	lost := r.charge(t, 40_000)
	r.fake.WebhookURL = ""
	r.sim(t, "pay", lost)
	checked, mism, err := r.s.Reconcile(ctx, "2026-12-17", time.Now().Add(-48*time.Hour))
	if err != nil || checked != 2 || mism != 1 {
		t.Fatalf("reconcile checked=%d mismatches=%d err=%v, want 2/1", checked, mism, err)
	}
	if st := r.status(t, lost); st != "paid" {
		t.Fatalf("status %s, want paid after reconcile", st)
	}
	if again, _, _ := r.s.Reconcile(ctx, "2026-12-17", time.Now()); again != -1 {
		t.Fatal("same day reconciled twice")
	}
}
