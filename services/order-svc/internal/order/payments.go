package order

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
)

// HandlePayment consumes payment.events. Every branch is idempotent: the
// order's status decides, so a redelivered event changes nothing.
func (s *Server) HandlePayment(ctx context.Context, r *kgo.Record) error {
	switch kafka.TypeOf(r) {
	case string(proto.MessageName(&paymentv1.PaymentSucceeded{})):
		var ev paymentv1.PaymentSucceeded
		if err := proto.Unmarshal(r.Value, &ev); err != nil {
			slog.Error("order: undecodable PaymentSucceeded skipped", "err", err)
			return nil
		}
		return s.onPaid(ctx, &ev)
	case string(proto.MessageName(&paymentv1.PaymentRefunded{})):
		var ev paymentv1.PaymentRefunded
		if err := proto.Unmarshal(r.Value, &ev); err != nil {
			slog.Error("order: undecodable PaymentRefunded skipped", "err", err)
			return nil
		}
		return s.onRefunded(ctx, &ev)
	}
	return nil
}

func (s *Server) onPaid(ctx context.Context, ev *paymentv1.PaymentSucceeded) error {
	id, err := uuid.Parse(ev.GetOrderId())
	if err != nil {
		return nil
	}
	var st string
	var total int64
	var tier, event uuid.UUID
	var qty int32
	err = s.DB.QueryRow(ctx, `SELECT status, total, tier_id, event_id, quantity FROM orders WHERE id = $1`, id).Scan(&st, &total, &tier, &event, &qty)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Error("order: payment for an unknown order", "order", id)
		return nil
	}
	if err != nil {
		return err
	}
	paidAt := ev.GetPaidAt().AsTime()
	if ev.GetAmount().GetIdr() != total {
		slog.Error("order: paid amount differs from order total, refunding", "order", id, "paid", ev.GetAmount().GetIdr(), "total", total)
		return s.refund(ctx, id, "paid amount differs from order total")
	}
	switch st {
	case "issued", "refund_pending", "refunded":
		return nil // duplicate
	case "pending_payment":
		_, err := s.Inventory.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: id.String()})
		if err == nil {
			return s.issueOrRefund(ctx, id, paidAt)
		}
		if status.Code(err) != codes.FailedPrecondition {
			return err // retried by the consumer
		}
		// The hold expired under us: treat it as a late payment.
	}
	// Late payment (spec §5): issue if seats remain, otherwise refund.
	t, err := s.Events.GetTier(ctx, &eventv1.GetTierRequest{TierId: tier.String()})
	if err != nil {
		return err
	}
	_, err = s.Inventory.Reserve(ctx, &inventoryv1.ReserveRequest{OrderId: id.String(), TierId: tier.String(), EventId: event.String(),
		Quantity: qty, Capacity: t.GetTier().GetQuota(), ExpiresAt: timestamppb.New(time.Now().Add(5 * time.Minute))})
	if status.Code(err) == codes.ResourceExhausted {
		slog.Warn("order: late payment but sold out, refunding", "order", id)
		return s.refund(ctx, id, "paid after the order expired and tickets sold out")
	}
	if err != nil {
		return err
	}
	if _, err := s.Inventory.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: id.String()}); err != nil {
		return err
	}
	slog.Info("order: late payment, seats still available", "order", id)
	return s.issueOrRefund(ctx, id, paidAt)
}

// issueOrRefund issues; if the account limit no longer allows it (the
// buyer bought elsewhere meanwhile) the seats go back and the money too.
func (s *Server) issueOrRefund(ctx context.Context, id uuid.UUID, paidAt time.Time) error {
	err := s.issue(ctx, id, paidAt)
	if !errors.Is(err, errLimit) {
		return err
	}
	if _, err := s.Inventory.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: id.String(), Refund: true}); err != nil {
		return err
	}
	return s.refund(ctx, id, "account ticket limit reached")
}

// refund marks the order refund_pending and queues the refund job.
func (s *Server) refund(ctx context.Context, id uuid.UUID, reason string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE orders SET status = 'refund_pending', refund_requested_at = now(), updated_at = now()
		WHERE id = $1 AND status IN ('pending_payment', 'expired', 'cancelled')`, id)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if err := s.Enqueue(ctx, SubjectRefund, "refund-"+id.String(), &paymentv1.RefundJob{OrderId: id.String(), Reason: reason}); err != nil {
		slog.Warn("order: refund job not queued yet, sweep retries", "order", id, "err", err)
	}
	return nil
}

func (s *Server) onRefunded(ctx context.Context, ev *paymentv1.PaymentRefunded) error {
	id, err := uuid.Parse(ev.GetOrderId())
	if err != nil {
		return nil
	}
	var st string
	if err := s.DB.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, id).Scan(&st); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if st == "refunded" {
		return nil
	}
	if st == "issued" {
		// Tickets are void from here, so their seats go back on sale.
		if _, err := s.Inventory.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: id.String(), Refund: true}); err != nil {
			return err
		}
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var user, email, buyer, title string
		var tier, org, event uuid.UUID
		var qty int32
		var total, fee int64
		var prev string
		err := tx.QueryRow(ctx, `SELECT status, user_id, tier_id, organization_id, quantity, total, platform_fee, buyer_email, buyer_name, event_title,
			event_id FROM orders WHERE id = $1 FOR UPDATE`, id).
			Scan(&prev, &user, &tier, &org, &qty, &total, &fee, &email, &buyer, &title, &event)
		if err != nil || prev == "refunded" {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE orders SET status = 'refunded', holds_released = true, updated_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		if prev != "issued" {
			return nil // never issued: no tickets, no ledger split to undo
		}
		if err := giveLimit(ctx, tx, user, tier, qty); err != nil {
			return err
		}
		return outbox.Add(ctx, tx, Topic, id.String(), &orderv1.OrderRefunded{OrderId: id.String(), OrganizationId: org.String(),
			Total: money(total), PlatformFee: money(fee), UserId: user, BuyerEmail: email, BuyerName: buyer, EventTitle: title, EventId: event.String()})
	})
}

// Sweep expires unpaid orders and re-queues refunds that saw no answer.
func (s *Server) Sweep(ctx context.Context) error {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		if err := s.sweepOnce(ctx); err != nil && ctx.Err() == nil {
			slog.Error("order: sweep", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// expireGrace lets an in-flight webhook land before an order expires.
const expireGrace = 30 * time.Second

func (s *Server) sweepOnce(ctx context.Context) error {
	rows, err := s.DB.Query(ctx, `SELECT id, total FROM orders WHERE status = 'pending_payment' AND expires_at < $1
		ORDER BY expires_at LIMIT 200`, time.Now().Add(-expireGrace))
	if err != nil {
		return err
	}
	type open struct {
		id    uuid.UUID
		total int64
	}
	due, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (o open, err error) {
		return o, r.Scan(&o.id, &o.total)
	})
	if err != nil {
		return err
	}
	for _, o := range due {
		if o.total > 0 {
			// Ask Midtrans before giving up: a missed webhook must not turn
			// a paid order into an expired one.
			ch, err := s.Payments.SyncCharge(ctx, &paymentv1.SyncChargeRequest{OrderId: o.id.String()})
			switch {
			case status.Code(err) == codes.NotFound: // charge never created (crash mid-saga)
			case err != nil:
				slog.Warn("order: sync before expiry failed, retrying", "order", o.id, "err", err)
				continue
			case ch.GetCharge().GetStatus() == paymentv1.ChargeStatus_CHARGE_STATUS_PAID:
				continue // PaymentSucceeded is on its way
			}
		}
		s.abandon(ctx, o.id, "expired")
		if o.total > 0 {
			if err := s.Enqueue(ctx, SubjectCancel, "cancel-"+o.id.String(), &paymentv1.CancelJob{OrderId: o.id.String()}); err != nil {
				slog.Warn("order: cancel job not queued; the QRIS expires by itself", "order", o.id, "err", err)
			}
		}
	}
	// payment-svc refunds idempotently (refund_key = order id), so asking
	// again is safe.
	rows, err = s.DB.Query(ctx, `UPDATE orders SET refund_requested_at = now() WHERE id IN (
		SELECT id FROM orders WHERE status = 'refund_pending' AND refund_requested_at < now() - interval '15 minutes' LIMIT 100)
		RETURNING id`)
	if err != nil {
		return err
	}
	stuck, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range stuck {
		if err := s.Enqueue(ctx, SubjectRefund, fmt.Sprintf("refund-%s-%d", id, time.Now().Unix()),
			&paymentv1.RefundJob{OrderId: id.String(), Reason: "order refund"}); err != nil {
			return err
		}
	}
	return nil
}
