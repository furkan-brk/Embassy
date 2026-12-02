package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyfed"
)

func TestInboundTTLFromEnv(t *testing.T) {
	for _, c := range []struct {
		env  string
		want time.Duration
	}{
		{"", embassyfed.DefaultInboundTTL},
		{"48h", 48 * time.Hour},
		{"10m", embassyfed.DefaultInboundTTL}, // below 1h
		{"soon", embassyfed.DefaultInboundTTL},
	} {
		t.Setenv("EMBASSY_BLOB_TTL", c.env)
		if got := inboundTTLFromEnv(); got != c.want {
			t.Errorf("EMBASSY_BLOB_TTL=%q: got %s want %s", c.env, got, c.want)
		}
	}
}

type fakeSweeper struct {
	mu    sync.Mutex
	calls int
	ttl   time.Duration
}

func (f *fakeSweeper) SweepInbox(_ context.Context, _ time.Time, ttl time.Duration) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.ttl = ttl
	return 1, nil
}

func TestRunInboxSweeper_TicksUntilCancel(t *testing.T) {
	f := &fakeSweeper{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { runInboxSweeper(ctx, f, 72*time.Hour, 5*time.Millisecond); close(done) }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		f.mu.Lock()
		c := f.calls
		f.mu.Unlock()
		if c >= 3 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls < 3 || f.ttl != 72*time.Hour {
		t.Fatalf("calls=%d ttl=%s", f.calls, f.ttl)
	}
}
