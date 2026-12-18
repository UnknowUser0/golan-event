// event-svc: events, ticket tiers, rundown, speakers and publishing.
//
//	event-svc                         serve
//	event-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	_ "time/tzdata" // event timezones are validated even on images without zoneinfo

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/event-svc/internal/event"
	"github.com/UnknowUser0/golan-event/services/event-svc/migrations"
)

const name, schema = "event-svc", "event_svc"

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
	orgAddr, userAddr, invAddr := env.Required("ORGANIZER_SVC_ADDR"), env.Required("USER_SVC_ADDR"), env.Required("INVENTORY_SVC_ADDR")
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
	// The publisher owns its topics (spec §8a). Retention -1: search-svc
	// rebuilds its index by replaying the topic from the start.
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: event.Topic, Partitions: 6, RetentionMs: "-1"}, audit.Topic); err != nil {
		return err
	}
	orgs, err := svc.Dial(orgAddr)
	if err != nil {
		return err
	}
	defer orgs.Close()
	users, err := svc.Dial(userAddr)
	if err != nil {
		return err
	}
	defer users.Close()
	inv, err := svc.Dial(invAddr)
	if err != nil {
		return err
	}
	defer inv.Close()
	s := svc.New(name)
	srv := &event.Server{DB: db, Orgs: orgv1.NewOrganizerServiceClient(orgs),
		Users: userv1.NewUserServiceClient(users), Inventory: inventoryv1.NewInventoryServiceClient(inv)}
	eventv1.RegisterEventServiceServer(s.GRPC, srv)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		srv.Reminders,
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name+"-autosave", []string{"order.events"}, srv.HandleOrder)
		})
}
