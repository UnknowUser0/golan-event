// queue-svc: the war-ticket waiting room. State is in Redis only, so there
// is no database and no migrate command.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	queuev1 "github.com/UnknowUser0/golan-event/gen/go/golan/queue/v1"
	"github.com/UnknowUser0/golan-event/pkg/admission"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/rdb"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/queue-svc/internal/queue"
)

const name = "queue-svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background()); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	var env config.Env
	redisURL := env.Required("REDIS_URL")
	redisPW := env.Secret("REDIS_PASSWORD")
	eventAddr := env.Required("EVENT_SVC_ADDR")
	admissionKey := env.Secret("ADMISSION_TOKEN_KEY")
	rtKey := env.Secret("CENTRIFUGO_TOKEN_HMAC_SECRET")
	rtURL := env.Required("CENTRIFUGO_URL")
	rtAPIKey := env.Secret("CENTRIFUGO_API_KEY")
	turnstile := env.Secret("TURNSTILE_SECRET_KEY")
	rate := env.Int("QUEUE_ADMIT_PER_SECOND", 200)
	ttl := env.Duration("QUEUE_ADMISSION_TTL", 5*time.Minute)
	before := env.Duration("QUEUE_OPENS_BEFORE", 30*time.Minute)
	if err := env.Err(); err != nil {
		return err
	}
	if len(admissionKey) < admission.MinKeyLen || len(rtKey) < 32 {
		return errors.New("ADMISSION_TOKEN_KEY and CENTRIFUGO_TOKEN_HMAC_SECRET must be at least 32 bytes")
	}
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") &&
		(turnstile == queue.TurnstileTestPass || turnstile == queue.TurnstileTestFail) {
		return errors.New("TURNSTILE_SECRET_KEY is Cloudflare's test key; set the real secret in production")
	}
	if rate < 1 || ttl < time.Minute {
		return errors.New("QUEUE_ADMIT_PER_SECOND must be ≥1 and QUEUE_ADMISSION_TTL ≥1m")
	}
	defer svc.SetupOTel(ctx)(context.Background())
	rc, err := rdb.Connect(redisURL, redisPW)
	if err != nil {
		return err
	}
	defer rc.Close()
	if err := rdb.Ping(ctx, rc); err != nil {
		slog.Warn("redis unreachable at start; joins fail until it returns", "err", err)
	}
	events, err := svc.Dial(eventAddr)
	if err != nil {
		return err
	}
	defer events.Close()
	hc := &http.Client{Timeout: 3 * time.Second}
	cf := &realtime.Centrifugo{URL: rtURL, APIKey: rtAPIKey, Client: hc}
	ts := &queue.Turnstile{Secret: turnstile, Client: hc}
	srv := &queue.Server{Redis: rc, Events: eventv1.NewEventServiceClient(events),
		AdmissionKey: []byte(admissionKey), RealtimeKey: []byte(rtKey),
		Publish: cf.Publish, Human: ts.Verify,
		AdmitPerSecond: rate, AdmissionTTL: ttl, OpensBefore: before}
	s := svc.New(name)
	queuev1.RegisterQueueServiceServer(s.GRPC, srv)
	return s.Run(ctx, srv.Run)
}
