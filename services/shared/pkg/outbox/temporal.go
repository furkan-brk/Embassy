// Outbox handler that starts a Temporal workflow.

package outbox

import (
	"context"
	"errors"
	"fmt"
	"log"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

// WorkflowStarter is the slice of client.Client the workflow handler needs.
// Keeping it to one method lets the handler be tested without a Temporal
// server.
type WorkflowStarter interface {
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
}

// WorkflowStart is the workflow an event turns into.
type WorkflowStart struct {
	Options  client.StartWorkflowOptions
	Workflow interface{}
	Args     []interface{}
}

// StartWorkflow returns a Handler that starts the workflow build maps each
// event to. It is idempotent, which the relay's at-least-once delivery needs:
//
//   - The workflow ID is the dedupe key. build should derive it from the
//     aggregate (e.g. "agent-create-<id>"); left empty it defaults to
//     "outbox-<event id>", one run per event.
//   - Unless build picks a reuse policy, it is set to reject duplicates, so a
//     redelivery after the first run has already finished is refused too, not
//     only one that arrives while it is still running.
//   - Temporal answering "already started" counts as delivered.
//
// An error from build is permanent: a payload that does not map to a workflow
// will not map on the next attempt either.
func StartWorkflow(c WorkflowStarter, build func(Event) (WorkflowStart, error)) Handler {
	return func(ctx context.Context, ev Event) error {
		ws, err := build(ev)
		if err != nil {
			return Permanent(fmt.Errorf("outbox: map %s event %d to a workflow: %w", ev.Topic, ev.ID, err))
		}
		opts := ws.Options
		if opts.ID == "" {
			opts.ID = fmt.Sprintf("outbox-%d", ev.ID)
		}
		if opts.WorkflowIDReusePolicy == enumspb.WORKFLOW_ID_REUSE_POLICY_UNSPECIFIED {
			opts.WorkflowIDReusePolicy = enumspb.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE
		}
		// Ask for the error rather than the SDK's default of quietly
		// returning the existing run, so a dedupe is visible in the log.
		opts.WorkflowExecutionErrorWhenAlreadyStarted = true

		_, err = c.ExecuteWorkflow(ctx, opts, ws.Workflow, ws.Args...)
		var already *serviceerror.WorkflowExecutionAlreadyStarted
		if errors.As(err, &already) {
			log.Printf("[outbox] %s event %d: workflow %s already started — dedupe", ev.Topic, ev.ID, opts.ID)
			return nil
		}
		if err != nil {
			return fmt.Errorf("outbox: start workflow %s: %w", opts.ID, err)
		}
		return nil
	}
}
