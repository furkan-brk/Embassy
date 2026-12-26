package config

import (
	"os"
	"testing"
)

// unsetEnv removes key for the duration of the test. t.Setenv can only set a
// value, and an empty value now means something different from "unset".
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "") // registers restore of the original value
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRedisDefaults(t *testing.T) {
	t.Setenv("RAILWAY_ENVIRONMENT", "")
	unsetEnv(t, "REDIS_URL")
	unsetEnv(t, "REDIS_RATE_LIMIT_URL")
	t.Setenv("REDIS_CACHE_DB", "")

	cfg := Load()
	if cfg.RedisURL != "redis://redis:6379" {
		t.Fatalf("RedisURL = %q, want compose default", cfg.RedisURL)
	}
	if cfg.RedisCacheDB != 1 {
		t.Fatalf("RedisCacheDB = %d, want 1", cfg.RedisCacheDB)
	}
	if cfg.RedisRateLimitURL != cfg.RedisURL {
		t.Fatalf("RedisRateLimitURL = %q, want RedisURL fallback", cfg.RedisRateLimitURL)
	}
}

// The documented contract (dev/deployment/env/example.env): an explicitly empty
// REDIS_URL disables Redis instead of silently pointing at redis://redis:6379,
// a host that does not resolve outside the compose network.
func TestLoadRedisExplicitEmptyDisables(t *testing.T) {
	t.Setenv("RAILWAY_ENVIRONMENT", "")
	t.Setenv("REDIS_URL", "")
	unsetEnv(t, "REDIS_RATE_LIMIT_URL")

	cfg := Load()
	if cfg.RedisURL != "" {
		t.Fatalf("RedisURL = %q, want empty (disabled)", cfg.RedisURL)
	}
	if cfg.RedisRateLimitURL != "" {
		t.Fatalf("RedisRateLimitURL = %q, want empty (follows disabled REDIS_URL)", cfg.RedisRateLimitURL)
	}
}

func TestLoadRedisURLTrimmed(t *testing.T) {
	t.Setenv("REDIS_URL", "redis://cache:6379\r\n")
	unsetEnv(t, "REDIS_RATE_LIMIT_URL")
	cfg := Load()
	if cfg.RedisURL != "redis://cache:6379" || cfg.RedisRateLimitURL != "redis://cache:6379" {
		t.Fatalf("RedisURL = %q, RedisRateLimitURL = %q, want trimmed", cfg.RedisURL, cfg.RedisRateLimitURL)
	}
}

func TestLoadRedisRateLimitURLOverride(t *testing.T) {
	t.Setenv("REDIS_URL", "redis://cache:6379")
	t.Setenv("REDIS_RATE_LIMIT_URL", "redis://ratelimit:6379")
	cfg := Load()
	if cfg.RedisURL == cfg.RedisRateLimitURL {
		t.Fatal("rate-limit Redis URL must support an independent override")
	}
}

func TestLoadRedisCacheDBOverride(t *testing.T) {
	t.Setenv("REDIS_CACHE_DB", "7")
	cfg := Load()
	if cfg.RedisCacheDB != 7 {
		t.Fatalf("RedisCacheDB = %d, want 7", cfg.RedisCacheDB)
	}
}
