// Package kafka builds Kafka clients from .env and ensures topics exist.
package kafka

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
