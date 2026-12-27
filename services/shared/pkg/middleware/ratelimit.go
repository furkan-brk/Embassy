// Rate limits per IP, wallet or key, shared through Redis when it is
// available.

package middleware

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/redisx"
	"github.com/agenttale/shared/pkg/safego"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// redisClient is a shared, process-wide Redis connection used by every
// RateLimiter for distributed counting. nil (the default) means no Redis was
// configured or it failed its startup ping — every RateLimiter then falls
// back to its in-process counter, exactly as before this was added.
var redisClient *redis.Client

// ConfigureRedis wires distributed rate limiting to a Redis instance shared
// across replicas. Call once per process at startup (see
// config.Config.RedisRateLimitURL).
//
// Best-effort, same "empty/unreachable config disables the feature" contract
// as MinIO/OpenSearch elsewhere in this codebase: an empty url, a malformed
// url, or a failed PING all leave redisClient nil rather than failing
// startup — rate limiting still works, just per-process instead of
// cluster-wide, which is the exact behavior this codebase already shipped
// with before Redis-backed limiting existed.
func ConfigureRedis(url string) {
	if url == "" {
		return
	}
	client, err := redisx.NewClient(url, nil)
	if err != nil {
		log.Printf("[ratelimit] invalid REDIS_URL, rate limiting stays in-process: %v", err)
		return
	}
	if client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		log.Printf("[ratelimit] Redis unreachable, rate limiting stays in-process: %v", err)
		return
	}
	redisClient = client
	log.Println("[ratelimit] distributed rate limiting enabled via Redis")
}

type entry struct {
	count     int
	windowEnd time.Time
}

// RateLimiter provides a per-key sliding-window rate limiter. When
// ConfigureRedis has wired a shared Redis client, counting happens there
// (INCR + EXPIRE, shared across every replica of this process); otherwise it
// falls back to an in-process map, scoped to this replica only.
type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*entry
	limit    int
	window   time.Duration

	// name namespaces this limiter's keys in the shared Redis keyspace so two
	// different limiters (e.g. agent-create vs toolset-create, both 10/hour)
	// never collide just because they share a limit/window/wallet. Required
	// precisely because Redis is shared process-wide while the old in-memory
	// map was implicitly namespaced by being a distinct Go value per limiter.
	name string
}

// NewRateLimiter creates a rate limiter that allows `limit` requests per
// `window`, namespaced under `name` in the shared Redis keyspace (when
// Redis-backed — see ConfigureRedis). name should be unique per call site,
// e.g. "agent-create", "agent-chat", "auth".
func NewRateLimiter(name string, limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*entry),
		limit:    limit,
		window:   window,
		name:     name,
	}
	safego.Go("ratelimiter-cleanup:"+name, func() {
		for {
			time.Sleep(window * 2)
			rl.cleanup()
		}
	})
	return rl
}

func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for ip, e := range rl.visitors {
		if now.After(e.windowEnd) {
			delete(rl.visitors, ip)
		}
	}
}

// Middleware returns a Gin middleware that enforces the rate limit using client IP.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return rl.middleware(func(c *gin.Context) string { return c.ClientIP() })
}

// WalletMiddleware returns a Gin middleware that enforces rate limits per wallet address.
func (rl *RateLimiter) WalletMiddleware() gin.HandlerFunc {
	return rl.middleware(func(c *gin.Context) string {
		key := c.GetString("wallet")
		if key == "" {
			key = c.ClientIP()
		}
		return key
	})
}

// KeyedMiddleware returns a Gin middleware that enforces the rate limit using
// a caller-supplied key, for limits that aren't per-IP or per-wallet (e.g.
// auth-service limiting login attempts per target email address). keyFn should
// return "" when it can't derive a key; the request is then limited by client
// IP instead of being let through unlimited.
func (rl *RateLimiter) KeyedMiddleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return rl.middleware(func(c *gin.Context) string {
		if key := keyFn(c); key != "" {
			return key
		}
		return c.ClientIP()
	})
}

func (rl *RateLimiter) middleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)

		if redisClient != nil {
			allowed, err := rl.allowRedis(c.Request.Context(), key)
			if err != nil {
				log.Printf("[ratelimit] redis error for %s, falling back to in-process check for this request: %v", rl.name, err)
			} else {
				if !allowed {
					c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
						"error": "rate limit exceeded, try again later",
					})
					return
				}
				c.Next()
				return
			}
		}

		if !rl.allowInProcess(key) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded, try again later",
			})
			return
		}
		c.Next()
	}
}

// fixedWindowScript increments the counter and guarantees it carries a TTL in
// the same atomic step. A separate INCR then EXPIRE (the previous version)
// could leave a TTL-less key when the client vanished between the two calls
// or the EXPIRE failed — that key never expired, so its IP/wallet/email was
// rate-limited forever (guaranteed under a noeviction Redis). Checking
// `TTL == -1` instead of `count == 1` also repairs any such key left behind.
var fixedWindowScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if redis.call('PTTL', KEYS[1]) == -1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return count
`)

// redisRateLimitTimeout bounds every Redis round-trip of a limiter check so a
// stalled Redis degrades to the in-process fallback instead of stalling every
// rate-limited request behind it.
const redisRateLimitTimeout = 250 * time.Millisecond

// Allow counts one hit against key and reports whether it is within the
// limit — the check the middlewares run, for limits that can only be decided
// inside a handler (e.g. per tool inside one MCP request). Redis first,
// in-process fallback on a Redis error, exactly like the middlewares.
func (rl *RateLimiter) Allow(ctx context.Context, key string) bool {
	if redisClient != nil {
		allowed, err := rl.allowRedis(ctx, key)
		if err == nil {
			return allowed
		}
		log.Printf("[ratelimit] redis error for %s, falling back to in-process check for this request: %v", rl.name, err)
	}
	return rl.allowInProcess(key)
}

// allowRedis increments a fixed-window counter in Redis.
func (rl *RateLimiter) allowRedis(ctx context.Context, key string) (bool, error) {
	// Detached from the request context: a client disconnect must not abort
	// the script halfway through a window it already counted against.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), redisRateLimitTimeout)
	defer cancel()
	redisKey := redisx.RateLimitKey(rl.name, key)
	count, err := fixedWindowScript.Run(ctx, redisClient, []string{redisKey}, rl.window.Milliseconds()).Int64()
	if err != nil {
		return false, err
	}
	return count <= int64(rl.limit), nil
}

func (rl *RateLimiter) allowInProcess(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	e, exists := rl.visitors[key]
	now := time.Now()

	if !exists || now.After(e.windowEnd) {
		rl.visitors[key] = &entry{count: 1, windowEnd: now.Add(rl.window)}
		return true
	}

	e.count++
	return e.count <= rl.limit
}
