package order

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
)

// wib is Jakarta's fixed offset: Indonesia has no daylight saving, and a fixed
// zone needs no tz database in the container.
var wib = time.FixedZone("WIB", 7*3600)

// paidAt is the day a sale counts on: free orders have no payment, so they fall back to creation.
const paidAt = `COALESCE(paid_at, created_at)`

func (s *Server) totals(ctx context.Context, from, to time.Time) (*orderv1.FinanceTotals, error) {
	var gross, fee, refunded int64
	t := &orderv1.FinanceTotals{}
	err := s.DB.QueryRow(ctx, `SELECT
		COALESCE(sum(total) FILTER (WHERE status = 'issued'), 0),
		COALESCE(sum(platform_fee) FILTER (WHERE status = 'issued'), 0),
		count(*) FILTER (WHERE status = 'issued' AND total > 0),
		COALESCE(sum(quantity) FILTER (WHERE status = 'issued' AND total > 0), 0),
		COALESCE(sum(total) FILTER (WHERE status IN ('refunded', 'refund_pending')), 0),
		count(*) FILTER (WHERE status IN ('refunded', 'refund_pending')),
		count(*) FILTER (WHERE status IN ('expired', 'cancelled'))
		FROM orders WHERE `+paidAt+` >= $1 AND `+paidAt+` < $2`, from, to).
		Scan(&gross, &fee, &t.Orders, &t.Tickets, &refunded, &t.Refunds, &t.Unpaid)
	t.Gross, t.PlatformFee, t.Refunded = money(gross), money(fee), money(refunded)
	return t, err
}

func (s *Server) top(ctx context.Context, idCol, nameCol string, from, to time.Time) ([]*orderv1.FinanceTop, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+idCol+`::text, max(`+nameCol+`), sum(total), sum(platform_fee), sum(quantity)
		FROM orders WHERE status = 'issued' AND total > 0 AND `+paidAt+` >= $1 AND `+paidAt+` < $2
		GROUP BY `+idCol+` ORDER BY sum(total) DESC LIMIT 5`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (*orderv1.FinanceTop, error) {
		var id, name string
		var gross, fee, tickets int64
		if err := r.Scan(&id, &name, &gross, &fee, &tickets); err != nil {
			return nil, err
		}
		return &orderv1.FinanceTop{Id: id, Name: name, Gross: money(gross), PlatformFee: money(fee), Tickets: tickets}, nil
	})
}

// GetFinanceSummary reads the orders table, which holds the fee each order was
// charged, so it matches the ledger's platform_fee_revenue by construction.
func (s *Server) GetFinanceSummary(ctx context.Context, r *orderv1.GetFinanceSummaryRequest) (*orderv1.GetFinanceSummaryResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	days := int(r.GetDays())
	switch days {
	case 0:
		days = 30
	case 7, 30, 90, 365:
	default:
		return nil, status.Error(codes.InvalidArgument, "days must be 7, 30, 90 or 365")
	}
	now := time.Now().In(wib)
	end := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, wib)
	start := end.AddDate(0, 0, -days)
	out := &orderv1.GetFinanceSummaryResponse{Days: int32(days)}
	var err error
	if out.Totals, err = s.totals(ctx, start, end); err != nil {
		return nil, err
	}
	if out.Previous, err = s.totals(ctx, start.AddDate(0, 0, -days), start); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT to_char((`+paidAt+` AT TIME ZONE 'Asia/Jakarta')::date, 'YYYY-MM-DD'), sum(total), sum(platform_fee), count(*)
		FROM orders WHERE status = 'issued' AND total > 0 AND `+paidAt+` >= $1 AND `+paidAt+` < $2 GROUP BY 1`, start, end)
	if err != nil {
		return nil, err
	}
	byDay := map[string]*orderv1.FinanceDay{}
	for rows.Next() {
		var d orderv1.FinanceDay
		var gross, fee int64
		if err := rows.Scan(&d.Date, &gross, &fee, &d.Orders); err != nil {
			return nil, err
		}
		d.Gross, d.PlatformFee = money(gross), money(fee)
		byDay[d.Date] = &d
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		if v, ok := byDay[k]; ok {
			out.Series = append(out.Series, v)
		} else {
			out.Series = append(out.Series, &orderv1.FinanceDay{Date: k, Gross: money(0), PlatformFee: money(0)})
		}
	}
	if out.TopEvents, err = s.top(ctx, "event_id", "event_title", start, end); err != nil {
		return nil, err
	}
	if out.TopOrganizations, err = s.top(ctx, "organization_id", "''::text", start, end); err != nil {
		return nil, err
	}
	var life int64
	if err := s.DB.QueryRow(ctx, `SELECT COALESCE(sum(platform_fee), 0) FROM orders WHERE status = 'issued'`).Scan(&life); err != nil {
		return nil, err
	}
	out.LifetimeFee = money(life)
	return out, nil
}
