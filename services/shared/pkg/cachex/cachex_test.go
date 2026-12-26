package cachex

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/cache"
	"github.com/stretchr/testify/require"
)

type fakeRedis struct {
	mu       sync.Mutex
	values   map[string]fakeValue
	getErr   error
	setErr   error
	setCalls int
}

type fakeValue struct {
	data   []byte
	expiry time.Time
}

type fakeDistributed struct {
	*fakeRedis
	genMu          sync.Mutex
	generations    map[string]uint64
	subs           []chan Invalidation
	subscribeCalls int
}

func newFakeDistributed() *fakeDistributed {
	return &fakeDistributed{fakeRedis: newFakeRedis(), generations: make(map[string]uint64)}
}

func (f *fakeDistributed) Generation(_ context.Context, namespace string) (uint64, error) {
	f.genMu.Lock()
	defer f.genMu.Unlock()
	return f.generations[namespace], nil
}

func (f *fakeDistributed) IncrementGeneration(_ context.Context, namespace string) (uint64, error) {
	f.genMu.Lock()
	defer f.genMu.Unlock()
	f.generations[namespace]++
	return f.generations[namespace], nil
}

func (f *fakeDistributed) PublishInvalidation(_ context.Context, event Invalidation) error {
	f.genMu.Lock()
	defer f.genMu.Unlock()
	for _, sub := range f.subs {
		sub <- event
	}
	return nil
}

func (f *fakeDistributed) Subscribe(_ context.Context, _ string) (RedisSubscription, error) {
	f.genMu.Lock()
	defer f.genMu.Unlock()
	f.subscribeCalls++
	if f.subscribeCalls == 1 {
		return failingSubscription{}, nil
	}
	ch := make(chan Invalidation, 8)
	f.subs = append(f.subs, ch)
	return fakeSubscription{ch: ch}, nil
}

type fakeSubscription struct{ ch <-chan Invalidation }

func (s fakeSubscription) Receive(ctx context.Context, timeout time.Duration) (*Invalidation, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case event := <-s.ch:
		return &event, nil
	case <-timer.C:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (fakeSubscription) Close() error { return nil }

type failingSubscription struct{}

func (failingSubscription) Receive(context.Context, time.Duration) (*Invalidation, error) {
	return nil, errors.New("subscription disconnected")
}

func (failingSubscription) Close() error { return nil }

func newFakeRedis() *fakeRedis {
	return &fakeRedis{values: make(map[string]fakeValue)}
}

func (f *fakeRedis) Get(_ context.Context, key string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return nil, f.getErr
	}
	v, ok := f.values[key]
	if !ok || !time.Now().Before(v.expiry) {
		delete(f.values, key)
		return nil, errors.New("redis: nil")
	}
	return append([]byte(nil), v.data...), nil
}

func (f *fakeRedis) Set(_ context.Context, key string, data []byte, ttl time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setCalls++
	if f.setErr != nil {
		return f.setErr
	}
	f.values[key] = fakeValue{data: append([]byte(nil), data...), expiry: time.Now().Add(ttl)}
	return nil
}

func (f *fakeRedis) DeletePrefix(_ context.Context, prefix string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for key := range f.values {
		if strings.HasPrefix(key, prefix) {
			delete(f.values, key)
		}
	}
	return nil
}

func (f *fakeRedis) stored(key string) (fakeValue, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.values[key]
	return v, ok
}

func TestCacheL1Hit(t *testing.T) {
	l1 := cache.NewStore()
	redis := newFakeRedis()
	c := New(l1, redis)
	l1.Set(Key("agents", "list"), []byte("l1"), time.Minute)

	data, ok := c.Get(context.Background(), "agents", "list", time.Minute)
	require.True(t, ok)
	require.Equal(t, []byte("l1"), data)
	fake, exists := redis.stored(Key("agents", "list"))
	require.False(t, exists)
	require.Zero(t, fake)
}

func TestCacheL2HitPopulatesL1(t *testing.T) {
	l1 := cache.NewStore()
	redis := newFakeRedis()
	c := New(l1, redis)
	redis.values[Key("agents", "list")] = fakeValue{data: []byte("l2"), expiry: time.Now().Add(time.Minute)}

	data, ok := c.Get(context.Background(), "agents", "list", time.Minute)
	require.True(t, ok)
	require.Equal(t, []byte("l2"), data)
	data, ok = l1.Get(Key("agents", "list"))
	require.True(t, ok)
	require.Equal(t, []byte("l2"), data)
}

func TestGetOrLoadOriginMissCachesResult(t *testing.T) {
	redis := newFakeRedis()
	c := New(cache.NewStore(), redis)
	var loads atomic.Int32

	data, err := c.GetOrLoad(context.Background(), "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) {
			loads.Add(1)
			return []byte("origin"), true, nil
		})
	require.NoError(t, err)
	require.Equal(t, []byte("origin"), data)
	require.Equal(t, int32(1), loads.Load())
	require.NotEmpty(t, redis.values[Key("agents", "list")])
}

func TestLoaderErrorDoesNotCache(t *testing.T) {
	redis := newFakeRedis()
	c := New(cache.NewStore(), redis)
	wantErr := errors.New("origin failed")

	data, err := c.GetOrLoad(context.Background(), "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("bad"), true, wantErr })
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, data)
	require.Equal(t, 0, redis.setCalls)
	_, ok := c.Get(context.Background(), "agents", "list", time.Minute)
	require.False(t, ok)
}

func TestRedisDownFailsOpenToOriginAndL1(t *testing.T) {
	redis := newFakeRedis()
	redis.getErr = errors.New("redis down")
	redis.setErr = errors.New("redis down")
	c := New(cache.NewStore(), redis)

	data, err := c.GetOrLoad(context.Background(), "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("origin"), true, nil })
	require.NoError(t, err)
	require.Equal(t, []byte("origin"), data)
	data, ok := c.Get(context.Background(), "agents", "list", time.Minute)
	require.True(t, ok)
	require.Equal(t, []byte("origin"), data)
}

func TestTTLExpiration(t *testing.T) {
	redis := newFakeRedis()
	c := New(cache.NewStore(), redis)

	_, err := c.GetOrLoad(context.Background(), "agents", "list", 15*time.Millisecond,
		func(context.Context) ([]byte, bool, error) { return []byte("value"), true, nil })
	require.NoError(t, err)
	time.Sleep(25 * time.Millisecond)
	_, ok := c.Get(context.Background(), "agents", "list", time.Minute)
	require.False(t, ok)
}

func TestSingleflightCallsLoaderOnce(t *testing.T) {
	redis := newFakeRedis()
	c := New(cache.NewStore(), redis)
	var loads atomic.Int32
	start := make(chan struct{})
	release := make(chan struct{})
	const callers = 20
	results := make(chan []byte, callers)
	errorsCh := make(chan error, callers)

	for i := 0; i < callers; i++ {
		go func() {
			data, err := c.GetOrLoad(context.Background(), "agents", "same", time.Minute,
				func(context.Context) ([]byte, bool, error) {
					loads.Add(1)
					close(start)
					<-release
					return []byte("one"), true, nil
				})
			results <- data
			errorsCh <- err
		}()
	}
	<-start
	time.Sleep(10 * time.Millisecond)
	close(release)
	for i := 0; i < callers; i++ {
		require.NoError(t, <-errorsCh)
		require.Equal(t, []byte("one"), <-results)
	}
	require.Equal(t, int32(1), loads.Load())
}

func TestKeyUsesCacheNamespaceAndSchemaVersion(t *testing.T) {
	key := Key("library:0xabc", "page=1")
	require.True(t, strings.HasPrefix(key, "cache:library:0xabc:v1:"))
	require.NotContains(t, key, "ratelimit:")
	require.NotContains(t, key, "page=1")
}

func TestLogicalKeysRemainDistinct(t *testing.T) {
	require.NotEqual(t, Key("agents", "search=redis|page=1|limit=20"), Key("agents", "search=redis|page=2|limit=20"))
	require.NotEqual(t, Key("agents", "search=redis|page=1|limit=20"), Key("agents", "search=go|page=1|limit=20"))
	require.NotEqual(t, Key("agents", "search=redis|page=1|limit=20"), Key("trending", "top6"))
}

func TestBustClearsL1(t *testing.T) {
	l1 := cache.NewStore()
	redis := newFakeRedis()
	c := New(l1, redis)
	key := Key("agents", "page=1")
	data := []byte("value")
	l1.Set(key, data, time.Minute)
	redis.Set(context.Background(), key, data, time.Minute)

	require.NoError(t, c.Bust(context.Background(), "agents"))
	_, ok := l1.Get(key)
	require.False(t, ok)
}

func TestGenerationAndOldKeyIsolation(t *testing.T) {
	redis := newFakeDistributed()
	c := New(cache.NewStore(), redis)
	generation, err := redis.Generation(context.Background(), "agents")
	require.NoError(t, err)
	require.Zero(t, generation)
	_, err = c.GetOrLoad(context.Background(), "agents", "same", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)
	require.Equal(t, uint64(1), mustIncrement(t, redis, "agents"))
	require.NoError(t, c.Bust(context.Background(), "agents"))
	data, err := c.GetOrLoad(context.Background(), "agents", "same", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("new"), true, nil })
	require.NoError(t, err)
	require.Equal(t, []byte("new"), data)
	require.NotEqual(t, Key("agents", "same"), keyForGeneration("agents", 2, "same"))
}

func TestConcurrentGenerationIncrementsAreAtomic(t *testing.T) {
	redis := newFakeDistributed()
	const callers = 32
	results := make(chan uint64, callers)
	for i := 0; i < callers; i++ {
		go func() {
			generation, err := redis.IncrementGeneration(context.Background(), "agents")
			require.NoError(t, err)
			results <- generation
		}()
	}
	seen := make(map[uint64]bool, callers)
	for i := 0; i < callers; i++ {
		seen[<-results] = true
	}
	require.Len(t, seen, callers)
	final, err := redis.Generation(context.Background(), "agents")
	require.NoError(t, err)
	require.Equal(t, uint64(callers), final)
}

func mustIncrement(t *testing.T, redis *fakeDistributed, namespace string) uint64 {
	t.Helper()
	g, err := redis.IncrementGeneration(context.Background(), namespace)
	require.NoError(t, err)
	return g
}

func TestPubSubInvalidatesOtherInstanceL1(t *testing.T) {
	redis := newFakeDistributed()
	first := New(cache.NewStore(), redis)
	second := New(cache.NewStore(), redis)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.NoError(t, second.StartSubscriber(ctx))
	_, err := second.GetOrLoad(ctx, "agents", "same", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)
	require.NoError(t, first.Bust(ctx, "agents"))
	require.Eventually(t, func() bool {
		_, ok := second.l1.Get(keyForGeneration("agents", 0, "same"))
		return !ok
	}, time.Second, 5*time.Millisecond)
}

func TestResyncRecoversMissedInvalidation(t *testing.T) {
	ResetForTest()
	redis := newFakeDistributed()
	first := New(cache.NewStore(), redis)
	second := New(cache.NewStore(), redis)
	_, err := second.GetOrLoad(context.Background(), "agents", "same", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)
	require.NoError(t, first.Bust(context.Background(), "agents"))
	require.NoError(t, second.Resync(context.Background()))
	_, ok := second.l1.Get(keyForGeneration("agents", 0, "same"))
	require.False(t, ok)
	require.GreaterOrEqual(t, Snapshot().Counters[metricGenerationResyncs]["agents"], uint64(1))
}

func TestSubscriberReconnectsAfterDisconnect(t *testing.T) {
	ResetForTest()
	redis := newFakeDistributed()
	first := New(cache.NewStore(), redis)
	second := New(cache.NewStore(), redis)
	_, err := second.GetOrLoad(context.Background(), "agents", "same", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.NoError(t, second.StartSubscriber(ctx))
	require.Eventually(t, func() bool {
		redis.genMu.Lock()
		calls := redis.subscribeCalls
		redis.genMu.Unlock()
		return calls >= 2
	}, time.Second, 5*time.Millisecond)
	require.GreaterOrEqual(t, Snapshot().Counters[metricSubscriberReconnects]["all"], uint64(1))
	require.GreaterOrEqual(t, Snapshot().Counters[metricRedisPubSubErrors]["all"], uint64(1))
	require.NoError(t, first.Bust(ctx, "agents"))
	require.Eventually(t, func() bool {
		_, ok := second.l1.Get(keyForGeneration("agents", 0, "same"))
		return !ok
	}, time.Second, 5*time.Millisecond)
}

func TestCacheMetricsRecordHitsMissesOriginAndSingleflight(t *testing.T) {
	ResetForTest()
	redis := newFakeRedis()
	c := New(cache.NewStore(), redis)
	_, ok := c.Get(context.Background(), "agents", "missing", time.Minute)
	require.False(t, ok)
	_, err := c.GetOrLoad(context.Background(), "agents", "loaded", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("origin"), true, nil })
	require.NoError(t, err)
	_, ok = c.Get(context.Background(), "agents", "loaded", time.Minute)
	require.True(t, ok)
	snapshot := Snapshot()
	require.Equal(t, uint64(2), snapshot.Counters[metricMisses]["agents"])
	require.Equal(t, uint64(1), snapshot.Counters[metricOriginLoads]["agents"])
	require.Equal(t, uint64(1), snapshot.Counters[metricSets]["agents"])
	require.GreaterOrEqual(t, snapshot.Counters[metricL1Hits]["agents"], uint64(1))
	require.NotEmpty(t, snapshot.Latencies[metricL1Latency]["agents"])
	require.NotEmpty(t, snapshot.Latencies[metricOriginLatency]["agents"])
}

func TestCacheMetricsBoundNamespaceLabels(t *testing.T) {
	ResetForTest()
	RecordBypass("wallet=0x123456")
	snapshot := Snapshot()
	require.Equal(t, uint64(1), snapshot.Counters[metricBypasses]["other"])
	require.NotContains(t, snapshot.Counters[metricBypasses], "wallet=0x123456")
}

func TestCacheMetricsRecordRedisErrorsAndBust(t *testing.T) {
	ResetForTest()
	redis := newFakeDistributed()
	redis.getErr = errors.New("redis down")
	redis.setErr = errors.New("redis down")
	c := New(cache.NewStore(), redis)
	_, ok := c.Get(context.Background(), "guilds", "list", time.Minute)
	require.False(t, ok)
	_ = c.Set(context.Background(), "guilds", "list", []byte("value"), time.Minute)
	// Generation remains available in this fake, so Bust reaches the publish path.
	require.NoError(t, c.Bust(context.Background(), "guilds"))
	snapshot := Snapshot()
	require.Equal(t, uint64(1), snapshot.Counters[metricRedisReadErrors]["guilds"])
	require.Equal(t, uint64(1), snapshot.Counters[metricRedisWriteErrors]["guilds"])
	require.Equal(t, uint64(1), snapshot.Counters[metricBusts]["guilds"])
	require.NotEmpty(t, snapshot.Latencies[metricBustLatency]["guilds"])
}
