// Package jobwf holds the platform's Temporal job workflows and their
// registration. The rules they run live in embassyjobs, which the
// Temporal-free node engine shares; the node binary must not import this
// package (F-FND-01 import ban, ADR-K19 §2.4).
package jobwf

import (
	"errors"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Register puts the three job workflows and the embassy-jobs-tq activities on
// w. The inbound workflow is registered under chaintq.InboundJobWorkflowName,
// the name the chain worker's Dispatcher starts it by.
func Register(w worker.Registry, a *embassyjobs.Activities) {
	w.RegisterWorkflow(OutboundJobWorkflow)
	w.RegisterWorkflow(OutboundWatchWorkflow)
	w.RegisterWorkflowWithOptions(InboundJobWorkflow, workflow.RegisterOptions{Name: chaintq.InboundJobWorkflowName})
	w.RegisterActivity(a)
	// E9 #18: key-less link-write workflow (one chain-tq activity each).
	w.RegisterWorkflow(chaintq.LinkWorkflow)
}

// WorkerOptions bounds embassy-jobs-tq (E9 #19): a flood of JobCreated
// becomes queued Temporal tasks (back-pressure), never unbounded goroutines,
// DB connections or outbound fetches. Defaults: 16 / 16.
func WorkerOptions(maxActivities, maxWorkflowTasks int) worker.Options {
	if maxActivities <= 0 {
		maxActivities = 16
	}
	if maxWorkflowTasks <= 0 {
		maxWorkflowTasks = 16
	}
	return worker.Options{
		MaxConcurrentActivityExecutionSize:     maxActivities,
		MaxConcurrentWorkflowTaskExecutionSize: maxWorkflowTasks,
		MaxConcurrentActivityTaskPollers:       min(4, maxActivities),
		MaxConcurrentWorkflowTaskPollers:       max(2, min(4, maxWorkflowTasks)),
	}
}

// RegisterNodeWorkflows puts chaintq.RegistryWorkflow on w (embassy-jobs-tq):
// the key-less workflow NodeService's chain-tq client starts. Its write
// activities run on chain-tq in the chain worker.
func RegisterNodeWorkflows(w worker.Registry) {
	w.RegisterWorkflow(chaintq.RegistryWorkflow)
}

// SubmitHandler is the outbox handler for TopicJobSubmit.
func SubmitHandler(c outbox.WorkflowStarter, queue string) outbox.Handler {
	return outbox.StartWorkflow(c, func(ev outbox.Event) (outbox.WorkflowStart, error) {
		var p embassyjobs.SubmitPayload
		if err := ev.Decode(&p); err != nil {
			return outbox.WorkflowStart{}, err
		}
		if p.RowID == 0 || p.WorkflowID == "" || !common.IsHexAddress(p.Peer) {
			return outbox.WorkflowStart{}, errors.New("incomplete submit payload")
		}
		return outbox.WorkflowStart{
			Options:  client.StartWorkflowOptions{ID: p.WorkflowID, TaskQueue: queue},
			Workflow: OutboundJobWorkflow,
			Args:     []interface{}{embassyjobs.OutboundInput{RowID: p.RowID, Peer: p.Peer}},
		}, nil
	})
}
