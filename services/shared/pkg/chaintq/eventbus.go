// Announces new chain events inside the process.

package chaintq

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/agenttale/shared/pkg/embassyports"
)

// EventBus is the in-process "Go channel event bus" of plan F-CHN-04
// (embassyports.IFinalizedEvents). The projector publishes an event only AFTER
// its database transaction committed, and only the first time the log is seen,
// so a subscriber gets each finalized event at most once. Delivery is a
// notification, not the record: a subscriber that falls behind its buffer
// loses events (counted in Dropped) and must re-read the projection tables.
type EventBus struct {
	mu      sync.RWMutex
	subs    map[*subscription]struct{}
	buffer  int
	dropped atomic.Int64
	highest atomic.Uint64

	// Checkpoint, when set, reads the listener's persisted position
	// (Listener.LastProcessed); without it GetCheckpoint reports the highest
	// block published in this process.
	Checkpoint func(ctx context.Context) (uint64, error)
}

type subscription struct {
	ch     chan embassyports.ChainEvent
	filter embassyports.EventFilter
	once   sync.Once
}

// DefaultEventBuffer is each subscriber's channel capacity.
const DefaultEventBuffer = 256

// NewEventBus returns a bus; buffer <= 0 uses DefaultEventBuffer.
func NewEventBus(buffer int) *EventBus {
	if buffer <= 0 {
		buffer = DefaultEventBuffer
	}
	return &EventBus{subs: map[*subscription]struct{}{}, buffer: buffer}
}

var _ embassyports.IFinalizedEvents = (*EventBus)(nil)

// Subscribe returns a channel of events matching f (contracts and event
// types, case-insensitive; empty = all) and a cancel func. SDD Table 32 takes
// only eventTypes; the contract filter is a deliberate extension. The channel
// closes on cancel or when ctx ends.
func (b *EventBus) Subscribe(ctx context.Context, f embassyports.EventFilter) (<-chan embassyports.ChainEvent, func()) {
	s := &subscription{ch: make(chan embassyports.ChainEvent, b.buffer), filter: f}
	b.mu.Lock()
	b.subs[s] = struct{}{}
	b.mu.Unlock()
	cancel := func() {
		s.once.Do(func() {
			b.mu.Lock()
			delete(b.subs, s)
			b.mu.Unlock()
			close(s.ch)
		})
	}
	go func() {
		<-ctx.Done()
		cancel()
	}()
	return s.ch, cancel
}

// Publish delivers ev to every matching subscriber without blocking.
func (b *EventBus) Publish(ev embassyports.ChainEvent) {
	for {
		h := b.highest.Load()
		if ev.BlockNumber <= h || b.highest.CompareAndSwap(h, ev.BlockNumber) {
			break
		}
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for s := range b.subs {
		if !matches(s.filter, ev) {
			continue
		}
		select {
		case s.ch <- ev:
		default:
			b.dropped.Add(1)
		}
	}
}

// GetCheckpoint returns the last processed finalized block (SDD Table 32).
func (b *EventBus) GetCheckpoint(ctx context.Context) (uint64, error) {
	if b.Checkpoint != nil {
		return b.Checkpoint(ctx)
	}
	return b.highest.Load(), nil
}

// Dropped counts events a slow subscriber missed.
func (b *EventBus) Dropped() int64 { return b.dropped.Load() }

func matches(f embassyports.EventFilter, ev embassyports.ChainEvent) bool {
	return inList(f.Contracts, ev.Contract) && inList(f.Events, ev.Event)
}

func inList(list []string, v string) bool {
	if len(list) == 0 {
		return true
	}
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}
