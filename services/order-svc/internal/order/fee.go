package order

import (
	"context"
	"log/slog"
	"time"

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
	by string
	at time.Time
}

func readFee(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (feeRow, error) {
	var f feeRow
	err := q.QueryRow(ctx, `SELECT bps, flat_idr, updated_by, updated_at FROM platform_fee`).Scan(&f.BPS, &f.FlatIDR, &f.by, &f.at)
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

// FeeLoop refreshes the cached fee.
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
	return &orderv1.PlatformFee{Bps: int32(f.BPS), Flat: money(f.FlatIDR), UpdatedAt: timestamppb.New(f.at), UpdatedBy: f.by}
}

func (s *Server) GetPlatformFee(ctx context.Context, _ *orderv1.GetPlatformFeeRequest) (*orderv1.GetPlatformFeeResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	f, err := readFee(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	return &orderv1.GetPlatformFeeResponse{Fee: f.proto()}, nil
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
	var f feeRow
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		old, err := readFee(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE platform_fee SET bps = $1, flat_idr = $2, updated_by = $3, updated_at = now()`, bps, flat, c.Sub); err != nil {
			return err
		}
		if f, err = readFee(ctx, tx); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "order.platform_fee_set", "platform_fee", "platform", map[string]any{
			"from": map[string]int64{"bps": old.BPS, "flat_idr": old.FlatIDR}, "to": map[string]int64{"bps": bps, "flat_idr": flat}})
	})
	if err != nil {
		return nil, err
	}
	s.fee.Store(&f.Fee) // this replica at once, the others within FeeLoop's period
	return &orderv1.SetPlatformFeeResponse{Fee: f.proto()}, nil
}
