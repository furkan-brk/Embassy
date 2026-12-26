package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/redisx"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// realRateLimitRedis wires the package-global client to an isolated DB on a
// real Redis. Skipped unless REDIS_INTEGRATION=1 (see CACHE_RUNBOOK.md).
func realRateLimitRedis(t *testing.T) *redis.Client {
	t.Helper()
	if os.Getenv("REDIS_INTEGRATION") != "1" {
		t.Skip("set REDIS_INTEGRATION=1 to run real Redis integration tests")
	}
	url := os.Getenv("REDIS_INTEGRATION_URL")
	if url == "" {
		url = "redis://127.0.0.1:6379"
	}
	db := 14
	client, err := redisx.NewClient(url, &db)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Skipf("Redis unavailable: %v", err)
	}
	require.NoError(t, client.FlushDB(context.Background()).Err())
	previous := redisClient
	redisClient = client
	t.Cleanup(func() {
		redisClient = previous
		_ = client.FlushDB(context.Background()).Err()
		_ = client.Close()
	})
	return client
}

func TestRealRedisRateLimitCountsAcrossLimitersAndSetsTTL(t *testing.T) {
	client := realRateLimitRedis(t)
	gin.SetMode(gin.TestMode)
	window := 2 * time.Second
	// Two limiter values with the same name model two replicas sharing Redis.
	replicaA := NewRateLimiter("it-login", 3, window)
	replicaB := NewRateLimiter("it-login", 3, window)

	codes := make([]int, 0, 4)
	for _, rl := range []*RateLimiter{replicaA, replicaB, replicaA, replicaB} {
		r := gin.New()
		r.GET("/", rl.Middleware(), func(c *gin.Context) { c.Status(http.StatusOK) })
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "203.0.113.7:1234"
		r.ServeHTTP(w, req)
		codes = append(codes, w.Code)
	}
	require.Equal(t, []int{200, 200, 200, 429}, codes, "the 4th request across replicas must be limited")

	key := redisx.RateLimitKey("it-login", "203.0.113.7")
	ttl, err := client.PTTL(context.Background(), key).Result()
	require.NoError(t, err)
	require.Greater(t, ttl, time.Duration(0), "counter must always carry a TTL")
	require.LessOrEqual(t, ttl, window)
}

// A counter left without a TTL by the old INCR-then-EXPIRE code (client gone
// between the two calls) used to lock its key out forever. The script repairs
// it on the next hit.
func TestRealRedisRateLimitRepairsTTLlessCounter(t *testing.T) {
	client := realRateLimitRedis(t)
	ctx := context.Background()
	rl := NewRateLimiter("it-orphan", 1, time.Minute)
	key := redisx.RateLimitKey("it-orphan", "wallet-1")
	require.NoError(t, client.Set(ctx, key, 99, 0).Err()) // orphaned, no TTL

	allowed, err := rl.allowRedis(ctx, "wallet-1")
	require.NoError(t, err)
	require.False(t, allowed)
	ttl, err := client.PTTL(ctx, key).Result()
	require.NoError(t, err)
	require.Greater(t, ttl, time.Duration(0))
}

// A cancelled request context must not abort the counter update.
func TestRealRedisRateLimitIgnoresRequestCancellation(t *testing.T) {
	client := realRateLimitRedis(t)
	rl := NewRateLimiter("it-cancel", 5, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	allowed, err := rl.allowRedis(ctx, "ip-1")
	require.NoError(t, err)
	require.True(t, allowed)
	count, err := client.Get(context.Background(), redisx.RateLimitKey("it-cancel", "ip-1")).Int()
	require.NoError(t, err)
	require.Equal(t, 1, count)
}
