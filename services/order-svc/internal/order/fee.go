package order

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

type feeRow struct {
	Fee
	id       string
	by       string
	from, at time.Time // effective from; entered at
}

const feeCols = `id, bps, flat_idr, created_by, effective_from, created_at`

func (f *feeRow) scan(r pgx.Row) error {
	return r.Scan(&f.id, &f.BPS, &f.FlatIDR, &f.by, &f.from, &f.at)
}

// readFee is the fee in force now: the newest one whose date has come.
func readFee(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (feeRow, error) {
	var f feeRow
	err := f.scan(q.QueryRow(ctx, `SELECT `+feeCols+` FROM platform_fee_history WHERE effective_from <= now() ORDER BY effective_from DESC, created_at DESC LIMIT 1`))
	return f, err
}

// LoadFee reads the platform fee into memory, so the war path never
// queries it per order.
func (s *Server) LoadFee(ctx context.Context) error {
	f, err := readFee(ctx, s.DB)
	if err != nil {
		return err
	}
	s.fee.Store(&f.Fee)
	return nil
}

// FeeLoop refreshes the cached fee. It also picks up a scheduled fee once its
// date has passed.
//
// ponytail: a change takes up to 30 s to reach every replica — orders in
// that window use the old fee, which is fine for an admin setting; push the
// change over NATS if it must be instant.
func (s *Server) FeeLoop(ctx context.Context) error {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := s.LoadFee(ctx); err != nil && ctx.Err() == nil {
				slog.Error("refresh platform fee, keeping the last one", "err", err)
			}
		}
	}
}

func (s *Server) superAdmin(ctx context.Context) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	r, err := s.Users.HasPermission(ctx, &userv1.HasPermissionRequest{UserId: c.Sub, Permission: "fee.manage"})
	if err != nil {
		return c, err
	}
	if !r.Allowed {
		return c, status.Error(codes.PermissionDenied, "you do not have permission: fee.manage")
	}
	return c, nil
}

func (f feeRow) proto() *orderv1.PlatformFee {
	return &orderv1.PlatformFee{Id: f.id, Bps: int32(f.BPS), Flat: money(f.FlatIDR), UpdatedAt: timestamppb.New(f.at), UpdatedBy: f.by, EffectiveFrom: timestamppb.New(f.from)}
}

func (s *Server) GetPlatformFee(ctx context.Context, _ *orderv1.GetPlatformFeeRequest) (*orderv1.GetPlatformFeeResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	f, err := readFee(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT `+feeCols+` FROM platform_fee_history ORDER BY effective_from DESC, created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &orderv1.GetPlatformFeeResponse{Fee: f.proto()}
	for rows.Next() {
		var h feeRow
		if err := h.scan(rows); err != nil {
			return nil, err
		}
		out.Fees = append(out.Fees, h.proto())
	}
	return out, rows.Err()
}

func (s *Server) SetPlatformFee(ctx context.Context, r *orderv1.SetPlatformFeeRequest) (*orderv1.SetPlatformFeeResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	bps, flat := int64(r.GetBps()), r.GetFlat().GetIdr()
	if bps < 0 || bps > 10_000 || flat < 0 {
		return nil, status.Error(codes.InvalidArgument, "bps must be 0-10000 and the flat fee a non-negative rupiah amount")
	}
	// nil means "now" by the database's clock, so a fee set right now is in force at once.
	var from *time.Time
	if ts := r.GetEffectiveFrom(); ts != nil {
		at := ts.AsTime()
		if at.Before(time.Now().Add(-time.Minute)) || at.After(time.Now().AddDate(1, 0, 0)) {
			return nil, status.Error(codes.InvalidArgument, "effective date must be from now to a year ahead")
		}
		from = &at
	}
	var f, cur feeRow
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		old, err := readFee(ctx, tx)
		if err != nil {
			return err
		}
		if err := f.scan(tx.QueryRow(ctx, `INSERT INTO platform_fee_history (bps, flat_idr, effective_from, created_by) VALUES ($1, $2, COALESCE($3, now()), $4) RETURNING `+feeCols,
			bps, flat, from, c.Sub)); err != nil {
			return err
		}
		if cur, err = readFee(ctx, tx); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "order.platform_fee_set", "platform_fee", "platform", map[string]any{
			"from": map[string]int64{"bps": old.BPS, "flat_idr": old.FlatIDR}, "to": map[string]int64{"bps": bps, "flat_idr": flat},
			"effective_from": f.from.UTC().Format(time.RFC3339)})
	})
	if err != nil {
		return nil, err
	}
	s.fee.Store(&cur.Fee) // this replica at once, the others within FeeLoop's period
	return &orderv1.SetPlatformFeeResponse{Fee: f.proto()}, nil
}

func (s *Server) CancelPlatformFee(ctx context.Context, r *orderv1.CancelPlatformFeeRequest) (*orderv1.CancelPlatformFeeResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(r.GetId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid fee id")
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM platform_fee_history WHERE id = $1 AND effective_from > now()`, r.GetId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.FailedPrecondition, "only a fee that has not taken effect yet can be cancelled")
		}
		return audit.Record(ctx, tx, Name, c.Sub, "order.platform_fee_cancelled", "platform_fee", r.GetId(), nil)
	})
	if err != nil {
		return nil, err
	}
	return &orderv1.CancelPlatformFeeResponse{}, nil
}
