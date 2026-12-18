package event

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"

	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
)

// HandleOrder saves an event for whoever just bought a ticket to it, so the
// reminder flow (which reads saved events) covers every ticket holder.
// A person's own choice wins: an existing row is left alone, and the cap
// that applies to manual saves applies here too.
func (s *Server) HandleOrder(ctx context.Context, r *kgo.Record) error {
	if kafka.TypeOf(r) != string(proto.MessageName(&orderv1.OrderIssued{})) {
		return nil
	}
	var ev orderv1.OrderIssued
	if proto.Unmarshal(r.Value, &ev) != nil || ev.GetUserId() == "" || ev.GetEventId() == "" {
		return nil
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO saved_events (user_id, event_id, email, name)
		SELECT $1, $2, $3, $4 WHERE (SELECT count(*) FROM saved_events WHERE user_id = $1) < $5
		ON CONFLICT (user_id, event_id) DO NOTHING`, ev.GetUserId(), ev.GetEventId(), ev.GetBuyerEmail(), ev.GetBuyerName(), maxSaved)
	return err
}
