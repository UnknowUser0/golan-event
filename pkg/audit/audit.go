// Package audit records admin and finance actions as facts on Kafka
// (spec §3: audit is a Kafka use). Each service writes the record through
// its own outbox, in the same transaction as the action, so an action is
// never left unaudited; user-svc keeps the trail the admin page reads.
package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditv1 "github.com/UnknowUser0/golan-event/gen/go/golan/audit/v1"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
)

// Topic is ensured by every service that writes to it (EnsureTopics is
// idempotent). Kept forever: it is the record.
var Topic = kafka.Topic{Name: "audit.events", Partitions: 3, RetentionMs: "-1"}

// System is the actor for scheduled jobs.
const System = "system"

// Record stages one audit fact in tx. detail must not hold secrets or full
// account numbers.
func Record(ctx context.Context, tx pgx.Tx, service, actor, action, targetType, targetID string, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	b, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	return outbox.Add(ctx, tx, Topic.Name, targetID, &auditv1.AuditRecorded{
		Id: uuid.NewString(), Service: service, ActorId: actor, Action: action,
		TargetType: targetType, TargetId: targetID, DetailJson: string(b), At: timestamppb.New(time.Now()),
	})
}
