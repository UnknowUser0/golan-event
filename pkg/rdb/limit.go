package rdb

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// allowScript counts one hit in a fixed window and starts the window's
// expiry on its first hit, atomically, so a crash can't leave a key that
// never expires.
var allowScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n`)

// Allow reports whether one more call under key fits within limit per
// window. Per-account limits live here because Envoy's limiter runs before
// the JWT is verified and only sees the client IP.
// ponytail: fixed window allows up to 2×limit across a window edge — use a
// sliding log if that burst ever matters.
func Allow(ctx context.Context, c *redis.Client, key string, limit int, window time.Duration) (bool, error) {
	n, err := allowScript.Run(ctx, c, []string{"rl:" + key + ":" + strconv.FormatInt(time.Now().UnixNano()/int64(window), 10)}, window.Milliseconds()).Int()
	if err != nil {
		return false, err
	}
	return n <= limit, nil
}
