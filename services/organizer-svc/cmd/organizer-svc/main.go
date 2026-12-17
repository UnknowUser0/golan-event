// organizer-svc: organizations, members, KYC and payout accounts.
//
//	organizer-svc                         serve
//	organizer-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/crypto"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/organizer-svc/internal/organizer"
	"github.com/UnknowUser0/golan-event/services/organizer-svc/migrations"
)

const name, schema = "organizer-svc", "organizer_svc"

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
	payoutKey := env.Secret("PAYOUT_ENCRYPTION_KEY")
	userAddr := env.Required("USER_SVC_ADDR")
	mediaAddr := env.Required("MEDIA_SVC_ADDR")
	kc := kafka.Config{Brokers: env.Required("KAFKA_BROKERS"), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	if err := env.Err(); err != nil {
		return err
	}
	defer svc.SetupOTel(ctx)(context.Background())
	sealer, err := crypto.NewSealer(payoutKey)
	if err != nil {
		return fmt.Errorf("PAYOUT_ENCRYPTION_KEY: %w", err)
	}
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
	if err := kafka.EnsureTopics(ctx, kcl, audit.Topic); err != nil {
		return err
	}
	users, err := svc.Dial(userAddr)
	if err != nil {
		return err
	}
	media, err := svc.Dial(mediaAddr)
	if err != nil {
		return err
	}
	s := svc.New(name)
	orgv1.RegisterOrganizerServiceServer(s.GRPC, &organizer.Server{
		DB: db, Users: userv1.NewUserServiceClient(users), Media: mediav1.NewMediaServiceClient(media), Sealer: sealer,
	})
	return s.Run(ctx, func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) })
}
