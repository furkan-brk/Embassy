package jobwf

import (
	"testing"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/stretchr/testify/require"
	enumspb "go.temporal.io/api/enums/v1"
)

// F-FED-15: the inbound job runs its eight steps in the ADR §5.2 order — link
// check, row, fetch/verify/decrypt/policy, Officer decision, acceptJob, the
// finalized JobAccepted, tool run, completeJob. Read from the real history so
// a reordering inside InboundJobWorkflow fails here, not in production.
func TestSim_InboundStepsRunInOrder(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()
	s.approve(s.inboundRow(models.EmbassyJobWaitingApproval), true, 0)
	done := s.outRow(out.ID, models.EmbassyJobCompleted)

	h := fetchHistory(t, s.tc, chaintq.InboundJobWorkflowID(*done.JobID))
	var seen []string
	for _, ev := range h.Events {
		switch ev.GetEventType() {
		case enumspb.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED:
			seen = append(seen, ev.GetActivityTaskScheduledEventAttributes().GetActivityType().GetName())
		case enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_SIGNALED:
			a := ev.GetWorkflowExecutionSignaledEventAttributes()
			switch a.GetSignalName() {
			case embassyjobs.SignalApprove:
				seen = append(seen, "approve")
			case chaintq.JobEventSignal:
				seen = append(seen, "event")
			}
		case enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_UPDATE_ACCEPTED:
			seen = append(seen, "approve")
		}
	}

	steps := []string{
		"EmbassyLink",         // 1. link
		"RegisterInboundJob",  // 2. row + cheap checks
		"FetchInboundPayload", // 3. fetch → verify → decrypt → scope → policy
		"approve",             // 4. Officer decision
		"AcceptJob",           // 5. acceptJob
		"event",               // 6. finalized JobAccepted
		"RunInboundTool",      // 7. run + seal
		"CompleteJob",         // 8. completeJob
	}
	at := 0
	for _, name := range seen {
		if at < len(steps) && name == steps[at] {
			at++
		}
	}
	require.Equal(t, len(steps), at, "steps out of order; got %v", seen)
	for _, before := range []string{"RunInboundTool", "CompleteJob"} {
		require.Less(t, indexOf(seen, "approve"), indexOf(seen, before), "%s before the Officer decision", before)
		require.Less(t, indexOf(seen, "AcceptJob"), indexOf(seen, before), "%s before acceptJob", before)
	}
}

func indexOf(xs []string, x string) int {
	for i, v := range xs {
		if v == x {
			return i
		}
	}
	return len(xs)
}
