// Package pg connects a service to PostgreSQL and runs its embedded
// migrations. Each service owns one schema; search_path pins every query to
// it so a service cannot accidentally read another service's tables.
package pg

import (
	"context"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Connect opens a pool bound to schema, retrying with backoff while the
// database is still starting (compose/k8s start order is not guaranteed).
func Connect(ctx context.Context, url, schema string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	var pool *pgxpool.Pool
	backoff := 250 * time.Millisecond
	for attempt := 1; ; attempt++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				return pool, nil
			}
			pool.Close()
		}
		if attempt == 10 {
			return nil, fmt.Errorf("postgres unreachable after %d attempts: %w", attempt, err)
		}
		slog.Warn("postgres not ready, retrying", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 5*time.Second)
	}
}

// Migrate creates the schema and applies pending migrations from fsys.
// A PostgreSQL advisory lock keyed by the schema name makes concurrent
// replicas wait for each other instead of racing (spec §8a).
func Migrate(ctx context.Context, pool *pgxpool.Pool, schema string, fsys fs.FS) error {
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()); err != nil {
		return fmt.Errorf("create schema %s: %w", schema, err)
	}
	p, err := provider(pool, schema, fsys)
	if err != nil {
		return err
	}
	res, err := p.Up(ctx)
	for _, r := range res {
		slog.Info("migration applied", "schema", schema, "version", r.Source.Version, "file", r.Source.Path)
	}
	return err
}

// provider builds the goose provider used by Migrate and the migrate CLI.
func provider(pool *pgxpool.Pool, schema string, fsys fs.FS) (*goose.Provider, error) {
	h := fnv.New64a()
	h.Write([]byte("golan-migrate:" + schema))
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockID(int64(h.Sum64() >> 1)))
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, stdlib.OpenDBFromPool(pool), fsys,
		goose.WithSessionLocker(locker),
		goose.WithTableName(schema+".goose_db_version"),
		goose.WithDisableGlobalRegistry(true),
	)
}

// MigrateCommand runs `<svc> migrate up|down|status`.
func MigrateCommand(ctx context.Context, pool *pgxpool.Pool, schema string, fsys fs.FS, cmd string) error {
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()); err != nil {
		return err
	}
	p, err := provider(pool, schema, fsys)
	if err != nil {
		return err
	}
	switch cmd {
	case "up":
		_, err = p.Up(ctx)
	case "down":
		_, err = p.Down(ctx)
	case "status":
		var st []*goose.MigrationStatus
		st, err = p.Status(ctx)
		for _, s := range st {
			fmt.Printf("%-8s %d %s\n", s.State, s.Source.Version, s.Source.Path)
		}
	default:
		err = fmt.Errorf("unknown migrate command %q (want up|down|status)", cmd)
	}
	return err
}
