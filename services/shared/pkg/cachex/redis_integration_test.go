package cachex

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/redisx"
	"github.com/redis/go-redis/v9"
)

func realRedisClient(t *testing.T) *redis.Client {
	t.Helper()
	if os.Getenv("REDIS_INTEGRATION") != "1" {
		t.Skip("set REDIS_INTEGRATION=1 to run real Redis integration tests")
	}
	url := os.Getenv("REDIS_INTEGRATION_URL")
	if url == "" {
		url = "redis://127.0.0.1:6379"
	}
	db := 15
	client, err := redisx.NewClient(url, &db)
	if err != nil {
		t.Skipf("Redis URL unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Skipf("Redis unavailable: %v", err)
	}
	return client
}

func TestRealRedisCacheGenerationPubSubAndKeyLoss(t *testing.T) {
	client := realRedisClient(t)
	defer client.Close()
	ctx := context.Background()
	if err := client.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	defer client.FlushDB(ctx)

	first := NewWithRedisClient(cache.NewStore(), client)
	secondClient := redis.NewClient(client.Options())
	defer secondClient.Close()
	second := NewWithRedisClient(cache.NewStore(), secondClient)

	if err := first.Set(ctx, "agents", "integration", []byte("value"), 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if value, ok := second.Get(ctx, "agents", "integration", time.Second); !ok || string(value) != "value" {
		t.Fatalf("real Redis L2 get = %q/%v", value, ok)
	}
	time.Sleep(150 * time.Millisecond)
	if _, ok := second.Get(ctx, "agents", "integration", time.Second); ok {
		t.Fatal("real Redis TTL did not expire")
	}

	listenerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := second.StartSubscriber(listenerCtx); err != nil {
		t.Fatal(err)
	}
	if _, err := second.GetOrLoad(ctx, "agents", "pubsub", time.Minute, func(context.Context) ([]byte, bool, error) {
		return []byte("old"), true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := first.Bust(ctx, "agents"); err != nil {
		t.Fatal(err)
	}
	// Pub/Sub is asynchronous: wait for the event instead of racing it.
	waitForGeneration(t, second, "agents", 1)
	if value, err := second.GetOrLoad(ctx, "agents", "pubsub", time.Minute, func(context.Context) ([]byte, bool, error) {
		return []byte("new"), true, nil
	}); err != nil || string(value) != "new" {
		t.Fatalf("Pub/Sub invalidation result = %q/%v", value, err)
	}

	cancel()
	if err := first.Bust(ctx, "agents"); err != nil {
		t.Fatal(err)
	}
	if err := second.Resync(ctx); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := first.Bust(ctx, "agents"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	generation, err := first.l2.(GenerationBackend).Generation(ctx, "agents")
	if err != nil || generation < 10 {
		t.Fatalf("concurrent generation = %d/%v", generation, err)
	}

	// The dev/prod policy is no persistence for this cache DB. Flushing this
	// isolated integration DB models restart key loss: generation and payload
	// disappear together, so old generation keys cannot be reused.
	if err := client.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	snapshot := second.GenerationSnapshot(ctx, "agents")
	if snapshot["agents"] != 0 {
		t.Fatalf("generation after key loss = %d, want 0", snapshot["agents"])
	}
	if _, ok := second.Get(ctx, "agents", "pubsub", time.Minute); ok {
		t.Fatal("cache value survived simulated Redis restart")
	}
}

func waitForGeneration(t *testing.T, c *Cache, namespace string, want uint64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if g, known := c.localGeneration(namespace); known && g >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	g, _ := c.localGeneration(namespace)
	t.Fatalf("%s generation = %d, want >= %d", namespace, g, want)
}

// go-redis reports an idle Pub/Sub read as a timeout net error. The
// subscriber must treat that as "no message", not as a disconnect — before the
// fix it tore the subscription down and reconnected every second, losing any
// event published in the gap.
func TestRealRedisIdleSubscriberDoesNotReconnect(t *testing.T) {
	client := realRedisClient(t)
	defer client.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ResetForTest()

	subscriber := NewWithRedisClient(cache.NewStore(), client)
	if err := subscriber.StartSubscriber(ctx); err != nil {
		t.Fatal(err)
	}
	// Make the namespace known so a later event is visibly applied.
	subscriber.GenerationSnapshot(ctx, "idle-ns")
	time.Sleep(3500 * time.Millisecond) // > 3 receive timeouts with no traffic

	if n := Snapshot().Counters[metricSubscriberReconnects]["all"]; n != 0 {
		t.Fatalf("idle subscriber reconnected %d times, want 0", n)
	}
	publisherClient := redis.NewClient(client.Options())
	defer publisherClient.Close()
	publisher := NewWithRedisClient(cache.NewStore(), publisherClient)
	before, _ := subscriber.localGeneration("idle-ns")
	if err := publisher.Bust(ctx, "idle-ns"); err != nil {
		t.Fatal(err)
	}
	waitForGeneration(t, subscriber, "idle-ns", before+1)
	_ = client.Del(ctx, generationKey("idle-ns")).Err()
}
