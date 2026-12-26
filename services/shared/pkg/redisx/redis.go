// Package redisx contains shared Redis connection and keyspace primitives.
// It deliberately does not implement caching or rate limiting; those remain
// owned by their respective packages.
package redisx

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

const (
	// RateLimitPrefix is reserved for distributed rate-limit counters.
	RateLimitPrefix = "ratelimit:"
	// CachePrefix is reserved for the future L2 application cache.
	CachePrefix = "cache:"
)

// NewClient parses a Redis URL and creates a client without performing I/O.
// When dbOverride is nil, the DB encoded in the URL is preserved. This is
// important for backwards compatibility with the existing rate limiter.
// When supplied, dbOverride selects the logical DB for a separate subsystem.
func NewClient(url string, dbOverride *int) (*redis.Client, error) {
	// Trim before parsing too: a trailing \r from a CRLF env file or a \n from
	// a mounted secret would otherwise fail ParseURL and silently disable Redis.
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, nil
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	if dbOverride != nil {
		if *dbOverride < 0 {
			return nil, fmt.Errorf("redis db must be non-negative: %d", *dbOverride)
		}
		options.DB = *dbOverride
	}
	return redis.NewClient(options), nil
}

// RateLimitKey keeps all rate-limit counters in an explicit namespace.
func RateLimitKey(name, key string) string {
	return fmt.Sprintf("%s%s:%s", RateLimitPrefix, name, key)
}

// CacheKey reserves a separate namespace for future application cache keys.
// The logical key is hashed so query strings, wallet addresses, and other
// caller data do not become readable Redis key material. The namespace and
// schema segments remain visible for operations and future generation bumps.
func CacheKey(namespace, key string) string {
	digest := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%s%s:%x", CachePrefix, namespace, digest[:16])
}
