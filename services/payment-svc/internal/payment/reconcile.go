package payment

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/UnknowUser0/golan-event/services/payment-svc/internal/midtrans"
)

// reconcileLock is the pg advisory lock id so only one replica reconciles.
const reconcileLock = 0x60_1a_9e_01

// Daily runs Reconcile once a day after 02:00 Asia/Jakarta (spec §5). It
// checks hourly whether today's run is still missing, so a restart or a
// failed run is picked up again within the hour.
func (s *Server) Daily(ctx context.Context) error {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		now := time.Now().In(jakarta)
		if now.Hour() >= 2 {
			day := now.Format("2006-01-02")
			if checked, n, err := s.Reconcile(ctx, day, now.Add(-48*time.Hour)); err != nil {
				slog.Error("reconcile failed, retrying within the hour", "day", day, "err", err)
			} else if checked >= 0 {
				slog.Info("reconcile done", "day", day, "checked", checked, "mismatches", n)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// Reconcile compares every charge touched since `since` (and every charge
// still open) with the Midtrans status API, applies what Midtrans says and
// counts each disagreement. Returns checked = -1 when the day was already
// done or another replica holds the lock.
// ponytail: one status call per charge, sequential (~thousands/day is fine) — batch via Midtrans settlement report files when volume grows.
func (s *Server) Reconcile(ctx context.Context, day string, since time.Time) (checked, mismatched int, err error) {
	conn, err := s.DB.Acquire(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Release()
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, reconcileLock).Scan(&got); err != nil || !got {
		return -1, 0, err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, reconcileLock)
	var done bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reconciliations WHERE day = $1 AND finished_at IS NOT NULL)`, day).Scan(&done); err != nil || done {
		return -1, 0, err
	}
	rows, err := conn.Query(ctx, `SELECT order_id, status FROM charges
		WHERE updated_at >= $1 OR status IN ('creating', 'pending') ORDER BY created_at`, since)
	if err != nil {
		return 0, 0, err
	}
	type row struct {
		id     uuid.UUID
		status string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.id, &x.status)
	})
	if err != nil {
		return 0, 0, err
	}
	for _, c := range list {
		st, err := s.MT.GetStatus(ctx, c.id.String())
		var ae *midtrans.APIError
		if errors.As(err, &ae) && ae.StatusCode == "404" {
			if c.status != "creating" && c.status != "failed" {
				mismatched++
				mismatches.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", "missing_at_midtrans")))
				slog.Error("reconcile: charge unknown to Midtrans", "order", c.id, "ours", c.status)
			}
			checked++
			continue
		}
		if err != nil {
			return checked, mismatched, err // retried next hour; partial work is harmless
		}
		checked++
		if want := expected(st); want != "" && want != c.status {
			mismatched++
			mismatches.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", "status")))
			slog.Error("reconcile: status differs, applying Midtrans", "order", c.id, "ours", c.status, "midtrans", st.TransactionStatus)
			if err := s.Apply(ctx, st); err != nil {
				slog.Error("reconcile: apply failed", "order", c.id, "err", err)
			}
		}
	}
	_, err = conn.Exec(ctx, `INSERT INTO reconciliations (day, checked, mismatches, finished_at) VALUES ($1, $2, $3, now())
		ON CONFLICT (day) DO UPDATE SET checked = EXCLUDED.checked, mismatches = EXCLUDED.mismatches, finished_at = now()`,
		day, checked, mismatched)
	return checked, mismatched, err
}

// expected maps a Midtrans status to our charge status ("" = still open).
func expected(st midtrans.Status) string {
	switch {
	case st.Paid():
		return "paid"
	case st.TransactionStatus == "refund" || st.TransactionStatus == "partial_refund":
		return "refunded"
	case st.TransactionStatus == "expire":
		return "expired"
	case st.TransactionStatus == "cancel":
		return "cancelled"
	case st.TransactionStatus == "deny" || st.TransactionStatus == "failure":
		return "failed"
	}
	return ""
}
