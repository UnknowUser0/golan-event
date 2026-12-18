package event

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
)

// Reminder kinds, also the Novu workflow's payload.kind.
const (
	kindWarSoon   = "war_soon"
	kindLowStock  = "low_stock"
	kindDayBefore = "day_before"
)

// lowStock: a tier counts as nearly sold out at this many seats or 10%.
const lowStockSeats = 10

// Reminders tells everyone who saved an event about it, once per kind:
// sales opening within the hour, a tier nearly sold out, the event within 24 h.
// Each fact goes to event.events through the outbox; notification-svc mails.
//
// shortcut: one sweep a minute, so a reminder can be up to a minute late; a
// replica crash between sweeps loses nothing (the sent-table is the cursor).
func (s *Server) Reminders(ctx context.Context) error {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := s.sweepReminders(ctx); err != nil && ctx.Err() == nil {
				slog.Error("event reminders sweep failed", "err", err)
			}
		}
	}
}

func (s *Server) sweepReminders(ctx context.Context) error {
	now := s.now()
	// Dedupe through the table's primary key; RETURNING is who is new.
	if err := s.remind(ctx, kindWarSoon, `
		SELECT e.id, v.user_id, (SELECT min(t.sale_starts_at) FROM tiers t WHERE t.event_id = e.id AND t.sale_starts_at > $1)
		FROM events e JOIN saved_events v ON v.event_id = e.id
		WHERE e.status = 'published' AND e.ends_at > $1 AND EXISTS (
			SELECT 1 FROM tiers t WHERE t.event_id = e.id AND t.sale_starts_at > $1 AND t.sale_starts_at <= $1 + interval '1 hour')`, now, ""); err != nil {
		return err
	}
	if err := s.remind(ctx, kindDayBefore, `
		SELECT e.id, v.user_id, e.starts_at FROM events e JOIN saved_events v ON v.event_id = e.id
		WHERE e.status = 'published' AND e.starts_at > $1 AND e.starts_at <= $1 + interval '24 hours'`, now, ""); err != nil {
		return err
	}
	return s.lowStockSweep(ctx, now)
}

// lowStockSweep asks inventory about events on sale that someone saved and
// has not been told about yet.
func (s *Server) lowStockSweep(ctx context.Context, now time.Time) error {
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT e.id FROM events e JOIN saved_events v ON v.event_id = e.id
		WHERE e.status = 'published' AND e.ends_at > $1
		  AND EXISTS (SELECT 1 FROM tiers t WHERE t.event_id = e.id AND t.sale_starts_at <= $1 AND t.sale_ends_at > $1)
		  AND EXISTS (SELECT 1 FROM saved_events w WHERE w.event_id = e.id
		      AND NOT EXISTS (SELECT 1 FROM reminders_sent r WHERE r.event_id = e.id AND r.user_id = w.user_id AND r.kind = $2))
		LIMIT 200`, now, kindLowStock)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range ids {
		tiers, err := s.tiers(ctx, id)
		if err != nil {
			return err
		}
		var tierIDs []string
		quota := map[string]int32{}
		for _, t := range tiers {
			if t.SaleStartsAt.AsTime().Before(now) && t.SaleEndsAt.AsTime().After(now) {
				tierIDs = append(tierIDs, t.Id)
				quota[t.Id] = t.Quota
			}
		}
		av, err := s.Inventory.GetAvailability(ctx, &inventoryv1.GetAvailabilityRequest{TierIds: tierIDs})
		if err != nil {
			slog.Warn("event reminders: availability unavailable", "event", id, "err", err)
			continue
		}
		low := false
		for _, a := range av.GetTiers() {
			if a.GetRemaining() > 0 && (a.GetRemaining() <= lowStockSeats || a.GetRemaining()*10 <= quota[a.GetTierId()]) {
				low = true
			}
		}
		if low {
			if err := s.remind(ctx, kindLowStock, `SELECT $2::uuid, v.user_id, $1::timestamptz FROM saved_events v WHERE v.event_id = $2`, now, id.String()); err != nil {
				return err
			}
		}
	}
	return nil
}

// remind records and emits one reminder per (event, user) the query selects
// that has not had this kind yet. The query's $1 is now; arg, when set, is $2.
func (s *Server) remind(ctx context.Context, kind, selectSQL string, now time.Time, arg string) error {
	args := []any{now}
	if arg != "" {
		args = append(args, arg)
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `WITH due(id, user_id, at) AS (`+selectSQL+`), ins AS (
				INSERT INTO reminders_sent (event_id, user_id, kind) SELECT id, user_id, '`+kind+`' FROM due
				ON CONFLICT DO NOTHING RETURNING event_id, user_id)
			SELECT ins.event_id, ins.user_id, v.email, v.name, e.title, due.at
			FROM ins JOIN due ON due.id = ins.event_id AND due.user_id = ins.user_id
			JOIN saved_events v ON v.event_id = ins.event_id AND v.user_id = ins.user_id
			JOIN events e ON e.id = ins.event_id`, args...)
		if err != nil {
			return err
		}
		type row struct {
			ev                       uuid.UUID
			user, email, name, title string
			at                       *time.Time
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.ev, &x.user, &x.email, &x.name, &x.title, &x.at)
		})
		if err != nil {
			return err
		}
		for _, x := range list {
			m := &eventv1.EventReminder{EventId: x.ev.String(), UserId: x.user, Email: x.email, Name: x.name, Kind: kind, EventTitle: x.title}
			if x.at != nil {
				m.At = timestamppb.New(*x.at)
			}
			if err := outbox.Add(ctx, tx, Topic, x.ev.String(), m); err != nil {
				return err
			}
		}
		return nil
	})
}
