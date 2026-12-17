// Package inventory holds ticket stock. Two layers, one truth:
//
//   - Redis answers "is there anything left?" for every request in a war,
//     with one Lua script per reservation (atomic, no lock round-trips), so
//     a sold-out tier costs PostgreSQL nothing.
//   - PostgreSQL decides. A reservation that passed Redis still needs
//     `UPDATE stock ... WHERE sold + held + n <= capacity` to succeed, and a
//     CHECK constraint backs that up. Redis can drift; the database cannot
//     oversell.
//
// If Redis is down every request goes straight to PostgreSQL: slower, still
// correct.
package inventory

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
)

// Grace is how long past its expiry a hold survives before the sweeper takes
// it back. order-svc owns expiry and releases on time; the sweeper only
// catches holds whose order-svc call was lost.
const Grace = 2 * time.Minute

type Server struct {
	inventoryv1.UnimplementedInventoryServiceServer
	DB    *pgxpool.Pool
	Redis *redis.Client // nil: database only

	mu       sync.Mutex
	capacity map[uuid.UUID]int32 // last capacity written per tier
}

// Keys share the {tier} hash tag so the script stays on one Redis Cluster slot.
func availKey(tier uuid.UUID) string { return "inv:{" + tier.String() + "}:avail" }
func holdKey(tier, order uuid.UUID) string {
	return "inv:{" + tier.String() + "}:hold:" + order.String()
}

// reserveScript: 2 = this order already holds seats, 1 = reserved,
// 0 = not enough left, -1 = counter not loaded yet.
var reserveScript = redis.NewScript(`
if redis.call('EXISTS', KEYS[2]) == 1 then return 2 end
local v = redis.call('GET', KEYS[1])
if not v then return -1 end
if tonumber(v) < tonumber(ARGV[1]) then return 0 end
redis.call('DECRBY', KEYS[1], ARGV[1])
redis.call('SET', KEYS[2], ARGV[1], 'PX', ARGV[2])
return 1`)

// giveBackScript returns seats to a loaded counter. An unloaded counter is
// left alone: the next load reads the database, which already has them.
var giveBackScript = redis.NewScript(`
redis.call('DEL', KEYS[2])
if redis.call('EXISTS', KEYS[1]) == 1 then redis.call('INCRBY', KEYS[1], ARGV[1]) end
return 1`)

func (s *Server) Reserve(ctx context.Context, r *inventoryv1.ReserveRequest) (*inventoryv1.ReserveResponse, error) {
	order, err1 := uuid.Parse(r.GetOrderId())
	tier, err2 := uuid.Parse(r.GetTierId())
	event, err3 := uuid.Parse(r.GetEventId())
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	qty := r.GetQuantity()
	if qty < 1 || qty > 100 || r.GetCapacity() < 0 || !r.GetExpiresAt().IsValid() {
		return nil, status.Error(codes.InvalidArgument, "invalid quantity, capacity or expiry")
	}
	exp := r.GetExpiresAt().AsTime()
	if err := s.ensureStock(ctx, tier, event, r.GetCapacity()); err != nil {
		return nil, err
	}

	gated := false // true once Redis has taken seats we may have to give back
	if s.Redis != nil {
		res, err := s.gate(ctx, tier, order, qty, exp)
		switch {
		case err != nil:
			slog.Warn("inventory: redis gate unavailable, using database only", "err", err)
		case res == 0:
			return nil, status.Error(codes.ResourceExhausted, "sold out")
		case res == 1:
			gated = true
		}
		// res == 2 falls through: the database returns the existing hold.
	}

	held, err := s.reserveDB(ctx, order, tier, qty, exp)
	if err != nil || held != nil {
		if gated {
			s.giveBack(ctx, tier, order, qty)
		}
	}
	if err != nil {
		return nil, err
	}
	if held != nil {
		return &inventoryv1.ReserveResponse{ExpiresAt: timestamppb.New(*held)}, nil
	}
	return &inventoryv1.ReserveResponse{ExpiresAt: timestamppb.New(exp)}, nil
}

// gate runs the reservation script, loading the counter from the database
// the first time a tier is seen.
func (s *Server) gate(ctx context.Context, tier, order uuid.UUID, qty int32, exp time.Time) (int64, error) {
	ttl := max(time.Until(exp)+Grace, time.Second).Milliseconds()
	keys := []string{availKey(tier), holdKey(tier, order)}
	for range 2 {
		res, err := reserveScript.Run(ctx, s.Redis, keys, qty, ttl).Int64()
		if err != nil || res != -1 {
			return res, err
		}
		left, err := s.remaining(ctx, tier)
		if err != nil {
			return 0, err
		}
		if err := s.Redis.SetNX(ctx, availKey(tier), left, 0).Err(); err != nil {
			return 0, err
		}
	}
	return 0, errors.New("counter vanished twice")
}

func (s *Server) giveBack(ctx context.Context, tier, order uuid.UUID, qty int32) {
	if s.Redis == nil {
		return
	}
	// Detached: a cancelled request must still return its seats to Redis.
	if err := giveBackScript.Run(context.WithoutCancel(ctx), s.Redis,
		[]string{availKey(tier), holdKey(tier, order)}, qty).Err(); err != nil {
		slog.Warn("inventory: redis give back failed, resync will fix", "tier", tier, "err", err)
	}
}

// reserveDB returns the expiry of an existing hold when the order already
// has one (idempotent repeat), or nil after creating a new one.
func (s *Server) reserveDB(ctx context.Context, order, tier uuid.UUID, qty int32, exp time.Time) (*time.Time, error) {
	var existing *time.Time
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// A released hold can be taken again (late payment after expiry).
		tag, err := tx.Exec(ctx, `INSERT INTO holds (order_id, tier_id, quantity, status, expires_at) VALUES ($1, $2, $3, 'held', $4)
			ON CONFLICT (order_id) DO UPDATE SET quantity = EXCLUDED.quantity, status = 'held', expires_at = EXCLUDED.expires_at, updated_at = now()
			WHERE holds.status = 'released' AND holds.tier_id = EXCLUDED.tier_id`, order, tier, qty, exp)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var e time.Time
			var st string
			if err := tx.QueryRow(ctx, `SELECT expires_at, status FROM holds WHERE order_id = $1`, order).Scan(&e, &st); err != nil {
				return err
			}
			if st == "released" {
				return status.Error(codes.InvalidArgument, "order belongs to another tier")
			}
			existing = &e
			return nil
		}
		tag, err = tx.Exec(ctx, `UPDATE stock SET held = held + $2 WHERE tier_id = $1 AND sold + held + $2 <= capacity`, tier, qty)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.ResourceExhausted, "sold out")
		}
		return nil
	})
	return existing, err
}

// ensureStock creates the tier's row or raises its capacity. A published
// tier's quota can only grow (event-svc enforces it), so GREATEST never
// lowers capacity under seats already sold.
func (s *Server) ensureStock(ctx context.Context, tier, event uuid.UUID, capacity int32) error {
	s.mu.Lock()
	known, ok := s.capacity[tier]
	s.mu.Unlock()
	if ok && capacity <= known {
		return nil
	}
	var now, before int32
	err := s.DB.QueryRow(ctx, `WITH prev AS (SELECT capacity FROM stock WHERE tier_id = $1)
		INSERT INTO stock (tier_id, event_id, capacity) VALUES ($1, $2, $3)
		ON CONFLICT (tier_id) DO UPDATE SET capacity = GREATEST(stock.capacity, EXCLUDED.capacity)
		RETURNING capacity, COALESCE((SELECT capacity FROM prev), -1)`, tier, event, capacity).Scan(&now, &before)
	if err != nil {
		return err
	}
	if before >= 0 && now > before && s.Redis != nil {
		// Only a loaded counter needs the new seats; an unloaded one reads them.
		giveBackScript.Run(ctx, s.Redis, []string{availKey(tier), "inv:{" + tier.String() + "}:none"}, now-before)
	}
	s.mu.Lock()
	if s.capacity == nil {
		s.capacity = map[uuid.UUID]int32{}
	}
	s.capacity[tier] = now
	s.mu.Unlock()
	return nil
}

func (s *Server) remaining(ctx context.Context, tier uuid.UUID) (int32, error) {
	var left int32
	err := s.DB.QueryRow(ctx, `SELECT capacity - sold - held FROM stock WHERE tier_id = $1`, tier).Scan(&left)
	return left, err
}

func (s *Server) Confirm(ctx context.Context, r *inventoryv1.ConfirmRequest) (*inventoryv1.ConfirmResponse, error) {
	order, err := uuid.Parse(r.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	var tier uuid.UUID
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var qty int32
		var st string
		err := tx.QueryRow(ctx, `SELECT tier_id, quantity, status FROM holds WHERE order_id = $1 FOR UPDATE`, order).Scan(&tier, &qty, &st)
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Error(codes.FailedPrecondition, "no hold for this order")
		}
		if err != nil || st == "confirmed" {
			return err
		}
		if st != "held" {
			return status.Error(codes.FailedPrecondition, "hold was released")
		}
		if _, err := tx.Exec(ctx, `UPDATE holds SET status = 'confirmed', updated_at = now() WHERE order_id = $1`, order); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE stock SET held = held - $2, sold = sold + $2 WHERE tier_id = $1`, tier, qty)
		return err
	})
	if err != nil {
		return nil, err
	}
	if s.Redis != nil {
		s.Redis.Del(context.WithoutCancel(ctx), holdKey(tier, order)) // seats stay taken in the counter
	}
	return &inventoryv1.ConfirmResponse{}, nil
}

func (s *Server) Release(ctx context.Context, r *inventoryv1.ReleaseRequest) (*inventoryv1.ReleaseResponse, error) {
	order, err := uuid.Parse(r.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	return &inventoryv1.ReleaseResponse{}, s.release(ctx, order, r.GetRefund())
}

func (s *Server) release(ctx context.Context, order uuid.UUID, refund bool) error {
	var tier uuid.UUID
	var qty int32
	freed := false
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var st string
		err := tx.QueryRow(ctx, `SELECT tier_id, quantity, status FROM holds WHERE order_id = $1 FOR UPDATE`, order).Scan(&tier, &qty, &st)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // nothing was ever held: releasing is a no-op
		}
		if err != nil {
			return err
		}
		col := ""
		switch {
		case st == "held":
			col = "held"
		case st == "confirmed" && refund:
			col = "sold"
		default:
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE holds SET status = 'released', updated_at = now() WHERE order_id = $1`, order); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, fmt.Sprintf(`UPDATE stock SET %s = %s - $2 WHERE tier_id = $1`, col, col), tier, qty)
		freed = err == nil
		return err
	})
	if freed {
		s.giveBack(ctx, tier, order, qty)
	}
	return err
}

func (s *Server) GetAvailability(ctx context.Context, r *inventoryv1.GetAvailabilityRequest) (*inventoryv1.GetAvailabilityResponse, error) {
	if len(r.GetTierIds()) > 50 {
		return nil, status.Error(codes.InvalidArgument, "at most 50 tiers")
	}
	resp := &inventoryv1.GetAvailabilityResponse{}
	for _, id := range r.GetTierIds() {
		tier, err := uuid.Parse(id)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid tier id")
		}
		left, ok := int32(0), false
		if s.Redis != nil {
			// The public page polls this during a war: Redis keeps it off PostgreSQL.
			if v, err := s.Redis.Get(ctx, availKey(tier)).Result(); err == nil {
				n, _ := strconv.Atoi(v)
				left, ok = int32(max(n, 0)), true
			}
		}
		if !ok {
			left, err = s.remaining(ctx, tier)
			if errors.Is(err, pgx.ErrNoRows) {
				continue // never reserved: the client shows the tier's quota
			}
			if err != nil {
				return nil, err
			}
		}
		resp.Tiers = append(resp.Tiers, &inventoryv1.Availability{TierId: id, Remaining: left})
	}
	return resp, nil
}

// Sweep releases holds that outlived their expiry by Grace, and rewrites the
// Redis counters of recently active tiers from the database so any drift
// (a crash between Redis and PostgreSQL) heals within a minute. Runs until
// ctx ends.
//
// ponytail: the resync can briefly over-count by in-flight reservations; the
// database guard rejects those. Resyncs every tier touched in the last day —
// scope it to running sales if that list gets long.
func (s *Server) Sweep(ctx context.Context) error {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	last := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
		if err := s.sweepOnce(ctx); err != nil {
			slog.Warn("inventory sweep", "err", err)
		}
		if s.Redis != nil && time.Since(last) > time.Minute {
			last = time.Now()
			if err := s.resync(ctx); err != nil {
				slog.Warn("inventory resync", "err", err)
			}
		}
	}
}

func (s *Server) sweepOnce(ctx context.Context) error {
	rows, err := s.DB.Query(ctx, `SELECT order_id FROM holds WHERE status = 'held' AND expires_at < $1 LIMIT 500`, time.Now().Add(-Grace))
	if err != nil {
		return err
	}
	orders, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, o := range orders {
		if err := s.release(ctx, o, false); err != nil {
			return err
		}
	}
	if len(orders) > 0 {
		slog.Info("inventory: released expired holds", "count", len(orders))
	}
	return nil
}

func (s *Server) resync(ctx context.Context) error {
	rows, err := s.DB.Query(ctx, `SELECT tier_id, capacity - sold - held FROM stock
		WHERE tier_id IN (SELECT DISTINCT tier_id FROM holds WHERE updated_at > now() - interval '1 day')`)
	if err != nil {
		return err
	}
	type row struct {
		Tier uuid.UUID
		Left int32
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return err
	}
	for _, r := range all {
		if err := s.Redis.Set(ctx, availKey(r.Tier), r.Left, 0).Err(); err != nil {
			return err
		}
	}
	return nil
}
