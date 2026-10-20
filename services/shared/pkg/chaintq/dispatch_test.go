package chaintq

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type fakeTemporal struct {
	started  []client.StartWorkflowOptions
	startArg []interface{}
	signals  []signalCall
	startErr error
	sigErr   error
}

type signalCall struct {
	id, name string
	arg      interface{}
}

func (f *fakeTemporal) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, _ interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.started = append(f.started, o)
	f.startArg = append(f.startArg, args...)
	return nil, f.startErr
}

func (f *fakeTemporal) SignalWorkflow(_ context.Context, id, _ string, name string, arg interface{}) error {
	f.signals = append(f.signals, signalCall{id, name, arg})
	return f.sigErr
}

func inboundWF(context.Context, JobEvent) error { return nil }

func newDispatcher(f *fakeTemporal) *Dispatcher {
	return &Dispatcher{Temporal: f, Self: selfAddr, InboundWorkflow: inboundWF}
}

func TestDispatch_CompletedJobSignalsOutboundWorkflow(t *testing.T) {
	f := &fakeTemporal{}
	require.NoError(t, newDispatcher(f).Handle(t.Context(), jobCompletedLog(9, 0, 1, 42, selfAddr, peerAddr, true)))

	require.Len(t, f.signals, 1)
	require.Equal(t, "embassy-job-out-42", f.signals[0].id)
	require.Equal(t, JobEventSignal, f.signals[0].name)
	ev := f.signals[0].arg.(JobEvent)
	require.Equal(t, JobEventCompleted, ev.Kind)
	require.True(t, ev.OK)
	require.Equal(t, "42", ev.JobID)
	require.EqualValues(t, 7, ev.ResultSize)
	require.Len(t, ev.ResultHash, 64)
}

func TestDispatch_IgnoresJobsOfOtherNodes(t *testing.T) {
	f := &fakeTemporal{}
	d := newDispatcher(f)
	// A job between two other nodes: neither From nor To is us.
	require.NoError(t, d.Handle(t.Context(), jobCompletedLog(9, 0, 1, 5, peerAddr, otherAddr, true)))
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(9, 1, 2, 6, peerAddr, otherAddr)))
	require.Empty(t, f.signals)
	require.Empty(t, f.started)
}

func TestDispatch_CreatedJobToUsStartsInboundWorkflowOnce(t *testing.T) {
	f := &fakeTemporal{}
	d := newDispatcher(f)
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(9, 0, 1, 7, peerAddr, selfAddr)))

	require.Len(t, f.started, 1)
	require.Equal(t, "embassy-job-in-7", f.started[0].ID)
	require.Equal(t, "embassy-jobs-tq", f.started[0].TaskQueue)
	require.True(t, f.started[0].WorkflowExecutionErrorWhenAlreadyStarted)

	// A replayed log hits AlreadyStarted — that is success, not an error.
	f.startErr = &serviceerror.WorkflowExecutionAlreadyStarted{}
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(9, 0, 1, 7, peerAddr, selfAddr)))
}

func TestDispatch_CreatedJobWithoutInboundWorkflowIsSkipped(t *testing.T) {
	f := &fakeTemporal{}
	d := newDispatcher(f)
	d.InboundWorkflow = nil
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(9, 0, 1, 7, peerAddr, selfAddr)))
	require.Empty(t, f.started)
}

func TestDispatch_SignalToMissingWorkflowIsDropped(t *testing.T) {
	f := &fakeTemporal{sigErr: &serviceerror.NotFound{}}
	require.NoError(t, newDispatcher(f).Handle(t.Context(), jobCompletedLog(9, 0, 1, 42, selfAddr, peerAddr, true)))
}

func TestDispatch_TransientTemporalErrorIsReturnedForRetry(t *testing.T) {
	f := &fakeTemporal{sigErr: errors.New("unavailable")}
	require.Error(t, newDispatcher(f).Handle(t.Context(), jobCompletedLog(9, 0, 1, 42, selfAddr, peerAddr, true)))
	f = &fakeTemporal{startErr: errors.New("unavailable")}
	require.Error(t, newDispatcher(f).Handle(t.Context(), jobCreatedLog(9, 0, 1, 7, peerAddr, selfAddr)))
}

func TestDispatch_MalformedLogIsDroppedNotStalled(t *testing.T) {
	f := &fakeTemporal{}
	bad := jobCompletedLog(9, 0, 1, 42, selfAddr, peerAddr, true)
	bad.Data = bad.Data[:10] // truncated data cannot decode
	require.NoError(t, newDispatcher(f).Handle(t.Context(), bad))
	require.Empty(t, f.signals)
}

func TestDispatch_LinkEventsGoToOnLink(t *testing.T) {
	f := &fakeTemporal{}
	d := newDispatcher(f)
	var got []types.Log
	d.OnLink = func(_ context.Context, l types.Log) error { got = append(got, l); return nil }
	link := logAt(3, 0, 9, []common.Hash{chain.TopicLinkProposed}, nil)
	require.NoError(t, d.Handle(t.Context(), link))
	require.Len(t, got, 1)
}
