package event

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// maxSaved keeps one account from bookmarking the whole catalogue.
const maxSaved = 200

func (s *Server) SaveEvent(ctx context.Context, r *eventv1.SaveEventRequest) (*eventv1.SaveEventResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(r.GetEventId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid event id")
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT status = 'published' FROM events WHERE id = $1`, id).Scan(&ok); err != nil || !ok {
			return status.Error(codes.NotFound, "event not found")
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM saved_events WHERE user_id = $1 AND event_id <> $2`, c.Sub, id).Scan(&n); err != nil {
			return err
		}
		if n >= maxSaved {
			return status.Errorf(codes.ResourceExhausted, "you can save at most %d events", maxSaved)
		}
		_, err := tx.Exec(ctx, `INSERT INTO saved_events (user_id, event_id, email, name) VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, event_id) DO UPDATE SET email = EXCLUDED.email, name = EXCLUDED.name`, c.Sub, id, c.Email, c.Name)
		return err
	})
	return &eventv1.SaveEventResponse{}, err
}

func (s *Server) UnsaveEvent(ctx context.Context, r *eventv1.UnsaveEventRequest) (*eventv1.UnsaveEventResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(r.GetEventId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid event id")
	}
	_, err = s.DB.Exec(ctx, `DELETE FROM saved_events WHERE user_id = $1 AND event_id = $2`, c.Sub, id)
	return &eventv1.UnsaveEventResponse{}, err
}

func (s *Server) ListSavedEvents(ctx context.Context, r *eventv1.ListSavedEventsRequest) (*eventv1.ListSavedEventsResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT e.id FROM saved_events v JOIN events e ON e.id = v.event_id
		WHERE v.user_id = $1 AND e.status = 'published' AND ($3 = '' OR e.id::text = $3)
		ORDER BY v.created_at DESC LIMIT $2`, c.Sub, maxSaved, r.GetEventId())
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	resp := &eventv1.ListSavedEventsResponse{}
	for _, id := range ids {
		e, err := s.load(ctx, id.String())
		if err != nil {
			return nil, err
		}
		e.Description, e.Rundown, e.Speakers = "", nil, nil
		resp.Events = append(resp.Events, e)
	}
	return resp, nil
}
