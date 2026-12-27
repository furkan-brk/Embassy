// Delivers outbox events, with retries and a dead state.

package outbox

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Relay defaults. Twenty-five attempts on this schedule span roughly three
// hours of backoff, long enough to ride out a Temporal restart or a short
// outage; past that the event goes dead and waits for Requeue.
const (
	DefaultInterval        = time.Second
	DefaultBatchSize       = 50
	DefaultMaxAttempts     = 25
	DefaultHandlerTimeout  = 30 * time.Second
	DefaultLease           = 2 * time.Minute
	DefaultRetainDelivered = 7 * 24 * time.Hour

	baseBackoff           = 2 * time.Second
	maxBackoff            = 10 * time.Minute
	backoffJitterFraction = 0.2
	pruneEvery            = time.Hour
)

// Handler delivers one event. Returning nil marks it delivered; wrapping the
// error in Permanent marks it dead; any other error retries it with backoff.
// A handler can see the same event more than once (see the package comment),
// so it must be idempotent.
type Handler func(ctx context.Context, ev Event) error

// Options tunes a Relay. Zero fields take the Default* values.
type Options struct {
	// OnOutcome runs only after the claim owner persisted a delivery, retry or dead letter.
	OnOutcome func(topic string, id uint, state string)
	// Interval is how often the relay polls when nothing wakes it sooner.
	Interval time.Duration
	// BatchSize caps how many events one sweep claims.
	BatchSize int
	// MaxAttempts is how many deliveries an event gets before it goes dead.
	MaxAttempts int
	// HandlerTimeout bounds a single handler call.
	HandlerTimeout time.Duration
	// Lease is how long a claim keeps other relays off an event. It must
	// outlast HandlerTimeout, or a slow handler's event is handed out again
	// while the first call is still running; NewRelay stretches it if not.
	Lease time.Duration
	// RetainDelivered is how long delivered events are kept before being
	// pruned. Negative disables pruning. Dead events are never pruned.
	RetainDelivered time.Duration
	// BaseBackoff / MaxBackoff shape the retry schedule (doubling, ±20%);
	// zero keeps 2 s / 10 min. The peer outbox uses 30 s / 30 min (F-FED-02).
	BaseBackoff time.Duration
	MaxBackoff  time.Duration
}

func (o Options) withDefaults() Options {
	if o.Interval <= 0 {
		o.Interval = DefaultInterval
	}
	if o.BatchSize <= 0 {
		o.BatchSize = DefaultBatchSize
	}
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = DefaultMaxAttempts
	}
	if o.HandlerTimeout <= 0 {
		o.HandlerTimeout = DefaultHandlerTimeout
	}
	if o.Lease <= 0 {
		o.Lease = DefaultLease
	}
	if o.Lease <= o.HandlerTimeout {
		o.Lease = 2 * o.HandlerTimeout
	}
	if o.RetainDelivered == 0 {
		o.RetainDelivered = DefaultRetainDelivered
	}
	if o.BaseBackoff <= 0 {
		o.BaseBackoff = baseBackoff
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = maxBackoff
	}
	return o
}

// Relay is the outbox pump: it claims due events for the topics it has
// handlers for, hands each to its handler, and records the outcome.
//
// Several relays may run against the same table, in one process or many.
// Each only claims the topics it handles, so services sharing a database
// leave each other's events alone, and two relays handling the same topic
// never deliver one event concurrently: a claim is a conditional update on
// the attempt counter, so only one of them can win it.
type Relay struct {
	db       *gorm.DB
	handlers map[string]Handler
	topics   []string
	opts     Options
	wake     chan struct{}

	// now is the relay's clock; tests move it forward to make retries due.
	now       func() time.Time
	lastPrune time.Time
}

// NewRelay builds a relay over db for the given topic → handler map. The map
// is copied; handlers cannot be added once the relay exists.
func NewRelay(db *gorm.DB, handlers map[string]Handler, opts Options) *Relay {
	r := &Relay{
		db:       db,
		handlers: make(map[string]Handler, len(handlers)),
		opts:     opts.withDefaults(),
		wake:     make(chan struct{}, 1),
		now:      time.Now,
	}
	for topic, h := range handlers {
		if h == nil {
			continue
		}
		r.handlers[topic] = h
		r.topics = append(r.topics, topic)
	}
	return r
}

// Notify asks a running relay to sweep now instead of at the next tick. It
// never blocks; call it after committing a transaction that emitted events.
func (r *Relay) Notify() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// Run sweeps until ctx is cancelled: once at start, then on every tick or
// Notify. Sweep errors are logged and the loop carries on; a failing database
// must not stop the relay for good.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.opts.Interval)
	defer ticker.Stop()
	for {
		r.drain(ctx)
		r.maybePrune()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-r.wake:
		}
	}
}

// drain sweeps until a sweep comes back short of a full batch, so a backlog
// clears without waiting a tick per batch.
func (r *Relay) drain(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := r.Sweep(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("[outbox] sweep: %v", err)
			}
			return
		}
		if n < r.opts.BatchSize {
			return
		}
	}
}

// Sweep claims one batch of due events, delivers them, and returns how many
// it claimed. It fails only when the claim itself fails; per-event failures
// are recorded on the event.
func (r *Relay) Sweep(ctx context.Context) (int, error) {
	claimed, err := r.claim(ctx)
	if err != nil {
		return 0, err
	}
	for _, row := range claimed {
		r.deliver(ctx, row)
	}
	return len(claimed), nil
}

// claim takes up to a batch of due events. Taking an event bumps its attempt
// counter and pushes its next attempt out by the lease, both in one update
// that only applies if the counter still holds the value this relay read. A
// relay that lost the race to another one affects no row and skips the event.
//
// On postgres the read also takes FOR UPDATE SKIP LOCKED, so relays sharing
// the table pass over each other's rows instead of queueing behind them.
// sqlite has no row locks (and one writer at a time anyway); there the
// conditional update alone keeps a claim exclusive.
func (r *Relay) claim(ctx context.Context) ([]models.OutboxEvent, error) {
	return r.claimAggregate(ctx, "")
}

// DeliverAggregate attempts only due records of this aggregate. It shares the
// normal relay's lease, crash recovery and retry path. This keeps synchronous
// callers from waiting on unrelated work or bypassing the outbox.
func (r *Relay) DeliverAggregate(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("outbox: aggregate id required")
	}
	rows, err := r.claimAggregate(ctx, id)
	if err != nil {
		return err
	}
	for _, row := range rows {
		r.deliver(ctx, row)
	}
	return nil
}

func (r *Relay) claimAggregate(ctx context.Context, id string) ([]models.OutboxEvent, error) {
	if len(r.topics) == 0 {
		return nil, nil
	}
	now := r.now().UTC()
	leaseUntil := now.Add(r.opts.Lease)

	var claimed []models.OutboxEvent
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Where("state = ? AND topic IN ? AND next_attempt_at <= ?",
			models.OutboxStatePending, r.topics, now).
			Order("id").
			Limit(r.opts.BatchSize)
		if id != "" {
			q = q.Where("aggregate_id = ?", id)
		}
		if tx.Dialector.Name() == "postgres" {
			q = q.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		}
		var due []models.OutboxEvent
		if err := q.Find(&due).Error; err != nil {
			return fmt.Errorf("outbox: list due events: %w", err)
		}

		claimed = claimed[:0]
		for _, row := range due {
			res := tx.Model(&models.OutboxEvent{}).
				Where("id = ? AND state = ? AND attempts = ?", row.ID, models.OutboxStatePending, row.Attempts).
				Updates(map[string]any{
					"attempts":        row.Attempts + 1,
					"next_attempt_at": leaseUntil,
				})
			if res.Error != nil {
				return fmt.Errorf("outbox: claim event %d: %w", row.ID, res.Error)
			}
			if res.RowsAffected == 1 {
				row.Attempts++
				row.NextAttemptAt = leaseUntil
				claimed = append(claimed, row)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

// deliver runs one claimed event through its handler and records the result.
func (r *Relay) deliver(ctx context.Context, row models.OutboxEvent) {
	if row.Attempts > r.opts.MaxAttempts {
		// The previous claim used the last attempt and never reported back
		// (the process died mid-call); there is no attempt left to give.
		r.markDead(row, fmt.Errorf("gave up after %d attempts; the last one never reported back", r.opts.MaxAttempts))
		return
	}

	handlerCtx, cancel := context.WithTimeout(ctx, r.opts.HandlerTimeout)
	err := callHandler(handlerCtx, r.handlers[row.Topic], toEvent(row))
	cancel()

	switch {
	case err == nil:
		r.markDelivered(row)
	case isPermanent(err):
		r.markDead(row, err)
	case row.Attempts >= r.opts.MaxAttempts:
		r.markDead(row, err)
	default:
		r.markRetry(row, err)
	}
}

// callHandler runs h, turning a panic into an ordinary (retryable) error so a
// bad event cannot take the relay down with it.
func callHandler(ctx context.Context, h Handler, ev Event) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("handler panicked: %v", rec)
		}
	}()
	return h(ctx, ev)
}

func toEvent(row models.OutboxEvent) Event {
	return Event{
		ID:          row.ID,
		Topic:       row.Topic,
		AggregateID: row.AggregateID,
		Payload:     []byte(row.Payload),
		Attempt:     row.Attempts,
		CreatedAt:   row.CreatedAt,
	}
}

func (r *Relay) markDelivered(row models.OutboxEvent) {
	now := r.now().UTC()
	r.record(row, map[string]any{
		"state":        models.OutboxStateDelivered,
		"delivered_at": now,
		"last_error":   "",
	})
}

func (r *Relay) markDead(row models.OutboxEvent, cause error) {
	log.Printf("[outbox] %s event %d (aggregate %s) is dead after %d attempt(s): %v",
		row.Topic, row.ID, row.AggregateID, row.Attempts, cause)
	r.record(row, map[string]any{
		"state":      models.OutboxStateDead,
		"last_error": cause.Error(),
	})
}

func (r *Relay) markRetry(row models.OutboxEvent, cause error) {
	r.record(row, map[string]any{
		"next_attempt_at": r.now().UTC().Add(backoffWith(row.Attempts, r.opts.BaseBackoff, r.opts.MaxBackoff)),
		"last_error":      cause.Error(),
	})
}

// record writes an outcome, but only onto the claim this relay still holds.
// If the lease ran out and another relay re-claimed the event, the attempt
// counter has moved on and this write matches nothing: the newer claim owns
// the outcome. It deliberately ignores the sweep's context so a shutdown
// mid-sweep still records what already happened.
func (r *Relay) record(row models.OutboxEvent, fields map[string]any) {
	res := r.db.Model(&models.OutboxEvent{}).
		Where("id = ? AND state = ? AND attempts = ?", row.ID, models.OutboxStatePending, row.Attempts).
		Updates(fields)
	if res.Error != nil {
		// The claim lease brings the event back, so nothing is lost.
		log.Printf("[outbox] record outcome of %s event %d: %v", row.Topic, row.ID, res.Error)
	} else if res.RowsAffected == 1 && r.opts.OnOutcome != nil {
		state, _ := fields["state"].(string)
		if state == "" {
			state = models.OutboxStatePending
		}
		r.opts.OnOutcome(row.Topic, row.ID, state)
	}
}

// maybePrune drops delivered events past the retention window, at most once
// an hour.
func (r *Relay) maybePrune() {
	if r.opts.RetainDelivered < 0 {
		return
	}
	now := r.now()
	if now.Sub(r.lastPrune) < pruneEvery {
		return
	}
	r.lastPrune = now
	if _, err := r.prune(now.UTC().Add(-r.opts.RetainDelivered)); err != nil {
		log.Printf("[outbox] prune: %v", err)
	}
}

// prune deletes delivered events whose delivery is older than before. Pending
// and dead events stay whatever their age.
func (r *Relay) prune(before time.Time) (int64, error) {
	res := r.db.Where("state = ? AND delivered_at < ?", models.OutboxStateDelivered, before).
		Delete(&models.OutboxEvent{})
	return res.RowsAffected, res.Error
}

// backoffBase is the deterministic delay after the nth failed attempt: 2s
// doubling per attempt, capped at 10m. Split out from backoff so the schedule
// can be asserted without fighting the jitter.
func backoffBase(attempts int) time.Duration {
	if attempts <= 0 {
		return baseBackoff
	}
	if attempts >= 63 {
		return maxBackoff
	}
	d := baseBackoff << uint(attempts-1)
	if d <= 0 || d > maxBackoff {
		return maxBackoff
	}
	return d
}

// backoff spreads the schedule by ±20% so events that failed together (one
// Temporal outage) do not all come due in the same sweep. The result never
// exceeds maxBackoff.
func backoff(attempts int) time.Duration {
	base := backoffBase(attempts)
	jitter := (rand.Float64()*2 - 1) * backoffJitterFraction
	d := time.Duration(float64(base) * (1 + jitter))
	if d > maxBackoff {
		return maxBackoff
	}
	if d <= 0 {
		return base
	}
	return d
}

// backoffWith is backoff on a custom base/max (Options.BaseBackoff/MaxBackoff).
func backoffWith(attempts int, base, max time.Duration) time.Duration {
	d := base
	if attempts > 0 {
		if attempts >= 63 {
			d = max
		} else if d = base << uint(attempts-1); d <= 0 || d > max {
			d = max
		}
	}
	jitter := (rand.Float64()*2 - 1) * backoffJitterFraction
	out := time.Duration(float64(d) * (1 + jitter))
	if out > max {
		return max
	}
	if out <= 0 {
		return d
	}
	return out
}
