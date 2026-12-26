package cachex

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/cache"
	"github.com/stretchr/testify/require"
)

// recordingDistributed extends fakeDistributed with per-namespace INCR
// failures, a published-event log and a "Redis restarted" switch.
type recordingDistributed struct {
	*fakeDistributed
	mu        sync.Mutex
	incrErr   map[string]error
	published []Invalidation
}

func newRecordingDistributed() *recordingDistributed {
	return &recordingDistributed{fakeDistributed: newFakeDistributed(), incrErr: map[string]error{}}
}

func (r *recordingDistributed) IncrementGeneration(ctx context.Context, namespace string) (uint64, error) {
	r.mu.Lock()
	err := r.incrErr[namespace]
	r.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return r.fakeDistributed.IncrementGeneration(ctx, namespace)
}

func (r *recordingDistributed) PublishInvalidation(ctx context.Context, event Invalidation) error {
	r.mu.Lock()
	r.published = append(r.published, event)
	r.mu.Unlock()
	return r.fakeDistributed.PublishInvalidation(ctx, event)
}

func (r *recordingDistributed) restart() {
	r.genMu.Lock()
	r.generations = make(map[string]uint64)
	r.genMu.Unlock()
}

func (r *recordingDistributed) setGeneration(namespace string, g uint64) {
	r.genMu.Lock()
	r.generations[namespace] = g
	r.genMu.Unlock()
}

// A Bust that lands while the origin is loading must not let the pre-bust
// result be cached under the post-bust generation.
func TestGetOrLoadDropsResultWhenBustLandsMidLoad(t *testing.T) {
	redis := newRecordingDistributed()
	c := New(cache.NewStore(), redis)
	ctx := context.Background()

	data, err := c.GetOrLoad(ctx, "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) {
			require.NoError(t, c.Bust(ctx, "agents")) // mutation commits mid-load
			return []byte("pre-bust"), true, nil
		})
	require.NoError(t, err)
	require.Equal(t, []byte("pre-bust"), data, "the caller still gets its own load")

	_, ok := c.Get(ctx, "agents", "list", time.Minute)
	require.False(t, ok, "pre-bust data must not be served after the bust")
	_, stored := redis.stored(keyForGeneration("agents", 1, "list"))
	require.False(t, stored, "pre-bust data must not reach L2 under the new generation")
}

// The loader is shared by every coalesced caller, so the first caller going
// away must not cancel it for the others.
func TestGetOrLoadLoaderSurvivesFirstCallerCancel(t *testing.T) {
	c := New(cache.NewStore(), newFakeRedis())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var loadCtxErr error
	_, err := c.GetOrLoad(ctx, "agents", "list", time.Minute,
		func(loadCtx context.Context) ([]byte, bool, error) {
			loadCtxErr = loadCtx.Err()
			return []byte("v"), true, nil
		})
	require.NoError(t, err)
	require.NoError(t, loadCtxErr)
}

// Only the namespace whose INCR failed is skipped — and no namespace may ever
// publish generation 0 (peers that never saw it would pin it to 0).
func TestBustNeverPublishesGenerationZeroForFailedNamespaces(t *testing.T) {
	redis := newRecordingDistributed()
	redis.incrErr["guilds"] = errors.New("redis down")
	redis.incrErr["toolsets"] = errors.New("redis down")
	c := New(cache.NewStore(), redis)

	err := c.Bust(context.Background(), "agents", "guilds", "toolsets")
	require.Error(t, err)
	redis.mu.Lock()
	defer redis.mu.Unlock()
	require.Equal(t, []Invalidation{{Namespace: "agents", Generation: 1}}, redis.published)
}

// After Redis restarts, INCR restarts from 1. The busting process must adopt
// Redis's counter instead of ignoring it as "older".
func TestBustAfterRedisRestartAdoptsRedisGeneration(t *testing.T) {
	redis := newRecordingDistributed()
	c := New(cache.NewStore(), redis)
	ctx := context.Background()
	redis.setGeneration("agents", 57)
	_, err := c.GetOrLoad(ctx, "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)

	redis.restart()
	require.NoError(t, c.Bust(ctx, "agents"))
	g, known := c.localGeneration("agents")
	require.True(t, known)
	require.Equal(t, uint64(1), g)
	_, ok := c.Get(ctx, "agents", "list", time.Minute)
	require.False(t, ok)
}

// A peer receiving a lower generation (Redis restart) re-reads Redis instead
// of ignoring the event until the next periodic resync.
func TestLowerInvalidationTriggersAuthoritativeResync(t *testing.T) {
	redis := newRecordingDistributed()
	c := New(cache.NewStore(), redis)
	ctx := context.Background()
	redis.setGeneration("agents", 57)
	_, err := c.GetOrLoad(ctx, "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)

	var notified []Invalidation
	c.AddInvalidationListener(func(e Invalidation) { notified = append(notified, e) })
	redis.restart()
	redis.setGeneration("agents", 1)
	c.applyInvalidation(ctx, Invalidation{Namespace: "agents", Generation: 1})

	g, _ := c.localGeneration("agents")
	require.Equal(t, uint64(1), g)
	require.Equal(t, []Invalidation{{Namespace: "agents", Generation: 1}}, notified)
	_, ok := c.Get(ctx, "agents", "list", time.Minute)
	require.False(t, ok)
}

// Out-of-order delivery (5 after 6) must not move a process backwards when
// Redis still says 6.
func TestOutOfOrderLowerInvalidationKeepsNewerGeneration(t *testing.T) {
	redis := newRecordingDistributed()
	c := New(cache.NewStore(), redis)
	ctx := context.Background()
	redis.setGeneration("agents", 6)
	c.applyInvalidation(ctx, Invalidation{Namespace: "agents", Generation: 6})
	c.applyInvalidation(ctx, Invalidation{Namespace: "agents", Generation: 5})
	g, _ := c.localGeneration("agents")
	require.Equal(t, uint64(6), g)
}

// A generation increase found only by Resync (the Pub/Sub event was missed)
// must reach listeners — they feed SSE clients.
func TestResyncNotifiesListenersOfMissedIncrease(t *testing.T) {
	redis := newRecordingDistributed()
	c := New(cache.NewStore(), redis)
	ctx := context.Background()
	_, err := c.GetOrLoad(ctx, "agents", "list", time.Minute,
		func(context.Context) ([]byte, bool, error) { return []byte("old"), true, nil })
	require.NoError(t, err)

	var notified []Invalidation
	c.AddInvalidationListener(func(e Invalidation) { notified = append(notified, e) })
	redis.setGeneration("agents", 3) // another process busted; event missed
	require.NoError(t, c.Resync(ctx))
	require.Equal(t, []Invalidation{{Namespace: "agents", Generation: 3}}, notified)

	require.NoError(t, c.Resync(ctx))
	require.Len(t, notified, 1, "an unchanged generation must not notify again")
}
