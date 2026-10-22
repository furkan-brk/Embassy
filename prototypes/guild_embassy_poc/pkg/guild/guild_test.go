package guild_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// AC-1: At least 2 agents in Company A share tasks asynchronously via Guild channel,
// update state, and complete successfully.
func TestAC1_IntraCompanyAsyncChannelTaskCollaboration(t *testing.T) {
	g := guild.NewGuild("guild-alpha", "company-alpha", "AlphaCorp Engineering Guild")

	// 1. Create two member agents
	agentA1 := guild.NewAgent(
		"agent-a1",
		"Alpha Coordinator",
		"Coordinator",
		"guild-alpha",
		[]string{"planning", "dispatch"},
	)
	agentA2 := guild.NewAgent(
		"agent-a2",
		"Alpha Data Specialist",
		"Data Specialist",
		"guild-alpha",
		[]string{"data_analysis", "sql"},
	)

	if err := g.RegisterAgent(agentA1); err != nil {
		t.Fatalf("failed to register agentA1: %v", err)
	}
	if err := g.RegisterAgent(agentA2); err != nil {
		t.Fatalf("failed to register agentA2: %v", err)
	}

	// 2. Agent A2 subscribes to tasks on the Guild channel
	taskCh, unsub := g.Channel.SubscribeTasks()
	defer unsub()

	// Goroutine simulating Agent A2 listening and reacting to tasks
	var wg sync.WaitGroup
	wg.Add(1)

	var workerErr error
	go func() {
		defer wg.Done()
		select {
		case task, ok := <-taskCh:
			if !ok {
				workerErr = errors.New("task channel closed unexpectedly")
				return
			}

			// Validate capability match
			if !agentA2.HasCapability("data_analysis") {
				workerErr = errors.New("agentA2 missing required capability")
				return
			}

			// Atomic Claim
			claimedTask, err := g.ClaimTask(task.ID, agentA2.ID)
			if err != nil {
				workerErr = fmt.Errorf("failed to claim task: %w", err)
				return
			}
			if claimedTask.Status != models.TaskStatusClaimed {
				workerErr = fmt.Errorf("expected claimed status, got %s", claimedTask.Status)
				return
			}

			// Start task
			startedTask, err := g.StartTask(task.ID, agentA2.ID)
			if err != nil {
				workerErr = fmt.Errorf("failed to start task: %w", err)
				return
			}
			if startedTask.Status != models.TaskStatusInProgress {
				workerErr = fmt.Errorf("expected in_progress status, got %s", startedTask.Status)
				return
			}

			// Complete task with output result
			resultData := map[string]any{
				"records_processed": 1450,
				"revenue_total":     98250.50,
				"currency":          "USD",
				"analysis_summary":  "All ledger entries reconciled successfully",
			}

			if err := g.CompleteTask(task.ID, agentA2.ID, resultData); err != nil {
				workerErr = fmt.Errorf("failed to complete task: %w", err)
				return
			}

		case <-time.After(2 * time.Second):
			workerErr = errors.New("timeout waiting for task broadcast")
		}
	}()

	// 3. Agent A1 creates and publishes the task
	task := &models.Task{
		ID:                   "task-rev-2026-q3",
		Title:                "Quarterly Revenue Data Extraction",
		Description:          "Extract and aggregate Q3 financial transactions",
		CreatorID:            agentA1.ID,
		RequiredCapabilities: []string{"data_analysis"},
		Payload: map[string]any{
			"quarter": "2026-Q3",
			"ledger":  "primary_sales",
		},
	}

	if err := g.PublishTask(task); err != nil {
		t.Fatalf("failed to publish task: %v", err)
	}

	// 4. Wait for Agent A2 worker to process task
	wg.Wait()
	if workerErr != nil {
		t.Fatalf("worker error: %v", workerErr)
	}

	// 5. Verify final task state in Guild registry
	finalTask, err := g.GetTask("task-rev-2026-q3")
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}

	if finalTask.Status != models.TaskStatusCompleted {
		t.Errorf("expected final status %s, got %s", models.TaskStatusCompleted, finalTask.Status)
	}
	if finalTask.AssigneeID != agentA2.ID {
		t.Errorf("expected assignee %s, got %s", agentA2.ID, finalTask.AssigneeID)
	}
	if finalTask.CompletedAt == nil {
		t.Errorf("expected completed_at timestamp to be set")
	}
	if finalTask.RevisionID < 3 {
		t.Errorf("expected revision id to be incremented at least 3 times, got %d", finalTask.RevisionID)
	}

	// 6. Verify audit event stream in Channel
	history := g.Channel.GetEventHistory()
	if len(history) < 4 {
		t.Fatalf("expected at least 4 audit events, got %d", len(history))
	}

	eventTypes := make(map[string]bool)
	for _, ev := range history {
		eventTypes[ev.Type] = true
	}

	for _, expectedType := range []string{"agent_registered", "task_created", "task_claimed", "task_started", "task_completed"} {
		if !eventTypes[expectedType] {
			t.Errorf("missing expected audit event type: %s", expectedType)
		}
	}
}

// AC-2: An agent calls another guild agent as tool/RPC function and uses the output in its workflow.
func TestAC2_IntraGuildAgentAsAToolDirectRPC(t *testing.T) {
	g := guild.NewGuild("guild-alpha", "company-alpha", "AlphaCorp Engineering Guild")

	agentA1 := guild.NewAgent(
		"agent-a1",
		"Lead Coordinator",
		"Coordinator",
		"guild-alpha",
		[]string{"orchestration"},
	)
	agentA2 := guild.NewAgent(
		"agent-a2",
		"Security & Risk Specialist",
		"Risk Specialist",
		"guild-alpha",
		[]string{"risk_evaluation"},
	)

	// Agent A2 registers a functional risk calculation tool
	riskTool, err := guild.NewFunctionalTool(
		"calculate_risk_score",
		"Calculates financial and operational risk score for transactions",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			amountVal, ok := input["amount"].(float64)
			if !ok {
				return nil, errors.New("invalid or missing 'amount' field")
			}
			vendor, _ := input["vendor"].(string)

			score := 95
			if amountVal > 10000.0 {
				score -= 30
			}
			if vendor == "unknown_vendor" {
				score -= 40
			}

			return map[string]any{
				"risk_score":       score,
				"requires_manager": score < 70,
				"evaluated_by":     "agent-a2",
				"verdict":          "RISK_EVALUATION_PASS",
			}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create risk tool: %v", err)
	}

	if err := agentA2.RegisterTool(riskTool); err != nil {
		t.Fatalf("failed to register tool on agentA2: %v", err)
	}

	if err := g.RegisterAgent(agentA1); err != nil {
		t.Fatalf("failed to register agentA1: %v", err)
	}
	if err := g.RegisterAgent(agentA2); err != nil {
		t.Fatalf("failed to register agentA2: %v", err)
	}

	// Agent A1 executes synchronous in-guild RPC tool call on Agent A2
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	input := map[string]any{
		"amount": 5400.0,
		"vendor": "trusted_supplier_corp",
	}

	output, err := g.CallAgentTool(ctx, agentA1.ID, agentA2.ID, "calculate_risk_score", input)
	if err != nil {
		t.Fatalf("CallAgentTool failed: %v", err)
	}

	// Verify output fields returned by Agent A2
	riskScore, ok := output["risk_score"].(int)
	if !ok || riskScore != 95 {
		t.Errorf("expected risk_score 95, got %v", output["risk_score"])
	}

	reqManager, ok := output["requires_manager"].(bool)
	if !ok || reqManager != false {
		t.Errorf("expected requires_manager false, got %v", output["requires_manager"])
	}

	if output["evaluated_by"] != "agent-a2" {
		t.Errorf("expected evaluated_by agent-a2, got %v", output["evaluated_by"])
	}

	// Verify that Agent A1 can incorporate this output into its workflow logic
	workflowDecision := "REJECT"
	if riskScore >= 70 && !reqManager {
		workflowDecision = "AUTO_APPROVE"
	}

	if workflowDecision != "AUTO_APPROVE" {
		t.Errorf("expected workflow decision AUTO_APPROVE, got %s", workflowDecision)
	}

	// Verify event history contains tool_called and tool_call_completed
	history := g.Channel.GetEventHistory()
	var toolCalled, toolCompleted bool
	for _, ev := range history {
		if ev.Type == "tool_called" {
			toolCalled = true
		}
		if ev.Type == "tool_call_completed" {
			toolCompleted = true
		}
	}

	if !toolCalled || !toolCompleted {
		t.Errorf("expected tool_called and tool_call_completed events in history")
	}
}

// Concurrency: Multiple agents attempting to claim the same task; verify atomic CAS guarantees exactly 1 winner.
func TestConcurrency_AtomicTaskClaimingCAS(t *testing.T) {
	g := guild.NewGuild("guild-concurrency", "company-alpha", "Concurrency Test Guild")

	const workerCount = 20
	agents := make([]*guild.Agent, workerCount)
	for i := 0; i < workerCount; i++ {
		agentID := fmt.Sprintf("worker-agent-%02d", i)
		agents[i] = guild.NewAgent(agentID, agentID, "Worker", "guild-concurrency", []string{"compute"})
		if err := g.RegisterAgent(agents[i]); err != nil {
			t.Fatalf("failed to register agent %s: %v", agentID, err)
		}
	}

	targetTask := &models.Task{
		ID:                   "task-atomic-race-001",
		Title:                "Exclusive Processing Unit Task",
		RequiredCapabilities: []string{"compute"},
	}

	if err := g.PublishTask(targetTask); err != nil {
		t.Fatalf("failed to publish task: %v", err)
	}

	var winCount int64
	var alreadyClaimedCount int64
	var otherErrorCount int64

	startBarrier := make(chan struct{})
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(workerIdx int) {
			defer wg.Done()
			<-startBarrier // synchronize start of all goroutines

			_, err := g.ClaimTask(targetTask.ID, agents[workerIdx].ID)
			if err == nil {
				atomic.AddInt64(&winCount, 1)
			} else if errors.Is(err, models.ErrTaskAlreadyClaimed) {
				atomic.AddInt64(&alreadyClaimedCount, 1)
			} else {
				atomic.AddInt64(&otherErrorCount, 1)
			}
		}(i)
	}

	// Release all workers simultaneously
	close(startBarrier)
	wg.Wait()

	if otherErrorCount > 0 {
		t.Fatalf("unexpected errors occurred during concurrent claim: %d", otherErrorCount)
	}

	// Exactly 1 winner guaranteed by CAS
	if winCount != 1 {
		t.Errorf("expected exactly 1 winner, got %d", winCount)
	}

	// All other workers must receive ErrTaskAlreadyClaimed
	if alreadyClaimedCount != workerCount-1 {
		t.Errorf("expected %d ErrTaskAlreadyClaimed, got %d", workerCount-1, alreadyClaimedCount)
	}

	// Verify task final state
	task, err := g.GetTask(targetTask.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}

	if task.Status != models.TaskStatusClaimed {
		t.Errorf("expected task status %s, got %s", models.TaskStatusClaimed, task.Status)
	}

	if task.AssigneeID == "" {
		t.Errorf("expected non-empty AssigneeID")
	}

	if task.RevisionID != 2 {
		t.Errorf("expected revision id 2 after 1 atomic claim, got %d", task.RevisionID)
	}
}

// Edge cases: Unknown agent, unknown tool, duplicate claims, invalid state transitions.
func TestEdgeCases_GuildValidationAndTransitions(t *testing.T) {
	g := guild.NewGuild("guild-edge", "company-alpha", "Edge Case Guild")

	agent1 := guild.NewAgent("agent-1", "Agent One", "Worker", "guild-edge", []string{"test"})
	if err := g.RegisterAgent(agent1); err != nil {
		t.Fatalf("failed to register agent1: %v", err)
	}

	t.Run("Duplicate Agent Registration", func(t *testing.T) {
		err := g.RegisterAgent(agent1)
		if !errors.Is(err, models.ErrAgentAlreadyExists) {
			t.Errorf("expected ErrAgentAlreadyExists, got %v", err)
		}
	})

	t.Run("Cross Guild Agent Registration", func(t *testing.T) {
		alienAgent := guild.NewAgent("alien", "Alien", "Worker", "other-guild", []string{})
		err := g.RegisterAgent(alienAgent)
		if !errors.Is(err, models.ErrCrossGuildProhibited) {
			t.Errorf("expected ErrCrossGuildProhibited, got %v", err)
		}
	})

	t.Run("Unknown Agent Retrieval", func(t *testing.T) {
		_, err := g.GetAgent("non-existent-agent")
		if !errors.Is(err, models.ErrAgentNotFound) {
			t.Errorf("expected ErrAgentNotFound, got %v", err)
		}
	})

	t.Run("Unknown Task Retrieval and Claim", func(t *testing.T) {
		_, err := g.GetTask("non-existent-task")
		if !errors.Is(err, models.ErrTaskNotFound) {
			t.Errorf("expected ErrTaskNotFound, got %v", err)
		}

		_, err = g.ClaimTask("non-existent-task", agent1.ID)
		if !errors.Is(err, models.ErrTaskNotFound) {
			t.Errorf("expected ErrTaskNotFound, got %v", err)
		}
	})

	t.Run("Unknown Agent Claiming Task", func(t *testing.T) {
		task := &models.Task{ID: "task-edge-1", Title: "Edge Task"}
		if err := g.PublishTask(task); err != nil {
			t.Fatalf("failed to publish task: %v", err)
		}

		_, err := g.ClaimTask(task.ID, "ghost-agent")
		if !errors.Is(err, models.ErrAgentNotFound) {
			t.Errorf("expected ErrAgentNotFound, got %v", err)
		}
	})

	t.Run("Invalid Task State Transitions", func(t *testing.T) {
		task := &models.Task{ID: "task-state-trans", Title: "State Trans Task"}
		if err := g.PublishTask(task); err != nil {
			t.Fatalf("failed to publish task: %v", err)
		}

		// Cannot start unassigned task
		_, err := g.StartTask(task.ID, agent1.ID)
		if !errors.Is(err, models.ErrUnauthorized) {
			t.Errorf("expected ErrUnauthorized when starting unassigned task, got %v", err)
		}

		// Claim task
		_, err = g.ClaimTask(task.ID, agent1.ID)
		if err != nil {
			t.Fatalf("failed to claim task: %v", err)
		}

		// Double claim fails
		_, err = g.ClaimTask(task.ID, agent1.ID)
		if !errors.Is(err, models.ErrTaskAlreadyClaimed) {
			t.Errorf("expected ErrTaskAlreadyClaimed on double claim, got %v", err)
		}

		// Start task
		_, err = g.StartTask(task.ID, agent1.ID)
		if err != nil {
			t.Fatalf("failed to start task: %v", err)
		}

		// Cannot start already in_progress task
		_, err = g.StartTask(task.ID, agent1.ID)
		if !errors.Is(err, models.ErrInvalidTaskState) {
			t.Errorf("expected ErrInvalidTaskState when starting already in_progress task, got %v", err)
		}

		// Complete task
		err = g.CompleteTask(task.ID, agent1.ID, map[string]any{"ok": true})
		if err != nil {
			t.Fatalf("failed to complete task: %v", err)
		}

		// Cannot complete already completed task
		err = g.CompleteTask(task.ID, agent1.ID, map[string]any{"ok": true})
		if !errors.Is(err, models.ErrInvalidTaskState) {
			t.Errorf("expected ErrInvalidTaskState on second completion, got %v", err)
		}

		// Cannot fail already completed task
		err = g.FailTask(task.ID, agent1.ID, "some error")
		if !errors.Is(err, models.ErrInvalidTaskState) {
			t.Errorf("expected ErrInvalidTaskState when failing completed task, got %v", err)
		}
	})

	t.Run("Tool Registration and Invocations Edge Cases", func(t *testing.T) {
		tool, err := guild.NewFunctionalTool(
			"echo_tool",
			"Echoes input",
			func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
				if shouldFail, ok := input["fail"].(bool); ok && shouldFail {
					return nil, errors.New("simulated tool failure")
				}
				return input, nil
			},
		)
		if err != nil {
			t.Fatalf("failed to create functional tool: %v", err)
		}

		if err := agent1.RegisterTool(tool); err != nil {
			t.Fatalf("failed to register tool: %v", err)
		}

		// Duplicate tool registration on same agent
		err = agent1.RegisterTool(tool)
		if !errors.Is(err, models.ErrToolAlreadyExists) {
			t.Errorf("expected ErrToolAlreadyExists, got %v", err)
		}

		// Call non-existent tool
		_, err = g.CallAgentTool(context.Background(), agent1.ID, agent1.ID, "missing_tool", nil)
		if !errors.Is(err, models.ErrToolNotFound) {
			t.Errorf("expected ErrToolNotFound, got %v", err)
		}

		// Call tool with unauthorized caller
		_, err = g.CallAgentTool(context.Background(), "unauthorized-agent", agent1.ID, "echo_tool", nil)
		if !errors.Is(err, models.ErrUnauthorized) {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}

		// Call tool with non-existent target
		_, err = g.CallAgentTool(context.Background(), agent1.ID, "missing-target", "echo_tool", nil)
		if !errors.Is(err, models.ErrAgentNotFound) {
			t.Errorf("expected ErrAgentNotFound, got %v", err)
		}

		// Tool execution failure returns the error
		_, err = g.CallAgentTool(context.Background(), agent1.ID, agent1.ID, "echo_tool", map[string]any{"fail": true})
		if err == nil || err.Error() != "simulated tool failure" {
			t.Errorf("expected simulated tool failure, got %v", err)
		}

		// Tool execution success
		res, err := g.CallAgentTool(context.Background(), agent1.ID, agent1.ID, "echo_tool", map[string]any{"msg": "hello"})
		if err != nil {
			t.Errorf("unexpected error on echo_tool: %v", err)
		}
		if res["msg"] != "hello" {
			t.Errorf("expected msg hello, got %v", res["msg"])
		}
	})

	t.Run("Channel Subscription and Close", func(t *testing.T) {
		ch := guild.NewChannel()
		taskSub, unsubTask := ch.SubscribeTasks()
		eventSub, unsubEvent := ch.SubscribeEvents()

		ch.PublishTask(&models.Task{ID: "sub-task-1"})
		ch.EmitEvent(models.GuildEvent{ID: "evt-sub-1", Type: "test_event"})

		select {
		case tsk := <-taskSub:
			if tsk.ID != "sub-task-1" {
				t.Errorf("expected task id sub-task-1, got %s", tsk.ID)
			}
		case <-time.After(1 * time.Second):
			t.Errorf("timeout waiting for taskSub")
		}

		select {
		case ev := <-eventSub:
			if ev.ID != "evt-sub-1" {
				t.Errorf("expected event id evt-sub-1, got %s", ev.ID)
			}
		case <-time.After(1 * time.Second):
			t.Errorf("timeout waiting for eventSub")
		}

		unsubTask()
		unsubEvent()
		ch.Close()
	})
}
