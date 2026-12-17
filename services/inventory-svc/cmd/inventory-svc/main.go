// inventory-svc: ticket stock per tier (Redis gate + PostgreSQL truth).
//
//	inventory-svc                         serve
//	inventory-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/rdb"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/inventory-svc/internal/inventory"
	"github.com/UnknowUser0/golan-event/services/inventory-svc/migrations"
)

const name, schema = "inventory-svc", "inventory_svc"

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
	redisURL := env.Required("REDIS_URL")
	redisPW := env.Secret("REDIS_PASSWORD")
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
	rc, err := rdb.Connect(redisURL, redisPW)
	if err != nil {
		return err
	}
	defer rc.Close()
	if err := rdb.Ping(ctx, rc); err != nil {
		// Start anyway: reservations fall back to PostgreSQL until Redis returns.
		slog.Warn("redis unreachable at start", "err", err)
	}
	inv := &inventory.Server{DB: db, Redis: rc}
	s := svc.New(name)
	inventoryv1.RegisterInventoryServiceServer(s.GRPC, inv)
	return s.Run(ctx, inv.Sweep)
}
