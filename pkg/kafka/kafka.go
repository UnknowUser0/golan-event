// Package kafka builds Kafka clients from .env and ensures topics exist.
package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

// Config is read from KAFKA_BROKERS / KAFKA_SASL_USERNAME / KAFKA_SASL_PASSWORD.
type Config struct {
	Brokers  string
	Username string
	Password string
}

// NewClient returns a client; extra options add consumer-group settings.
// SASL/SCRAM-SHA-512 is enabled only when a username is set (managed
// clusters); the local container is plaintext.
func NewClient(c Config, opts ...kgo.Opt) (*kgo.Client, error) {
	o := []kgo.Opt{
		kgo.SeedBrokers(strings.Split(c.Brokers, ",")...),
		kgo.RequiredAcks(kgo.AllISRAcks()), // an acked event must survive a broker loss
		kgo.ProducerBatchCompression(kgo.ZstdCompression()),
	}
	if c.Username != "" {
		o = append(o, kgo.SASL(scram.Auth{User: c.Username, Pass: c.Password}.AsSha512Mechanism()))
	}
	return kgo.NewClient(append(o, opts...)...)
}

// Topic is a topic this service publishes, with its sizing.
type Topic struct {
	Name       string
	Partitions int32
	// RetentionMs = -1 keeps events forever (needed to replay into search).
	RetentionMs string
}

// EnsureTopics creates missing topics and leaves existing ones untouched
// (spec §8a "ensure"). Replication is 1 locally and should be 3 in
// production; the broker default decides (-1).
func EnsureTopics(ctx context.Context, cl *kgo.Client, topics ...Topic) error {
	adm := kadm.NewClient(cl)
	for _, t := range topics {
		cfg := map[string]*string{"retention.ms": &t.RetentionMs}
		resp, err := adm.CreateTopic(ctx, t.Partitions, -1, cfg, t.Name)
		if err == nil {
			err = resp.Err
		}
		if err != nil && !errors.Is(err, kerr.TopicAlreadyExists) {
			return fmt.Errorf("ensure topic %s: %w", t.Name, err)
		}
	}
	return nil
}

// TypeOf returns the protobuf message name the outbox stored in the record.
func TypeOf(r *kgo.Record) string {
	for _, h := range r.Headers {
		if h.Key == "type" {
			return string(h.Value)
		}
	}
	return ""
}

// Consume hands every record of topics to handle, in order per partition,
// and commits only after handle succeeds. A failing record is retried with
// backoff and never skipped: these are money and ticket facts, so a stuck
// partition (visible in the log and lag metrics) beats a lost event.
// Handlers must be idempotent (outbox.Once): a crash before the commit
// redelivers.
//
// ponytail: one record at a time per consumer — fine for thousands of
// orders a minute. Process partitions concurrently if lag grows.
func Consume(ctx context.Context, c Config, group string, topics []string, handle func(context.Context, *kgo.Record) error) error {
	cl, err := NewClient(c, kgo.ConsumerGroup(group), kgo.ConsumeTopics(topics...),
		kgo.DisableAutoCommit(), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	if err != nil {
		return err
	}
	defer cl.Close()
	for {
		fs := cl.PollFetches(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fs.EachError(func(t string, p int32, err error) {
			slog.Warn("kafka fetch", "topic", t, "partition", p, "err", err)
		})
		var done []*kgo.Record
		fs.EachRecord(func(r *kgo.Record) {
			if ctx.Err() != nil {
				return
			}
			for delay := 200 * time.Millisecond; ; delay = min(delay*2, 30*time.Second) {
				err := handle(ctx, r)
				if err == nil {
					done = append(done, r)
					return
				}
				slog.Error("kafka handle (will retry)", "topic", r.Topic, "offset", r.Offset, "type", TypeOf(r), "err", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
			}
		})
		if len(done) > 0 {
			if err := cl.CommitRecords(context.WithoutCancel(ctx), done...); err != nil {
				slog.Warn("kafka commit", "err", err)
			}
		}
	}
}
