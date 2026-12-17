// checkin-svc: the gate. Atomic scans of the rotating ticket QR, an offline
// manifest and upload for scanners, and the live check-in dashboard.
//
//	checkin-svc                         serve
//	checkin-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
	"github.com/UnknowUser0/golan-event/services/checkin-svc/internal/checkin"
	"github.com/UnknowUser0/golan-event/services/checkin-svc/migrations"
)

const name, schema = "checkin-svc", "checkin_svc"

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
	eventAddr := env.Required("EVENT_SVC_ADDR")
	orgAddr := env.Required("ORGANIZER_SVC_ADDR")
	qrKey := env.Secret("TICKET_QR_KEY")
	rtKey := env.Secret("CENTRIFUGO_TOKEN_HMAC_SECRET")
	rtURL := env.Required("CENTRIFUGO_URL")
	rtAPIKey := env.Secret("CENTRIFUGO_API_KEY")
	if err := env.Err(); err != nil {
		return err
	}
	if len(qrKey) < ticketqr.MinKeyLen || len(rtKey) < realtime.MinKeyLen {
		return fmt.Errorf("TICKET_QR_KEY and CENTRIFUGO_TOKEN_HMAC_SECRET must be at least %d characters", ticketqr.MinKeyLen)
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
	if err := kafka.EnsureTopics(ctx, kcl, kafka.Topic{Name: checkin.Topic, Partitions: 6, RetentionMs: "-1"}); err != nil {
		return err
	}
	events, err := svc.Dial(eventAddr)
	if err != nil {
		return err
	}
	defer events.Close()
	orgs, err := svc.Dial(orgAddr)
	if err != nil {
		return err
	}
	defer orgs.Close()
	cf := &realtime.Centrifugo{URL: rtURL, APIKey: rtAPIKey, Client: &http.Client{Timeout: 2 * time.Second}}
	srv := &checkin.Server{DB: db, Events: eventv1.NewEventServiceClient(events), Orgs: orgv1.NewOrganizerServiceClient(orgs),
		QRKey: []byte(qrKey), RealtimeKey: []byte(rtKey), Publish: cf.Publish, Now: time.Now}
	s := svc.New(name)
	checkinv1.RegisterCheckinServiceServer(s.GRPC, srv)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, name, []string{"ticket.events"}, srv.HandleTicket)
		})
}
