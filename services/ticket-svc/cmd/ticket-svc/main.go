// ticket-svc: tickets from issued orders, voids on refund, official transfer.
//
//	ticket-svc                         serve
//	ticket-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/ticket-svc/internal/ticket"
	"github.com/UnknowUser0/golan-event/services/ticket-svc/migrations"
)

const name, schema = "ticket-svc", "ticket_svc"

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
	srv := &ticket.Server{DB: db}
	s := svc.New(name)
	ticketv1.RegisterTicketServiceServer(s.GRPC, srv)
	return s.Run(ctx, func(ctx context.Context) error {
		return kafka.Consume(ctx, kc, name, []string{"order.events"}, srv.HandleOrder)
	})
}
