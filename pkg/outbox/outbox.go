// Package outbox implements the transactional outbox (spec §4): a service
// writes its domain event into its own `outbox` table in the same DB
// transaction as the state change, and a relay publishes it to Kafka.
// Either both the change and the event happen, or neither does.
//
// Each service's first migration creates the table:
//
//	CREATE TABLE outbox (
//	  id         bigserial PRIMARY KEY,
//	  topic      text NOT NULL,
//	  key        text NOT NULL,
//	  type       text NOT NULL,
//	  payload    bytea NOT NULL,
//	  created_at timestamptz NOT NULL DEFAULT now()
//	);
package outbox

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"
)

// TypeHeader carries the protobuf message name so consumers of a topic with
// several event types know what to decode.
const TypeHeader = "type"

// Add stages msg for publishing inside tx. key picks the partition, so all
// events of one aggregate (an order, an event) stay in order on Kafka.
func Add(ctx context.Context, tx pgx.Tx, topic, key string, msg proto.Message) error {
	b, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox (topic, key, type, payload) VALUES ($1, $2, $3, $4)`,
		topic, key, string(proto.MessageName(msg)), b)
	return err
}

// Relay publishes staged events until ctx ends. Delivery is at-least-once:
// a crash after Kafka acks but before the DELETE commits re-sends the batch,
// which is why every consumer is idempotent.
//
// ponytail: polling every 100ms with SKIP LOCKED — two replicas can publish
// one aggregate's events out of order; consumers tolerate that today. Switch
// to LISTEN/NOTIFY or a single leader relay if strict ordering is needed.
func Relay(ctx context.Context, pool *pgxpool.Pool, cl *kgo.Client) error {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		n, err := relayBatch(ctx, pool, cl)
		if err != nil && ctx.Err() == nil {
			slog.Warn("outbox relay", "err", err)
		}
		if n > 0 {
			continue // drain backlog without waiting
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

func relayBatch(ctx context.Context, pool *pgxpool.Pool, cl *kgo.Client) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id, topic, key, type, payload FROM outbox ORDER BY id LIMIT 500 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	var ids []int64
	var recs []*kgo.Record
	for rows.Next() {
		var id int64
		var topic, key, typ string
		var payload []byte
		if err := rows.Scan(&id, &topic, &key, &typ, &payload); err != nil {
			return 0, err
		}
		ids = append(ids, id)
		recs = append(recs, &kgo.Record{Topic: topic, Key: []byte(key), Value: payload,
			Headers: []kgo.RecordHeader{{Key: TypeHeader, Value: []byte(typ)}}})
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(recs) == 0 {
		return 0, nil
	}
	if err := cl.ProduceSync(ctx, recs...).FirstErr(); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM outbox WHERE id = ANY($1)`, ids); err != nil {
		return 0, err
	}
	return len(recs), tx.Commit(ctx)
}

// Once records that message id was handled, inside the same transaction as
// the handling, and reports false when it was already handled. Consumers use
// it to stay idempotent under Kafka's at-least-once delivery (spec §4). The
// service's migration creates:
//
//	CREATE TABLE inbox (id text PRIMARY KEY, handled_at timestamptz NOT NULL DEFAULT now());
func Once(ctx context.Context, tx pgx.Tx, id string) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO inbox (id) VALUES ($1) ON CONFLICT DO NOTHING`, id)
	return tag.RowsAffected() == 1, err
}
