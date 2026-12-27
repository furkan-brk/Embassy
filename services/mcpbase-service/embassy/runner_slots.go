// Limits which runs may start: one at a time per assignment, plus the list of
// runs in progress.

package embassy

import (
	"context"
	"sync"
)

// activeRun is a run in progress, keyed by its report UID (the runId of
// IToolScopeVerifier / IMCPToolCaller).
type activeRun struct {
	assignment Assignment
	dryRun     bool
}

func (r *Runner) beginRun(uid string, a Assignment, dryRun bool) func() {
	r.activeMu.Lock()
	if r.active == nil {
		r.active = map[string]activeRun{}
	}
	r.active[uid] = activeRun{assignment: a, dryRun: dryRun}
	r.activeMu.Unlock()
	return func() {
		r.activeMu.Lock()
		delete(r.active, uid)
		r.activeMu.Unlock()
	}
}

// ActiveRun returns the assignment of a run in progress.
func (r *Runner) ActiveRun(runID string) (Assignment, bool, bool) {
	r.activeMu.Lock()
	defer r.activeMu.Unlock()
	ar, ok := r.active[runID]
	return ar.assignment, ar.dryRun, ok
}

// runSlot allows one running and one queued run per assignment.
type runSlot struct {
	mu      sync.Mutex // held by the running run
	waiting int        // running + queued
}

func (r *Runner) skipReason(ctx context.Context, a Assignment, opt runOptions) string {
	if r.Preflight != nil {
		if err := r.Preflight(ctx); err != nil {
			return err.Error()
		}
	}
	if r.Cloud {
		if a.AgreementID != "" && !a.CloudLLM {
			return SkipCloudNotAgreed
		}
		if r.CloudOptIn == nil || !r.CloudOptIn() {
			return SkipCloudNoOptIn
		}
	}
	if a.Local && a.DryRunUID == "" && !opt.dryRun {
		return SkipNotVerified
	}
	// A dry run is not a run of the agreement: it neither needs nor uses a
	// slot.
	if a.AgreementID != "" && r.Gate != nil && !opt.dryRun {
		if err := r.Gate(ctx, a, r.now()); err != nil {
			return err.Error()
		}
	}
	return ""
}

// acquire takes the assignment's slot; a second caller queues behind the
// running one, a third is refused (overlap).
func (r *Runner) acquire(id uint) (func(), bool) {
	r.slotMu.Lock()
	if r.slots == nil {
		r.slots = map[uint]*runSlot{}
	}
	s := r.slots[id]
	if s == nil {
		s = &runSlot{}
		r.slots[id] = s
	}
	if s.waiting >= 2 {
		r.slotMu.Unlock()
		return nil, false
	}
	s.waiting++
	r.slotMu.Unlock()
	s.mu.Lock()
	return func() {
		s.mu.Unlock()
		r.slotMu.Lock()
		s.waiting--
		r.slotMu.Unlock()
	}, true
}

// busy reports whether a run of the assignment is in progress or queued.
func (r *Runner) busy(id uint) bool {
	r.slotMu.Lock()
	defer r.slotMu.Unlock()
	s := r.slots[id]
	return s != nil && s.waiting > 0
}

// tryAcquire takes the slot only when nothing runs or waits.
func (r *Runner) tryAcquire(id uint) (func(), bool) {
	r.slotMu.Lock()
	defer r.slotMu.Unlock()
	if r.slots == nil {
		r.slots = map[uint]*runSlot{}
	}
	s := r.slots[id]
	if s == nil {
		s = &runSlot{}
		r.slots[id] = s
	}
	if s.waiting > 0 || !s.mu.TryLock() {
		return nil, false
	}
	s.waiting++
	return func() {
		s.mu.Unlock()
		r.slotMu.Lock()
		s.waiting--
		r.slotMu.Unlock()
	}, true
}
