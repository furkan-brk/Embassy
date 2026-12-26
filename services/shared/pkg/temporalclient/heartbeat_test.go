package temporalclient

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.temporal.io/sdk/testsuite"
)

var errBoom = errors.New("boom")

func slowActivity(ctx context.Context) error {
	return HeartbeatWhile(ctx, 5*time.Millisecond, func(context.Context) error {
		time.Sleep(80 * time.Millisecond)
		return errBoom
	})
}

func TestHeartbeatWhile_OutsideActivityJustRuns(t *testing.T) {
	ran := false
	err := HeartbeatWhile(context.Background(), time.Millisecond, func(context.Context) error {
		ran = true
		return nil
	})
	if err != nil || !ran {
		t.Fatalf("err=%v ran=%v", err, ran)
	}
}

func TestHeartbeatWhile_BeatsWhileBlockedAndPropagatesError(t *testing.T) {
	var beats atomic.Int32
	prev := recordHeartbeat
	recordHeartbeat = func(context.Context) { beats.Add(1) }
	t.Cleanup(func() { recordHeartbeat = prev })

	var s testsuite.WorkflowTestSuite
	env := s.NewTestActivityEnvironment()
	env.RegisterActivity(slowActivity)

	_, err := env.ExecuteActivity(slowActivity)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("want boom error, got %v", err)
	}
	// 1 immediate beat + several ticks during the 80ms sleep.
	if got := beats.Load(); got < 3 {
		t.Fatalf("expected >=3 heartbeats, got %d", got)
	}
}
