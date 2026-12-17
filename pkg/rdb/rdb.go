// Package rdb connects to Redis (REDIS_URL). Redis is a fast gate in front
// of PostgreSQL here (stock, waiting room), never the source of truth, so
// every caller must keep working when it is unreachable.
package rdb

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Connect parses a redis:// or rediss:// URL (REDIS_URL); password, when set
// (REDIS_PASSWORD), overrides any in the URL so the URL itself holds no
// secret. It does not fail when Redis is down: callers degrade to their
// database path and the client reconnects.
func Connect(url, password string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	if password != "" {
		opt.Password = password
	}
	// Short timeouts: a slow Redis must cost a request milliseconds, not
	// seconds, before the caller falls back.
	opt.DialTimeout, opt.ReadTimeout, opt.WriteTimeout = time.Second, 300*time.Millisecond, 300*time.Millisecond
	return redis.NewClient(opt), nil
}

// Ping reports whether Redis answers right now.
func Ping(ctx context.Context, c *redis.Client) error {
	return c.Ping(ctx).Err()
}
