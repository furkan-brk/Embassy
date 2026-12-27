// Workflows for credit spends and attestations.

package chaintq

import (
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// writeCtx schedules the single signing activity on the chain queue with NO
// retries (money writes) and a short ScheduleToStart so a dead chain worker
// fails fast instead of leaving a stale tx to fire later.
func writeCtx(ctx workflow.Context, chainQueue string) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		TaskQueue:              chainQueueOrDefault(chainQueue),
		ScheduleToStartTimeout: scheduleToStartTimeout,
		StartToCloseTimeout:    startToCloseTimeout,
		RetryPolicy:            &temporal.RetryPolicy{MaximumAttempts: 1},
	})
}

// SpendWorkflow runs on platform-tq (it holds no key); its one activity runs on
// chain-tq. Workflow ID: chain-spend-<uuid> — callers never retry a spend, so
// there is nothing to dedupe against.
func SpendWorkflow(ctx workflow.Context, in SpendInput) (TxResult, error) {
	var a *Activities
	var res TxResult
	err := workflow.ExecuteActivity(writeCtx(ctx, in.ChainQueue), a.SpendCredits, in).Get(ctx, &res)
	return res, err
}

// AttestWorkflow anchors one case run's output hash. Workflow ID: chain-attest-<runID>-<uuid>.
func AttestWorkflow(ctx workflow.Context, in AttestInput) (TxResult, error) {
	var a *Activities
	var res TxResult
	err := workflow.ExecuteActivity(writeCtx(ctx, in.ChainQueue), a.RegisterAgreement, in).Get(ctx, &res)
	return res, err
}
