// Starts assignments on their cron schedule.

package embassy

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// cronParser mirrors workspace-service's parser exactly — 5 fields, no seconds
// — so an operator writing a cron expression for either system uses the same
// syntax.
var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// ScheduleLoop fires assignments whose cron expression has come due, stamping
// LastRunAt/NextRunAt back into the store, until ctx is cancelled. It mirrors
// SyncLoop's ticker shape but ticks far more often, since a minute-resolution
// cron schedule needs sub-minute checking to land on the right minute.
//
// The embassy is a single process running one ScheduleLoop; a manual or
// dashboard trigger of the same assignment queues behind it in
// RunAssignment, and a third concurrent trigger is skipped (F-EXE-04).
func (r *Runner) ScheduleLoop(ctx context.Context, tickInterval time.Duration) {
	if tickInterval <= 0 {
		tickInterval = DefaultScheduleTick
	}
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tickSchedule(ctx)
		}
	}
}

// tickSchedule is one pass over the snapshot: schedule what is new, run what is
// due, persist the result. A single bad assignment never stops the others.
func (r *Runner) tickSchedule(ctx context.Context) {
	assignments, err := r.store.LoadAssignments()
	if err != nil {
		log.Printf("embassy: schedule tick: load assignments: %v", err)
		return
	}

	// UTC, because the TUI labels every rendered schedule time "UTC"
	// unconditionally (cron_prose in apps/tui/src/ui/widgets.rs). Computing
	// due-ness in local time would make that display lie about when a run
	// actually fires.
	now := r.now()

	for i := range assignments {
		a := &assignments[i]
		if a.Schedule == "" || !a.Enabled {
			continue
		}
		sched, err := cronParser.Parse(a.Schedule)
		if err != nil {
			log.Printf("embassy: schedule tick: assignment %d has an invalid cron expression %q: %v", a.ID, a.Schedule, err)
			continue
		}
		// First sight of a schedule plans the next slot rather than firing
		// immediately — an operator adding a nightly job must not get a run
		// the moment the embassy notices it.
		if a.NextRunAt == nil {
			next := sched.Next(now)
			r.planNext(a.ID, a.Schedule, nil, next)
			continue
		}
		if a.NextRunAt.After(now) {
			continue
		}

		// An earlier run of this pass can take minutes; the assignment may be
		// gone or changed by now.
		cur, err := r.assignment(a.ID)
		if err != nil || !cur.Enabled || cur.Schedule != a.Schedule {
			continue
		}
		if _, err := r.RunAssignment(ctx, cur); err != nil {
			// NextRunAt still advances below: a skipped or persistently
			// failing assignment must not retry on every tick forever, it
			// gets its next scheduled slot like a successful run would.
			if errors.Is(err, ErrRunSkipped) {
				log.Printf("embassy: schedule tick: assignment %d skipped: %v", a.ID, err)
			} else {
				log.Printf("embassy: schedule tick: run assignment %d: %v", a.ID, err)
			}
		}
		lastRun := now
		r.planNext(a.ID, a.Schedule, &lastRun, sched.Next(now))
	}
}

// planNext writes one assignment's run state. It never writes the pass's own
// snapshot back: an assignment bound, enabled or removed meanwhile would be
// undone.
func (r *Runner) planNext(id uint, schedule string, lastRun *time.Time, next time.Time) {
	err := r.updateAssignment(id, func(x *Assignment) {
		if lastRun != nil {
			x.LastRunAt = lastRun
		}
		if x.Schedule == schedule {
			x.NextRunAt = &next
		}
	})
	if err != nil && !errors.Is(err, ErrAssignmentNotFound) {
		log.Printf("embassy: schedule tick: persist run state: %v", err)
	}
}

// mergeAssignments reconciles a fresh platform snapshot with what the store
// already holds. Platform-owned content (prompt, schedule, enabled flag, …)
// always comes from incoming — the platform is the source of truth for what an
// assignment says. Locally-owned run state (NextRunAt, LastRunAt) is carried
// over from existing, since only ScheduleLoop computes it and a sync must not
// erase it. A changed Schedule drops NextRunAt so the next tick recomputes it
// against the new expression instead of firing at a stale time. An assignment
// missing from incoming was deleted upstream and is dropped: membership always
// follows the platform. Local (agreement-bound) assignments are not the
// platform's and are always kept; a platform entry can never replace one.
func mergeAssignments(incoming, existing []Assignment) []Assignment {
	byID := make(map[uint]Assignment, len(existing))
	var local []Assignment
	for _, e := range existing {
		if e.Local {
			local = append(local, e)
			continue
		}
		byID[e.ID] = e
	}
	localIDs := map[uint]bool{}
	for _, l := range local {
		localIDs[l.ID] = true
	}
	merged := make([]Assignment, 0, len(incoming)+len(local))
	for _, a := range incoming {
		if a.Local || localIDs[a.ID] {
			continue
		}
		if prev, ok := byID[a.ID]; ok {
			if prev.Schedule == a.Schedule {
				a.NextRunAt = prev.NextRunAt
			}
			a.LastRunAt = prev.LastRunAt
		}
		merged = append(merged, a)
	}
	return append(merged, local...)
}
