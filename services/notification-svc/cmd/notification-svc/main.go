// notification-svc: emails and push through Novu (spec §4, §8a). Kafka
// facts (order.events, ticket.events) become NATS jobs; the worker triggers
// Novu workflows whose definitions live in this repo.
//
//	notification-svc            serve
//	notification-svc fake-novu  local Novu stand-in (never in production)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/notification-svc/internal/notify"
)

const name = "notification-svc"

// JobStream holds jobs.notify.*; this service owns it (spec §8a).
const JobStream = "NOTIFY_JOBS"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	var env config.Env
	novuKey := env.Secret("NOVU_API_KEY")
	if len(args) == 1 && args[0] == "fake-novu" {
		if err := env.Err(); err != nil {
			return err
		}
		return fakeNovu(novuKey)
	} else if len(args) > 0 {
		return fmt.Errorf("usage: %s [fake-novu]", name)
	}
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	natsURL, natsUser, natsPass := env.Required("NATS_URL"), env.Required("NATS_USER"), env.Secret("NATS_PASSWORD")
	eventAddr := env.Required("EVENT_SVC_ADDR")
	novu := &notify.Novu{URL: strings.TrimSuffix(env.Required("NOVU_API_URL"), "/"), Key: novuKey, HTTP: &http.Client{Timeout: 15 * time.Second}}
	syncTo := env.Optional("NOVU_SYNC_TARGET_ENVIRONMENT_ID", "")
	origin := strings.TrimSuffix(env.Required("WEB_ORIGIN"), "/")
	integrations := providers(&env)
	if err := env.Err(); err != nil {
		return err
	}
	defer svc.SetupOTel(ctx)(context.Background())

	// Novu may still be starting: retry, then fail with the last error.
	var err error
	for wait, deadline := time.Second, time.Now().Add(3*time.Minute); ; wait = min(wait*2, 15*time.Second) {
		if err = novu.Provision(ctx, integrations, syncTo); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("provision novu: %w", err)
		}
		slog.Warn("novu not ready, retrying", "err", err, "in", wait)
		time.Sleep(wait)
	}

	events, err := svc.Dial(eventAddr)
	if err != nil {
		return err
	}
	defer events.Close()
	nc, js, err := jobs.Connect(natsURL, natsUser, natsPass, name)
	if err != nil {
		return err
	}
	defer nc.Close()
	if err := jobs.EnsureStream(ctx, js, JobStream, []string{"jobs.notify.>"}, 3*24*time.Hour); err != nil {
		return err
	}
	facts := &notify.Facts{
		Events:    eventv1.NewEventServiceClient(events),
		WebOrigin: origin,
		Now:       time.Now,
		Enqueue: func(ctx context.Context, id string, j *notificationv1.SendJob) error {
			return jobs.Publish(ctx, js, notify.SubjectSend, id, j)
		},
	}
	s := svc.New(name)
	notificationv1.RegisterNotificationServiceServer(s.GRPC, &notify.Devices{Novu: novu})
	return s.Run(ctx,
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name, []string{"order.events", "ticket.events", "event.events"}, facts.Handle)
		},
		func(ctx context.Context) error {
			return jobs.Run(ctx, js, JobStream, "notify-send", notify.SubjectSend, novu.Send)
		},
	)
}

// providers reads the delivery providers to provision. Each is optional:
// leave it unset to manage that provider in the Novu dashboard instead.
// Android tokens go to FCM and iOS tokens to APNs: the app's push plugin
// returns a raw APNs token on iOS (docs/adr/0012).
func providers(env *config.Env) []notify.Integration {
	var out []notify.Integration
	if host := env.Optional("SMTP_HOST", ""); host != "" {
		// A local relay (mailpit) takes no login; a real provider does.
		user, pass := env.Optional("SMTP_USER", ""), ""
		if user != "" {
			pass = env.Secret("SMTP_PASSWORD")
		}
		out = append(out, notify.Integration{Identifier: "golan-smtp", Name: "Golan SMTP", ProviderID: "nodemailer", Channel: "email",
			Credentials: map[string]any{
				"host": host, "port": fmt.Sprint(env.Int("SMTP_PORT", 587)), "secure": env.Optional("SMTP_SECURE", "false") == "true",
				"user": user, "password": pass,
				"from": env.Required("SMTP_FROM"), "senderName": env.Optional("SMTP_SENDER_NAME", "Golan Event"),
			}})
	}
	if sa := env.Optional("FCM_SERVICE_ACCOUNT", ""); sa != "" {
		if !json.Valid([]byte(sa)) {
			env.Invalid("FCM_SERVICE_ACCOUNT", "not the service account JSON")
		}
		out = append(out, notify.Integration{Identifier: "golan-fcm", Name: "Golan FCM", ProviderID: "fcm", Channel: "push",
			Credentials: map[string]any{"serviceAccount": sa}})
	}
	if key := env.Optional("APNS_KEY_ID", ""); key != "" {
		// Field names follow Novu's APNs provider form (Private Key, Key ID,
		// Team ID, Bundle ID, Production). TODO verifikasi against a real
		// Novu before the first iOS release (docs/adr/0012).
		out = append(out, notify.Integration{Identifier: "golan-apns", Name: "Golan APNs", ProviderID: "apns", Channel: "push",
			Credentials: map[string]any{
				"secretKey": strings.ReplaceAll(env.Secret("APNS_PRIVATE_KEY"), `\n`, "\n"), "apiKey": key, "projectName": env.Required("APNS_TEAM_ID"),
				"applicationId": env.Required("APNS_BUNDLE_ID"), "secure": env.Optional("APNS_PRODUCTION", "false") == "true",
			}})
	}
	return out
}

// fakeNovu serves notify.Fake for local runs and e2e tests.
func fakeNovu(key string) error {
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		return errors.New("fake-novu refuses to run with APP_ENV=production")
	}
	mux := http.NewServeMux()
	mux.Handle("/", &notify.Fake{Key: key})
	ok := func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }
	mux.HandleFunc("GET /healthz", ok)
	mux.HandleFunc("GET /readyz", ok)
	slog.Warn("fake Novu running: nothing is delivered", "addr", ":8080")
	return (&http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}
