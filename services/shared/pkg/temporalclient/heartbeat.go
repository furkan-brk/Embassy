// Keeps a long activity alive with heartbeats.

package temporalclient

import (
	"context"
	"time"

	"go.temporal.io/sdk/activity"
)

// HeartbeatInterval is how often HeartbeatWhile pings Temporal. Keep it well
// under the HeartbeatTimeout configured on the activity (30s), so one missed
// beat does not look like a dead worker.
const HeartbeatInterval = 10 * time.Second

// recordHeartbeat is a seam: the SDK throttles real heartbeats, so tests count
// calls here instead of observing the server-side listener.
var recordHeartbeat = func(ctx context.Context) { activity.RecordHeartbeat(ctx) }

// HeartbeatWhile runs fn while recording an activity heartbeat every `every`
// (HeartbeatInterval when <= 0). Temporal cancels the activity context when the
// server stops hearing heartbeats or the workflow cancels the activity; that
// context is the one handed to fn, so a long blocking call (Imagen render, LLM
// round, upstream HTTP tool) aborts instead of finishing work nobody awaits.
//
// Outside an activity (unit tests calling the method directly) there is no
// heartbeat target, so fn simply runs.
func HeartbeatWhile(ctx context.Context, every time.Duration, fn func(ctx context.Context) error) error {
	if every <= 0 {
		every = HeartbeatInterval
	}
	if !activity.IsActivity(ctx) {
		return fn(ctx)
	}
	hbCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-t.C:
				recordHeartbeat(ctx)
			}
		}
	}()
	defer func() {
		stop()
		<-done
	}()
	recordHeartbeat(ctx)
	return fn(ctx)
}
