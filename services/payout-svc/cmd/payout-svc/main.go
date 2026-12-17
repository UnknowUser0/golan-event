// payout-svc: payout policies, organizer withdrawals and monthly payout
// batches sent through Midtrans Payouts (Iris) with maker/approver (spec §6).
//
//	payout-svc                         serve (gRPC + POST /webhooks/midtrans-payouts)
//	payout-svc migrate up|down|status  run migrations by hand
//	payout-svc fake-iris               local Iris simulator (never in production)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/payout-svc/internal/iris"
	"github.com/UnknowUser0/golan-event/services/payout-svc/internal/payout"
	"github.com/UnknowUser0/golan-event/services/payout-svc/migrations"
)

const name, schema = payout.Name, "payout_svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "fake-iris" {
		return fakeIris()
	}
	var env config.Env
	dbURL := env.Secret("DATABASE_URL")
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	addrs := map[string]string{}
	for _, k := range []string{"ORGANIZER_SVC_ADDR", "USER_SVC_ADDR", "LEDGER_SVC_ADDR", "EVENT_SVC_ADDR"} {
		addrs[k] = env.Required(k)
	}
	// Two Iris users: the creator only proposes payouts, the approver
	// only approves them, so one leaked key cannot move money alone.
	ic := &iris.Client{
		BaseURL:     env.Required("MIDTRANS_PAYOUT_BASE_URL"),
		CreatorKey:  env.Secret("MIDTRANS_PAYOUT_CREATOR_KEY"),
		ApproverKey: env.Secret("MIDTRANS_PAYOUT_APPROVER_KEY"),
		HTTP:        &http.Client{Timeout: 20 * time.Second},
	}
	notifyKey := env.Secret("MIDTRANS_PAYOUT_NOTIFICATION_KEY")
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
		return fmt.Errorf("usage: %s [migrate up|down|status | fake-iris]", name)
	}
	if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
		return err
	}
	kcl, err := kafka.NewClient(kc)
	if err != nil {
		return err
	}
	defer kcl.Close()
	// Retention -1: ledger-svc rebuilds balances by replaying releases and payouts.
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: payout.Topic, Partitions: 6, RetentionMs: "-1"}, audit.Topic); err != nil {
		return err
	}
	conns := map[string]*grpc.ClientConn{}
	for k, a := range addrs {
		cc, err := svc.Dial(a)
		if err != nil {
			return err
		}
		defer cc.Close()
		conns[k] = cc
	}
	srv := &payout.Server{
		DB:        db,
		Orgs:      orgv1.NewOrganizerServiceClient(conns["ORGANIZER_SVC_ADDR"]),
		Users:     userv1.NewUserServiceClient(conns["USER_SVC_ADDR"]),
		Ledger:    ledgerv1.NewLedgerServiceClient(conns["LEDGER_SVC_ADDR"]),
		Events:    eventv1.NewEventServiceClient(conns["EVENT_SVC_ADDR"]),
		Iris:      ic,
		NotifyKey: notifyKey,
	}
	s := svc.New(name)
	payoutv1.RegisterPayoutServiceServer(s.GRPC, srv)
	s.HTTP.HandleFunc("POST /webhooks/midtrans-payouts", srv.Webhook)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name, []string{"order.events", "event.events"}, srv.Handle)
		},
		srv.Scheduler,
	)
}

// fakeIris serves the simulator for local runs and e2e tests. Its keys must
// match payout-svc's; MIDTRANS_PAYOUT_NOTIFICATION_URL is where it posts.
func fakeIris() error {
	if os.Getenv("APP_ENV") == "production" {
		return errors.New("fake-iris refuses to run with APP_ENV=production")
	}
	var env config.Env
	f := &iris.Fake{
		CreatorKey:  env.Secret("MIDTRANS_PAYOUT_CREATOR_KEY"),
		ApproverKey: env.Secret("MIDTRANS_PAYOUT_APPROVER_KEY"),
		NotifyKey:   env.Secret("MIDTRANS_PAYOUT_NOTIFICATION_KEY"),
		NotifyURL:   env.Required("MIDTRANS_PAYOUT_NOTIFICATION_URL"),
	}
	addr := env.Optional("HTTP_ADDR", ":8080")
	if err := env.Err(); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/", f)
	ok := func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }
	mux.HandleFunc("GET /healthz", ok)
	mux.HandleFunc("GET /readyz", ok)
	slog.Warn("fake Iris running: no real money moves", "addr", addr)
	return (&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}
