package middleware

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConfigureRedisEmptyURLKeepsInProcessFallback(t *testing.T) {
	redisClient = nil
	ConfigureRedis("")
	require.Nil(t, redisClient)
}

func TestConfigureRedisUnavailableKeepsInProcessFallback(t *testing.T) {
	redisClient = nil
	// Port 1 is deliberately closed in the test environment. ConfigureRedis
	// must treat the failed PING as non-fatal and leave the fallback enabled.
	ConfigureRedis("redis://127.0.0.1:1")
	require.Nil(t, redisClient)
}

func TestRateLimiterAllowCountsPerKey(t *testing.T) {
	rl := NewRateLimiter("test-allow", 2, time.Minute)
	ctx := context.Background()
	if !rl.Allow(ctx, "a") || !rl.Allow(ctx, "a") {
		t.Fatal("first two hits must be allowed")
	}
	if rl.Allow(ctx, "a") {
		t.Fatal("third hit within the window must be refused")
	}
	if !rl.Allow(ctx, "b") {
		t.Fatal("another key has its own budget")
	}
}
