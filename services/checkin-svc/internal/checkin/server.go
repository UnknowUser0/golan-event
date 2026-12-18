// Package checkin runs the gate: atomic online scans, a manifest for
// scanners that lose the network, upload of their offline scans, and the
// organizer's live dashboard.
package checkin

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/paging"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
)

// Topic carries TicketCheckedIn; ticket-svc marks the ticket used.
const Topic = "checkin.events"

// MaxSync bounds one offline upload; a scanner sends the rest in more calls.
const MaxSync = 2000

type Server struct {
	checkinv1.UnimplementedCheckinServiceServer
	DB     *pgxpool.Pool
	Events eventv1.EventServiceClient
	Orgs   orgv1.OrganizerServiceClient
	// QRKey is the master secret shared with ticket-svc (pkg/ticketqr).
	QRKey []byte
	// RealtimeKey signs Centrifugo tokens for the dashboard.
	RealtimeKey []byte
	// Publish pushes to a Centrifugo channel; nil turns pushes off.
	Publish func(ctx context.Context, channel string, data any) error
	Now     func() time.Time

	access sync.Map // user+"|"+event -> time.Time (allowed until)
	days   sync.Map // event -> schedule, see dayOf
}

// schedule is an event's time span, kept a few minutes so a gate's scans don't
// each ask event-svc.
// ponytail: an organizer moving the dates reaches the gate after the TTL.
type schedule struct {
	start, end time.Time
	loc        *time.Location
	fetched    time.Time
}

const scheduleTTL = 5 * time.Minute

// dayOf says which day of the event the moment at falls on, counting calendar
// days in the event's time zone from 1 and clamped to the event's own days.
func (s *Server) dayOf(ctx context.Context, ev uuid.UUID, at time.Time) (int32, error) {
	sc, ok := s.days.Load(ev)
	if !ok || s.Now().Sub(sc.(schedule).fetched) > scheduleTTL {
		got, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: ev.String()})
		if err != nil {
			return 0, err
		}
		e := got.GetEvent()
		loc, err := time.LoadLocation(e.GetTimezone())
		if err != nil {
			loc = time.UTC
		}
		sc = schedule{start: e.GetStartsAt().AsTime(), end: e.GetEndsAt().AsTime(), loc: loc, fetched: s.Now()}
		s.days.Store(ev, sc)
	}
	x := sc.(schedule)
	index := func(t time.Time) int32 {
		a, b := x.start.In(x.loc), t.In(x.loc)
		a = time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, x.loc)
		b = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, x.loc)
		return int32(b.Sub(a).Round(24*time.Hour)/(24*time.Hour)) + 1
	}
	return min(max(index(at), 1), max(index(x.end.Add(-time.Second)), 1)), nil
}


func channel(eventID string) string { return "gate:" + eventID }

// staff lets the event organizer's owner and check-in staff through.
// A gate scans many tickets a minute, so a yes is remembered for a minute
// instead of asking event-svc and organizer-svc on every scan.
// ponytail: per-replica cache — removing a staff member takes up to a minute
// to bite; publish membership changes to drop it at once if that matters.
func (s *Server) staff(ctx context.Context, eventID string) (auth.Claims, uuid.UUID, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, uuid.Nil, err
	}
	ev, err := uuid.Parse(eventID)
	if err != nil {
		return c, uuid.Nil, status.Error(codes.InvalidArgument, "invalid event id")
	}
	key := c.Sub + "|" + ev.String()
	if until, ok := s.access.Load(key); ok && s.Now().Before(until.(time.Time)) {
		return c, ev, nil
	}
	got, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: ev.String()})
	if err != nil {
		return c, ev, err
	}
	m, err := s.Orgs.CheckMembership(ctx, &orgv1.CheckMembershipRequest{OrganizationId: got.GetEvent().GetOrganizationId(),
		UserId: c.Sub, Roles: []orgv1.Role{orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_STAFF_CHECKIN}})
	if err != nil {
		return c, ev, err
	}
	if !m.GetMember() {
		return c, ev, status.Error(codes.PermissionDenied, "only this event's organizer and check-in staff can do that")
	}
	s.access.Store(key, s.Now().Add(time.Minute))
	return c, ev, nil
}

// HandleTicket consumes ticket.events into gate_tickets, newest version wins.
func (s *Server) HandleTicket(ctx context.Context, r *kgo.Record) error {
	if kafka.TypeOf(r) != string(proto.MessageName(&ticketv1.TicketChanged{})) {
		return nil
	}
	var ev ticketv1.TicketChanged
	if err := proto.Unmarshal(r.Value, &ev); err != nil {
		slog.Error("checkin: undecodable TicketChanged skipped", "err", err)
		return nil
	}
	st, ok := statusText[ev.GetStatus()]
	if !ok {
		slog.Error("checkin: TicketChanged with unknown status skipped", "ticket", ev.GetTicketId())
		return nil
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO gate_tickets (ticket_id, event_id, organization_id, tier_name, holder_name, code, status, version, tier_day)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (ticket_id) DO UPDATE SET event_id = EXCLUDED.event_id, organization_id = EXCLUDED.organization_id,
			tier_name = EXCLUDED.tier_name, holder_name = EXCLUDED.holder_name, code = EXCLUDED.code,
			status = EXCLUDED.status, version = EXCLUDED.version, tier_day = EXCLUDED.tier_day
		WHERE gate_tickets.version < EXCLUDED.version`,
		ev.GetTicketId(), ev.GetEventId(), ev.GetOrganizationId(), ev.GetTierName(), ev.GetHolderName(), ev.GetCode(), st, ev.GetVersion(), ev.GetTierDay())
	return err
}

var statusText = map[ticketv1.TicketStatus]string{
	ticketv1.TicketStatus_TICKET_STATUS_VALID: "valid", ticketv1.TicketStatus_TICKET_STATUS_USED: "used",
	ticketv1.TicketStatus_TICKET_STATUS_VOID: "void", ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING: "transfer_pending",
}

type gateTicket struct {
	id, event, tier, holder, code, status string
	tierDay                               int32
}

func device(d string) string {
	d = strings.TrimSpace(d)
	if len([]rune(d)) > 64 {
		d = string([]rune(d)[:64])
	}
	return d
}

// admit records one entry for t in tx. It applies the ticket's status, then
// relies on the checkins primary key for "exactly one entry per ticket and day".
func (s *Server) admit(ctx context.Context, tx pgx.Tx, ev uuid.UUID, t *gateTicket, at time.Time, dev, staff string, offline bool) (checkinv1.ScanResult, time.Time, error) {
	switch {
	case t == nil:
		return checkinv1.ScanResult_SCAN_RESULT_INVALID, time.Time{}, nil
	case t.event != ev.String():
		return checkinv1.ScanResult_SCAN_RESULT_WRONG_EVENT, time.Time{}, nil
	case t.status == "void":
		return checkinv1.ScanResult_SCAN_RESULT_VOID, time.Time{}, nil
	case t.status == "transfer_pending":
		return checkinv1.ScanResult_SCAN_RESULT_TRANSFER_PENDING, time.Time{}, nil
	}
	day, err := s.dayOf(ctx, ev, at)
	if err != nil {
		return 0, time.Time{}, err
	}
	if t.tierDay != 0 && t.tierDay != day {
		return checkinv1.ScanResult_SCAN_RESULT_WRONG_DAY, time.Time{}, nil
	}
	var first time.Time
	err = tx.QueryRow(ctx, `INSERT INTO checkins (ticket_id, event_id, checked_in_at, device_id, staff_user_id, offline, day)
		VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (ticket_id, day) DO NOTHING RETURNING checked_in_at`,
		t.id, ev, at, dev, staff, offline, day).Scan(&first)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `SELECT checked_in_at FROM checkins WHERE ticket_id = $1 AND day = $2`, t.id, day).Scan(&first)
		return checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED, first, err
	}
	if err != nil {
		return 0, first, err
	}
	return checkinv1.ScanResult_SCAN_RESULT_ADMITTED, first, outbox.Add(ctx, tx, Topic, t.id,
		&checkinv1.TicketCheckedIn{TicketId: t.id, EventId: ev.String(), CheckedInAt: timestamppb.New(at)})
}

func load(ctx context.Context, tx pgx.Tx, id string) (*gateTicket, error) {
	var t gateTicket
	var tid, ev uuid.UUID
	err := tx.QueryRow(ctx, `SELECT ticket_id, event_id, tier_name, holder_name, code, status, tier_day FROM gate_tickets WHERE ticket_id = $1`, id).
		Scan(&tid, &ev, &t.tier, &t.holder, &t.code, &t.status, &t.tierDay)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	t.id, t.event = tid.String(), ev.String()
	return &t, err
}

func logScan(ctx context.Context, tx pgx.Tx, ev uuid.UUID, ticket string, res checkinv1.ScanResult, dev, staff string, offline bool, at time.Time) error {
	var tid any
	if ticket != "" {
		tid = ticket
	}
	_, err := tx.Exec(ctx, `INSERT INTO scans (event_id, ticket_id, result, device_id, staff_user_id, offline, at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, ev, tid, strings.TrimPrefix(res.String(), "SCAN_RESULT_"), dev, staff, offline, at)
	return err
}

func (s *Server) push(ctx context.Context, ev uuid.UUID) {
	if s.Publish == nil {
		return
	}
	// Only "something changed": the dashboard refetches its numbers, so no
	// attendee data goes through Centrifugo.
	if err := s.Publish(ctx, channel(ev.String()), map[string]string{"type": "scan"}); err != nil {
		slog.Warn("checkin: dashboard push failed", "err", err)
	}
}

func (s *Server) Scan(ctx context.Context, r *checkinv1.ScanRequest) (*checkinv1.ScanResponse, error) {
	c, ev, err := s.staff(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	now, dev := s.Now(), device(r.GetDeviceId())
	out := &checkinv1.ScanResponse{Result: checkinv1.ScanResult_SCAN_RESULT_INVALID}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		id, step, sig, err := ticketqr.Parse(r.GetPayload())
		if err != nil {
			return logScan(ctx, tx, ev, "", out.Result, dev, c.Sub, false, now)
		}
		t, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		var qrErr error
		if t != nil {
			qrErr = ticketqr.Check(ticketqr.Key(s.QRKey, t.id, t.code), t.id, step, sig, now)
		}
		switch {
		case t == nil:
			id = "" // unknown id: don't store what may be made up
		case qrErr == ticketqr.ErrStale:
			out.Result = checkinv1.ScanResult_SCAN_RESULT_EXPIRED_QR
		case qrErr != nil:
			// forged, or the old holder's QR after a transfer
		default:
			var first time.Time
			if out.Result, first, err = s.admit(ctx, tx, ev, t, now, dev, c.Sub, false); err != nil {
				return err
			}
			if !first.IsZero() && out.Result == checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED {
				out.FirstCheckedInAt = timestamppb.New(first)
			}
			if out.Result != checkinv1.ScanResult_SCAN_RESULT_WRONG_EVENT {
				out.Ticket = &checkinv1.Admission{TicketId: t.id, HolderName: t.holder, TierName: t.tier, Code: t.code}
			}
		}
		return logScan(ctx, tx, ev, id, out.Result, dev, c.Sub, false, now)
	})
	if err != nil {
		return nil, err
	}
	s.push(ctx, ev)
	return out, nil
}

func (s *Server) GetManifest(ctx context.Context, r *checkinv1.GetManifestRequest) (*checkinv1.GetManifestResponse, error) {
	c, ev, err := s.staff(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	// ponytail: whole event in one response (~120 bytes a ticket, so 100k
	// tickets ≈ 12 MB) — page it by ticket id if events get bigger.
	day, err := s.dayOf(ctx, ev, s.Now())
	if err != nil {
		return nil, err
	}
	// Only today's tickets: a one-day ticket for another day is not on the list.
	rows, err := s.DB.Query(ctx, `SELECT g.ticket_id, g.holder_name, g.tier_name, g.code, c.checked_in_at
		FROM gate_tickets g LEFT JOIN checkins c ON c.ticket_id = g.ticket_id AND c.day = $2
		WHERE g.event_id = $1 AND g.status IN ('valid', 'used') AND g.tier_day IN (0, $2) ORDER BY g.ticket_id`, ev, day)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*checkinv1.ManifestTicket, error) {
		var m checkinv1.ManifestTicket
		var id uuid.UUID
		var at *time.Time
		if err := row.Scan(&id, &m.HolderName, &m.TierName, &m.Code, &at); err != nil {
			return nil, err
		}
		m.TicketId, m.QrKey = id.String(), ticketqr.Key(s.QRKey, id.String(), m.Code)
		if at != nil {
			m.CheckedInAt = timestamppb.New(*at)
		}
		return &m, nil
	})
	if err != nil {
		return nil, err
	}
	// The manifest holds every QR key of the event: record who took one.
	slog.Info("checkin: manifest downloaded", "event", ev, "user", c.Sub, "tickets", len(list))
	return &checkinv1.GetManifestResponse{Tickets: list, ServerTime: timestamppb.New(s.Now())}, nil
}

func (s *Server) ListAttendees(ctx context.Context, r *checkinv1.ListAttendeesRequest) (*checkinv1.ListAttendeesResponse, error) {
	_, ev, err := s.staff(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	day, err := s.dayOf(ctx, ev, s.Now())
	if err != nil {
		return nil, err
	}
	if f := r.GetCheckedIn(); f != "" && f != "in" && f != "out" {
		return nil, status.Error(codes.InvalidArgument, `checked_in must be "in", "out" or empty`)
	}
	q := strings.TrimSpace(r.GetQuery())
	if len(q) > 80 {
		q = q[:80]
	}
	const from = `FROM gate_tickets g LEFT JOIN checkins c ON c.ticket_id = g.ticket_id AND c.day = $2
		WHERE g.event_id = $1 AND g.status IN ('valid', 'used') AND g.tier_day IN (0, $2)`
	resp := &checkinv1.ListAttendeesResponse{}
	if err := s.DB.QueryRow(ctx, `SELECT count(*), count(c.checked_in_at) `+from, ev, day).Scan(&resp.Total, &resp.CheckedIn); err != nil {
		return nil, err
	}
	limit, offset := paging.Parse(r.GetPageToken(), r.GetPageSize(), 25, 200)
	// strpos, not ILIKE: a % or _ typed in the search box means itself.
	rows, err := s.DB.Query(ctx, `SELECT g.ticket_id, g.holder_name, g.tier_name, g.code, c.checked_in_at `+from+`
		AND ($3 = '' OR strpos(lower(g.holder_name), lower($3)) > 0 OR strpos(lower(g.code), lower($3)) > 0)
		AND ($4 = '' OR ($4 = 'in' AND c.checked_in_at IS NOT NULL) OR ($4 = 'out' AND c.checked_in_at IS NULL))
		ORDER BY g.holder_name, g.ticket_id LIMIT $5 OFFSET $6`, ev, day, q, r.GetCheckedIn(), limit+1, offset)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*checkinv1.Attendee, error) {
		var a checkinv1.Attendee
		var id uuid.UUID
		var at *time.Time
		if err := row.Scan(&id, &a.HolderName, &a.TierName, &a.Code, &at); err != nil {
			return nil, err
		}
		a.TicketId = id.String()
		if at != nil {
			a.CheckedInAt = timestamppb.New(*at)
		}
		return &a, nil
	})
	if err != nil {
		return nil, err
	}
	resp.NextPageToken = paging.Next(offset, limit, len(list))
	if len(list) > limit {
		list = list[:limit]
	}
	resp.Attendees = list
	return resp, nil
}

func (s *Server) SyncScans(ctx context.Context, r *checkinv1.SyncScansRequest) (*checkinv1.SyncScansResponse, error) {
	c, ev, err := s.staff(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	if len(r.GetScans()) > MaxSync {
		return nil, status.Errorf(codes.InvalidArgument, "send at most %d scans per upload", MaxSync)
	}
	now, dev := s.Now(), device(r.GetDeviceId())
	out := &checkinv1.SyncScansResponse{}
	// One transaction per scan: a bad row can't undo the others, and a retry
	// of the whole upload is harmless (already-synced ones come back as
	// ALREADY_USED with their own time).
	for _, sc := range r.GetScans() {
		res := &checkinv1.SyncResult{TicketId: sc.GetTicketId(), Result: checkinv1.ScanResult_SCAN_RESULT_INVALID}
		out.Results = append(out.Results, res)
		id, err := uuid.Parse(sc.GetTicketId())
		if err != nil {
			continue
		}
		at := sc.GetScannedAt().AsTime()
		if sc.GetScannedAt() == nil || at.After(now) {
			at = now // a scanner's clock can't put an entry in the future
		}
		err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
			t, err := load(ctx, tx, id.String())
			if err != nil {
				return err
			}
			var first time.Time
			if res.Result, first, err = s.admit(ctx, tx, ev, t, at, dev, c.Sub, true); err != nil {
				return err
			}
			if !first.IsZero() {
				res.FirstCheckedInAt = timestamppb.New(first)
			}
			tid := ""
			if t != nil {
				tid = t.id
			}
			return logScan(ctx, tx, ev, tid, res.Result, dev, c.Sub, true, at)
		})
		if err != nil {
			return nil, err
		}
	}
	if len(out.Results) > 0 {
		s.push(ctx, ev)
	}
	return out, nil
}

func (s *Server) GetStats(ctx context.Context, r *checkinv1.GetStatsRequest) (*checkinv1.GetStatsResponse, error) {
	c, ev, err := s.staff(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	out := &checkinv1.GetStatsResponse{RealtimeChannel: channel(ev.String()), ServerTime: timestamppb.New(s.Now())}
	day, err := s.dayOf(ctx, ev, s.Now())
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT g.tier_name, count(*), count(c.ticket_id)
		FROM gate_tickets g LEFT JOIN checkins c ON c.ticket_id = g.ticket_id AND c.day = $2
		WHERE g.event_id = $1 AND g.status IN ('valid', 'used', 'transfer_pending') AND g.tier_day IN (0, $2)
		GROUP BY g.tier_name ORDER BY g.tier_name`, ev, day)
	if err != nil {
		return nil, err
	}
	if out.Tiers, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (*checkinv1.TierStats, error) {
		var t checkinv1.TierStats
		return &t, row.Scan(&t.TierName, &t.Tickets, &t.CheckedIn)
	}); err != nil {
		return nil, err
	}
	for _, t := range out.Tiers {
		out.Tickets += t.Tickets
		out.CheckedIn += t.CheckedIn
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM scans WHERE event_id = $1 AND result <> 'ADMITTED'`, ev).Scan(&out.Rejected); err != nil {
		return nil, err
	}
	rows, err = s.DB.Query(ctx, `SELECT s.result, coalesce(g.holder_name, ''), coalesce(g.tier_name, ''), s.device_id, s.at, s.offline
		FROM scans s LEFT JOIN gate_tickets g ON g.ticket_id = s.ticket_id
		WHERE s.event_id = $1 ORDER BY s.id DESC LIMIT 20`, ev)
	if err != nil {
		return nil, err
	}
	if out.Recent, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (*checkinv1.RecentScan, error) {
		var rs checkinv1.RecentScan
		var res string
		var at time.Time
		if err := row.Scan(&res, &rs.HolderName, &rs.TierName, &rs.DeviceId, &at, &rs.Offline); err != nil {
			return nil, err
		}
		rs.Result, rs.At = checkinv1.ScanResult(checkinv1.ScanResult_value["SCAN_RESULT_"+res]), timestamppb.New(at)
		return &rs, nil
	}); err != nil {
		return nil, err
	}
	exp := s.Now().Add(time.Hour)
	if out.RealtimeToken, err = realtime.ConnToken(s.RealtimeKey, c.Sub, exp); err != nil {
		return nil, err
	}
	if out.RealtimeSubscriptionToken, err = realtime.SubToken(s.RealtimeKey, c.Sub, out.RealtimeChannel, exp); err != nil {
		return nil, err
	}
	return out, nil
}
