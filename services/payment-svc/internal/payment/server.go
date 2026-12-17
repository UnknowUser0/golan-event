// Package payment owns Midtrans QRIS charges. A charge only counts as paid
// when a signed webhook arrives AND the Midtrans status API, asked right
// then, says so with the same amount (spec §5). Everything else is a hint.
package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/services/payment-svc/internal/midtrans"
)

// Topic carries PaymentSucceeded / PaymentRefunded, keyed by order id.
const Topic = "payment.events"

// NATS subjects of the jobs this service runs.
const (
	SubjectRefund = "jobs.payment.refund"
	SubjectCancel = "jobs.payment.cancel"
)

var (
	meter       = otel.Meter("payment-svc")
	webhooks, _ = meter.Int64Counter("payment_webhooks_total", metric.WithDescription("Midtrans notifications by result"))
	// Alerted on (deploy/observability): any mismatch means money and records disagree.
	mismatches, _ = meter.Int64Counter("payment_reconcile_mismatches_total")
)

type Server struct {
	paymentv1.UnimplementedPaymentServiceServer
	DB *pgxpool.Pool
	MT *midtrans.Client
}

const chargeCols = `order_id, amount, status, qr_string, qr_url, expires_at, paid_at`

func scanCharge(row pgx.Row) (*paymentv1.Charge, error) {
	var id uuid.UUID
	var amount int64
	var st, qr, qrURL string
	var exp time.Time
	var paid *time.Time
	if err := row.Scan(&id, &amount, &st, &qr, &qrURL, &exp, &paid); err != nil {
		return nil, err
	}
	c := &paymentv1.Charge{OrderId: id.String(), Status: statusEnum[st], Amount: &commonv1.Money{Idr: amount},
		QrString: qr, QrUrl: qrURL, ExpiresAt: timestamppb.New(exp)}
	if paid != nil {
		c.PaidAt = timestamppb.New(*paid)
	}
	return c, nil
}

var statusEnum = map[string]paymentv1.ChargeStatus{
	"creating": paymentv1.ChargeStatus_CHARGE_STATUS_PENDING, "pending": paymentv1.ChargeStatus_CHARGE_STATUS_PENDING,
	"paid": paymentv1.ChargeStatus_CHARGE_STATUS_PAID, "expired": paymentv1.ChargeStatus_CHARGE_STATUS_EXPIRED,
	"cancelled": paymentv1.ChargeStatus_CHARGE_STATUS_CANCELLED, "refunded": paymentv1.ChargeStatus_CHARGE_STATUS_REFUNDED,
	"failed": paymentv1.ChargeStatus_CHARGE_STATUS_FAILED,
}

func (s *Server) get(ctx context.Context, order uuid.UUID) (*paymentv1.Charge, error) {
	c, err := scanCharge(s.DB.QueryRow(ctx, `SELECT `+chargeCols+` FROM charges WHERE order_id = $1`, order))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "no charge for this order")
	}
	return c, err
}

func (s *Server) CreateCharge(ctx context.Context, r *paymentv1.CreateChargeRequest) (*paymentv1.CreateChargeResponse, error) {
	order, err := uuid.Parse(r.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	amount := r.GetAmount().GetIdr()
	if amount < 1 || amount > midtrans.MaxAmount {
		return nil, status.Errorf(codes.InvalidArgument, "amount must be 1-%d", midtrans.MaxAmount)
	}
	exp := r.GetExpiresAt().AsTime()
	if !r.GetExpiresAt().IsValid() || time.Until(exp) < time.Minute || time.Until(exp) > time.Hour {
		return nil, status.Error(codes.InvalidArgument, "expiry must be 1-60 minutes ahead")
	}
	tag, err := s.DB.Exec(ctx, `INSERT INTO charges (order_id, amount, status, expires_at) VALUES ($1, $2, 'creating', $3)
		ON CONFLICT (order_id) DO NOTHING`, order, amount, exp)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 { // idempotent repeat
		c, err := s.get(ctx, order)
		if err != nil {
			return nil, err
		}
		if c.QrString == "" && c.QrUrl == "" {
			return nil, status.Error(codes.Unavailable, "charge is still being created or failed; start a new order")
		}
		return &paymentv1.CreateChargeResponse{Charge: c}, nil
	}
	st, err := s.MT.Charge(ctx, order.String(), amount, exp)
	if err != nil {
		slog.Error("midtrans charge failed", "order", order, "err", err)
		s.DB.Exec(context.WithoutCancel(ctx), `UPDATE charges SET status = 'failed', updated_at = now() WHERE order_id = $1`, order)
		return nil, status.Error(codes.Unavailable, "payment provider unavailable")
	}
	c, err := scanCharge(s.DB.QueryRow(ctx, `UPDATE charges SET status = 'pending', transaction_id = $2, qr_string = $3, qr_url = $4, updated_at = now()
		WHERE order_id = $1 AND status = 'creating' RETURNING `+chargeCols, order, st.TransactionID, st.QRString, st.QRURL()))
	if err != nil {
		return nil, err
	}
	return &paymentv1.CreateChargeResponse{Charge: c}, nil
}

func (s *Server) SyncCharge(ctx context.Context, r *paymentv1.SyncChargeRequest) (*paymentv1.SyncChargeResponse, error) {
	order, err := uuid.Parse(r.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	if _, err := s.get(ctx, order); err != nil {
		return nil, err
	}
	st, err := s.MT.GetStatus(ctx, order.String())
	if err != nil {
		var ae *midtrans.APIError
		if !errors.As(err, &ae) || ae.StatusCode != "404" {
			return nil, status.Error(codes.Unavailable, "payment provider unavailable")
		}
		// Never reached Midtrans: nothing to sync.
	} else if err := s.Apply(ctx, st); err != nil {
		return nil, err
	}
	c, err := s.get(ctx, order)
	if err != nil {
		return nil, err
	}
	return &paymentv1.SyncChargeResponse{Charge: c}, nil
}

// errUnknownOrder: a notification or status for an order we never charged.
var errUnknownOrder = errors.New("unknown order")

// Apply moves a charge to what Midtrans reports. st must come from the
// Midtrans API itself (never straight from a webhook body). Idempotent:
// duplicates and stale statuses change nothing.
func (s *Server) Apply(ctx context.Context, st midtrans.Status) error {
	order, err := uuid.Parse(st.OrderID)
	if err != nil {
		return errUnknownOrder
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var amount int64
		var cur string
		err := tx.QueryRow(ctx, `SELECT amount, status FROM charges WHERE order_id = $1 FOR UPDATE`, order).Scan(&amount, &cur)
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnknownOrder
		}
		if err != nil {
			return err
		}
		got, err := st.Amount()
		if err != nil || got != amount {
			mismatches.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", "amount")))
			slog.Error("payment: amount mismatch, not applied", "order", order, "ours", amount, "midtrans", st.GrossAmount)
			return fmt.Errorf("amount mismatch for %s", order)
		}
		next := expected(st)
		if next == "" {
			return nil // pending, authorize: nothing to do
		}
		allowed := map[string][]string{
			// A late payment settles at the bank even after we gave up on it.
			"paid":      {"creating", "pending", "expired", "cancelled", "failed"},
			"refunded":  {"paid"},
			"expired":   {"creating", "pending"},
			"cancelled": {"creating", "pending"},
			"failed":    {"creating", "pending"},
		}
		ok := false
		for _, from := range allowed[next] {
			ok = ok || from == cur
		}
		if !ok {
			return nil
		}
		now := time.Now()
		var event proto.Message
		switch next {
		case "paid":
			paidAt := now
			if t, err := time.ParseInLocation("2006-01-02 15:04:05", st.SettlementTime, jakarta); err == nil {
				paidAt = t
			}
			_, err = tx.Exec(ctx, `UPDATE charges SET status = 'paid', paid_at = $2, transaction_id = $3, updated_at = now() WHERE order_id = $1`,
				order, paidAt, st.TransactionID)
			event = &paymentv1.PaymentSucceeded{OrderId: order.String(), Amount: &commonv1.Money{Idr: amount},
				TransactionId: st.TransactionID, PaidAt: timestamppb.New(paidAt)}
		case "refunded":
			_, err = tx.Exec(ctx, `UPDATE charges SET status = 'refunded', refunded_at = now(), updated_at = now() WHERE order_id = $1`, order)
			event = &paymentv1.PaymentRefunded{OrderId: order.String(), Amount: &commonv1.Money{Idr: amount}, RefundedAt: timestamppb.New(now)}
		default:
			_, err = tx.Exec(ctx, `UPDATE charges SET status = $2, updated_at = now() WHERE order_id = $1`, order, next)
		}
		if err != nil || event == nil {
			return err
		}
		slog.Info("payment: charge "+next, "order", order, "from", cur)
		return outbox.Add(ctx, tx, Topic, order.String(), event)
	})
}

// Midtrans reports local Jakarta time without a zone.
var jakarta, _ = time.LoadLocation("Asia/Jakarta")

// Webhook handles POST /webhooks/midtrans. The body is only trusted to name
// an order: after the signature check, the status is fetched from Midtrans.
// Responses: 200 handled (or duplicate), 401 forged, 404 unknown order,
// 503 retry later (Midtrans retries; reconciliation is the backstop).
func (s *Server) Webhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var n midtrans.Status
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&n); err != nil {
		webhooks.Add(ctx, 1, metric.WithAttributes(attribute.String("result", "bad_body")))
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	sigErr := midtrans.VerifyNotification(n, s.MT.ServerKey)
	s.DB.Exec(ctx, `INSERT INTO notifications (order_id, transaction_status, signature_ok) VALUES ($1, $2, $3)`,
		truncate(n.OrderID, 64), truncate(n.TransactionStatus, 32), sigErr == nil)
	if sigErr != nil {
		webhooks.Add(ctx, 1, metric.WithAttributes(attribute.String("result", "bad_signature")))
		slog.Warn("payment: webhook with bad signature", "order", truncate(n.OrderID, 64), "ip", r.Header.Get("X-Forwarded-For"))
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	st, err := s.MT.GetStatus(ctx, n.OrderID)
	if err == nil {
		err = s.Apply(ctx, st)
	}
	switch {
	case errors.Is(err, errUnknownOrder):
		webhooks.Add(ctx, 1, metric.WithAttributes(attribute.String("result", "unknown_order")))
		http.Error(w, "unknown order", http.StatusNotFound)
	case err != nil:
		webhooks.Add(ctx, 1, metric.WithAttributes(attribute.String("result", "error")))
		slog.Error("payment: webhook not applied", "order", n.OrderID, "err", err)
		http.Error(w, "try again", http.StatusServiceUnavailable)
	default:
		webhooks.Add(ctx, 1, metric.WithAttributes(attribute.String("result", "ok")))
		w.Write([]byte("ok"))
	}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// Refund runs a RefundJob: full refund of a paid charge. refund_key = order
// id, so a retried job can't refund twice.
func (s *Server) Refund(ctx context.Context, j *paymentv1.RefundJob) error {
	c, err := s.get(ctx, uuid.MustParse(j.GetOrderId()))
	if status.Code(err) == codes.NotFound {
		return fmt.Errorf("%w: no charge for %s", jobs.Permanent, j.GetOrderId())
	}
	if err != nil {
		return err
	}
	if c.Status == paymentv1.ChargeStatus_CHARGE_STATUS_REFUNDED {
		return nil
	}
	if c.Status != paymentv1.ChargeStatus_CHARGE_STATUS_PAID {
		return fmt.Errorf("%w: charge %s is %s, not paid", jobs.Permanent, j.GetOrderId(), c.Status)
	}
	if _, err := s.MT.Refund(ctx, j.GetOrderId(), truncate(j.GetReason(), 255)); err != nil {
		var ae *midtrans.APIError
		if errors.As(err, &ae) && (ae.StatusCode == "202" || ae.StatusCode == "414" || ae.StatusCode == "412") {
			// Denied by the bank or not refundable: a person must act.
			mismatches.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", "refund_rejected")))
			return fmt.Errorf("%w: refund rejected: %v", jobs.Permanent, err)
		}
		return err
	}
	st, err := s.MT.GetStatus(ctx, j.GetOrderId())
	if err != nil {
		return err
	}
	return s.Apply(ctx, st)
}

// Cancel runs a CancelJob: void an unpaid QRIS. If the buyer paid in the
// meantime Midtrans says so, and Apply records the (late) payment.
func (s *Server) Cancel(ctx context.Context, j *paymentv1.CancelJob) error {
	if _, err := s.MT.Cancel(ctx, j.GetOrderId()); err != nil {
		var ae *midtrans.APIError
		if !errors.As(err, &ae) || ae.StatusCode != "404" {
			return err
		}
	}
	st, err := s.MT.GetStatus(ctx, j.GetOrderId())
	if err != nil {
		var ae *midtrans.APIError
		if errors.As(err, &ae) && ae.StatusCode == "404" {
			return nil // never reached Midtrans
		}
		return err
	}
	if err := s.Apply(ctx, st); !errors.Is(err, errUnknownOrder) {
		return err
	}
	return nil
}
