// order-svc: the checkout saga, promos and per-account limits.
//
//	order-svc                         serve
//	order-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/admission"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/order-svc/internal/order"
	"github.com/UnknowUser0/golan-event/services/order-svc/migrations"
)

const name, schema = order.Name, "order_svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	var env config.Env
	dbURL := env.Secret("DATABASE_URL")
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	natsURL, natsUser, natsPass := env.Required("NATS_URL"), env.Required("NATS_USER"), env.Secret("NATS_PASSWORD")
	addrs := map[string]string{}
	for _, k := range []string{"EVENT_SVC_ADDR", "ORGANIZER_SVC_ADDR", "INVENTORY_SVC_ADDR", "PAYMENT_SVC_ADDR", "USER_SVC_ADDR"} {
		addrs[k] = env.Required(k)
	}
	ttl := env.Optional("ORDER_PAYMENT_TTL", "10m")
	admKey := env.Secret("ADMISSION_TOKEN_KEY")
	rtKey, rtURL, rtAPIKey := env.Secret("CENTRIFUGO_TOKEN_HMAC_SECRET"), env.Required("CENTRIFUGO_URL"), env.Secret("CENTRIFUGO_API_KEY")
	if err := env.Err(); err != nil {
		return err
	}
	payTTL, err := time.ParseDuration(ttl)
	if err != nil || payTTL < 2*time.Minute || payTTL > time.Hour {
		return fmt.Errorf("ORDER_PAYMENT_TTL must be 2m-1h, got %q", ttl)
	}
	if len(admKey) < admission.MinKeyLen {
		return fmt.Errorf("ADMISSION_TOKEN_KEY must be at least %d characters", admission.MinKeyLen)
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
		return fmt.Errorf("usage: %s [migrate up|down|status]", name)
	}
	if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
		return err
	}
	kcl, err := kafka.NewClient(kc)
	if err != nil {
		return err
	}
	defer kcl.Close()
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: order.Topic, Partitions: 6, RetentionMs: "-1"}, audit.Topic); err != nil {
		return err
	}
	nc, js, err := jobs.Connect(natsURL, natsUser, natsPass, name)
	if err != nil {
		return err
	}
	defer nc.Close()
	conns := map[string]*grpc.ClientConn{}
	for k, a := range addrs {
		cc, err := svc.Dial(a)
		if err != nil {
			return err
		}
		defer cc.Close()
		conns[k] = cc
	}
	srv := &order.Server{
		DB:        db,
		Events:    eventv1.NewEventServiceClient(conns["EVENT_SVC_ADDR"]),
		Orgs:      orgv1.NewOrganizerServiceClient(conns["ORGANIZER_SVC_ADDR"]),
		Inventory: inventoryv1.NewInventoryServiceClient(conns["INVENTORY_SVC_ADDR"]),
		Payments:  paymentv1.NewPaymentServiceClient(conns["PAYMENT_SVC_ADDR"]),
		Enqueue: func(ctx context.Context, subject, id string, msg proto.Message) error {
			return jobs.Publish(ctx, js, subject, id, msg)
		},
		Users: userv1.NewUserServiceClient(conns["USER_SVC_ADDR"]),
		TTL:   payTTL, AdmissionKey: []byte(admKey),
		RealtimeKey: []byte(rtKey),
		Publish:     (&realtime.Centrifugo{URL: rtURL, APIKey: rtAPIKey, Client: &http.Client{Timeout: 2 * time.Second}}).Publish,
	}
	s := svc.New(name)
	orderv1.RegisterOrderServiceServer(s.GRPC, srv)
	// Fail at start rather than take orders without a fee.
	if err := srv.LoadFee(ctx); err != nil {
		return fmt.Errorf("load platform fee: %w", err)
	}
	return s.Run(ctx,
		srv.FeeLoop,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name, []string{"payment.events"}, srv.HandlePayment)
		},
		srv.Sweep,
	)
}
