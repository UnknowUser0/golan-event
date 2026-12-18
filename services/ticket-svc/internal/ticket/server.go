// Package ticket issues one ticket per seat of an issued order, voids them
// on refund and runs the official transfer: the holder names an email, the
// owner of that (verified) email accepts, and the ticket gets a new code.
package ticket

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/paging"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
)

// Topic carries TicketChanged for checkin-svc's gate copy.
const Topic = "ticket.events"

type Server struct {
	ticketv1.UnimplementedTicketServiceServer
	DB *pgxpool.Pool
	// QRKey is the master secret for rotating QR keys (pkg/ticketqr),
	// shared with checkin-svc.
	QRKey []byte
	Now   func() time.Time
}

// changed stages the ticket's new state for ticket.events in tx.
func changed(ctx context.Context, tx pgx.Tx, id string) error {
	var ev ticketv1.TicketChanged
	var tid, eid, oid uuid.UUID
	var st string
	if err := tx.QueryRow(ctx, `SELECT id, event_id, organization_id, tier_name, holder_name, code, status, version, transfer_to_email, event_title, tier_day
		FROM tickets WHERE id = $1`, id).Scan(&tid, &eid, &oid, &ev.TierName, &ev.HolderName, &ev.Code, &st, &ev.Version,
		&ev.TransferToEmail, &ev.EventTitle, &ev.TierDay); err != nil {
		return err
	}
	ev.TicketId, ev.EventId, ev.OrganizationId, ev.Status = tid.String(), eid.String(), oid.String(), statusEnum[st]
	return outbox.Add(ctx, tx, Topic, ev.TicketId, &ev)
}

const cols = `id, order_id, event_id, tier_id, event_title, tier_name, holder_user_id, holder_name, status,
	event_starts_at, event_ends_at, code, transfer_to_email, created_at`

var statusEnum = map[string]ticketv1.TicketStatus{
	"valid": ticketv1.TicketStatus_TICKET_STATUS_VALID, "used": ticketv1.TicketStatus_TICKET_STATUS_USED,
	"void": ticketv1.TicketStatus_TICKET_STATUS_VOID, "transfer_pending": ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING,
}

func scan(row pgx.Row) (*ticketv1.Ticket, error) {
	var t ticketv1.Ticket
	var id, order, ev, tier uuid.UUID
	var st string
	var starts, ends, created time.Time
	if err := row.Scan(&id, &order, &ev, &tier, &t.EventTitle, &t.TierName, &t.HolderUserId, &t.HolderName, &st,
		&starts, &ends, &t.Code, &t.TransferToEmail, &created); err != nil {
		return nil, err
	}
	t.Id, t.OrderId, t.EventId, t.TierId = id.String(), order.String(), ev.String(), tier.String()
	t.Status, t.EventStartsAt, t.EventEndsAt, t.CreatedAt = statusEnum[st], timestamppb.New(starts), timestamppb.New(ends), timestamppb.New(created)
	return &t, nil
}

// codeAlphabet drops 0/O and 1/I/L so a code read aloud at the gate is unambiguous.
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// newCode returns GLN-XXXX-XXXX (~39 bits). It is a lookup aid for staff,
// not the secret that admits entry (the rotating QR of phase 4 is).
func newCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	out := []byte("GLN-XXXX-XXXX")
	for i, j := range []int{4, 5, 6, 7, 9, 10, 11, 12} {
		out[j] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(out)
}

func isUniqueViolation(err error, constraint string) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == constraint
}

// HandleOrder consumes order.events. Idempotent through UNIQUE (order_id, seq)
// and the status checks.
func (s *Server) HandleOrder(ctx context.Context, r *kgo.Record) error {
	switch kafka.TypeOf(r) {
	case string(proto.MessageName(&orderv1.OrderIssued{})):
		var ev orderv1.OrderIssued
		if err := proto.Unmarshal(r.Value, &ev); err != nil {
			slog.Error("ticket: undecodable OrderIssued skipped", "err", err)
			return nil
		}
		return s.issue(ctx, &ev)
	case string(proto.MessageName(&orderv1.OrderRefunded{})):
		var ev orderv1.OrderRefunded
		if err := proto.Unmarshal(r.Value, &ev); err != nil {
			slog.Error("ticket: undecodable OrderRefunded skipped", "err", err)
			return nil
		}
		return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `UPDATE tickets SET status = 'void', transfer_to_email = '', updated_at = now(), version = version + 1
				WHERE order_id = $1 AND status <> 'void' RETURNING id::text`, ev.GetOrderId())
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			for _, id := range ids {
				if err := changed(ctx, tx, id); err != nil {
					return err
				}
			}
			if len(ids) > 0 {
				slog.Info("ticket: voided after refund", "order", ev.GetOrderId(), "tickets", len(ids))
			}
			return nil
		})
	}
	return nil
}

// HandleCheckin consumes checkin.events: a checked-in ticket shows as used
// in the holder's app and can no longer be transferred. Idempotent.
func (s *Server) HandleCheckin(ctx context.Context, r *kgo.Record) error {
	if kafka.TypeOf(r) != string(proto.MessageName(&checkinv1.TicketCheckedIn{})) {
		return nil
	}
	var ev checkinv1.TicketCheckedIn
	if err := proto.Unmarshal(r.Value, &ev); err != nil {
		slog.Error("ticket: undecodable TicketCheckedIn skipped", "err", err)
		return nil
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `UPDATE tickets SET status = 'used', updated_at = now(), version = version + 1
			WHERE id = $1 AND status = 'valid' RETURNING id::text`, ev.GetTicketId()).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // already used, or void/transferring: the gate decided on its own copy
		}
		if err != nil {
			return err
		}
		return changed(ctx, tx, id)
	})
}

func (s *Server) issue(ctx context.Context, ev *orderv1.OrderIssued) error {
	for seq := int32(1); seq <= ev.GetQuantity(); seq++ {
		for attempt := 0; ; attempt++ {
			err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
				var id string
				err := tx.QueryRow(ctx, `INSERT INTO tickets (id, order_id, seq, event_id, tier_id, organization_id, event_title, tier_name,
				event_starts_at, event_ends_at, holder_user_id, holder_name, holder_email, status, code, tier_day)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'valid',$14,$15) ON CONFLICT (order_id, seq) DO NOTHING RETURNING id::text`,
					uuid.New(), ev.GetOrderId(), seq, ev.GetEventId(), ev.GetTierId(), ev.GetOrganizationId(), ev.GetEventTitle(), ev.GetTierName(),
					ev.GetEventStartsAt().AsTime(), ev.GetEventEndsAt().AsTime(), ev.GetUserId(), ev.GetBuyerName(),
					strings.ToLower(ev.GetBuyerEmail()), newCode(), ev.GetTierDay()).Scan(&id)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // already issued: a redelivered event
				}
				if err != nil {
					return err
				}
				return changed(ctx, tx, id)
			})
			if isUniqueViolation(err, "tickets_code_key") && attempt < 5 {
				continue // a code collision: draw again
			}
			if err != nil {
				return err
			}
			break
		}
	}
	slog.Info("ticket: issued", "order", ev.GetOrderId(), "tickets", ev.GetQuantity())
	return nil
}

func (s *Server) ListMyTickets(ctx context.Context, r *ticketv1.ListMyTicketsRequest) (*ticketv1.ListMyTicketsResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	// Upcoming first; past and void tickets after, newest first.
	limit, offset := paging.Parse(r.GetPageToken(), r.GetPageSize(), 200, 200)
	rows, err := s.DB.Query(ctx, `SELECT `+cols+` FROM tickets WHERE holder_user_id = $1
		ORDER BY (event_ends_at < now() OR status = 'void'), CASE WHEN event_ends_at >= now() THEN event_starts_at END,
		event_starts_at DESC, id LIMIT $2 OFFSET $3`, c.Sub, limit+1, offset)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*ticketv1.Ticket, error) { return scan(r) })
	if err != nil {
		return nil, err
	}
	next := paging.Next(offset, limit, len(list))
	if len(list) > limit {
		list = list[:limit]
	}
	return &ticketv1.ListMyTicketsResponse{Tickets: list, NextPageToken: next}, nil
}

// mine loads a ticket the caller holds (NotFound otherwise, so ids can't be probed).
func (s *Server) mine(ctx context.Context, q pgx.Tx, raw string) (*ticketv1.Ticket, string, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, "", err
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, "", status.Error(codes.InvalidArgument, "invalid ticket id")
	}
	var row pgx.Row
	if q != nil {
		row = q.QueryRow(ctx, `SELECT `+cols+` FROM tickets WHERE id = $1 FOR UPDATE`, id)
	} else {
		row = s.DB.QueryRow(ctx, `SELECT `+cols+` FROM tickets WHERE id = $1`, id)
	}
	t, err := scan(row)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && t.HolderUserId != c.Sub) {
		return nil, "", status.Error(codes.NotFound, "ticket not found")
	}
	return t, c.Email, err
}

func (s *Server) GetTicket(ctx context.Context, r *ticketv1.GetTicketRequest) (*ticketv1.GetTicketResponse, error) {
	t, _, err := s.mine(ctx, nil, r.GetId())
	if err != nil {
		return nil, err
	}
	out := &ticketv1.GetTicketResponse{Ticket: t, ServerTime: timestamppb.New(s.Now())}
	if t.Status == ticketv1.TicketStatus_TICKET_STATUS_VALID {
		out.QrKey = ticketqr.Key(s.QRKey, t.Id, t.Code)
	}
	return out, nil
}

func (s *Server) TransferTicket(ctx context.Context, r *ticketv1.TransferTicketRequest) (*ticketv1.TransferTicketResponse, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(r.GetRecipientEmail()))
	if err != nil || addr.Name != "" || len(addr.Address) > 254 {
		return nil, status.Error(codes.InvalidArgument, "enter the recipient's email address")
	}
	to := strings.ToLower(addr.Address)
	var out *ticketv1.Ticket
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		t, email, err := s.mine(ctx, tx, r.GetId())
		if err != nil {
			return err
		}
		switch {
		case t.Status != ticketv1.TicketStatus_TICKET_STATUS_VALID:
			return status.Error(codes.FailedPrecondition, "only a valid ticket can be transferred")
		case !time.Now().Before(t.EventStartsAt.AsTime()):
			return status.Error(codes.FailedPrecondition, "transfers close when the event starts")
		case to == strings.ToLower(email):
			return status.Error(codes.InvalidArgument, "this ticket is already yours")
		}
		if out, err = scan(tx.QueryRow(ctx, `UPDATE tickets SET status = 'transfer_pending', transfer_to_email = $2, updated_at = now(),
			version = version + 1 WHERE id = $1 RETURNING `+cols, t.Id, to)); err != nil {
			return err
		}
		return changed(ctx, tx, t.Id)
	})
	if err != nil {
		return nil, err
	}
	return &ticketv1.TransferTicketResponse{Ticket: out}, nil
}

func (s *Server) CancelTransfer(ctx context.Context, r *ticketv1.CancelTransferRequest) (*ticketv1.CancelTransferResponse, error) {
	var out *ticketv1.Ticket
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		t, _, err := s.mine(ctx, tx, r.GetId())
		if err != nil {
			return err
		}
		if t.Status != ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING {
			return status.Error(codes.FailedPrecondition, "no transfer is waiting on this ticket")
		}
		if out, err = scan(tx.QueryRow(ctx, `UPDATE tickets SET status = 'valid', transfer_to_email = '', updated_at = now(),
			version = version + 1 WHERE id = $1 RETURNING `+cols, t.Id)); err != nil {
			return err
		}
		return changed(ctx, tx, t.Id)
	})
	if err != nil {
		return nil, err
	}
	return &ticketv1.CancelTransferResponse{Ticket: out}, nil
}

// verifiedEmail is the caller's email only when the identity provider
// vouched for it: a transfer goes to whoever proves they own the address.
func verifiedEmail(ctx context.Context) (auth.Claims, string, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, "", err
	}
	if !c.EmailVerified || c.Email == "" {
		return c, "", status.Error(codes.FailedPrecondition, "sign in with a verified email to receive tickets")
	}
	return c, strings.ToLower(c.Email), nil
}

func (s *Server) ListIncomingTransfers(ctx context.Context, _ *ticketv1.ListIncomingTransfersRequest) (*ticketv1.ListIncomingTransfersResponse, error) {
	_, email, err := verifiedEmail(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT `+cols+` FROM tickets WHERE status = 'transfer_pending' AND transfer_to_email = $1
		ORDER BY event_starts_at LIMIT 100`, email)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*ticketv1.Ticket, error) {
		t, err := scan(r)
		if t != nil {
			t.Code = "" // the code is the current holder's until accepted
		}
		return t, err
	})
	return &ticketv1.ListIncomingTransfersResponse{Tickets: list}, err
}

func (s *Server) AcceptTransfer(ctx context.Context, r *ticketv1.AcceptTransferRequest) (*ticketv1.AcceptTransferResponse, error) {
	c, email, err := verifiedEmail(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(r.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid ticket id")
	}
	var out *ticketv1.Ticket
	for attempt := 0; ; attempt++ {
		err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
			var err error
			if out, err = scan(tx.QueryRow(ctx, `UPDATE tickets SET status = 'valid', transfer_to_email = '', holder_user_id = $3,
				holder_name = $4, holder_email = $2, code = $5, updated_at = now(), version = version + 1
				WHERE id = $1 AND status = 'transfer_pending' AND transfer_to_email = $2 AND event_starts_at > now()
				RETURNING `+cols, id, email, c.Sub, c.Name, newCode())); err != nil {
				return err
			}
			return changed(ctx, tx, out.Id)
		})
		if isUniqueViolation(err, "tickets_code_key") && attempt < 5 {
			continue
		}
		break
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "no transfer to you for this ticket (it may have been cancelled)")
	}
	if err != nil {
		return nil, err
	}
	slog.Info("ticket: transferred", "ticket", id)
	return &ticketv1.AcceptTransferResponse{Ticket: out}, nil
}
