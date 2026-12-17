// ticket-svc: tickets from issued orders, voids on refund, official
// transfer, rotating QR keys, "used" after check-in.
//
//	ticket-svc                         serve
//	ticket-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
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
	qrKey := env.Secret("TICKET_QR_KEY")
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	if err := env.Err(); err != nil {
		return err
	}
	if len(qrKey) < ticketqr.MinKeyLen {
		return fmt.Errorf("TICKET_QR_KEY must be at least %d characters", ticketqr.MinKeyLen)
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
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: ticket.Topic, Partitions: 6, RetentionMs: "-1"}); err != nil {
		return err
	}
	srv := &ticket.Server{DB: db, QRKey: []byte(qrKey), Now: time.Now}
	s := svc.New(name)
	ticketv1.RegisterTicketServiceServer(s.GRPC, srv)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name, []string{"order.events", "checkin.events"}, func(ctx context.Context, r *kgo.Record) error {
				if r.Topic == "checkin.events" {
					return srv.HandleCheckin(ctx, r)
				}
				return srv.HandleOrder(ctx, r)
			})
		})
}
