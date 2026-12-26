package outbox

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

// recorder is a handler that counts calls per event and fails on demand.
type recorder struct {
	mu    sync.Mutex
	calls map[uint]int
	seen  []Event
	fail  func(ev Event) error
}

func newRecorder() *recorder { return &recorder{calls: map[uint]int{}} }

func (r *recorder) handle(_ context.Context, ev Event) error {
	r.mu.Lock()
	r.calls[ev.ID]++
	r.seen = append(r.seen, ev)
	fail := r.fail
	r.mu.Unlock()
	if fail != nil {
		return fail(ev)
	}
	return nil
}

func (r *recorder) count(id uint) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls[id]
}

// clock is a movable relay clock. It starts a second ahead of the wall clock
// so events emitted after it is created are already due; starting it at
// time.Now() would leave them microseconds in its future on a fine-grained
// clock (Linux) and never due until the test advanced it.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock                   { return &clock{t: time.Now().Add(time.Second)} }
func (c *clock) now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) advance(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func newTestRelay(db *gorm.DB, handlers map[string]Handler, opts Options, c *clock) *Relay {
	r := NewRelay(db, handlers, opts)
	if c != nil {
		r.now = c.now
	}
	return r
}

func emit(t *testing.T, db *gorm.DB, topic, agg string) uint {
	t.Helper()
	if err := Emit(db, topic, agg, map[string]string{"id": agg}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	var ev models.OutboxEvent
	if err := db.Order("id desc").First(&ev).Error; err != nil {
		t.Fatalf("load emitted event: %v", err)
	}
	return ev.ID
}

func load(t *testing.T, db *gorm.DB, id uint) models.OutboxEvent {
	t.Helper()
	var ev models.OutboxEvent
	if err := db.First(&ev, id).Error; err != nil {
		t.Fatalf("load event %d: %v", id, err)
	}
	return ev
}

func sweep(t *testing.T, r *Relay) int {
	t.Helper()
	n, err := r.Sweep(context.Background())
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	return n
}

func TestRelayOutcomeOnlyForCommittedClaim(t *testing.T) {
	db := testutil.NewTestDB(t)
	id := emit(t, db, "peer.send", "42")
	var seen []string
	r := NewRelay(db, map[string]Handler{"peer.send": newRecorder().handle}, Options{OnOutcome: func(topic string, rowID uint, state string) {
		if topic != "peer.send" || rowID != id || load(t, db, id).State != state {
			t.Fatal("invalid outcome")
		}
		seen = append(seen, state)
	}})
	stale := load(t, db, id)
	sweep(t, r)
	r.markDead(stale, errors.New("late response"))
	if len(seen) != 1 || seen[0] != models.OutboxStateDelivered {
		t.Fatalf("got %v", seen)
	}
}

func TestRelay_DeliversOnceAndRecords(t *testing.T) {
	db := testutil.NewTestDB(t)
	rec := newRecorder()
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, nil)

	id := emit(t, db, "agent.created", "42")
	if n := sweep(t, r); n != 1 {
		t.Fatalf("first sweep claimed %d, want 1", n)
	}
	if n := sweep(t, r); n != 0 {
		t.Fatalf("second sweep claimed %d, want 0 (already delivered)", n)
	}

	if got := rec.count(id); got != 1 {
		t.Fatalf("handler ran %d times, want 1", got)
	}
	ev := load(t, db, id)
	if ev.State != models.OutboxStateDelivered || ev.DeliveredAt == nil || ev.Attempts != 1 {
		t.Fatalf("event after delivery = state %q delivered_at %v attempts %d", ev.State, ev.DeliveredAt, ev.Attempts)
	}
	got := rec.seen[0]
	if got.Topic != "agent.created" || got.AggregateID != "42" || got.Attempt != 1 {
		t.Fatalf("handler saw %+v", got)
	}
	var p map[string]string
	if err := got.Decode(&p); err != nil || p["id"] != "42" {
		t.Fatalf("payload decoded to %v (err %v)", p, err)
	}
}

func TestRelay_RetriesWithBackoffThenDelivers(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	rec.fail = func(ev Event) error {
		if ev.Attempt == 1 {
			return errors.New("temporal unavailable")
		}
		return nil
	}
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, c)

	id := emit(t, db, "agent.created", "1")
	sweep(t, r)

	ev := load(t, db, id)
	if ev.State != models.OutboxStatePending || ev.Attempts != 1 || ev.LastError != "temporal unavailable" {
		t.Fatalf("after a failed attempt: state %q attempts %d last_error %q", ev.State, ev.Attempts, ev.LastError)
	}
	wait := ev.NextAttemptAt.Sub(c.now())
	lo := time.Duration(float64(backoffBase(1)) * (1 - backoffJitterFraction))
	if wait < lo-time.Second || wait > backoffBase(1)+time.Second {
		t.Fatalf("retry scheduled %v out, want about %v", wait, backoffBase(1))
	}

	// Not due yet: the backoff holds the event back.
	if n := sweep(t, r); n != 0 {
		t.Fatalf("sweep before the backoff elapsed claimed %d, want 0", n)
	}

	c.advance(time.Minute)
	sweep(t, r)
	ev = load(t, db, id)
	if ev.State != models.OutboxStateDelivered || ev.Attempts != 2 || ev.LastError != "" {
		t.Fatalf("after retry: state %q attempts %d last_error %q", ev.State, ev.Attempts, ev.LastError)
	}
	if got := rec.count(id); got != 2 {
		t.Fatalf("handler ran %d times, want 2", got)
	}
}

func TestRelay_PermanentErrorGoesDeadAtOnce(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	rec.fail = func(Event) error { return Permanent(errors.New("agent row is gone")) }
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, c)

	id := emit(t, db, "agent.created", "1")
	sweep(t, r)
	c.advance(time.Hour)
	sweep(t, r)

	ev := load(t, db, id)
	if ev.State != models.OutboxStateDead || ev.LastError != "agent row is gone" {
		t.Fatalf("state %q last_error %q, want dead with the cause", ev.State, ev.LastError)
	}
	if got := rec.count(id); got != 1 {
		t.Fatalf("handler ran %d times, want 1 (no retry after a permanent error)", got)
	}
}

func TestRelay_GoesDeadAfterMaxAttempts(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	rec.fail = func(Event) error { return errors.New("still down") }
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{MaxAttempts: 3}, c)

	id := emit(t, db, "agent.created", "1")
	for i := 0; i < 10; i++ {
		sweep(t, r)
		c.advance(maxBackoff + time.Minute)
	}

	ev := load(t, db, id)
	if ev.State != models.OutboxStateDead || ev.Attempts != 3 || ev.LastError != "still down" {
		t.Fatalf("state %q attempts %d last_error %q, want dead after 3", ev.State, ev.Attempts, ev.LastError)
	}
	if got := rec.count(id); got != 3 {
		t.Fatalf("handler ran %d times, want 3", got)
	}
}

func TestRelay_PanicIsRetriedNotFatal(t *testing.T) {
	db := testutil.NewTestDB(t)
	rec := newRecorder()
	rec.fail = func(Event) error { panic("nil map") }
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, nil)

	id := emit(t, db, "agent.created", "1")
	sweep(t, r)

	ev := load(t, db, id)
	if ev.State != models.OutboxStatePending || ev.Attempts != 1 || ev.LastError == "" {
		t.Fatalf("after a panic: state %q attempts %d last_error %q, want a scheduled retry", ev.State, ev.Attempts, ev.LastError)
	}
}

// A relay that dies mid-delivery leaves its claim behind. The event must come
// back once the lease runs out (not lost), and not before (not doubled).
func TestRelay_CrashedClaimComesBackAfterLease(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	handlers := map[string]Handler{"agent.created": rec.handle}
	opts := Options{Lease: time.Minute, HandlerTimeout: 10 * time.Second}

	id := emit(t, db, "agent.created", "1")

	crashed := newTestRelay(db, handlers, opts, c)
	stale, err := crashed.claim(context.Background())
	if err != nil || len(stale) != 1 {
		t.Fatalf("claim = %d events, err %v", len(stale), err)
	}
	// ... and the process dies here, before calling the handler.

	survivor := newTestRelay(db, handlers, opts, c)
	if n := sweep(t, survivor); n != 0 {
		t.Fatalf("survivor claimed %d events inside the lease, want 0", n)
	}

	c.advance(opts.Lease + time.Second)
	if n := sweep(t, survivor); n != 1 {
		t.Fatalf("survivor claimed %d events after the lease, want 1", n)
	}
	ev := load(t, db, id)
	if ev.State != models.OutboxStateDelivered || ev.Attempts != 2 {
		t.Fatalf("state %q attempts %d, want delivered on attempt 2", ev.State, ev.Attempts)
	}
	if got := rec.count(id); got != 1 {
		t.Fatalf("handler ran %d times, want 1", got)
	}

	// The crashed relay's late report must not overwrite the newer outcome.
	crashed.markRetry(stale[0], errors.New("late failure"))
	ev = load(t, db, id)
	if ev.State != models.OutboxStateDelivered || ev.LastError != "" {
		t.Fatalf("stale outcome overwrote the newer one: state %q last_error %q", ev.State, ev.LastError)
	}
}

func TestRelay_CrashOnLastAttemptGoesDead(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	opts := Options{MaxAttempts: 1, Lease: time.Minute, HandlerTimeout: 10 * time.Second}
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, opts, c)

	id := emit(t, db, "agent.created", "1")
	if _, err := r.claim(context.Background()); err != nil { // uses the only attempt, then "crashes"
		t.Fatalf("claim: %v", err)
	}
	c.advance(opts.Lease + time.Second)
	sweep(t, r)

	ev := load(t, db, id)
	if ev.State != models.OutboxStateDead {
		t.Fatalf("state %q, want dead once no attempt is left", ev.State)
	}
	if got := rec.count(id); got != 0 {
		t.Fatalf("handler ran %d times, want 0", got)
	}
}

// Several relays sweeping the same table at once must still hand every event
// to its handler exactly once.
func TestRelay_ConcurrentRelaysDeliverEachEventOnce(t *testing.T) {
	db := testutil.NewTestDB(t)
	rec := newRecorder()
	handlers := map[string]Handler{"agent.created": rec.handle}

	const events = 60
	ids := make([]uint, 0, events)
	for i := 0; i < events; i++ {
		ids = append(ids, emit(t, db, "agent.created", strconv.Itoa(i)))
	}

	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		r := NewRelay(db, handlers, Options{BatchSize: 7})
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if _, err := r.Sweep(context.Background()); err != nil {
					t.Errorf("sweep: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()

	for _, id := range ids {
		if got := rec.count(id); got != 1 {
			t.Fatalf("event %d handled %d times, want exactly 1", id, got)
		}
	}
	var pending int64
	db.Model(&models.OutboxEvent{}).Where("state <> ?", models.OutboxStateDelivered).Count(&pending)
	if pending != 0 {
		t.Fatalf("%d events left undelivered", pending)
	}
}

func TestRelay_OnlyClaimsItsOwnTopics(t *testing.T) {
	db := testutil.NewTestDB(t)
	rec := newRecorder()
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, nil)

	other := emit(t, db, "guild.joined", "7")
	sweep(t, r)

	ev := load(t, db, other)
	if ev.State != models.OutboxStatePending || ev.Attempts != 0 {
		t.Fatalf("foreign-topic event was touched: state %q attempts %d", ev.State, ev.Attempts)
	}

	none := newTestRelay(db, nil, Options{}, nil)
	if n := sweep(t, none); n != 0 {
		t.Fatalf("relay without handlers claimed %d events", n)
	}
}

func TestRequeue_RevivesDeadEvent(t *testing.T) {
	db := testutil.NewTestDB(t)
	rec := newRecorder()
	rec.fail = func(Event) error { return Permanent(errors.New("bad deploy")) }
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, nil)

	id := emit(t, db, "agent.created", "1")
	sweep(t, r)
	if ev := load(t, db, id); ev.State != models.OutboxStateDead {
		t.Fatalf("state %q, want dead before requeue", ev.State)
	}

	rec.mu.Lock()
	rec.fail = nil // the fix is deployed
	rec.mu.Unlock()
	if err := Requeue(db, id); err != nil {
		t.Fatalf("requeue: %v", err)
	}
	ev := load(t, db, id)
	if ev.State != models.OutboxStatePending || ev.Attempts != 0 || ev.LastError != "" {
		t.Fatalf("after requeue: state %q attempts %d last_error %q", ev.State, ev.Attempts, ev.LastError)
	}

	sweep(t, r)
	if ev := load(t, db, id); ev.State != models.OutboxStateDelivered {
		t.Fatalf("state %q, want delivered after requeue", ev.State)
	}
	if err := Requeue(db, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("requeue of a delivered event = %v, want ErrNotFound", err)
	}
	if err := Requeue(db, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("requeue of a missing event = %v, want ErrNotFound", err)
	}
}

func TestRelay_PruneKeepsUndeliveredEvents(t *testing.T) {
	db := testutil.NewTestDB(t)
	c := newClock()
	rec := newRecorder()
	rec.fail = func(ev Event) error {
		if ev.AggregateID == "dead" {
			return Permanent(errors.New("no"))
		}
		return nil
	}
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{RetainDelivered: 24 * time.Hour}, c)

	delivered := emit(t, db, "agent.created", "ok")
	dead := emit(t, db, "agent.created", "dead")
	sweep(t, r)
	pending := emit(t, db, "guild.joined", "x") // no handler: stays pending

	c.advance(48 * time.Hour)
	r.maybePrune()

	var left []models.OutboxEvent
	db.Order("id").Find(&left)
	if len(left) != 2 || left[0].ID != dead || left[1].ID != pending {
		t.Fatalf("after prune %d events left (%+v), want only the dead and the pending one", len(left), left)
	}
	var n int64
	db.Model(&models.OutboxEvent{}).Where("id = ?", delivered).Count(&n)
	if n != 0 {
		t.Fatal("delivered event past retention was kept")
	}

	// Within the hour a second call does not prune again.
	fresh := emit(t, db, "agent.created", "fresh")
	sweep(t, r)
	c.advance(48 * time.Hour) // past retention, but not past the hourly gate below
	r.lastPrune = c.now()
	r.maybePrune()
	if ev := load(t, db, fresh); ev.State != models.OutboxStateDelivered {
		t.Fatalf("fresh event state %q, want it kept until the next prune window", ev.State)
	}
}

func TestRelay_NotifyWakesRun(t *testing.T) {
	db := testutil.NewTestDB(t)
	done := make(chan string, 4)
	r := NewRelay(db, map[string]Handler{
		"agent.created": func(_ context.Context, ev Event) error {
			done <- ev.AggregateID
			return nil
		},
	}, Options{Interval: time.Hour}) // the ticker never fires during the test

	emit(t, db, "agent.created", "first")
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { r.Run(ctx); close(stopped) }()
	defer func() { cancel(); <-stopped }()

	waitFor(t, done, "first") // the startup sweep

	emit(t, db, "agent.created", "second")
	r.Notify()
	waitFor(t, done, "second")
}

func waitFor(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Fatalf("delivered %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("event %q was not delivered", want)
	}
}

func TestOptions_LeaseOutlastsHandlerTimeout(t *testing.T) {
	o := Options{HandlerTimeout: time.Minute, Lease: 30 * time.Second}.withDefaults()
	if o.Lease <= o.HandlerTimeout {
		t.Fatalf("lease %v does not outlast handler timeout %v", o.Lease, o.HandlerTimeout)
	}
	d := Options{}.withDefaults()
	if d.Interval != DefaultInterval || d.BatchSize != DefaultBatchSize || d.MaxAttempts != DefaultMaxAttempts ||
		d.Lease != DefaultLease || d.HandlerTimeout != DefaultHandlerTimeout || d.RetainDelivered != DefaultRetainDelivered {
		t.Fatalf("defaults not applied: %+v", d)
	}
}

func TestBackoffSchedule(t *testing.T) {
	want := map[int]time.Duration{
		0: 2 * time.Second, 1: 2 * time.Second, 2: 4 * time.Second, 3: 8 * time.Second,
		9: 512 * time.Second, 10: maxBackoff, 25: maxBackoff, 100: maxBackoff,
	}
	for attempts, d := range want {
		if got := backoffBase(attempts); got != d {
			t.Errorf("backoffBase(%d) = %v, want %v", attempts, got, d)
		}
	}
	for attempts := 1; attempts <= 30; attempts++ {
		base := backoffBase(attempts)
		lo := time.Duration(float64(base) * (1 - backoffJitterFraction))
		for i := 0; i < 50; i++ {
			got := backoff(attempts)
			if got < lo || got > maxBackoff {
				t.Fatalf("backoff(%d) = %v, outside [%v, %v]", attempts, got, lo, maxBackoff)
			}
		}
	}
}

func TestBackoffWithCustomSchedule(t *testing.T) {
	base, max := 30*time.Second, 30*time.Minute
	for attempts, want := range map[int]time.Duration{0: base, 1: base, 2: time.Minute, 7: 30 * time.Minute, 12: max} {
		for i := 0; i < 50; i++ {
			got := backoffWith(attempts, base, max)
			lo, hi := time.Duration(float64(want)*0.8), time.Duration(float64(want)*1.2)
			if hi > max {
				hi = max
			}
			if got < lo || got > hi {
				t.Fatalf("attempt %d: %s outside [%s, %s]", attempts, got, lo, hi)
			}
		}
	}
	o := Options{}.withDefaults()
	if o.BaseBackoff != baseBackoff || o.MaxBackoff != maxBackoff {
		t.Fatalf("defaults changed: %+v", o)
	}
}
