package embassy

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// stubSubmitter answers every SubmitReport with the same canned outcome and
// counts the calls.
type stubSubmitter struct {
	mu      sync.Mutex
	deduped bool
	err     error
	calls   int
	seen    []Report
}

func (s *stubSubmitter) SubmitReport(_ context.Context, r Report) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	s.seen = append(s.seen, r)
	return s.deduped, s.err
}

func (s *stubSubmitter) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func newDeliverFixture(t *testing.T, sub *stubSubmitter) (*FileStore, *Deliverer) {
	t.Helper()
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return store, NewDeliverer(store, sub, time.Millisecond)
}

func seedApproved(t *testing.T, store Store) string {
	t.Helper()
	uid := NewUID()
	r := Report{
		UID:          uid,
		AssignmentID: 7,
		AgentID:      9,
		Status:       StatusSuccess,
		State:        StateReportApproved,
		Summary:      "ran fine",
		StartedAt:    time.Now().Add(-time.Minute),
		FinishedAt:   time.Now(),
	}
	if err := store.SaveReport(r); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}
	return uid
}

func mustLoad(t *testing.T, store Store, uid string) Report {
	t.Helper()
	r, ok, err := store.LoadReport(uid)
	if err != nil || !ok {
		t.Fatalf("LoadReport(%s): ok=%v err=%v", uid, ok, err)
	}
	return r
}

func TestDeliveryNotificationsFollowPersistedState(t *testing.T) {
	sub := &stubSubmitter{err: errors.New("temporary")}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)
	var seen []ReportState
	d.OnState = func(_ context.Context, id string, state ReportState) {
		if id != uid || mustLoad(t, store, uid).State != state {
			t.Fatal("published before commit")
		}
		seen = append(seen, state)
	}
	ctx := context.Background()
	if err := d.PumpOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateReport(uid, func(r *Report) error {
		r.NextAttemptAt = time.Time{}
		r.Attempts = MaxDeliveryAttempts - 1
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := d.PumpOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 4 || seen[0] != StateReportDelivering || seen[1] != StateReportApproved || seen[2] != StateReportDelivering || seen[3] != StateReportDead {
		t.Fatalf("unexpected delivery transitions: %v", seen)
	}
}

func TestPumpOnceDeliversOnSuccess(t *testing.T) {
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportDelivered {
		t.Fatalf("state = %q, want delivered", got.State)
	}
	if got.DeliveredAt == nil {
		t.Fatal("DeliveredAt not stamped")
	}
	if sub.callCount() != 1 {
		t.Fatalf("submit calls = %d, want 1", sub.callCount())
	}
}

func TestPumpOnceRetriesOnServerError(t *testing.T) {
	sub := &stubSubmitter{err: &SubmitError{StatusCode: 500, Body: "boom"}}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	before := time.Now()
	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportApproved {
		t.Fatalf("state = %q, want approved (queued for retry)", got.State)
	}
	if got.Attempts != 1 {
		t.Fatalf("attempts = %d, want 1", got.Attempts)
	}
	if !got.NextAttemptAt.After(before) {
		t.Fatalf("NextAttemptAt = %v, want pushed past %v", got.NextAttemptAt, before)
	}
	if got.LastError == "" {
		t.Fatal("LastError not recorded")
	}
}

func TestPumpOnceRetriesOnNetworkError(t *testing.T) {
	sub := &stubSubmitter{err: errors.New("dial tcp: connection refused")}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportApproved || got.Attempts != 1 {
		t.Fatalf("state=%q attempts=%d, want approved/1", got.State, got.Attempts)
	}
}

func TestPumpOnceDeadOnClientError(t *testing.T) {
	sub := &stubSubmitter{err: &SubmitError{StatusCode: 400, Body: "bad payload"}}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportDead {
		t.Fatalf("state = %q, want dead", got.State)
	}
	if got.LastError == "" {
		t.Fatal("LastError not recorded")
	}
}

func TestPumpOnceConflictCountsAsDelivered(t *testing.T) {
	sub := &stubSubmitter{err: &SubmitError{StatusCode: 409, Body: "duplicate"}}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportDelivered {
		t.Fatalf("state = %q, want delivered", got.State)
	}
}

func TestPumpOnceDedupedCountsAsDelivered(t *testing.T) {
	sub := &stubSubmitter{deduped: true, err: &SubmitError{StatusCode: 409}}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}

	if got := mustLoad(t, store, uid); got.State != StateReportDelivered {
		t.Fatalf("state = %q, want delivered", got.State)
	}
}

func TestPumpOnceSkipsUnapprovedAndScheduled(t *testing.T) {
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)

	for _, st := range []ReportState{StateReportPendingApproval, StateReportRejected, StateReportDelivered, StateReportDead} {
		if err := store.SaveReport(Report{UID: NewUID(), State: st, StartedAt: time.Now()}); err != nil {
			t.Fatalf("SaveReport: %v", err)
		}
	}
	backedOff := NewUID()
	if err := store.SaveReport(Report{
		UID:           backedOff,
		State:         StateReportApproved,
		Attempts:      1,
		NextAttemptAt: time.Now().Add(time.Hour),
		StartedAt:     time.Now(),
	}); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}
	if sub.callCount() != 0 {
		t.Fatalf("submit calls = %d, want 0", sub.callCount())
	}
	if got := mustLoad(t, store, backedOff); got.State != StateReportApproved {
		t.Fatalf("backed-off report state = %q, want untouched approved", got.State)
	}
}

func TestPumpOnceResumesCrashedDelivering(t *testing.T) {
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)
	uid := NewUID()
	if err := store.SaveReport(Report{UID: uid, State: StateReportDelivering, StartedAt: time.Now()}); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}

	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce: %v", err)
	}
	if got := mustLoad(t, store, uid); got.State != StateReportDelivered {
		t.Fatalf("state = %q, want delivered", got.State)
	}
}

func TestDeadAfterMaxAttempts(t *testing.T) {
	sub := &stubSubmitter{err: &SubmitError{StatusCode: 503}}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)

	for i := 1; i <= MaxDeliveryAttempts; i++ {
		if err := d.pumpOnce(context.Background()); err != nil {
			t.Fatalf("pumpOnce %d: %v", i, err)
		}
		got := mustLoad(t, store, uid)
		if got.Attempts != i {
			t.Fatalf("after pump %d attempts = %d", i, got.Attempts)
		}
		if i < MaxDeliveryAttempts {
			if got.State != StateReportApproved {
				t.Fatalf("after pump %d state = %q, want approved", i, got.State)
			}
			// Stand in for the backoff window elapsing.
			if err := store.UpdateReport(uid, func(r *Report) error {
				r.NextAttemptAt = time.Time{}
				return nil
			}); err != nil {
				t.Fatalf("UpdateReport: %v", err)
			}
		}
	}

	got := mustLoad(t, store, uid)
	if got.State != StateReportDead {
		t.Fatalf("state = %q, want dead after %d attempts", got.State, MaxDeliveryAttempts)
	}

	// A dead report is not retried again.
	calls := sub.callCount()
	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatalf("pumpOnce after dead: %v", err)
	}
	if sub.callCount() != calls {
		t.Fatalf("dead report was retried: calls %d → %d", calls, sub.callCount())
	}
}

func TestBackoffMonotonic(t *testing.T) {
	prev := time.Duration(0)
	for n := 1; n <= 20; n++ {
		d := backoffBase(n)
		if d > maxBackoff {
			t.Fatalf("backoffBase(%d) = %v exceeds cap %v", n, d, maxBackoff)
		}
		if d < prev {
			t.Fatalf("backoffBase(%d) = %v < backoffBase(%d) = %v", n, d, n-1, prev)
		}
		if d == prev && d != maxBackoff {
			t.Fatalf("backoffBase(%d) stalled at %v below the cap", n, d)
		}
		prev = d
	}
	if backoffBase(20) != maxBackoff {
		t.Fatalf("backoffBase(20) = %v, want cap %v", backoffBase(20), maxBackoff)
	}
}

func TestBackoffJitterStaysInBand(t *testing.T) {
	for n := 1; n <= 20; n++ {
		base := backoffBase(n)
		lo := time.Duration(float64(base) * (1 - backoffJitterFraction))
		for i := 0; i < 200; i++ {
			d := backoff(n)
			if d > maxBackoff {
				t.Fatalf("backoff(%d) = %v exceeds cap", n, d)
			}
			hi := time.Duration(float64(base) * (1 + backoffJitterFraction))
			if hi > maxBackoff {
				hi = maxBackoff
			}
			if d < lo || d > hi {
				t.Fatalf("backoff(%d) = %v outside [%v, %v]", n, d, lo, hi)
			}
		}
	}
	// Successive attempts never overlap, so retries keep spreading out.
	if time.Duration(float64(backoffBase(1))*1.2) >= time.Duration(float64(backoffBase(2))*0.8) {
		t.Fatal("jitter bands of consecutive attempts overlap")
	}
}

func TestPumpOnceRaceWithConcurrentUpdates(t *testing.T) {
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)
	uids := make([]string, 0, 8)
	for i := 0; i < 8; i++ {
		uids = append(uids, seedApproved(t, store))
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := d.pumpOnce(context.Background()); err != nil {
				t.Errorf("pumpOnce: %v", err)
			}
		}()
	}
	for _, uid := range uids {
		wg.Add(1)
		go func(uid string) {
			defer wg.Done()
			_ = store.UpdateReport(uid, func(r *Report) error {
				r.Summary = "touched"
				return nil
			})
			_, _, _ = store.LoadReport(uid)
		}(uid)
	}
	wg.Wait()

	for _, uid := range uids {
		if got := mustLoad(t, store, uid); got.State != StateReportDelivered {
			t.Fatalf("report %s state = %q, want delivered", uid, got.State)
		}
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	sub := &stubSubmitter{}
	store, _ := newDeliverFixture(t, sub)
	d := NewDeliverer(store, sub, time.Millisecond)
	seedApproved(t, store)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		d.Run(ctx)
		close(done)
	}()

	deadline := time.After(2 * time.Second)
	for sub.callCount() == 0 {
		select {
		case <-deadline:
			t.Fatal("Run never pumped")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

// F-STO-07: while the audit chain is broken nothing is delivered; the report
// stays approved and goes out once the hold clears.
func TestPumpOnceRespectsHold(t *testing.T) {
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)
	reason := "audit chain broken at entry 5"
	d.Hold = func() string { return reason }
	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sub.callCount() != 0 || mustLoad(t, store, uid).State != StateReportApproved {
		t.Fatal("delivered while on hold")
	}
	reason = ""
	if err := d.pumpOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sub.callCount() != 1 || mustLoad(t, store, uid).State != StateReportDelivered {
		t.Fatal("not delivered after the hold cleared")
	}
}

func TestRestoredApprovedReportUsesExternalReceiptWithoutResend(t *testing.T) {
	t.Setenv("NODE_UPGRADE_STATE_DIR", t.TempDir())
	sub := &stubSubmitter{}
	store, d := newDeliverFixture(t, sub)
	uid := seedApproved(t, store)
	before := mustLoad(t, store, uid)
	if err := d.PumpOnce(t.Context()); err != nil {
		t.Fatal(err)
	}
	sent := mustLoad(t, store, uid)
	if err := store.SaveReport(before); err != nil {
		t.Fatal(err)
	}
	if err := d.PumpOnce(t.Context()); err != nil {
		t.Fatal(err)
	}
	restored := mustLoad(t, store, uid)
	if sub.callCount() != 1 || restored.State != StateReportDelivered || restored.DeliveredAt == nil ||
		!restored.DeliveredAt.Equal(*sent.DeliveredAt) {
		t.Fatalf("restored delivery was not reconciled: calls=%d state=%s", sub.callCount(), restored.State)
	}
}
