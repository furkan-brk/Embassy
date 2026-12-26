package outbox

import (
	"context"
	"errors"
	"testing"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type fakeStarter struct {
	opts     []client.StartWorkflowOptions
	workflow interface{}
	args     []interface{}
	err      error
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, wf interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.opts = append(f.opts, o)
	f.workflow = wf
	f.args = args
	return nil, f.err
}

func testWorkflow(context.Context, uint) error { return nil }

func agentCreateStart(ev Event) (WorkflowStart, error) {
	var p agentPayload
	if err := ev.Decode(&p); err != nil {
		return WorkflowStart{}, err
	}
	return WorkflowStart{
		Options:  client.StartWorkflowOptions{ID: "agent-create-" + ev.AggregateID, TaskQueue: "platform-tq"},
		Workflow: testWorkflow,
		Args:     []interface{}{p.AgentID},
	}, nil
}

func TestStartWorkflow_StartsWithIdempotentOptions(t *testing.T) {
	f := &fakeStarter{}
	h := StartWorkflow(f, agentCreateStart)

	err := h(context.Background(), Event{ID: 3, Topic: "agent.created", AggregateID: "42", Payload: []byte(`{"agent_id":42}`)})
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	if len(f.opts) != 1 {
		t.Fatalf("ExecuteWorkflow called %d times, want 1", len(f.opts))
	}
	o := f.opts[0]
	if o.ID != "agent-create-42" || o.TaskQueue != "platform-tq" {
		t.Fatalf("options = %+v, want build's ID and queue", o)
	}
	if o.WorkflowIDReusePolicy != enumspb.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE {
		t.Fatalf("reuse policy = %v, want reject-duplicate by default", o.WorkflowIDReusePolicy)
	}
	if !o.WorkflowExecutionErrorWhenAlreadyStarted {
		t.Fatal("already-started must surface as an error so it can be counted as a dedupe")
	}
	if len(f.args) != 1 || f.args[0] != uint(42) {
		t.Fatalf("args = %v, want [42]", f.args)
	}
}

func TestStartWorkflow_DefaultsAndCallerChoices(t *testing.T) {
	f := &fakeStarter{}
	h := StartWorkflow(f, func(Event) (WorkflowStart, error) {
		return WorkflowStart{
			Options: client.StartWorkflowOptions{
				TaskQueue:             "platform-tq",
				WorkflowIDReusePolicy: enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
			},
			Workflow: testWorkflow,
		}, nil
	})
	if err := h(context.Background(), Event{ID: 11}); err != nil {
		t.Fatalf("handler: %v", err)
	}
	o := f.opts[0]
	if o.ID != "outbox-11" {
		t.Fatalf("ID = %q, want one run per event when build leaves it empty", o.ID)
	}
	if o.WorkflowIDReusePolicy != enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY {
		t.Fatalf("caller's reuse policy was overridden: %v", o.WorkflowIDReusePolicy)
	}
}

func TestStartWorkflow_AlreadyStartedIsSuccess(t *testing.T) {
	f := &fakeStarter{err: serviceerror.NewWorkflowExecutionAlreadyStarted("already started", "req", "run-1")}
	h := StartWorkflow(f, agentCreateStart)
	if err := h(context.Background(), Event{ID: 3, AggregateID: "42", Payload: []byte(`{"agent_id":42}`)}); err != nil {
		t.Fatalf("already-started returned %v, want nil (dedupe)", err)
	}
}

func TestStartWorkflow_OtherErrorsRetry(t *testing.T) {
	f := &fakeStarter{err: serviceerror.NewUnavailable("frontend down")}
	h := StartWorkflow(f, agentCreateStart)
	err := h(context.Background(), Event{ID: 3, AggregateID: "42", Payload: []byte(`{"agent_id":42}`)})
	if err == nil || isPermanent(err) {
		t.Fatalf("err = %v, want a retryable error", err)
	}
	var unavailable *serviceerror.Unavailable
	if !errors.As(err, &unavailable) {
		t.Fatalf("err = %v, want the Temporal cause kept", err)
	}
}

func TestStartWorkflow_BuildErrorIsPermanent(t *testing.T) {
	f := &fakeStarter{}
	h := StartWorkflow(f, agentCreateStart)
	err := h(context.Background(), Event{ID: 3, Topic: "agent.created", Payload: []byte(`garbage`)})
	if !isPermanent(err) {
		t.Fatalf("err = %v, want permanent for an undecodable payload", err)
	}
	if len(f.opts) != 0 {
		t.Fatal("workflow started despite a build error")
	}
}
