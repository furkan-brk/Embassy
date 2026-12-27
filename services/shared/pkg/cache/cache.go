// Package cache is an in-memory key-value store with expiry, private to one
// process.
package cache

import (
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/safego"
)

// Store is a thread-safe in-process TTL cache backed by sync.Map.
type Store struct {
	m sync.Map
}

type cacheEntry struct {
	data   []byte
	expiry time.Time
}

// Get returns the cached bytes for key, or (nil, false) if missing/expired.
func (c *Store) Get(key string) ([]byte, bool) {
	v, ok := c.m.Load(key)
	if !ok {
		return nil, false
	}
	e := v.(cacheEntry)
	if time.Now().After(e.expiry) {
		c.m.Delete(key)
		return nil, false
	}
	return e.data, true
}

// Set stores bytes under key with a TTL duration.
func (c *Store) Set(key string, data []byte, ttl time.Duration) {
	c.m.Store(key, cacheEntry{data: data, expiry: time.Now().Add(ttl)})
}

// Delete removes a single key.
func (c *Store) Delete(key string) {
	c.m.Delete(key)
}

// DeletePrefix removes all keys that start with prefix.
func (c *Store) DeletePrefix(prefix string) {
	c.m.Range(func(k, _ any) bool {
		if strings.HasPrefix(k.(string), prefix) {
			c.m.Delete(k)
		}
		return true
	})
}

// sweepInterval is how often NewStore's background goroutine scans for
// expired entries. Keys that are never Get() or DeletePrefix()'d again after
// they expire would otherwise sit in the sync.Map forever (Get/DeletePrefix
// are the only other paths that evict), which is a slow unbounded-growth
// leak for a long-lived process — same rationale as
// middleware.RateLimiter.cleanup().
const sweepInterval = 5 * time.Minute

// NewStore returns an initialized, ready-to-use Store with a background
// sweep for expired entries already running.
func NewStore() *Store {
	s := &Store{}
	safego.Go("cache-sweep", s.sweepLoop)
	return s
}

func (c *Store) sweepLoop() {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()
	for range ticker.C {
		c.sweep()
	}
}

// sweep removes every entry whose TTL has passed, regardless of whether it
// has been read since expiring.
func (c *Store) sweep() {
	now := time.Now()
	c.m.Range(func(k, v any) bool {
		if e, ok := v.(cacheEntry); ok && now.After(e.expiry) {
			c.m.Delete(k)
		}
		return true
	})
}
