// Package jobs runs "please do this" work on NATS JetStream (spec §4: Kafka
// carries facts, NATS carries jobs; a message type never goes to both).
//
// Each stream is a work queue: a job is delivered to one worker and removed
// once acked. The consuming service creates its stream (spec §8a).
package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/proto"
)

// Connect opens a JetStream context. Reconnects forever: a NATS restart must
// not take the service down with it.
func Connect(url, user, pass, name string) (*nats.Conn, jetstream.JetStream, error) {
	nc, err := nats.Connect(url, nats.UserInfo(user, pass), nats.Name(name),
		nats.MaxReconnects(-1), nats.RetryOnFailedConnect(true))
	if err != nil {
		return nil, nil, err
	}
	js, err := jetstream.New(nc)
	return nc, js, err
}

// EnsureStream creates or updates a work-queue stream. Jobs older than
// maxAge are dropped (a job nobody ran for that long is a bug to look at,
// not work to do later).
func EnsureStream(ctx context.Context, js jetstream.JetStream, name string, subjects []string, maxAge time.Duration) error {
	_, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name: name, Subjects: subjects, Retention: jetstream.WorkQueuePolicy,
		Storage: jetstream.FileStorage, MaxAge: maxAge, Duplicates: 10 * time.Minute,
	})
	return err
}

// Publish enqueues msg. id deduplicates within the stream's 10-minute window,
// so a retried publish of the same job doesn't run it twice.
func Publish(ctx context.Context, js jetstream.JetStream, subject, id string, msg proto.Message) error {
	b, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = js.Publish(ctx, subject, b, jetstream.WithMsgID(id))
	return err
}

// Permanent marks an error that retrying cannot fix: the job is dropped.
var Permanent = errors.New("permanent")

// Run feeds jobs to handle until ctx ends. A handler error retries the job
// with backoff (up to 6 deliveries, then JetStream gives up on it); wrap with Permanent to drop it. Handlers
// must be idempotent: a crash after the work but before the ack redelivers.
func Run[T any, PT interface {
	*T
	proto.Message
}](ctx context.Context, js jetstream.JetStream, stream, durable, subject string, handle func(context.Context, PT) error) error {
	backoff := []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute}
	cons, err := js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{
		Durable: durable, FilterSubject: subject, AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: time.Minute, MaxDeliver: len(backoff) + 1, BackOff: backoff,
	})
	if err != nil {
		return err
	}
	it, err := cons.Messages()
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); it.Stop() }()
	for {
		m, err := it.Next()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, jetstream.ErrMsgIteratorClosed) {
				return err
			}
			slog.Warn("jobs: next", "stream", stream, "err", err)
			continue
		}
		var job PT = new(T)
		if err := proto.Unmarshal(m.Data(), job); err != nil {
			slog.Error("jobs: undecodable job dropped", "subject", m.Subject(), "err", err)
			m.Term()
			continue
		}
		if err := handle(ctx, job); err != nil {
			if errors.Is(err, Permanent) {
				slog.Error("jobs: dropped", "subject", m.Subject(), "err", err)
				m.Term()
				continue
			}
			delay := backoff[len(backoff)-1]
			if md, mdErr := m.Metadata(); mdErr == nil && int(md.NumDelivered) <= len(backoff) {
				delay = backoff[md.NumDelivered-1]
			}
			slog.Warn("jobs: retry", "subject", m.Subject(), "err", err, "in", delay)
			m.NakWithDelay(delay) // plain Nak would redeliver at once and hammer a sick dependency
			continue
		}
		m.Ack()
	}
}
