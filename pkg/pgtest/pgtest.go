// Package pgtest gives each test a fresh, migrated schema in a real
// PostgreSQL (spec §12: integration tests against real dependencies).
//
// Uses TEST_DATABASE_URL when set (e.g. the compose postgres), otherwise
// starts one throwaway container per test binary with testcontainers.
package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/UnknowUser0/golan-event/pkg/pg"
)

// Image matches the dev compose.yaml so tests run on the production major version.
const Image = "postgres:18-alpine"

var (
	once     sync.Once
	url      string
	startErr error
)

func start() {
	if url = os.Getenv("TEST_DATABASE_URL"); url != "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err := tcpg.Run(ctx, Image,
		tcpg.WithDatabase("golan"), tcpg.WithUsername("golan"), tcpg.WithPassword("test"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(90*time.Second)),
	)
	if err != nil {
		startErr = err
		return
	}
	// The container is removed by the testcontainers reaper when the test
	// binary exits, so there is nothing to clean up here.
	url, startErr = c.ConnectionString(ctx, "sslmode=disable")
}

// URL returns the server URL (for tests that open their own connections).
func URL(t testing.TB) string {
	t.Helper()
	once.Do(start)
	if startErr != nil {
		t.Fatalf("start postgres (set TEST_DATABASE_URL or run Docker): %v", startErr)
	}
	return url
}

// Pool returns a pool on a new schema with migrations applied. The schema is
// dropped when the test ends, so tests can run in parallel without sharing rows.
func Pool(t testing.TB, migrations fs.FS) *pgxpool.Pool {
	t.Helper()
	u := URL(t)
	b := make([]byte, 6)
	rand.Read(b)
	schema := "t_" + hex.EncodeToString(b)
	ctx := context.Background()
	pool, err := pg.Connect(ctx, u, schema)
	if err != nil {
		t.Fatal(err)
	}
	if err := pg.Migrate(ctx, pool, schema, migrations); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		pool.Close()
	})
	return pool
}
