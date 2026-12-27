// Package cachex provides an L1 process-local plus L2 Redis cache-aside
// primitive with generation-based distributed invalidation.
package cachex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/redisx"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	RedisTimeout        = 150 * time.Millisecond
	schemaVersion       = "v1"
	InvalidationChannel = "cachex:invalidate:v1"
	resyncInterval      = 30 * time.Second
)

// RedisBackend is the shared second level of the cache.
type RedisBackend interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
}

// GenerationBackend adds a version number per namespace, which makes
// clearing a namespace a single write.
type GenerationBackend interface {
	RedisBackend
	Generation(context.Context, string) (uint64, error)
	IncrementGeneration(context.Context, string) (uint64, error)
	PublishInvalidation(context.Context, Invalidation) error
	Subscribe(context.Context, string) (RedisSubscription, error)
}

// RedisSubscription receives the clear messages of other processes.
type RedisSubscription interface {
	Receive(context.Context, time.Duration) (*Invalidation, error)
	Close() error
}

// Invalidation says that a namespace moved to a new generation.
type Invalidation struct {
	Namespace  string `json:"namespace"`
	Generation uint64 `json:"generation"`
}

type goRedisBackend struct{ client *redis.Client }

func (r goRedisBackend) Get(ctx context.Context, key string) ([]byte, error) {
	return r.client.Get(ctx, key).Bytes()
}

// GetWithTTL returns the value and its remaining TTL in one round-trip, so an
// L2 hit can refill L1 for the time Redis has left rather than a fresh full
// TTL (which let a value outlive its Redis copy by up to another TTL).
func (r goRedisBackend) GetWithTTL(ctx context.Context, key string) ([]byte, time.Duration, error) {
	pipe := r.client.Pipeline()
	get := pipe.Get(ctx, key)
	pttl := pipe.PTTL(ctx, key)
	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, redis.Nil) {
		return nil, 0, err
	}
	data, err := get.Bytes()
	if err != nil {
		return nil, 0, err
	}
	return data, pttl.Val(), nil
}

// ttlGetter is implemented by backends that can report a value's remaining TTL.
type ttlGetter interface {
	GetWithTTL(context.Context, string) ([]byte, time.Duration, error)
}

func (r goRedisBackend) Set(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, data, ttl).Err()
}
func (r goRedisBackend) Generation(ctx context.Context, namespace string) (uint64, error) {
	v, err := r.client.Get(ctx, generationKey(namespace)).Result()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(v, 10, 64)
}
func (r goRedisBackend) IncrementGeneration(ctx context.Context, namespace string) (uint64, error) {
	v, err := r.client.Incr(ctx, generationKey(namespace)).Result()
	return uint64(v), err
}
func (r goRedisBackend) PublishInvalidation(ctx context.Context, event Invalidation) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return r.client.Publish(ctx, InvalidationChannel, payload).Err()
}
func (r goRedisBackend) Subscribe(ctx context.Context, channel string) (RedisSubscription, error) {
	p := r.client.Subscribe(ctx, channel)
	vc, cancel := context.WithTimeout(ctx, RedisTimeout)
	defer cancel()
	if _, err := p.Receive(vc); err != nil {
		_ = p.Close()
		return nil, err
	}
	return goRedisSubscription{p}, nil
}

type goRedisSubscription struct{ pubsub *redis.PubSub }

func (s goRedisSubscription) Receive(ctx context.Context, timeout time.Duration) (*Invalidation, error) {
	v, err := s.pubsub.ReceiveTimeout(ctx, timeout)
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	// go-redis reports an idle channel as a read-deadline net error, not
	// redis.Nil. The connection stays healthy (go-redis keeps it on timeout),
	// so this is "no message yet" — not a reason to drop the subscription.
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() && ctx.Err() == nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m, ok := v.(*redis.Message)
	if !ok {
		return nil, nil
	}
	var e Invalidation
	if err := json.Unmarshal([]byte(m.Payload), &e); err != nil {
		return nil, err
	}
	return &e, nil
}
func (s goRedisSubscription) Close() error { return s.pubsub.Close() }

// Cache keeps values in memory (L1) and in Redis (L2).
type Cache struct {
	l1          *cache.Store
	l2          RedisBackend
	loaders     singleflight.Group
	mu          sync.Mutex
	generations map[string]uint64
	known       map[string]bool
	active      map[string]struct{}
	flightMu    sync.Mutex
	inflight    map[string]int
	listenersMu sync.RWMutex
	listeners   []func(Invalidation)
}

// New returns a cache; a nil l2 means memory only.
func New(l1 *cache.Store, l2 RedisBackend) *Cache {
	if l1 == nil {
		l1 = cache.NewStore()
	}
	return &Cache{l1: l1, l2: l2, generations: make(map[string]uint64), known: make(map[string]bool), active: make(map[string]struct{}), inflight: make(map[string]int)}
}

// NewWithRedisClient is New with a Redis client.
func NewWithRedisClient(l1 *cache.Store, client *redis.Client) *Cache {
	if client == nil {
		return New(l1, nil)
	}
	return New(l1, goRedisBackend{client})
}

// AddInvalidationListener attaches a local observer to the same generation /
// Pub/Sub stream used by cachex. Observers are best-effort and never run while
// cachex holds its generation mutex.
func (c *Cache) AddInvalidationListener(listener func(Invalidation)) {
	if listener == nil {
		return
	}
	c.listenersMu.Lock()
	c.listeners = append(c.listeners, listener)
	c.listenersMu.Unlock()
}

// GenerationSnapshot returns authoritative generations when Redis is
// available, falling back to the cache's last known local values.
func (c *Cache) GenerationSnapshot(ctx context.Context, namespaces ...string) map[string]uint64 {
	result := make(map[string]uint64, len(namespaces))
	for _, namespace := range namespaces {
		if generation, ok := c.authoritativeGeneration(ctx, namespace); ok {
			result[namespace] = generation
			continue
		}
		c.mu.Lock()
		result[namespace] = c.generations[namespace]
		c.mu.Unlock()
	}
	return result
}

func (c *Cache) authoritativeGeneration(ctx context.Context, namespace string) (uint64, bool) {
	b, ok := c.l2.(GenerationBackend)
	if ok {
		rc, cancel := redisContext(ctx)
		generation, err := b.Generation(rc, namespace)
		cancel()
		if err == nil {
			c.applyAuthoritativeGeneration(namespace, generation)
			return generation, true
		}
		recordCounter(metricRedisReadErrors, namespace)
	}
	c.mu.Lock()
	generation, known := c.generations[namespace]
	c.mu.Unlock()
	if !known {
		return 0, true
	}
	return generation, true
}

// Key returns the Redis key of a value.
func Key(namespace, logicalKey string) string { return keyForGeneration(namespace, 0, logicalKey) }
func keyForGeneration(namespace string, generation uint64, logicalKey string) string {
	return redisx.CacheKey(fmt.Sprintf("%s:%s:%d", namespace, schemaVersion, generation), logicalKey)
}

// Get returns a value, from memory first and then from Redis.
func (c *Cache) Get(ctx context.Context, namespace, logicalKey string, ttl time.Duration) ([]byte, bool) {
	return c.get(ctx, namespace, logicalKey, ttl, true)
}

func (c *Cache) get(ctx context.Context, namespace, logicalKey string, ttl time.Duration, instrument bool) ([]byte, bool) {
	l1Started := time.Now()
	g, ok := c.generationForRead(ctx, namespace)
	if !ok {
		if instrument {
			recordLatency(metricL1Latency, namespace, l1Started)
			recordCounter(metricMisses, namespace)
		}
		return nil, false
	}
	key := keyForGeneration(namespace, g, logicalKey)
	if d, ok := c.l1.Get(key); ok {
		if instrument {
			recordLatency(metricL1Latency, namespace, l1Started)
			recordCounter(metricL1Hits, namespace)
		}
		return d, true
	}
	if instrument {
		recordLatency(metricL1Latency, namespace, l1Started)
	}
	if c.l2 == nil {
		if instrument {
			recordCounter(metricMisses, namespace)
		}
		return nil, false
	}
	l2Started := time.Now()
	rc, cancel := redisContext(ctx)
	defer cancel()
	var (
		d         []byte
		err       error
		remaining time.Duration
	)
	if tg, ok := c.l2.(ttlGetter); ok {
		d, remaining, err = tg.GetWithTTL(rc, key)
	} else {
		d, err = c.l2.Get(rc, key)
	}
	if instrument {
		recordLatency(metricL2Latency, namespace, l2Started)
	}
	if err != nil {
		if instrument && !isRedisMiss(err) {
			recordCounter(metricRedisReadErrors, namespace)
		}
		if instrument {
			recordCounter(metricMisses, namespace)
		}
		return nil, false
	}
	if instrument {
		recordCounter(metricL2Hits, namespace)
	}
	l1TTL := ttl
	if remaining > 0 && remaining < l1TTL {
		l1TTL = remaining
	}
	c.l1.Set(key, d, l1TTL)
	return d, true
}

// Set stores a value in both levels.
func (c *Cache) Set(ctx context.Context, namespace, logicalKey string, data []byte, ttl time.Duration) error {
	recordCounter(metricSets, namespace)
	g, ok := c.generationForRead(ctx, namespace)
	if !ok {
		c.applyGeneration(namespace, 0)
		c.l1.Set(keyForGeneration(namespace, 0, logicalKey), data, ttl)
		recordCounter(metricRedisWriteErrors, namespace)
		return fmt.Errorf("cachex: generation unavailable for %s", namespace)
	}
	return c.setAtGeneration(ctx, namespace, g, logicalKey, data, ttl)
}

// setAtGeneration writes under an explicit generation. When a Bust moved the
// namespace past g in the meantime the value is dropped: it was produced from
// pre-bust state and its key is unreachable for new readers anyway.
func (c *Cache) setAtGeneration(ctx context.Context, namespace string, g uint64, logicalKey string, data []byte, ttl time.Duration) error {
	if current, known := c.localGeneration(namespace); known && current != g {
		return nil
	}
	key := keyForGeneration(namespace, g, logicalKey)
	c.l1.Set(key, data, ttl)
	if c.l2 == nil {
		return nil
	}
	rc, cancel := redisContext(ctx)
	defer cancel()
	err := c.l2.Set(rc, key, data, ttl)
	if err != nil {
		recordCounter(metricRedisWriteErrors, namespace)
	}
	return err
}

// loadTimeout bounds a coalesced origin load. The load runs detached from the
// first caller's cancellation (other callers share its result), so it needs
// its own upper bound.
const loadTimeout = 30 * time.Second

// GetOrLoad returns a value, or loads it once for all callers that wait for
// it.
func (c *Cache) GetOrLoad(ctx context.Context, namespace, logicalKey string, ttl time.Duration, load func(context.Context) ([]byte, bool, error)) ([]byte, error) {
	if d, ok := c.Get(ctx, namespace, logicalKey, ttl); ok {
		return d, nil
	}
	// Pin the generation before loading. A Bust that lands while the origin
	// is loading must neither let the pre-bust result be stored under the
	// post-bust generation nor let post-bust callers join the pre-bust flight.
	g, genOK := c.generationForRead(ctx, namespace)
	key := namespace + "\x00" + strconv.FormatUint(g, 10) + "\x00" + logicalKey
	c.beginFlight(key, namespace)
	defer c.endFlight(key)
	// Do (not DoChan): a panicking loader must surface in the caller's
	// goroutine where gin's recovery can catch it; DoChan re-panics in a
	// fresh goroutine and would take the whole process down.
	v, err, _ := c.loaders.Do(key, func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		if d, ok := c.get(loadCtx, namespace, logicalKey, ttl, false); ok {
			return d, nil
		}
		recordCounter(metricOriginLoads, namespace)
		originStarted := time.Now()
		d, cacheable, err := load(loadCtx)
		recordLatency(metricOriginLatency, namespace, originStarted)
		if err != nil {
			return nil, err
		}
		if cacheable {
			if genOK {
				recordCounter(metricSets, namespace)
				_ = c.setAtGeneration(loadCtx, namespace, g, logicalKey, d, ttl)
			} else {
				_ = c.Set(loadCtx, namespace, logicalKey, d, ttl)
			}
		}
		return d, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

// Bust uses atomic INCR, local L1 invalidation, then a best-effort broadcast.
// Old generation keys remain until TTL and are unreachable by new readers.
func (c *Cache) Bust(ctx context.Context, namespaces ...string) error {
	started := time.Now()
	defer func() {
		for _, n := range namespaces {
			recordLatency(metricBustLatency, n, started)
		}
	}()
	var firstErr error
	for _, n := range namespaces {
		recordCounter(metricBusts, n)
		g := uint64(0)
		incrementOK := true
		if b, ok := c.l2.(GenerationBackend); ok {
			rc, cancel := redisContext(ctx)
			var err error
			g, err = b.IncrementGeneration(rc, n)
			cancel()
			if err != nil {
				recordCounter(metricRedisWriteErrors, n)
				incrementOK = false
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		if incrementOK && c.isBehind(n, g) {
			// INCR came back below what this process already holds: either
			// Redis restarted (generation state lost) or a concurrent bust
			// raced ahead. Only an authoritative read tells which.
			g = c.resyncNamespace(ctx, n, g)
		} else {
			c.applyGeneration(n, g)
		}
		c.l1.DeletePrefix(namespacePrefix(n))
		c.notifyListeners(Invalidation{Namespace: n, Generation: g})
		if b, ok := c.l2.(GenerationBackend); ok && incrementOK {
			rc, cancel := redisContext(ctx)
			err := b.PublishInvalidation(rc, Invalidation{n, g})
			cancel()
			if err != nil {
				recordCounter(metricRedisPubSubErrors, n)
			}
			if err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// Resync reads the current generations again, in case a clear message was
// missed.
func (c *Cache) Resync(ctx context.Context) error {
	b, ok := c.l2.(GenerationBackend)
	if !ok {
		return nil
	}
	c.mu.Lock()
	ns := make([]string, 0, len(c.active))
	for n := range c.active {
		ns = append(ns, n)
	}
	c.mu.Unlock()
	var firstErr error
	for _, n := range ns {
		recordCounter(metricGenerationResyncs, n)
		rc, cancel := redisContext(ctx)
		g, err := b.Generation(rc, n)
		cancel()
		if err != nil {
			recordCounter(metricRedisReadErrors, n)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		c.applyAuthoritativeGeneration(n, g)
	}
	return firstErr
}

// StartSubscriber starts listening for clear messages.
func (c *Cache) StartSubscriber(ctx context.Context) error {
	if _, ok := c.l2.(GenerationBackend); !ok {
		return nil
	}
	go c.subscriptionLoop(ctx)
	return nil
}
func (c *Cache) subscriptionLoop(ctx context.Context) {
	b := c.l2.(GenerationBackend)
	backoff := 100 * time.Millisecond
	// connected tracks the last logged state so the log shows transitions
	// only. Wiring code logs "L2 enabled" as soon as a client is configured;
	// this is the line that says whether Redis is actually reachable.
	connected, logged := false, false
	for ctx.Err() == nil {
		sub, err := b.Subscribe(ctx, InvalidationChannel)
		if err != nil {
			if !logged {
				log.Printf("[cachex] Redis unreachable, cache serving from L1/origin until it returns: %v", err)
				logged = true
			}
			recordCounter(metricRedisPubSubErrors, "all")
			recordCounter(metricSubscriberReconnects, "all")
			_ = c.Resync(ctx)
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			if backoff < 5*time.Second {
				backoff *= 2
			}
			continue
		}
		if !connected {
			log.Printf("[cachex] Redis invalidation subscriber connected (%s)", InvalidationChannel)
			connected, logged = true, true
		}
		// Events published before SUBSCRIBE took effect (startup, or the gap
		// after a reconnect) were never delivered; read them back now instead
		// of waiting up to resyncInterval.
		_ = c.Resync(ctx)
		backoff = 100 * time.Millisecond
		lastResync := time.Now()
		for {
			e, err := sub.Receive(ctx, time.Second)
			if err != nil {
				if ctx.Err() == nil {
					log.Printf("[cachex] Redis invalidation subscription lost, reconnecting: %v", err)
					connected = false
				}
				recordCounter(metricRedisPubSubErrors, "all")
				recordCounter(metricSubscriberReconnects, "all")
				_ = sub.Close()
				_ = c.Resync(ctx)
				break
			}
			if e != nil {
				c.applyInvalidation(ctx, *e)
			}
			if time.Since(lastResync) >= resyncInterval {
				_ = c.Resync(ctx)
				lastResync = time.Now()
			}
			if ctx.Err() != nil {
				_ = sub.Close()
				return
			}
		}
	}
}
func (c *Cache) generationForRead(ctx context.Context, n string) (uint64, bool) {
	c.mu.Lock()
	c.active[n] = struct{}{}
	if c.known[n] {
		g := c.generations[n]
		c.mu.Unlock()
		return g, true
	}
	c.mu.Unlock()
	b, ok := c.l2.(GenerationBackend)
	if !ok {
		c.applyGeneration(n, 0)
		return 0, true
	}
	rc, cancel := redisContext(ctx)
	g, err := b.Generation(rc, n)
	cancel()
	if err != nil {
		recordCounter(metricRedisReadErrors, n)
		return 0, false
	}
	c.applyGeneration(n, g)
	return g, true
}

func (c *Cache) beginFlight(key, namespace string) {
	c.flightMu.Lock()
	count := c.inflight[key]
	c.inflight[key] = count + 1
	c.flightMu.Unlock()
	if count > 0 {
		recordCounter(metricSingleflightWaits, namespace)
		recordCounter(metricSingleflightCoalesced, namespace)
	}
}

func (c *Cache) endFlight(key string) {
	c.flightMu.Lock()
	if count := c.inflight[key]; count <= 1 {
		delete(c.inflight, key)
	} else {
		c.inflight[key] = count - 1
	}
	c.flightMu.Unlock()
}

func isRedisMiss(err error) bool {
	if errors.Is(err, redis.Nil) {
		return true
	}
	return err.Error() == "redis: nil" || err.Error() == "cache miss"
}
func (c *Cache) applyInvalidation(ctx context.Context, e Invalidation) {
	g, known := c.localGeneration(e.Namespace)
	switch {
	case !known || e.Generation > g:
		c.applyGeneration(e.Namespace, e.Generation)
		c.notifyListeners(e)
	case e.Generation < g:
		// Lower than what we hold: Redis lost its generation state (restart)
		// or two publishers' messages arrived out of order. Ignoring it would
		// pin this process to a generation Redis no longer counts from until
		// the next periodic resync, so ask Redis which case it is.
		if ag, ok := c.readAuthoritative(ctx, e.Namespace); ok {
			c.applyAuthoritativeGeneration(e.Namespace, ag)
		}
	}
}

func (c *Cache) localGeneration(n string) (uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.generations[n], c.known[n]
}

func (c *Cache) isBehind(n string, g uint64) bool {
	current, known := c.localGeneration(n)
	return known && g < current
}

func (c *Cache) readAuthoritative(ctx context.Context, n string) (uint64, bool) {
	b, ok := c.l2.(GenerationBackend)
	if !ok {
		return 0, false
	}
	rc, cancel := redisContext(ctx)
	g, err := b.Generation(rc, n)
	cancel()
	if err != nil {
		recordCounter(metricRedisReadErrors, n)
		return 0, false
	}
	return g, true
}

// resyncNamespace adopts Redis's current generation for n without notifying
// listeners (the caller notifies). It returns fallback when Redis can't be read.
func (c *Cache) resyncNamespace(ctx context.Context, n string, fallback uint64) uint64 {
	g, ok := c.readAuthoritative(ctx, n)
	if !ok {
		return fallback
	}
	c.setAuthoritative(n, g)
	return g
}

func (c *Cache) notifyListeners(event Invalidation) {
	c.listenersMu.RLock()
	listeners := append([]func(Invalidation){}, c.listeners...)
	c.listenersMu.RUnlock()
	for _, listener := range listeners {
		listener(event)
	}
}
func (c *Cache) applyGeneration(n string, g uint64) {
	c.mu.Lock()
	old, known := c.generations[n], c.known[n]
	if known && g < old {
		c.mu.Unlock()
		return
	}
	c.generations[n] = g
	c.known[n] = true
	c.mu.Unlock()
	if (known && old != g) || (!known && g != 0) {
		c.l1.DeletePrefix(namespacePrefix(n))
	}
}

// Resync is allowed to observe a lower value only when Redis lost the
// generation key (normally together with its volatile cache data). In that
// exceptional case reset local state and make the loss visible instead of
// retaining an unreachable generation forever.
//
// A higher value found this way means a Pub/Sub invalidation was missed, so
// listeners (SSE clients) are notified for it too — otherwise they would only
// learn about the change on their next reconnect.
func (c *Cache) applyAuthoritativeGeneration(n string, g uint64) {
	if c.setAuthoritative(n, g) {
		c.notifyListeners(Invalidation{Namespace: n, Generation: g})
	}
}

// setAuthoritative applies g as Redis's truth and reports whether a
// previously known generation changed.
func (c *Cache) setAuthoritative(n string, g uint64) bool {
	c.mu.Lock()
	old, known := c.generations[n], c.known[n]
	if known && g < old {
		c.generations[n] = g
		c.mu.Unlock()
		c.l1.DeletePrefix(namespacePrefix(n))
		return true
	}
	c.mu.Unlock()
	c.applyGeneration(n, g)
	return known && g > old
}
func generationKey(n string) string   { return "cachegen:" + n }
func namespacePrefix(n string) string { return redisx.CachePrefix + n + ":" + schemaVersion + ":" }
func redisContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, RedisTimeout)
}
