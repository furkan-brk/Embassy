// Background loop that fetches assignments from the Agent Tale platform.

package embassy

import (
	"context"
	"log"
	"time"
)

// SyncLoop pulls the assignment snapshot from the platform on interval until
// ctx is cancelled. A failed sync is logged and retried on the next tick — the
// embassy keeps running the snapshot it already has.
func (r *Runner) SyncLoop(ctx context.Context, client *PlatformClient, interval time.Duration, runnerVersion string) {
	if interval <= 0 {
		interval = DefaultSyncInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	r.syncOnce(ctx, client, runnerVersion)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.syncOnce(ctx, client, runnerVersion)
		}
	}
}

// syncOnce merges rather than overwrites: the snapshot the platform sends
// carries no schedule run state, so writing it verbatim would wipe the
// NextRunAt/LastRunAt that ScheduleLoop maintains on every sync tick.
func (r *Runner) syncOnce(ctx context.Context, client *PlatformClient, runnerVersion string) {
	incoming, err := client.Sync(ctx, runnerVersion)
	if err != nil {
		log.Printf("embassy: sync failed: %v", err)
		return
	}
	r.asgMu.Lock()
	defer r.asgMu.Unlock()
	existing, err := r.store.LoadAssignments()
	if err != nil {
		// Losing run state is better than losing the sync itself; the next
		// tick reschedules what it cannot carry over.
		log.Printf("embassy: loading existing assignments for merge failed: %v", err)
		existing = nil
	}
	if err := r.store.SaveAssignments(mergeAssignments(incoming, existing)); err != nil {
		log.Printf("embassy: persisting assignments failed: %v", err)
	}
}
