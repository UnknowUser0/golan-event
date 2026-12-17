// search-svc: discovery search (Meilisearch) and "similar"/"for you"
// (Qdrant), indexed from event.events. No database of its own.
//
//	search-svc                  serve
//	search-svc fake-embeddings  local embedding stand-in (never in production)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	searchv1 "github.com/UnknowUser0/golan-event/gen/go/golan/search/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/search-svc/internal/search"
)

const name = "search-svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	var env config.Env
	embedKey := env.Secret("EMBEDDING_API_KEY")
	dims := env.Int("EMBEDDING_DIMENSIONS", 384)
	if len(args) == 1 && args[0] == "fake-embeddings" {
		if err := env.Err(); err != nil {
			return err
		}
		if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
			return errors.New("fake-embeddings refuses to run with APP_ENV=production")
		}
		slog.Info("fake embeddings listening", "addr", ":8080", "dims", dims)
		hs := &http.Server{Addr: ":8080", Handler: search.FakeEmbedder(embedKey, dims), ReadHeaderTimeout: 5 * time.Second}
		return hs.ListenAndServe()
	} else if len(args) > 0 {
		return fmt.Errorf("usage: %s [fake-embeddings]", name)
	}
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	eventAddr := env.Required("EVENT_SVC_ADDR")
	srv := &search.Server{
		Meili:      search.Meili(env.Required("MEILI_URL"), env.Secret("MEILI_API_KEY")),
		Qdrant:     search.Qdrant(env.Required("QDRANT_URL"), env.Secret("QDRANT_API_KEY")),
		Embed:      search.Embed(strings.TrimSuffix(env.Required("EMBEDDING_URL"), "/"), embedKey),
		Model:      env.Required("EMBEDDING_MODEL"),
		Dims:       dims,
		Index:      "events",
		Collection: "events",
		HTTP:       &http.Client{Timeout: 10 * time.Second},
		Now:        time.Now,
	}
	if err := env.Err(); err != nil {
		return err
	}
	if dims < 8 || dims > 4096 {
		return errors.New("EMBEDDING_DIMENSIONS must be between 8 and 4096")
	}
	defer svc.SetupOTel(ctx)(context.Background())
	events, err := svc.Dial(eventAddr)
	if err != nil {
		return err
	}
	defer events.Close()
	srv.Events = eventv1.NewEventServiceClient(events)

	// Meilisearch and Qdrant may still be starting: retry, then fail with
	// the last error instead of crash-looping silently.
	var empty bool
	for wait, deadline := time.Second, time.Now().Add(2*time.Minute); ; wait = min(wait*2, 10*time.Second) {
		if err = srv.Ensure(ctx); err == nil {
			if empty, err = srv.Empty(ctx); err == nil {
				break
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("search stores not ready: %w", err)
		}
		slog.Warn("search stores not ready, retrying", "err", err, "in", wait)
		time.Sleep(wait)
	}
	if empty {
		// New install or lost volume: forget our Kafka offsets so the
		// consumer replays event.events (kept forever) from the start.
		if err := resetOffsets(ctx, kc); err != nil {
			return err
		}
	}

	s := svc.New(name)
	searchv1.RegisterSearchServiceServer(s.GRPC, srv)
	return s.Run(ctx, func(ctx context.Context) error {
		return kafka.Consume(ctx, kc, name, []string{"event.events"}, srv.HandleEvent)
	})
}

func resetOffsets(ctx context.Context, kc kafka.Config) error {
	cl, err := kafka.NewClient(kc)
	if err != nil {
		return err
	}
	defer cl.Close()
	res, err := kadm.NewClient(cl).DeleteGroups(ctx, name)
	if err == nil {
		err = res[name].Err
	}
	switch {
	case err == nil:
		slog.Info("search index empty: replaying event.events from the start")
	case errors.Is(err, kerr.GroupIDNotFound):
		// never consumed: starts at the beginning anyway
	case errors.Is(err, kerr.NonEmptyGroup):
		// another replica is already consuming; the index fills either way
		slog.Warn("search index is empty but another replica holds the consumer group; restart all search-svc replicas together to rebuild it")
	default:
		return fmt.Errorf("reset search consumer offsets: %w", err)
	}
	return nil
}
