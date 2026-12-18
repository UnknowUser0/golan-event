package event

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

const Name = "event-svc"

func (s *Server) superAdmin(ctx context.Context) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	r, err := s.Users.HasPermission(ctx, &userv1.HasPermissionRequest{UserId: c.Sub, Permission: "moderation.manage"})
	if err != nil {
		return c, err
	}
	if !r.Allowed {
		return c, status.Error(codes.PermissionDenied, "you do not have permission: moderation.manage")
	}
	return c, nil
}

// ModerateEvent hides a published event (off sale, out of search and
// lists, its money frozen in payout-svc) or restores it. Only a published
// event can be hidden and only a hidden one restored, so moderation never
// publishes a draft or revives a cancelled event.
func (s *Server) ModerateEvent(ctx context.Context, r *eventv1.ModerateEventRequest) (*eventv1.ModerateEventResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(r.GetId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid event id")
	}
	reason := strings.TrimSpace(r.GetReason())
	from, to, action := "hidden", "published", "event.restored"
	if r.GetHide() {
		if reason == "" || len(reason) > 500 {
			return nil, status.Error(codes.InvalidArgument, "a reason (up to 500 characters) is required to hide an event")
		}
		from, to, action = "published", "hidden", "event.hidden"
	} else {
		reason = ""
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var org string
		err := tx.QueryRow(ctx, `UPDATE events SET status = $3, moderation_reason = $4, updated_at = now()
			WHERE id = $1 AND status = $2 RETURNING organization_id::text`, r.GetId(), from, to, reason).Scan(&org)
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Errorf(codes.FailedPrecondition, "only a %s event can be %s", from, map[bool]string{true: "hidden", false: "restored"}[r.GetHide()])
		}
		if err != nil {
			return err
		}
		if err := s.changed(ctx, tx, r.GetId(), org, to); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, action, "event", r.GetId(), map[string]any{"organization_id": org, "reason": reason})
	})
	if err != nil {
		return nil, err
	}
	e, err := s.load(ctx, r.GetId())
	return &eventv1.ModerateEventResponse{Event: e}, err
}

func (s *Server) ListHiddenEvents(ctx context.Context, r *eventv1.ListHiddenEventsRequest) (*eventv1.ListHiddenEventsResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	size := r.GetPageSize()
	if size <= 0 || size > 100 {
		size = 50
	}
	// ponytail: newest 100 at most, no paging — hidden events are few; add a keyset token if moderation grows.
	rows, err := s.DB.Query(ctx, `SELECT id::text FROM events WHERE status = 'hidden' ORDER BY updated_at DESC LIMIT $1`, size)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	resp := &eventv1.ListHiddenEventsResponse{}
	for _, id := range ids {
		e, err := s.load(ctx, id)
		if err != nil {
			return nil, err
		}
		resp.Events = append(resp.Events, e)
	}
	return resp, nil
}
