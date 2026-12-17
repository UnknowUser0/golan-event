package payout

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/services/payout-svc/internal/iris"
)

// Handle consumes order.events (which events hold money, and until when)
// and event.events (rescheduled, hidden or cancelled events).
func (s *Server) Handle(ctx context.Context, r *kgo.Record) error {
	switch kafka.TypeOf(r) {
	case string(proto.MessageName(&orderv1.OrderIssued{})):
		var ev orderv1.OrderIssued
		if proto.Unmarshal(r.Value, &ev) != nil || ev.GetTotal().GetIdr() == 0 || ev.GetEventId() == "" {
			return nil // free tickets hold no money
		}
		// The first paid order creates the hold; reschedules arrive as
		// EventChanged, so a replayed order never moves ends_at back.
		_, err := s.DB.Exec(ctx, `INSERT INTO event_holds (event_id, organization_id, ends_at) VALUES ($1, $2, $3)
			ON CONFLICT (event_id) DO NOTHING`, ev.GetEventId(), ev.GetOrganizationId(), ev.GetEventEndsAt().AsTime())
		return err
	case string(proto.MessageName(&eventv1.EventChanged{})):
		var ev eventv1.EventChanged
		if proto.Unmarshal(r.Value, &ev) != nil {
			return nil
		}
		switch ev.GetStatus() {
		case eventv1.EventStatus_EVENT_STATUS_HIDDEN, eventv1.EventStatus_EVENT_STATUS_CANCELLED:
			// Nothing is released for a hidden event until an admin restores
			// it, nor for a cancelled one, whose buyers are being refunded.
			_, err := s.DB.Exec(ctx, `UPDATE event_holds SET frozen = true WHERE event_id = $1`, ev.GetEventId())
			return err
		case eventv1.EventStatus_EVENT_STATUS_PUBLISHED:
			e, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: ev.GetEventId()})
			if status.Code(err) == codes.NotFound {
				return nil
			}
			if err != nil {
				return err
			}
			_, err = s.DB.Exec(ctx, `UPDATE event_holds SET frozen = false, ends_at = $2 WHERE event_id = $1`,
				ev.GetEventId(), e.GetEvent().GetEndsAt().AsTime())
			return err
		}
	}
	return nil
}

// tickLock keeps the scheduler to one replica at a time.
const tickLock = 7_000_000_006

// Scheduler runs Tick every minute (spec §6: a daily job would do, but a
// minute keeps the payout at the cutoff and status sync prompt).
func (s *Server) Scheduler(ctx context.Context) error {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
			slog.Error("payout tick failed, retrying in a minute", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// Tick releases events whose hold is over, builds the batches that are
// due, and syncs batches Midtrans is still working on.
func (s *Server) Tick(ctx context.Context) error {
	conn, err := s.DB.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, tickLock).Scan(&got); err != nil || !got {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, tickLock)
	return errors.Join(s.Release(ctx), s.Build(ctx), s.SyncAll(ctx))
}

// Release emits FundsReleased for every event whose hold is over; ledger-svc
// moves its money to org_available.
func (s *Server) Release(ctx context.Context) error {
	now := s.now()
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `WITH due AS (
			SELECT h.event_id FROM event_holds h
			WHERE h.released_at IS NULL AND NOT h.frozen
			  AND h.ends_at + make_interval(days => (SELECT p.hold_days_after_event FROM payout_policies p
			    WHERE p.organization_id = h.organization_id OR p.organization_id IS NULL
			    ORDER BY p.organization_id NULLS LAST LIMIT 1)) <= $1
			ORDER BY h.ends_at LIMIT 500 FOR UPDATE SKIP LOCKED)
			UPDATE event_holds h SET released_at = $1 FROM due WHERE h.event_id = due.event_id
			RETURNING h.event_id::text, h.organization_id::text`, now)
		if err != nil {
			return err
		}
		type hold struct{ event, org string }
		holds, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (hold, error) {
			var h hold
			return h, r.Scan(&h.event, &h.org)
		})
		if err != nil {
			return err
		}
		for _, h := range holds {
			if err := outbox.Add(ctx, tx, Topic, h.org, &payoutv1.FundsReleased{
				EventId: h.event, OrganizationId: h.org, ReleasedAt: timestamppb.New(now)}); err != nil {
				return err
			}
		}
		if len(holds) > 0 {
			slog.Info("released event funds", "events", len(holds))
		}
		return nil
	})
}

// Build makes this month's batch for every organizer with requests once
// the payout date's cutoff has passed: requests made before the cutoff,
// oldest first, as far as the released money covers them. The rest wait
// for next month. UNIQUE (organization_id, period) makes a re-run a no-op.
func (s *Server) Build(ctx context.Context) error {
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT organization_id::text FROM withdrawals WHERE status = 'requested'`)
	if err != nil {
		return err
	}
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	var errs []error
	for _, org := range orgs {
		if err := s.build(ctx, org); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Server) build(ctx context.Context, org string) error {
	now := s.now()
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockOrg(ctx, tx, org); err != nil {
			return err
		}
		p, err := policy(ctx, tx, org)
		if err != nil {
			return err
		}
		loc, err := time.LoadLocation(p.TZ)
		if err != nil {
			return err
		}
		l := now.In(loc)
		at, err := p.PayoutAt(l.Year(), l.Month())
		if err != nil || now.Before(at) {
			return err
		}
		period := Period(l.Year(), l.Month())
		var exists bool
		var spent int64
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM batches WHERE organization_id = $1 AND period = $2),
			(SELECT coalesce(sum(amount), 0) FROM withdrawals WHERE organization_id = $1 AND status IN ('batched', 'paid'))`,
			org, period).Scan(&exists, &spent); err != nil || exists {
			return err
		}
		rel, err := s.released(ctx, org)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text, amount FROM withdrawals
			WHERE organization_id = $1 AND status = 'requested' AND created_at < $2 ORDER BY created_at, id`, org, at)
		if err != nil {
			return err
		}
		type req struct {
			id     string
			amount int64
		}
		reqs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (req, error) {
			var q req
			return q, r.Scan(&q.id, &q.amount)
		})
		if err != nil {
			return err
		}
		var ids []string
		var total int64
		for _, q := range reqs {
			// First come, first paid: stop at the first request the balance
			// cannot cover (a refund after release can shrink it).
			if total+q.amount > rel-spent {
				break
			}
			ids, total = append(ids, q.id), total+q.amount
		}
		if total == 0 {
			return nil
		}
		id := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO batches (id, organization_id, period, amount, status) VALUES ($1, $2, $3, $4, 'pending_submit')`,
			id, org, period, total); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE withdrawals SET status = 'batched', batch_id = $1, updated_at = now() WHERE id = ANY($2)`, id, ids); err != nil {
			return err
		}
		slog.Info("payout batch built", "batch", id, "organization", org, "period", period, "amount", total)
		return audit.Record(ctx, tx, Name, audit.System, "payout.batch_created", "payout_batch", id.String(),
			map[string]any{"organization_id": org, "period": period, "amount": total, "withdrawals": len(ids)})
	})
}

// SyncAll asks Midtrans about every batch it is still working on, in case
// a notification was lost.
//
// ponytail: one status call per open batch per minute — fine for hundreds
// of organizers; move to the notification alone plus an hourly sweep if
// Midtrans rate-limits.
func (s *Server) SyncAll(ctx context.Context) error {
	rows, err := s.DB.Query(ctx, `SELECT reference_no FROM batches
		WHERE status IN ('awaiting_approval', 'approved', 'processing') ORDER BY updated_at LIMIT 200`)
	if err != nil {
		return err
	}
	refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	var errs []error
	for _, ref := range refs {
		if err := s.Sync(ctx, ref); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Sync applies what Midtrans says about one payout. The batch only moves
// forward; a notification is never trusted on its own, only this read.
func (s *Server) Sync(ctx context.Context, ref string) error {
	d, err := s.Iris.Get(ctx, ref)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var id, org uuid.UUID
		var amount int64
		var cur string
		err := tx.QueryRow(ctx, `SELECT id, organization_id, amount, status FROM batches WHERE reference_no = $1 FOR UPDATE`, ref).
			Scan(&id, &org, &amount, &cur)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // not ours
		}
		if err != nil {
			return err
		}
		open := cur == "awaiting_approval" || cur == "approved" || cur == "processing"
		if !open {
			return nil
		}
		next := map[string]string{"approved": "approved", "processed": "processing", "completed": "completed",
			"failed": "failed", "rejected": "rejected"}[d.Status]
		if next == "" || next == cur || (next == "approved" && cur == "processing") {
			return nil
		}
		if next == "completed" && int64(d.Amount) != amount {
			// Never mark paid what does not match: an admin must look.
			_, err := tx.Exec(ctx, `UPDATE batches SET error = $2, updated_at = now() WHERE id = $1`, id,
				"Midtrans reports a different amount for this payout; check the Iris portal")
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE batches SET status = $2, error = '', updated_at = now() WHERE id = $1`, id, next); err != nil {
			return err
		}
		switch next {
		case "completed":
			if _, err := tx.Exec(ctx, `UPDATE withdrawals SET status = 'paid', updated_at = now() WHERE batch_id = $1 AND status = 'batched'`, id); err != nil {
				return err
			}
			if err := outbox.Add(ctx, tx, Topic, org.String(), &payoutv1.PayoutCompleted{BatchId: id.String(), OrganizationId: org.String(),
				Amount: money(amount), ReferenceNo: ref, CompletedAt: timestamppb.New(s.now())}); err != nil {
				return err
			}
		case "failed", "rejected":
			if err := failWithdrawals(ctx, tx, id.String(), "Midtrans: "+d.Status); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, Name, audit.System, "payout.batch_"+next, "payout_batch", id.String(),
			map[string]any{"reference_no": ref, "amount": amount})
	})
}

// Webhook receives Iris notifications. It checks the signature, then
// reads the payout back from Midtrans before changing anything.
func (s *Server) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	if !iris.Verify(body, s.NotifyKey, r.Header.Get("Iris-Signature")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var n struct {
		ReferenceNo string `json:"reference_no"`
	}
	if json.Unmarshal(body, &n) != nil || n.ReferenceNo == "" {
		http.Error(w, "bad notification", http.StatusBadRequest)
		return
	}
	if err := s.Sync(r.Context(), n.ReferenceNo); err != nil {
		// Midtrans retries; the scheduler syncs it too.
		slog.Error("payout notification", "reference_no", n.ReferenceNo, "err", err)
		http.Error(w, "try again", http.StatusInternalServerError)
		return
	}
	w.Write([]byte("ok"))
}
