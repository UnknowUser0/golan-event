// Package order runs the checkout saga (spec §4/§7): validate → reserve
// stock → create the QRIS charge, compensating in reverse when a step fails.
// A free order skips payment and is issued at once. Payment facts arrive
// from Kafka; an order is issued only after payment-svc verified the money.
package order

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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
	"github.com/UnknowUser0/golan-event/pkg/paging"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
)

const (
	Name = "order-svc"
	// Topic carries OrderIssued / OrderRefunded, keyed by order id.
	Topic = "order.events"
	// MaxPerOrder also is the per-account default when a tier sets none.
	MaxPerOrder = 10
	// MaxTotal is the Midtrans QRIS ceiling (spec §5).
	MaxTotal = 10_000_000
	// Job subjects handled by payment-svc.
	SubjectRefund = "jobs.payment.refund"
	SubjectCancel = "jobs.payment.cancel"
)

// Fee is the platform's cut of a paid order (spec §1). The buyer pays the
// ticket price and nothing more; the fee comes out of the organizer's share.
type Fee struct {
	BPS     int64 // basis points of the order total
	FlatIDR int64 // per paid ticket
}

func (f Fee) For(qty int32, total int64) int64 {
	if total == 0 {
		return 0
	}
	return min(int64(qty)*f.FlatIDR+total*f.BPS/10_000, total)
}

type Server struct {
	orderv1.UnimplementedOrderServiceServer
	DB        *pgxpool.Pool
	Events    eventv1.EventServiceClient
	Orgs      orgv1.OrganizerServiceClient
	Inventory inventoryv1.InventoryServiceClient
	Payments  paymentv1.PaymentServiceClient
	// Enqueue publishes a NATS job (jobs.Publish in main). A failed publish
	// is retried by Sweep, so it never loses a refund or cancel.
	Enqueue func(ctx context.Context, subject, id string, msg proto.Message) error
	// Users answers IsSuperAdmin for the platform fee admin RPCs.
	Users        userv1.UserServiceClient
	fee          atomic.Pointer[Fee] // LoadFee/FeeLoop keep it fresh
	TTL          time.Duration       // how long a QRIS stays payable (spec §5: 10 min)
	AdmissionKey []byte
	// RealtimeKey signs Centrifugo tokens; Publish sends to a channel. Either nil: no live updates, polling only.
	RealtimeKey []byte
	Publish     func(ctx context.Context, channel string, data any) error
}

const cols = `id, user_id, event_id, organization_id, tier_id, event_title, tier_name, quantity, unit_price, discount,
	total, platform_fee, status, promo_code, expires_at, created_at, paid_at, qr_string, qr_url, buyer_email, buyer_name`

var statusEnum = map[string]orderv1.OrderStatus{
	"pending_payment": orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT,
	"issued":          orderv1.OrderStatus_ORDER_STATUS_ISSUED,
	"expired":         orderv1.OrderStatus_ORDER_STATUS_EXPIRED,
	"cancelled":       orderv1.OrderStatus_ORDER_STATUS_CANCELLED,
	"refund_pending":  orderv1.OrderStatus_ORDER_STATUS_REFUND_PENDING,
	"refunded":        orderv1.OrderStatus_ORDER_STATUS_REFUNDED,
}

func money(v int64) *commonv1.Money { return &commonv1.Money{Idr: v} }

func scanOrder(row pgx.Row) (*orderv1.Order, error) {
	var o orderv1.Order
	var id, ev, org, tier uuid.UUID
	var unit, disc, total, fee int64
	var st, qr, qrURL string
	var exp, created time.Time
	var paid *time.Time
	if err := row.Scan(&id, &o.UserId, &ev, &org, &tier, &o.EventTitle, &o.TierName, &o.Quantity, &unit, &disc,
		&total, &fee, &st, &o.PromoCode, &exp, &created, &paid, &qr, &qrURL, &o.BuyerEmail, &o.BuyerName); err != nil {
		return nil, err
	}
	o.Id, o.EventId, o.OrganizationId, o.TierId = id.String(), ev.String(), org.String(), tier.String()
	o.UnitPrice, o.Discount, o.Total, o.PlatformFee = money(unit), money(disc), money(total), money(fee)
	o.Status, o.ExpiresAt, o.CreatedAt = statusEnum[st], timestamppb.New(exp), timestamppb.New(created)
	if paid != nil {
		o.PaidAt = timestamppb.New(*paid)
	}
	if st == "pending_payment" && (qr != "" || qrURL != "") {
		o.Charge = &paymentv1.Charge{OrderId: o.Id, Status: paymentv1.ChargeStatus_CHARGE_STATUS_PENDING,
			Amount: o.Total, QrString: qr, QrUrl: qrURL, ExpiresAt: o.ExpiresAt}
	}
	return &o, nil
}

func (s *Server) get(ctx context.Context, id uuid.UUID) (*orderv1.Order, error) {
	o, err := scanOrder(s.DB.QueryRow(ctx, `SELECT `+cols+` FROM orders WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	return o, err
}

var (
	errDuplicate = errors.New("duplicate idempotency key")
	errLimit     = status.Error(codes.ResourceExhausted, "you have reached the ticket limit for this tier")
)

func (s *Server) CreateOrder(ctx context.Context, r *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	key := r.GetIdempotencyKey()
	if len(key) < 8 || len(key) > 64 {
		return nil, status.Error(codes.InvalidArgument, "idempotency_key must be 8-64 characters")
	}
	if o, err := scanOrder(s.DB.QueryRow(ctx, `SELECT `+cols+` FROM orders WHERE user_id = $1 AND idempotency_key = $2`, c.Sub, key)); err == nil {
		return &orderv1.CreateOrderResponse{Order: o, ServerTime: timestamppb.Now()}, nil // a retried tap
	}
	qty := r.GetQuantity()
	if qty < 1 || qty > MaxPerOrder {
		return nil, status.Errorf(codes.InvalidArgument, "quantity must be 1-%d", MaxPerOrder)
	}
	if _, err := uuid.Parse(r.GetTierId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tier id")
	}
	t, err := s.Events.GetTier(ctx, &eventv1.GetTierRequest{TierId: r.GetTierId()})
	if err != nil {
		return nil, err
	}
	now := time.Now()
	tier := t.GetTier()
	switch {
	case t.GetEventStatus() != eventv1.EventStatus_EVENT_STATUS_PUBLISHED:
		return nil, status.Error(codes.FailedPrecondition, "this event is not on sale")
	case tier.GetSaleStartsAt().IsValid() && now.Before(tier.GetSaleStartsAt().AsTime()):
		return nil, status.Error(codes.FailedPrecondition, "ticket sales have not started yet")
	case tier.GetSaleEndsAt().IsValid() && !now.Before(tier.GetSaleEndsAt().AsTime()),
		!now.Before(t.GetEventEndsAt().AsTime()):
		return nil, status.Error(codes.FailedPrecondition, "ticket sales have ended")
	}
	if t.GetWaitingRoom() {
		if err := admission.Verify(s.AdmissionKey, r.GetAdmissionToken(), tier.GetEventId(), c.Sub, now); err != nil {
			return nil, status.Error(codes.PermissionDenied, "join the waiting room first; your turn has not come or has passed")
		}
	}
	limit := tier.GetPerAccountLimit()
	if limit <= 0 {
		limit = MaxPerOrder
	}
	if qty > limit {
		return nil, status.Errorf(codes.InvalidArgument, "at most %d tickets of this tier per account", limit)
	}
	fee := s.fee.Load()
	if fee == nil {
		return nil, status.Error(codes.Unavailable, "platform fee not loaded yet, try again")
	}
	id := uuid.New()
	exp := now.Add(s.TTL)
	unit := tier.GetPrice().GetIdr()
	subtotal := unit * int64(qty)
	var total int64
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var promoID *uuid.UUID
		code := strings.ToUpper(strings.TrimSpace(r.GetPromoCode()))
		discount := int64(0)
		if code != "" {
			var pid uuid.UUID
			var bps, off int64
			err := tx.QueryRow(ctx, `UPDATE promos SET used = used + 1
				WHERE event_id = $1 AND code = $2 AND used < max_uses AND now() >= starts_at AND now() < ends_at
				RETURNING id, percent_bps, amount_off`, tier.GetEventId(), code).Scan(&pid, &bps, &off)
			if errors.Is(err, pgx.ErrNoRows) {
				return status.Error(codes.FailedPrecondition, "promo code is not valid for this event right now")
			}
			if err != nil {
				return err
			}
			promoID, discount = &pid, min(subtotal*bps/10_000+off, subtotal)
		}
		total = subtotal - discount
		if total > MaxTotal {
			return status.Error(codes.InvalidArgument, "order total is above Rp10.000.000, the QRIS limit; buy fewer tickets per order")
		}
		tag, err := tx.Exec(ctx, `INSERT INTO orders (id, user_id, buyer_email, buyer_name, idempotency_key, event_id, organization_id,
			tier_id, event_title, tier_name, event_starts_at, event_ends_at, quantity, unit_price, discount, total, platform_fee,
			promo_id, promo_code, status, expires_at, tier_day)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,'pending_payment',$20,$21)
			ON CONFLICT (user_id, idempotency_key) DO NOTHING`,
			id, c.Sub, c.Email, c.Name, key, tier.GetEventId(), t.GetOrganizationId(), tier.GetId(), t.GetEventTitle(), tier.GetName(),
			t.GetEventStartsAt().AsTime(), t.GetEventEndsAt().AsTime(), qty, unit, discount, total, fee.For(qty, total),
			promoID, code, exp, tier.GetDay())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errDuplicate // same tap racing itself; rollback undoes the promo use
		}
		return takeLimit(ctx, tx, c.Sub, tier.GetId(), qty, limit)
	})
	if errors.Is(err, errDuplicate) {
		o, err := scanOrder(s.DB.QueryRow(ctx, `SELECT `+cols+` FROM orders WHERE user_id = $1 AND idempotency_key = $2`, c.Sub, key))
		return &orderv1.CreateOrderResponse{Order: o, ServerTime: timestamppb.Now()}, err
	}
	if err != nil {
		return nil, err
	}

	// Saga: each failure below compensates everything taken so far.
	if _, err := s.Inventory.Reserve(ctx, &inventoryv1.ReserveRequest{OrderId: id.String(), TierId: tier.GetId(),
		EventId: tier.GetEventId(), Quantity: qty, Capacity: tier.GetQuota(), ExpiresAt: timestamppb.New(exp)}); err != nil {
		s.abandon(ctx, id, "cancelled")
		if status.Code(err) == codes.ResourceExhausted {
			return nil, status.Error(codes.ResourceExhausted, "sold out")
		}
		slog.Error("order: reserve failed", "order", id, "err", err)
		return nil, status.Error(codes.Unavailable, "could not reserve tickets, please try again")
	}
	if total == 0 {
		if _, err := s.Inventory.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: id.String()}); err != nil {
			s.abandon(ctx, id, "cancelled")
			return nil, status.Error(codes.Unavailable, "could not issue tickets, please try again")
		}
		if err := s.issue(ctx, id, now); err != nil {
			// Free the confirmed seats again, then end the order.
			s.Inventory.Release(context.WithoutCancel(ctx), &inventoryv1.ReleaseRequest{OrderId: id.String(), Refund: true})
			s.abandon(ctx, id, "cancelled")
			return nil, err
		}
	} else {
		ch, err := s.Payments.CreateCharge(ctx, &paymentv1.CreateChargeRequest{OrderId: id.String(), Amount: money(total), ExpiresAt: timestamppb.New(exp)})
		if err != nil {
			s.abandon(ctx, id, "cancelled")
			slog.Error("order: charge failed", "order", id, "err", err)
			return nil, status.Error(codes.Unavailable, "payment is unavailable right now, please try again")
		}
		if _, err := s.DB.Exec(ctx, `UPDATE orders SET qr_string = $2, qr_url = $3, updated_at = now() WHERE id = $1`,
			id, ch.GetCharge().GetQrString(), ch.GetCharge().GetQrUrl()); err != nil {
			return nil, err
		}
	}
	o, err := s.get(ctx, id)
	return &orderv1.CreateOrderResponse{Order: o, ServerTime: timestamppb.Now()}, err
}

// takeLimit counts qty against the account's tier limit, atomically.
func takeLimit(ctx context.Context, tx pgx.Tx, user, tier string, qty, limit int32) error {
	tag, err := tx.Exec(ctx, `INSERT INTO account_limits (user_id, tier_id, held) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, tier_id) DO UPDATE SET held = account_limits.held + EXCLUDED.held
		WHERE account_limits.held + EXCLUDED.held <= $4`, user, tier, qty, limit)
	if err == nil && tag.RowsAffected() == 0 {
		return errLimit
	}
	return err
}

func giveLimit(ctx context.Context, tx pgx.Tx, user string, tier uuid.UUID, qty int32) error {
	_, err := tx.Exec(ctx, `UPDATE account_limits SET held = GREATEST(held - $3, 0) WHERE user_id = $1 AND tier_id = $2`, user, tier, qty)
	return err
}

// abandon ends an unpaid order and gives back what it held: the account
// limit, the promo use and the stock. Safe to call twice.
func (s *Server) abandon(ctx context.Context, id uuid.UUID, to string) {
	ctx = context.WithoutCancel(ctx) // compensation must finish even if the caller went away
	var released bool
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var user string
		var tier uuid.UUID
		var qty int32
		var promo *uuid.UUID
		err := tx.QueryRow(ctx, `UPDATE orders SET status = $2, holds_released = true, updated_at = now()
			WHERE id = $1 AND status = 'pending_payment' RETURNING user_id, tier_id, quantity, promo_id`, id, to).Scan(&user, &tier, &qty, &promo)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if promo != nil {
			if _, err := tx.Exec(ctx, `UPDATE promos SET used = GREATEST(used - 1, 0) WHERE id = $1`, *promo); err != nil {
				return err
			}
		}
		released = true
		return giveLimit(ctx, tx, user, tier, qty)
	})
	if err != nil {
		slog.Error("order: abandon failed, sweep retries", "order", id, "err", err)
		return
	}
	if released {
		s.push(ctx, id, to)
		// A failure here is healed by inventory-svc's own expiry sweep.
		if _, err := s.Inventory.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: id.String()}); err != nil {
			slog.Warn("order: release failed, inventory sweep will free it", "order", id, "err", err)
		}
	}
}

// issue marks a paid (or free) order issued and announces it. An order
// that already gave its limit back (expired/cancelled, then paid late)
// takes it again; errLimit means it can't.
func (s *Server) issue(ctx context.Context, id uuid.UUID, paidAt time.Time) error {
	if err := s.issueTx(ctx, id, paidAt); err != nil {
		return err
	}
	s.push(ctx, id, "issued")
	return nil
}

func (s *Server) issueTx(ctx context.Context, id uuid.UUID, paidAt time.Time) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var user string
		var tier uuid.UUID
		var qty int32
		var st string
		var released bool
		err := tx.QueryRow(ctx, `SELECT user_id, tier_id, quantity, status, holds_released FROM orders WHERE id = $1 FOR UPDATE`, id).
			Scan(&user, &tier, &qty, &st, &released)
		if err != nil {
			return err
		}
		switch st {
		case "issued":
			return nil
		case "refund_pending", "refunded":
			return fmt.Errorf("order %s is %s and cannot be issued", id, st)
		}
		if released {
			// ponytail: re-checks against the default cap, not the tier's own limit (needs a GetTier call) — pass the limit in if tiers start using bigger caps.
			if err := takeLimit(ctx, tx, user, tier.String(), qty, MaxPerOrder); err != nil {
				return err
			}
		}
		o, err := scanOrder(tx.QueryRow(ctx, `UPDATE orders SET status = 'issued', holds_released = false, paid_at = $2, updated_at = now()
			WHERE id = $1 RETURNING `+cols, id, paidAt))
		if err != nil {
			return err
		}
		var starts, ends time.Time
		var tierDay int32
		if err := tx.QueryRow(ctx, `SELECT event_starts_at, event_ends_at, tier_day FROM orders WHERE id = $1`, id).Scan(&starts, &ends, &tierDay); err != nil {
			return err
		}
		slog.Info("order issued", "order", id, "total", o.Total.Idr)
		return outbox.Add(ctx, tx, Topic, id.String(), &orderv1.OrderIssued{
			OrderId: o.Id, UserId: o.UserId, BuyerEmail: o.BuyerEmail, BuyerName: o.BuyerName, EventId: o.EventId,
			OrganizationId: o.OrganizationId, TierId: o.TierId, EventTitle: o.EventTitle, TierName: o.TierName,
			Quantity: o.Quantity, Total: o.Total, PlatformFee: o.PlatformFee,
			EventStartsAt: timestamppb.New(starts), EventEndsAt: timestamppb.New(ends), IssuedAt: timestamppb.New(paidAt), TierDay: tierDay,
		})
	})
}

func (s *Server) owned(ctx context.Context, raw string) (*orderv1.Order, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	o, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if o.UserId != c.Sub {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	return o, nil
}

func (s *Server) GetOrder(ctx context.Context, r *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	o, err := s.owned(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	res := &orderv1.GetOrderResponse{Order: o, ServerTime: timestamppb.Now()}
	if o.Status == orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT && len(s.RealtimeKey) > 0 {
		c, _ := auth.Require(ctx) // owned() already checked
		exp := time.Now().Add(time.Hour)
		res.RealtimeChannel = orderChannel(o.Id)
		if res.RealtimeToken, err = realtime.ConnToken(s.RealtimeKey, c.Sub, exp); err != nil {
			return nil, err
		}
		if res.RealtimeSubscriptionToken, err = realtime.SubToken(s.RealtimeKey, c.Sub, res.RealtimeChannel, exp); err != nil {
			return nil, err
		}
	}
	return res, nil
}

func orderChannel(id string) string { return "order:" + id }

// push tells the buyer's open order page that the status changed. Best effort:
// the page still polls slowly, so a lost message only delays it.
func (s *Server) push(ctx context.Context, id uuid.UUID, st string) {
	if s.Publish == nil {
		return
	}
	if err := s.Publish(context.WithoutCancel(ctx), orderChannel(id.String()), map[string]string{"type": "order", "status": st}); err != nil {
		slog.Warn("order: push failed", "order", id, "err", err)
	}
}

func (s *Server) ListMyOrders(ctx context.Context, r *orderv1.ListMyOrdersRequest) (*orderv1.ListMyOrdersResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := paging.Parse(r.GetPageToken(), r.GetPageSize(), 100, 100)
	rows, err := s.DB.Query(ctx, `SELECT `+cols+` FROM orders WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`, c.Sub, limit+1, offset)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*orderv1.Order, error) { return scanOrder(r) })
	if err != nil {
		return nil, err
	}
	next := paging.Next(offset, limit, len(list))
	if len(list) > limit {
		list = list[:limit]
	}
	return &orderv1.ListMyOrdersResponse{Orders: list, NextPageToken: next}, nil
}

func (s *Server) CancelOrder(ctx context.Context, r *orderv1.CancelOrderRequest) (*orderv1.CancelOrderResponse, error) {
	o, err := s.owned(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if o.Status != orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT {
		return nil, status.Error(codes.FailedPrecondition, "only an unpaid order can be cancelled")
	}
	id := uuid.MustParse(o.Id)
	s.abandon(ctx, id, "cancelled")
	if o.Total.Idr > 0 {
		// Voids the QRIS. If the buyer paid a moment ago, the payment still
		// arrives and is issued or refunded like any late payment.
		if err := s.Enqueue(ctx, SubjectCancel, "cancel-"+o.Id, &paymentv1.CancelJob{OrderId: o.Id}); err != nil {
			slog.Warn("order: cancel job not queued; the QRIS expires by itself", "order", id, "err", err)
		}
	}
	o, err = s.get(ctx, id)
	return &orderv1.CancelOrderResponse{Order: o}, err
}

// orgOf returns the event's organization after checking the caller holds
// one of roles there.
func (s *Server) orgOf(ctx context.Context, eventID string, roles ...orgv1.Role) (string, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return "", err
	}
	if _, err := uuid.Parse(eventID); err != nil {
		return "", status.Error(codes.InvalidArgument, "invalid event id")
	}
	ev, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: eventID})
	if err != nil {
		return "", err
	}
	org := ev.GetEvent().GetOrganizationId()
	m, err := s.Orgs.CheckMembership(ctx, &orgv1.CheckMembershipRequest{OrganizationId: org, UserId: c.Sub, Roles: roles})
	if err != nil {
		return "", err
	}
	if !m.Member {
		return "", status.Error(codes.PermissionDenied, "you don't have access to this event's sales")
	}
	return org, nil
}

var codeRe = regexp.MustCompile(`^[A-Z0-9_-]{3,32}$`)

func (s *Server) CreatePromo(ctx context.Context, r *orderv1.CreatePromoRequest) (*orderv1.CreatePromoResponse, error) {
	org, err := s.orgOf(ctx, r.GetEventId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	p := r.GetPromo()
	code := strings.ToUpper(strings.TrimSpace(p.GetCode()))
	off := p.GetAmountOff().GetIdr()
	switch {
	case !codeRe.MatchString(code):
		return nil, status.Error(codes.InvalidArgument, "code: 3-32 letters, digits, - or _")
	case (p.GetPercentBps() > 0) == (off > 0), p.GetPercentBps() < 0, p.GetPercentBps() > 10_000, off < 0:
		return nil, status.Error(codes.InvalidArgument, "set either a percentage (1-100%) or an amount off")
	case p.GetMaxUses() < 1:
		return nil, status.Error(codes.InvalidArgument, "max uses must be at least 1")
	case !p.GetStartsAt().IsValid() || !p.GetEndsAt().IsValid() || !p.GetEndsAt().AsTime().After(p.GetStartsAt().AsTime()):
		return nil, status.Error(codes.InvalidArgument, "promo must end after it starts")
	}
	c, _ := auth.Require(ctx)
	id := uuid.New()
	_, err = s.DB.Exec(ctx, `INSERT INTO promos (id, event_id, organization_id, code, percent_bps, amount_off, max_uses, starts_at, ends_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, r.GetEventId(), org, code, p.GetPercentBps(), off, p.GetMaxUses(),
		p.GetStartsAt().AsTime(), p.GetEndsAt().AsTime(), c.Sub)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return nil, status.Error(codes.AlreadyExists, "this event already has that code")
	}
	if err != nil {
		return nil, err
	}
	return &orderv1.CreatePromoResponse{Promo: &orderv1.Promo{Id: id.String(), EventId: r.GetEventId(), Code: code,
		PercentBps: p.GetPercentBps(), AmountOff: money(off), MaxUses: p.GetMaxUses(), StartsAt: p.GetStartsAt(), EndsAt: p.GetEndsAt()}}, nil
}

func (s *Server) ListPromos(ctx context.Context, r *orderv1.ListPromosRequest) (*orderv1.ListPromosResponse, error) {
	if _, err := s.orgOf(ctx, r.GetEventId(), orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_FINANCE); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT id, code, percent_bps, amount_off, max_uses, used, starts_at, ends_at
		FROM promos WHERE event_id = $1 ORDER BY created_at DESC`, r.GetEventId())
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*orderv1.Promo, error) {
		var p orderv1.Promo
		var id uuid.UUID
		var off int64
		var st, en time.Time
		err := row.Scan(&id, &p.Code, &p.PercentBps, &off, &p.MaxUses, &p.Used, &st, &en)
		p.Id, p.EventId, p.AmountOff, p.StartsAt, p.EndsAt = id.String(), r.GetEventId(), money(off), timestamppb.New(st), timestamppb.New(en)
		return &p, err
	})
	return &orderv1.ListPromosResponse{Promos: list}, err
}

func (s *Server) ListEventOrders(ctx context.Context, r *orderv1.ListEventOrdersRequest) (*orderv1.ListEventOrdersResponse, error) {
	if _, err := s.orgOf(ctx, r.GetEventId(), orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_FINANCE); err != nil {
		return nil, err
	}
	size := r.GetPageSize()
	if size <= 0 || size > 200 {
		size = 50
	}
	// Keyset cursor "<unix nanos>_<id>": stable while new orders arrive.
	after, afterID := time.Now().Add(time.Hour), uuid.Max
	if tok := r.GetPageToken(); tok != "" {
		var ns int64
		var idStr string
		if _, err := fmt.Sscanf(strings.Replace(tok, "_", " ", 1), "%d %s", &ns, &idStr); err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid page token")
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid page token")
		}
		after, afterID = time.Unix(0, ns), id
	}
	rows, err := s.DB.Query(ctx, `SELECT `+cols+` FROM orders WHERE event_id = $1 AND (created_at, id) < ($2, $3)
		ORDER BY created_at DESC, id DESC LIMIT $4`, r.GetEventId(), after, afterID, size+1)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*orderv1.Order, error) { return scanOrder(r) })
	if err != nil {
		return nil, err
	}
	resp := &orderv1.ListEventOrdersResponse{}
	if len(list) > int(size) {
		list = list[:size]
		last := list[len(list)-1]
		resp.NextPageToken = fmt.Sprintf("%d_%s", last.CreatedAt.AsTime().UnixNano(), last.Id)
	}
	for _, o := range list {
		o.Charge = nil // organizers don't need the buyer's QR
	}
	resp.Orders = list
	var sold, gross int64
	err = s.DB.QueryRow(ctx, `SELECT COALESCE(sum(quantity), 0), COALESCE(sum(total), 0) FROM orders
		WHERE event_id = $1 AND status = 'issued'`, r.GetEventId()).Scan(&sold, &gross)
	resp.TicketsSold, resp.Gross = int32(sold), money(gross)
	return resp, err
}
