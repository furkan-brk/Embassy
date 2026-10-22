package simulation

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/company"
)

func TestSimulation_ScenariosIndividually(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	t.Run("Scenario1_1_AsyncTaskDelegation", func(t *testing.T) {
		res, err := RunScenario1_1_AsyncTaskDelegation(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario1_2_DirectAgentAsATool", func(t *testing.T) {
		res, err := RunScenario1_2_DirectAgentAsATool(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario2_1_CrossBorderDLP", func(t *testing.T) {
		res, err := RunScenario2_1_CrossBorderDLP(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario3_1_HITLSuspendAndApprove", func(t *testing.T) {
		res, err := RunScenario3_1_HITLSuspendAndApprove(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario3_2_HITLReject", func(t *testing.T) {
		res, err := RunScenario3_2_HITLReject(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario4_1_UnauthorizedToolACL", func(t *testing.T) {
		res, err := RunScenario4_1_UnauthorizedToolACL(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})

	t.Run("Scenario4_2_DirectBypassAttempt", func(t *testing.T) {
		res, err := RunScenario4_2_DirectBypassAttempt(ctx, topo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "PASS" {
			t.Errorf("expected PASS, got %s", res.Status)
		}
	})
}

func TestSimulation_RunAllWithOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var buf bytes.Buffer
	report, err := RunAllWithOutput(ctx, &buf)
	if err != nil {
		t.Fatalf("RunAllWithOutput error: %v", err)
	}
	if !report.Passed {
		t.Errorf("expected report.Passed = true")
	}

	for _, id := range []string{"AC-1", "AC-2", "AC-3", "AC-4", "AC-5", "AC-6"} {
		if !report.ACStatus[id] {
			t.Errorf("expected criterion %s to pass", id)
		}
	}
}
