// Package rdbtest gives tests a real Redis: TEST_REDIS_URL when set,
// otherwise one throwaway container per test binary.
package rdbtest

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/UnknowUser0/golan-event/pkg/rdb"
)

// Image matches the dev compose.yaml.
const Image = "redis:8.6-alpine"

var (
	once     sync.Once
	url      string
	startErr error
	db       int
	mu       sync.Mutex
)

func start() {
	if url = os.Getenv("TEST_REDIS_URL"); url != "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err := tcredis.Run(ctx, Image)
	if err != nil {
		startErr = err
		return
	}
	url, startErr = c.ConnectionString(ctx)
}

// Client returns a client on its own logical database (flushed first), so
// parallel tests in one binary don't share keys. Up to 15 per binary.
func Client(t testing.TB) *redis.Client {
	t.Helper()
	once.Do(start)
	if startErr != nil {
		t.Fatalf("start redis (set TEST_REDIS_URL or run Docker): %v", startErr)
	}
	mu.Lock()
	db++
	n := db
	mu.Unlock()
	c, err := rdb.Connect(url, "")
	if err != nil {
		t.Fatal(err)
	}
	opt := c.Options()
	opt.DB = n % 16
	c = redis.NewClient(opt)
	if err := c.FlushDB(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}
