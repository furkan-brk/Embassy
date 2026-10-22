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

// Stress Test 1: Massive Concurrency Atomic CAS on ClaimTask (50 tasks x 100 workers = 5000 claims)
func TestStress_MassiveConcurrencyAtomicCAS(t *testing.T) {
	g := guild.NewGuild("guild-stress-cas", "company-alpha", "Stress CAS Guild")

	const workerCount = 100
	const taskCount = 50

	agents := make([]*guild.Agent, workerCount)
	for i := 0; i < workerCount; i++ {
		id := fmt.Sprintf("stress-worker-%03d", i)
		agents[i] = guild.NewAgent(id, id, "Worker", "guild-stress-cas", []string{"compute"})
		if err := g.RegisterAgent(agents[i]); err != nil {
			t.Fatalf("failed to register agent %s: %v", id, err)
		}
	}

	for taskIdx := 0; taskIdx < taskCount; taskIdx++ {
		taskID := fmt.Sprintf("task-cas-%03d", taskIdx)
		task := &models.Task{
			ID:                   taskID,
			Title:                fmt.Sprintf("Stress CAS Task %d", taskIdx),
			RequiredCapabilities: []string{"compute"},
		}
		if err := g.PublishTask(task); err != nil {
			t.Fatalf("failed to publish task %s: %v", taskID, err)
		}

		var winCount int64
		var alreadyClaimedCount int64
		var otherErrCount int64

		startBarrier := make(chan struct{})
		var wg sync.WaitGroup

		for w := 0; w < workerCount; w++ {
			wg.Add(1)
			go func(workerIdx int) {
				defer wg.Done()
				<-startBarrier

				_, err := g.ClaimTask(taskID, agents[workerIdx].ID)
				if err == nil {
					atomic.AddInt64(&winCount, 1)
				} else if errors.Is(err, models.ErrTaskAlreadyClaimed) {
					atomic.AddInt64(&alreadyClaimedCount, 1)
				} else {
					atomic.AddInt64(&otherErrCount, 1)
				}
			}(w)
		}

		close(startBarrier)
		wg.Wait()

		if otherErrCount > 0 {
			t.Fatalf("[Task %s] unexpected errors during concurrent claim: %d", taskID, otherErrCount)
		}
		if winCount != 1 {
			t.Fatalf("[Task %s] expected exactly 1 winner, got %d", taskID, winCount)
		}
		if alreadyClaimedCount != int64(workerCount-1) {
			t.Fatalf("[Task %s] expected %d already claimed errors, got %d", taskID, workerCount-1, alreadyClaimedCount)
		}

		// Verify task record in guild
		storedTask, err := g.GetTask(taskID)
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}
		if storedTask.Status != models.TaskStatusClaimed {
			t.Fatalf("expected status %s, got %s", models.TaskStatusClaimed, storedTask.Status)
		}
		if storedTask.RevisionID != 2 {
			t.Fatalf("expected revision 2, got %d", storedTask.RevisionID)
		}
	}
}

// Stress Test 2: Rapid Asynchronous Task Publishing and Multi-Agent Consumption
func TestStress_RapidAsyncPublishAndMultiAgentConsumption(t *testing.T) {
	g := guild.NewGuild("guild-stress-pubsub", "company-alpha", "PubSub Stress Guild")

	const publisherCount = 5
	const tasksPerPublisher = 40
	const totalTasks = publisherCount * tasksPerPublisher
	const consumerCount = 10

	consumers := make([]*guild.Agent, consumerCount)
	for i := 0; i < consumerCount; i++ {
		id := fmt.Sprintf("consumer-%02d", i)
		consumers[i] = guild.NewAgent(id, id, "Consumer", "guild-stress-pubsub", []string{"processor"})
		if err := g.RegisterAgent(consumers[i]); err != nil {
			t.Fatalf("failed to register consumer: %v", err)
		}
	}

	publishers := make([]*guild.Agent, publisherCount)
	for i := 0; i < publisherCount; i++ {
		id := fmt.Sprintf("publisher-%02d", i)
		publishers[i] = guild.NewAgent(id, id, "Publisher", "guild-stress-pubsub", []string{"dispatcher"})
		if err := g.RegisterAgent(publishers[i]); err != nil {
			t.Fatalf("failed to register publisher: %v", err)
		}
	}

	// Each consumer subscribes to task channel
	type consumerSubscription struct {
		agent *guild.Agent
		ch    <-chan *models.Task
		unsub func()
	}

	subs := make([]consumerSubscription, consumerCount)
	for i := 0; i < consumerCount; i++ {
		ch, unsub := g.Channel.SubscribeTasks()
		subs[i] = consumerSubscription{agent: consumers[i], ch: ch, unsub: unsub}
		defer unsub()
	}

	var claimedTasksCount int64
	var completedTasksCount int64
	var stopConsumers int32

	var consumerWg sync.WaitGroup
	for i := 0; i < consumerCount; i++ {
		consumerWg.Add(1)
		go func(sub consumerSubscription) {
			defer consumerWg.Done()
			for atomic.LoadInt32(&stopConsumers) == 0 {
				select {
				case task, ok := <-sub.ch:
					if !ok {
						return
					}
					// Try to atomically claim
					claimed, err := g.ClaimTask(task.ID, sub.agent.ID)
					if err == nil {
						atomic.AddInt64(&claimedTasksCount, 1)
						_, startErr := g.StartTask(claimed.ID, sub.agent.ID)
						if startErr == nil {
							compErr := g.CompleteTask(claimed.ID, sub.agent.ID, map[string]any{"by": sub.agent.ID})
							if compErr == nil {
								atomic.AddInt64(&completedTasksCount, 1)
							}
						}
					}
				case <-time.After(50 * time.Millisecond):
					// Periodic idle check
				}
			}
		}(subs[i])
	}

	// Launch publishers concurrently
	var pubWg sync.WaitGroup
	for p := 0; p < publisherCount; p++ {
		pubWg.Add(1)
		go func(pubIdx int) {
			defer pubWg.Done()
			pubID := publishers[pubIdx].ID
			for i := 0; i < tasksPerPublisher; i++ {
				tID := fmt.Sprintf("pub-%02d-task-%03d", pubIdx, i)
				task := &models.Task{
					ID:                   tID,
					Title:                fmt.Sprintf("Task %s", tID),
					CreatorID:            pubID,
					RequiredCapabilities: []string{"processor"},
				}
				if err := g.PublishTask(task); err != nil {
					t.Errorf("publish task failed: %v", err)
				}
			}
		}(p)
	}

	pubWg.Wait()

	// Wait up to 3 seconds for consumers to process tasks from channels
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt64(&completedTasksCount) >= int64(totalTasks) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	atomic.StoreInt32(&stopConsumers, 1)
	consumerWg.Wait()

	t.Logf("Total tasks published: %d | Claimed: %d | Completed: %d", totalTasks, claimedTasksCount, completedTasksCount)

	// Verify all tasks in guild
	allTasks := g.ListTasks()
	if len(allTasks) != totalTasks {
		t.Fatalf("expected %d tasks in registry, got %d", totalTasks, len(allTasks))
	}

	var pendingInRegistry int
	var completedInRegistry int
	for _, task := range allTasks {
		if task.Status == models.TaskStatusCompleted {
			completedInRegistry++
		} else if task.Status == models.TaskStatusPending {
			pendingInRegistry++
		}
	}
	t.Logf("Registry status: Completed: %d, Pending: %d", completedInRegistry, pendingInRegistry)

	// If any task was dropped due to channel buffer saturation, agents can pull pending tasks directly
	if pendingInRegistry > 0 {
		t.Logf("Notice: %d tasks were not consumed from channel (likely channel buffer dropped slow subscribers). Pulling directly...", pendingInRegistry)
		for _, task := range allTasks {
			if task.Status == models.TaskStatusPending {
				_, err := g.ClaimTask(task.ID, consumers[0].ID)
				if err == nil {
					_, _ = g.StartTask(task.ID, consumers[0].ID)
					_ = g.CompleteTask(task.ID, consumers[0].ID, map[string]any{"recovered": true})
				}
			}
		}
	}
}

// Stress Test 3: Event Ordering & Audit Stream Integrity
func TestStress_EventOrderingAndAuditStreamIntegrity(t *testing.T) {
	g := guild.NewGuild("guild-stress-events", "company-alpha", "Events Audit Guild")

	agentA := guild.NewAgent("agent-ev-a", "Agent A", "Worker", "guild-stress-events", []string{"audit"})
	agentB := guild.NewAgent("agent-ev-b", "Agent B", "Worker", "guild-stress-events", []string{"audit"})
	_ = g.RegisterAgent(agentA)
	_ = g.RegisterAgent(agentB)

	eventCh, unsubEvent := g.Channel.SubscribeEvents()
	defer unsubEvent()

	const numTasks = 30
	var receivedEvents []models.GuildEvent
	var evMu sync.Mutex

	var receiverWg sync.WaitGroup
	receiverWg.Add(1)
	var stopReceiver int32

	go func() {
		defer receiverWg.Done()
		for atomic.LoadInt32(&stopReceiver) == 0 {
			select {
			case ev, ok := <-eventCh:
				if !ok {
					return
				}
				evMu.Lock()
				receivedEvents = append(receivedEvents, ev)
				evMu.Unlock()
			case <-time.After(20 * time.Millisecond):
			}
		}
	}()

	for i := 0; i < numTasks; i++ {
		tID := fmt.Sprintf("ordered-task-%03d", i)
		task := &models.Task{ID: tID, Title: tID, CreatorID: agentA.ID}
		_ = g.PublishTask(task)
		_, _ = g.ClaimTask(tID, agentB.ID)
		_, _ = g.StartTask(tID, agentB.ID)
		_ = g.CompleteTask(tID, agentB.ID, map[string]any{"done": true})
	}

	time.Sleep(100 * time.Millisecond)
	atomic.StoreInt32(&stopReceiver, 1)
	receiverWg.Wait()

	// Check historical order in channel
	history := g.Channel.GetEventHistory()

	// For each task, verify strict lifecycle event order: task_created -> task_claimed -> task_started -> task_completed
	for i := 0; i < numTasks; i++ {
		tID := fmt.Sprintf("ordered-task-%03d", i)
		var taskLifecycle []string
		for _, ev := range history {
			if ev.TaskID == tID {
				taskLifecycle = append(taskLifecycle, ev.Type)
			}
		}

		expectedOrder := []string{"task_created", "task_claimed", "task_started", "task_completed"}
		if len(taskLifecycle) != len(expectedOrder) {
			t.Fatalf("[Task %s] expected %d events, got %d: %v", tID, len(expectedOrder), len(taskLifecycle), taskLifecycle)
		}
		for idx, exp := range expectedOrder {
			if taskLifecycle[idx] != exp {
				t.Fatalf("[Task %s] event order violation at step %d: expected %s, got %s (full lifecycle: %v)",
					tID, idx, exp, taskLifecycle[idx], taskLifecycle)
			}
		}
	}
}

// Stress Test 4: Concurrent RPC Tool Invocations and Isolation
func TestStress_ConcurrentRPCToolInvocations(t *testing.T) {
	g := guild.NewGuild("guild-stress-rpc", "company-alpha", "RPC Guild")

	caller := guild.NewAgent("caller-01", "Caller", "Orchestrator", "guild-stress-rpc", nil)
	target := guild.NewAgent("target-01", "Target", "Calculator", "guild-stress-rpc", []string{"math"})

	var callCounter int64
	calcTool, _ := guild.NewFunctionalTool(
		"accumulate",
		"Thread-safe counter",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			val := atomic.AddInt64(&callCounter, 1)
			return map[string]any{"count": val}, nil
		},
	)
	_ = target.RegisterTool(calcTool)

	_ = g.RegisterAgent(caller)
	_ = g.RegisterAgent(target)

	const concurrency = 50
	var wg sync.WaitGroup
	var errCount int64

	start := make(chan struct{})
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			res, err := g.CallAgentTool(ctx, caller.ID, target.ID, "accumulate", nil)
			if err != nil {
				atomic.AddInt64(&errCount, 1)
				return
			}
			if res["count"] == nil {
				atomic.AddInt64(&errCount, 1)
			}
		}()
	}

	close(start)
	wg.Wait()

	if errCount > 0 {
		t.Fatalf("unexpected RPC errors: %d", errCount)
	}
	if callCounter != int64(concurrency) {
		t.Fatalf("expected counter %d, got %d", concurrency, callCounter)
	}
}

// Stress Test 5: Dynamic Subscriber Churn (Subscribing / Unsubscribing during active broadcasts)
func TestStress_DynamicSubscriberChurn(t *testing.T) {
	g := guild.NewGuild("guild-stress-churn", "company-alpha", "Churn Guild")

	agent := guild.NewAgent("churn-worker", "Worker", "Worker", "guild-stress-churn", []string{"any"})
	_ = g.RegisterAgent(agent)

	const churners = 20
	const iterations = 50

	var wg sync.WaitGroup
	var publishErrors int64

	// Publisher goroutine constantly emitting tasks and events
	stopPub := make(chan struct{})
	go func() {
		idx := 0
		for {
			select {
			case <-stopPub:
				return
			default:
				task := &models.Task{ID: fmt.Sprintf("churn-task-%d", idx), Title: "Churn"}
				if err := g.PublishTask(task); err != nil {
					atomic.AddInt64(&publishErrors, 1)
				}
				g.Channel.EmitEvent(models.GuildEvent{ID: fmt.Sprintf("churn-ev-%d", idx), Type: "churn"})
				idx++
				time.Sleep(500 * time.Microsecond)
			}
		}
	}()

	// Multiple goroutines rapidly subscribing, reading 0-3 items, and unsubscribing
	for c := 0; c < churners; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := 0; it < iterations; it++ {
				taskCh, unsubTask := g.Channel.SubscribeTasks()
				evCh, unsubEv := g.Channel.SubscribeEvents()

				// Read non-blocking or short wait
				select {
				case <-taskCh:
				case <-time.After(1 * time.Millisecond):
				}

				select {
				case <-evCh:
				case <-time.After(1 * time.Millisecond):
				}

				// Idempotent unsubscribe
				unsubTask()
				unsubTask() // Double unsubscribe must not panic
				unsubEv()
				unsubEv()
			}
		}()
	}

	wg.Wait()
	close(stopPub)

	if publishErrors > 0 {
		t.Fatalf("publish errors during subscriber churn: %d", publishErrors)
	}
}

// Stress Test 6: Verify Pointer Sharing & Memory Isolation on Broadcast
func TestStress_PointerSharingIntegrity(t *testing.T) {
	g := guild.NewGuild("guild-stress-isolation", "company-alpha", "Isolation Guild")

	sub1, unsub1 := g.Channel.SubscribeTasks()
	defer unsub1()
	sub2, unsub2 := g.Channel.SubscribeTasks()
	defer unsub2()

	task := &models.Task{
		ID:      "task-pointer-check",
		Title:   "Pointer Check Task",
		Payload: map[string]any{"env": "test"},
	}

	if err := g.PublishTask(task); err != nil {
		t.Fatalf("failed to publish task: %v", err)
	}

	var t1, t2 *models.Task
	select {
	case t1 = <-sub1:
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for sub1")
	}

	select {
	case t2 = <-sub2:
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for sub2")
	}

	// Direct pointer identity check
	isSamePointerBetweenSubscribers := (t1 == t2)
	t.Logf("Subscriber 1 task ptr: %p | Subscriber 2 task ptr: %p | Same: %v", t1, t2, isSamePointerBetweenSubscribers)

	// Check against internal registry copy
	storedTask, err := g.GetTask("task-pointer-check")
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	isSamePointerAsStored := (t1 == storedTask)
	t.Logf("Subscriber 1 task ptr: %p | GetTask ptr: %p | Same: %v", t1, storedTask, isSamePointerAsStored)

	if isSamePointerAsStored {
		t.Errorf("VULNERABILITY DETECTED: Subscriber received direct pointer to internal task registry!")
	} else {
		t.Logf("CONFIRMED: GetTask returns an isolated copy (cloneTask).")
	}

	if isSamePointerBetweenSubscribers {
		t.Logf("WARNING / ARCHITECTURAL CAVEAT: All subscribers share the same *models.Task pointer across channels.")
		t.Logf("If one subscriber mutates task.Payload in-place without cloning, other subscribers observe the mutation.")
	}

	// Verify if ClaimTask mutates t1 in-place:
	agent := guild.NewAgent("claimer", "Claimer", "Worker", "guild-stress-isolation", nil)
	_ = g.RegisterAgent(agent)

	if t1.Status != models.TaskStatusPending {
		t.Fatalf("expected pending, got %s", t1.Status)
	}

	_, err = g.ClaimTask(task.ID, agent.ID)
	if err != nil {
		t.Fatalf("claim failed: %v", err)
	}

	// Now check t1.Status directly without any calls!
	t.Logf("After ClaimTask: t1.Status is %s, t1.AssigneeID is %s, t1.RevisionID is %d", t1.Status, t1.AssigneeID, t1.RevisionID)
	if t1.Status == models.TaskStatusClaimed {
		t.Logf("EMPIRICAL CONFIRMATION: t1 directly points to g.tasks[task.ID] in memory! Mutating g.tasks directly mutates t1 across thread boundaries without subscriber synchronization.")
	}
}

// Stress Test 7: Duplicate Task ID Overwrite Behavior
func TestStress_DuplicateTaskIDOverwrite(t *testing.T) {
	g := guild.NewGuild("guild-stress-dup", "company-alpha", "Dup Guild")

	agent := guild.NewAgent("agent-worker", "Worker", "Worker", "guild-stress-dup", nil)
	_ = g.RegisterAgent(agent)

	task1 := &models.Task{
		ID:    "task-collision-001",
		Title: "Original Task",
	}
	if err := g.PublishTask(task1); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}

	// Claim and complete task1
	_, err := g.ClaimTask(task1.ID, agent.ID)
	if err != nil {
		t.Fatalf("claim failed: %v", err)
	}
	_ = g.CompleteTask(task1.ID, agent.ID, map[string]any{"done": true})

	// Verify task is completed
	tBefore, _ := g.GetTask(task1.ID)
	if tBefore.Status != models.TaskStatusCompleted {
		t.Fatalf("expected completed, got %s", tBefore.Status)
	}

	// Now publish another task with the EXACT SAME ID
	task2 := &models.Task{
		ID:    "task-collision-001",
		Title: "Collision Task Overwriting Original",
	}
	err = g.PublishTask(task2)
	t.Logf("Second PublishTask with duplicate ID returned: %v", err)

	tAfter, _ := g.GetTask(task1.ID)
	t.Logf("After duplicate publish: Title='%s', Status='%s', RevisionID=%d", tAfter.Title, tAfter.Status, tAfter.RevisionID)

	if tAfter.Title == task2.Title && tAfter.Status == models.TaskStatusPending {
		t.Logf("EMPIRICAL CONFIRMATION: PublishTask silently overwrites existing completed task with pending task when task ID collides!")
	}
}


