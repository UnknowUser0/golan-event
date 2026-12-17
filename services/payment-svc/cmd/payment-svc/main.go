// payment-svc: Midtrans QRIS charges, verified webhooks, refunds and the
// daily reconciliation (spec §5).
//
//	payment-svc                         serve (gRPC + POST /webhooks/midtrans)
//	payment-svc migrate up|down|status  run migrations by hand
//	payment-svc fake-midtrans           local Midtrans simulator (never in production)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/payment-svc/internal/midtrans"
	"github.com/UnknowUser0/golan-event/services/payment-svc/internal/payment"
	"github.com/UnknowUser0/golan-event/services/payment-svc/migrations"
)

const name, schema = "payment-svc", "payment_svc"

// JobStream holds jobs.payment.*; the consumer owns it (spec §8a).
const JobStream = "PAYMENT_JOBS"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "fake-midtrans" {
		return fakeMidtrans()
	}
	var env config.Env
	dbURL := env.Secret("DATABASE_URL")
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	natsURL, natsUser, natsPass := env.Required("NATS_URL"), env.Required("NATS_USER"), env.Secret("NATS_PASSWORD")
	mt := &midtrans.Client{
		BaseURL:   env.Required("MIDTRANS_BASE_URL"),
		ServerKey: env.Secret("MIDTRANS_SERVER_KEY"),
		Acquirer:  env.Required("MIDTRANS_QRIS_ACQUIRER"),
		HTTP:      &http.Client{Timeout: 15 * time.Second},
	}
	if err := env.Err(); err != nil {
		return err
	}
	defer svc.SetupOTel(ctx)(context.Background())
	db, err := pg.Connect(ctx, dbURL, schema)
	if err != nil {
		return err
	}
	defer db.Close()
	if len(args) == 2 && args[0] == "migrate" {
		return pg.MigrateCommand(ctx, db, schema, migrations.FS, args[1])
	} else if len(args) > 0 {
		return fmt.Errorf("usage: %s [migrate up|down|status | fake-midtrans]", name)
	}
	if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
		return err
	}
	kcl, err := kafka.NewClient(kc)
	if err != nil {
		return err
	}
	defer kcl.Close()
	// Retention -1: ledger-svc can rebuild balances by replaying payments.
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: payment.Topic, Partitions: 6, RetentionMs: "-1"}); err != nil {
		return err
	}
	nc, js, err := jobs.Connect(natsURL, natsUser, natsPass, name)
	if err != nil {
		return err
	}
	defer nc.Close()
	if err := jobs.EnsureStream(ctx, js, JobStream, []string{"jobs.payment.>"}, 7*24*time.Hour); err != nil {
		return err
	}
	srv := &payment.Server{DB: db, MT: mt}
	s := svc.New(name)
	paymentv1.RegisterPaymentServiceServer(s.GRPC, srv)
	s.HTTP.HandleFunc("POST /webhooks/midtrans", srv.Webhook)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		func(ctx context.Context) error {
			return jobs.Run(ctx, js, JobStream, "payment-refund", payment.SubjectRefund, srv.Refund)
		},
		func(ctx context.Context) error {
			return jobs.Run(ctx, js, JobStream, "payment-cancel", payment.SubjectCancel, srv.Cancel)
		},
		srv.Daily,
	)
}

// fakeMidtrans serves the simulator for local runs and e2e tests:
// MIDTRANS_SERVER_KEY must match payment-svc's, MIDTRANS_WEBHOOK_URL is
// where it posts notifications.
func fakeMidtrans() error {
	if os.Getenv("APP_ENV") == "production" {
		return errors.New("fake-midtrans refuses to run with APP_ENV=production")
	}
	var env config.Env
	f := &midtrans.Fake{ServerKey: env.Secret("MIDTRANS_SERVER_KEY"), WebhookURL: env.Required("MIDTRANS_WEBHOOK_URL")}
	addr := env.Optional("HTTP_ADDR", ":8080") // same port the healthcheck subcommand probes
	if err := env.Err(); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/", f)
	ok := func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }
	mux.HandleFunc("GET /healthz", ok)
	mux.HandleFunc("GET /readyz", ok)
	slog.Warn("fake Midtrans running: no real money moves", "addr", addr)
	return (&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}
