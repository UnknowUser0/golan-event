// user-svc: profiles synced from Logto and platform roles.
//
//	user-svc                                  serve
//	user-svc migrate up|down|status           run migrations by hand
//	user-svc grant-superadmin --email <addr>  grant super admin (audited)
//	user-svc logto-bootstrap                  configure Logto (idempotent)
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/user-svc/internal/logto"
	"github.com/UnknowUser0/golan-event/services/user-svc/internal/user"
	"github.com/UnknowUser0/golan-event/services/user-svc/migrations"
)

const name, schema = "user-svc", "user_svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "logto-bootstrap" {
		return logtoBootstrap(ctx) // needs Logto, not our database
	}
	var env config.Env
	dbURL := env.Secret("DATABASE_URL")
	bootstrapEmail := env.Optional("BOOTSTRAP_SUPERADMIN_EMAIL", "")
	setupCode := env.Optional("SETUP_CODE", "")
	wahaURL, wahaKey, wahaSession := env.Optional("WAHA_URL", ""), env.Optional("WAHA_API_KEY", ""), env.Optional("WAHA_SESSION", "default")
	kc := kafka.Config{Brokers: env.Optional("KAFKA_BROKERS", ""), Username: env.Optional("KAFKA_SASL_USERNAME", ""), Password: env.Optional("KAFKA_SASL_PASSWORD", "")}
	if err := env.Err(); err != nil {
		return err
	}
	defer svc.SetupOTel(ctx)(context.Background())

	db, err := pg.Connect(ctx, dbURL, schema)
	if err != nil {
		return err
	}
	defer db.Close()

	if len(args) > 0 {
		switch args[0] {
		case "migrate":
			if len(args) != 2 {
				return fmt.Errorf("usage: %s migrate up|down|status", name)
			}
			return pg.MigrateCommand(ctx, db, schema, migrations.FS, args[1])
		case "grant-superadmin":
			fs := flag.NewFlagSet("grant-superadmin", flag.ContinueOnError)
			email := fs.String("email", "", "email of a user who has signed in once")
			if err := fs.Parse(args[1:]); err != nil {
				return err
			}
			if *email == "" {
				return fmt.Errorf("--email is required")
			}
			if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
				return err
			}
			return user.GrantSuperAdmin(ctx, db, *email, "cli")
		default:
			return fmt.Errorf("unknown command %q", args[0])
		}
	}

	if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
		return err
	}
	if kc.Brokers == "" {
		return fmt.Errorf("KAFKA_BROKERS is required to serve")
	}
	srv := &user.Server{DB: db, BootstrapEmail: bootstrapEmail}
	if m2mID, m2mKey := env.Optional("LOGTO_M2M_APP_ID", ""), env.Optional("LOGTO_M2M_APP_SECRET", ""); m2mID != "" && m2mKey != "" {
		endpoint := env.Optional("LOGTO_ENDPOINT", "")
		cfg := logto.Config{BaseURL: env.Optional("LOGTO_INTERNAL_URL", endpoint), M2MID: m2mID, M2MKey: m2mKey}
		srv.DeleteIdentity = func(ctx context.Context, sub string) error { return logto.DeleteUser(ctx, cfg, sub) }
	}
	if wahaURL != "" {
		srv.WhatsApp = &user.WAHA{URL: wahaURL, Key: wahaKey, Session: wahaSession}
	}
	if err := srv.EnsureSetupCode(ctx, setupCode); err != nil {
		return err
	}
	if err := srv.WarnIfBootstrapIgnored(ctx); err != nil {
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
	s := svc.New(name)
	userv1.RegisterUserServiceServer(s.GRPC, srv)
	return s.Run(ctx,
		func(ctx context.Context) error { return outbox.Relay(ctx, db, kcl) },
		// user-svc keeps the central trail every service writes to (spec §10).
		func(ctx context.Context) error {
			return kafka.Consume(ctx, kc, "user-svc-audit", []string{audit.Topic.Name}, srv.HandleAudit)
		})
}

func logtoBootstrap(ctx context.Context) error {
	var env config.Env
	endpoint := env.Required("LOGTO_ENDPOINT")
	cfg := logto.Config{
		Endpoint:     endpoint,
		BaseURL:      env.Optional("LOGTO_INTERNAL_URL", endpoint),
		APIResource:  env.Required("LOGTO_API_RESOURCE"),
		WebOrigin:    env.Required("WEB_ORIGIN"),
		M2MID:        env.Optional("LOGTO_M2M_APP_ID", ""),
		M2MKey:       env.Optional("LOGTO_M2M_APP_SECRET", ""),
		GoogleID:     env.Optional("GOOGLE_CLIENT_ID", ""),
		GoogleSecret: env.Optional("GOOGLE_CLIENT_SECRET", ""),
		Out:          os.Stdout,
	}
	if err := env.Err(); err != nil {
		return err
	}
	return logto.Run(ctx, cfg)
}
