package chaintq

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
)

func newEnv() (*testsuite.TestWorkflowEnvironment, *string) {
	ts := &testsuite.WorkflowTestSuite{}
	env := ts.NewTestWorkflowEnvironment()
	env.RegisterWorkflow(SpendWorkflow)
	env.RegisterWorkflow(AttestWorkflow)
	env.RegisterActivity(&Activities{})
	queue := new(string)
	env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
		*queue = info.TaskQueue
	})
	return env, queue
}

func TestSpendWorkflow_RunsActivityOnChainQueue(t *testing.T) {
	env, queue := newEnv()
	a := &Activities{}
	in := SpendInput{Wallet: goodAddr, Amount: 2, Reason: "tool", ChainQueue: "chain-tq"}
	env.OnActivity(a.SpendCredits, mock.Anything, in).Return(TxResult{TxHash: "0x1"}, nil).Once()

	env.ExecuteWorkflow(SpendWorkflow, in)

	require.NoError(t, env.GetWorkflowError())
	var res TxResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "0x1", res.TxHash)
	require.Equal(t, "chain-tq", *queue)
	env.AssertExpectations(t)
}

func TestSpendWorkflow_EmptyChainQueueDefaultsToChainTQ(t *testing.T) {
	env, queue := newEnv()
	a := &Activities{}
	env.OnActivity(a.SpendCredits, mock.Anything, mock.Anything).Return(TxResult{TxHash: "0x1"}, nil).Once()
	env.ExecuteWorkflow(SpendWorkflow, SpendInput{Wallet: goodAddr, Amount: 1})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, "chain-tq", *queue)
}

// A failed money write must NOT be retried by Temporal: a repeat would charge
// twice. The mock is Once(); a retry would hit an unexpected second call.
func TestSpendWorkflow_FailureIsNotRetried(t *testing.T) {
	env, _ := newEnv()
	a := &Activities{}
	env.OnActivity(a.SpendCredits, mock.Anything, mock.Anything).Return(TxResult{}, errors.New("rpc hiccup")).Once()

	env.ExecuteWorkflow(SpendWorkflow, SpendInput{Wallet: goodAddr, Amount: 1})

	require.Error(t, env.GetWorkflowError())
	env.AssertExpectations(t)
	env.AssertNumberOfCalls(t, "SpendCredits", 1)
}

func TestAttestWorkflow_RunsActivityOnChainQueueNoRetry(t *testing.T) {
	env, queue := newEnv()
	a := &Activities{}
	in := AttestInput{ID: 4, HashHex: "ab", PartyA: goodAddr, PartyB: goodAddr, ChainQueue: "chain-tq"}
	env.OnActivity(a.RegisterAgreement, mock.Anything, in).Return(TxResult{}, errors.New("boom")).Once()

	env.ExecuteWorkflow(AttestWorkflow, in)

	require.Error(t, env.GetWorkflowError())
	require.Equal(t, "chain-tq", *queue)
	env.AssertNumberOfCalls(t, "RegisterAgreement", 1)
}
