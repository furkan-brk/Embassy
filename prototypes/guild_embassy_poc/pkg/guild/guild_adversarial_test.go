package guild_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// Adversarial Test 1: Cross-guild RPC invocation boundaries.
// Investigates whether an agent from Guild A can call a tool in Guild B directly,
// and tests whether the rejection error is ErrCrossGuildProhibited or ErrUnauthorized / ErrAgentNotFound.
func TestAdversarial_CrossGuildRPCToolInvocation(t *testing.T) {
	guildAlpha := guild.NewGuild("guild-alpha", "company-alpha", "AlphaCorp Guild")
	guildBeta := guild.NewGuild("guild-beta", "company-beta", "BetaCorp Guild")

	agentAlpha := guild.NewAgent("agent-alpha-1", "Alpha Agent", "Worker", "guild-alpha", []string{"alpha_ops"})
	agentBeta := guild.NewAgent("agent-beta-1", "Beta Agent", "Worker", "guild-beta", []string{"beta_ops"})

	betaTool, err := guild.NewFunctionalTool(
		"beta_confidential_tool",
		"Executes privileged BetaCorp operation",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			return map[string]any{"confidential_data": "BETA_SECRET_123"}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create betaTool: %v", err)
	}

	if err := agentBeta.RegisterTool(betaTool); err != nil {
		t.Fatalf("failed to register tool on agentBeta: %v", err)
	}

	if err := guildAlpha.RegisterAgent(agentAlpha); err != nil {
		t.Fatalf("failed to register agentAlpha: %v", err)
	}
	if err := guildBeta.RegisterAgent(agentBeta); err != nil {
		t.Fatalf("failed to register agentBeta: %v", err)
	}

	ctx := context.Background()

	// Scenario A: Agent Alpha attempts to directly invoke Beta's tool on guildBeta
	t.Run("Direct invocation on foreign guildBeta by agentAlpha", func(t *testing.T) {
		res, err := guildBeta.CallAgentTool(ctx, agentAlpha.ID, agentBeta.ID, "beta_confidential_tool", map[string]any{"query": "leak"})
		if err == nil {
			t.Fatalf("SECURITY VIOLATION: foreign agent successfully invoked tool across guild boundary! output=%v", res)
		}

		t.Logf("Empirical result for foreign caller on target guild: err=%v", err)

		// Check if it returns ErrCrossGuildProhibited
		if errors.Is(err, models.ErrCrossGuildProhibited) {
			t.Logf("PASS: Received ErrCrossGuildProhibited as requested by specification.")
		} else if errors.Is(err, models.ErrUnauthorized) {
			t.Logf("FINDING: CallAgentTool returned ErrUnauthorized instead of ErrCrossGuildProhibited. Blocked: YES, Expected Error Type: MISMATCH.")
		} else {
			t.Errorf("Unexpected error returned: %v", err)
		}
	})

	// Scenario B: Agent Alpha attempts to invoke Beta's agent through its own guildAlpha
	t.Run("Direct invocation on home guildAlpha targeting foreign agentBeta", func(t *testing.T) {
		res, err := guildAlpha.CallAgentTool(ctx, agentAlpha.ID, agentBeta.ID, "beta_confidential_tool", nil)
		if err == nil {
			t.Fatalf("SECURITY VIOLATION: home guild allowed invocation of foreign agent! output=%v", res)
		}

		t.Logf("Empirical result for foreign target on home guild: err=%v", err)

		if errors.Is(err, models.ErrCrossGuildProhibited) {
			t.Logf("PASS: Received ErrCrossGuildProhibited.")
		} else if errors.Is(err, models.ErrAgentNotFound) {
			t.Logf("FINDING: CallAgentTool returned ErrAgentNotFound instead of ErrCrossGuildProhibited. Blocked: YES, Expected Error Type: MISMATCH.")
		} else {
			t.Errorf("Unexpected error returned: %v", err)
		}
	})

	// Scenario C: Rogue attempt to register agentBeta into guildAlpha
	t.Run("Rogue registration of foreign agent into guildAlpha", func(t *testing.T) {
		err := guildAlpha.RegisterAgent(agentBeta)
		if err == nil {
			t.Fatalf("SECURITY VIOLATION: foreign agent registered into guildAlpha!")
		}
		if !errors.Is(err, models.ErrCrossGuildProhibited) {
			t.Errorf("expected ErrCrossGuildProhibited, got %v", err)
		} else {
			t.Logf("PASS: Registration of foreign agent correctly rejected with ErrCrossGuildProhibited.")
		}
	})
}

// Adversarial Test 2: Edge cases with nil inputs, nil maps, empty strings, and non-existent entities.
func TestAdversarial_NilInputsAndMissingEntities(t *testing.T) {
	g := guild.NewGuild("guild-edge-adv", "company-alpha", "Edge Guild")
	agent := guild.NewAgent("agent-adv-1", "Adv Agent", "Tester", "guild-edge-adv", []string{"testing"})

	// Tool that modifies input map or inspects nil
	mutatingTool, err := guild.NewFunctionalTool(
		"mutating_tool",
		"Tests nil map safety",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			if input == nil {
				return map[string]any{"received_nil": true}, nil
			}
			input["echo"] = "mutated"
			return input, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create tool: %v", err)
	}
	if err := agent.RegisterTool(mutatingTool); err != nil {
		t.Fatalf("failed to register tool: %v", err)
	}
	if err := g.RegisterAgent(agent); err != nil {
		t.Fatalf("failed to register agent: %v", err)
	}

	ctx := context.Background()

	t.Run("Nil input payload to CallAgentTool", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("PANIC on nil input: %v", r)
			}
		}()

		out, err := g.CallAgentTool(ctx, agent.ID, agent.ID, "mutating_tool", nil)
		if err != nil {
			t.Fatalf("unexpected error on nil input: %v", err)
		}
		if out["received_nil"] != true {
			t.Errorf("expected received_nil true, got %v", out)
		}
	})

	t.Run("Empty string parameters to CallAgentTool", func(t *testing.T) {
		// Empty caller
		_, err := g.CallAgentTool(ctx, "", agent.ID, "mutating_tool", nil)
		if !errors.Is(err, models.ErrUnauthorized) {
			t.Errorf("expected ErrUnauthorized for empty caller, got %v", err)
		}

		// Empty target
		_, err = g.CallAgentTool(ctx, agent.ID, "", "mutating_tool", nil)
		if !errors.Is(err, models.ErrAgentNotFound) {
			t.Errorf("expected ErrAgentNotFound for empty target, got %v", err)
		}

		// Empty tool name
		_, err = g.CallAgentTool(ctx, agent.ID, agent.ID, "", nil)
		if !errors.Is(err, models.ErrToolNotFound) {
			t.Errorf("expected ErrToolNotFound for empty tool name, got %v", err)
		}
	})

	t.Run("Nil Task in PublishTask", func(t *testing.T) {
		err := g.PublishTask(nil)
		if err == nil {
			t.Errorf("expected error when publishing nil task, got nil")
		}
	})

	t.Run("Task with empty ID in PublishTask", func(t *testing.T) {
		err := g.PublishTask(&models.Task{Title: "No ID"})
		if err == nil {
			t.Errorf("expected error when publishing task with empty ID, got nil")
		}
	})

	t.Run("Duplicate Task ID in PublishTask (ID collisions)", func(t *testing.T) {
		task1 := &models.Task{ID: "task-collision-1", Title: "Original Task"}
		if err := g.PublishTask(task1); err != nil {
			t.Fatalf("failed to publish task1: %v", err)
		}

		_, err := g.ClaimTask(task1.ID, agent.ID)
		if err != nil {
			t.Fatalf("failed to claim task1: %v", err)
		}

		// Attempt to publish another task with identical ID
		taskDuplicate := &models.Task{ID: "task-collision-1", Title: "Overwriting Task"}
		err = g.PublishTask(taskDuplicate)
		t.Logf("PublishTask on duplicate ID returned: %v", err)

		// Check what happens to the claimed task in the registry!
		storedTask, err := g.GetTask("task-collision-1")
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}

		if storedTask.Status != models.TaskStatusClaimed {
			t.Logf("FINDING: PublishTask silently overwrote an active claimed task! Status reset to %s (RevisionID=%d)", storedTask.Status, storedTask.RevisionID)
		}
	})
}

// Adversarial Test 3: Channel subscriptions to closed channels, cancellations, and heavy concurrency.
func TestAdversarial_ChannelLifecycleStress(t *testing.T) {
	t.Run("Subscribe to already closed channel", func(t *testing.T) {
		ch := guild.NewChannel()
		ch.Close()

		// SubscribeTasks on closed channel
		taskSub, unsubTask := ch.SubscribeTasks()
		// Must not panic
		unsubTask()

		// Read from closed channel should immediately return zero value / closed
		select {
		case task, ok := <-taskSub:
			if ok || task != nil {
				t.Errorf("expected closed channel, got ok=%v, task=%v", ok, task)
			}
		default:
			t.Errorf("expected immediate read from closed channel")
		}

		// SubscribeEvents on closed channel
		eventSub, unsubEvent := ch.SubscribeEvents()
		unsubEvent()

		select {
		case ev, ok := <-eventSub:
			if ok || ev.ID != "" {
				t.Errorf("expected closed event channel, got ok=%v, ev=%v", ok, ev)
			}
		default:
			t.Errorf("expected immediate read from closed channel")
		}
	})

	t.Run("Multiple Close and Idempotent Unsubscribe calls", func(t *testing.T) {
		ch := guild.NewChannel()
		_, unsubTask := ch.SubscribeTasks()
		_, unsubEvent := ch.SubscribeEvents()

		// Multiple unsubs must never panic
		unsubTask()
		unsubTask()
		unsubEvent()
		unsubEvent()

		// Multiple closes must never panic
		ch.Close()
		ch.Close()
		ch.Close()

		// Unsub after close must never panic
		unsubTask()
		unsubEvent()
	})

	t.Run("High concurrency unsubscribe during active broadcast", func(t *testing.T) {
		ch := guild.NewChannel()
		const subscriberCount = 50
		const broadcastCount = 100

		unsubs := make([]func(), subscriberCount)
		for i := 0; i < subscriberCount; i++ {
			taskCh, unsub := ch.SubscribeTasks()
			unsubs[i] = unsub

			// Drain channel in background
			go func(c <-chan *models.Task) {
				for range c {
				}
			}(taskCh)
		}

		var wg sync.WaitGroup
		wg.Add(2)

		// Thread 1: continuous broadcasts
		go func() {
			defer wg.Done()
			for i := 0; i < broadcastCount; i++ {
				ch.PublishTask(&models.Task{ID: fmt.Sprintf("stress-%d", i)})
				ch.EmitEvent(models.GuildEvent{ID: fmt.Sprintf("evt-stress-%d", i), Type: "stress"})
			}
		}()

		// Thread 2: random unsubscriptions
		go func() {
			defer wg.Done()
			for i := 0; i < subscriberCount; i++ {
				unsubs[i]()
			}
		}()

		wg.Wait()
		ch.Close()
	})
}
