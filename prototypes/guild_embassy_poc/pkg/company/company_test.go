package company

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

func TestCompany_SetupSimulationTopology(t *testing.T) {
	topo, err := SetupSimulationTopology()
	if err != nil {
		t.Fatalf("expected nil error on SetupSimulationTopology, got: %v", err)
	}

	if topo.AlphaCorp == nil || topo.BetaCorp == nil {
		t.Fatalf("expected non-nil AlphaCorp and BetaCorp companies")
	}

	if topo.AlphaCorp.ID != "AlphaCorp" {
		t.Errorf("expected AlphaCorp ID, got %s", topo.AlphaCorp.ID)
	}
	if topo.BetaCorp.ID != "BetaCorp" {
		t.Errorf("expected BetaCorp ID, got %s", topo.BetaCorp.ID)
	}

	// Verify Agent Rosters
	agentsA := topo.AlphaCorp.ListAgents()
	if len(agentsA) != 2 {
		t.Fatalf("expected 2 agents in AlphaCorp, got %d", len(agentsA))
	}

	agentsB := topo.BetaCorp.ListAgents()
	if len(agentsB) != 2 {
		t.Fatalf("expected 2 agents in BetaCorp, got %d", len(agentsB))
	}

	// Verify Agent A1
	a1, err := topo.AlphaCorp.GetAgent("agent-a1-coordinator")
	if err != nil {
		t.Fatalf("expected agent A1 in AlphaCorp: %v", err)
	}
	if !a1.HasCapability("task_dispatch") || !a1.HasCapability("workflow_coordination") {
		t.Errorf("agent A1 missing expected capabilities: %v", a1.Capabilities)
	}

	// Verify Agent A2 and risk tool
	a2, err := topo.AlphaCorp.GetAgent("agent-a2-data-specialist")
	if err != nil {
		t.Fatalf("expected agent A2 in AlphaCorp: %v", err)
	}
	if _, err := a2.GetTool("calculate_risk_score"); err != nil {
		t.Errorf("expected calculate_risk_score on agent A2: %v", err)
	}

	// Verify Agent B1 and quote tool
	b1, err := topo.BetaCorp.GetAgent("agent-b1-vendor-rep")
	if err != nil {
		t.Fatalf("expected agent B1 in BetaCorp: %v", err)
	}
	if _, err := b1.GetTool("get_product_quote"); err != nil {
		t.Errorf("expected get_product_quote on agent B1: %v", err)
	}

	// Verify Agent B2 and settlement tool
	b2, err := topo.BetaCorp.GetAgent("agent-b2-settlement-engine")
	if err != nil {
		t.Fatalf("expected agent B2 in BetaCorp: %v", err)
	}
	if _, err := b2.GetTool("process_purchase_order"); err != nil {
		t.Errorf("expected process_purchase_order on agent B2: %v", err)
	}
	if _, err := b2.GetTool("admin_dump_database"); err != nil {
		t.Errorf("expected internal admin_dump_database tool on agent B2: %v", err)
	}
}

func TestCompany_StructuralIsolation(t *testing.T) {
	topo, err := SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// Agents in AlphaCorp must have GuildID pointing strictly to Alpha's Guild
	if topo.AgentA1.GuildID != topo.AlphaCorp.Guild.ID {
		t.Errorf("agent A1 GuildID %q does not match Alpha Guild ID %q", topo.AgentA1.GuildID, topo.AlphaCorp.Guild.ID)
	}
	if topo.AgentA2.GuildID != topo.AlphaCorp.Guild.ID {
		t.Errorf("agent A2 GuildID %q does not match Alpha Guild ID %q", topo.AgentA2.GuildID, topo.AlphaCorp.Guild.ID)
	}

	// Attempt direct cross-guild tool invocation without Embassy gateway
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Calling Beta's guild with Alpha's agent ID
	_, err = topo.BetaCorp.Guild.CallAgentTool(ctx, topo.AgentA1.ID, topo.AgentB1.ID, "get_product_quote", map[string]any{"product_sku": "SKU-1"})
	if !errors.Is(err, models.ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized when caller is not in target guild, got: %v", err)
	}

	// Calling Alpha's guild targeting Beta's agent ID
	_, err = topo.AlphaCorp.Guild.CallAgentTool(ctx, topo.AgentA1.ID, topo.AgentB1.ID, "get_product_quote", map[string]any{"product_sku": "SKU-1"})
	if !errors.Is(err, models.ErrAgentNotFound) {
		t.Errorf("expected ErrAgentNotFound when target is not in caller's guild, got: %v", err)
	}

	// Attempt rogue registration of Beta agent into Alpha guild
	err = topo.AlphaCorp.RegisterAgent(topo.AgentB1)
	if !errors.Is(err, models.ErrCrossGuildProhibited) {
		t.Errorf("expected ErrCrossGuildProhibited on rogue cross-guild registration, got: %v", err)
	}
}

func TestCompany_EmbassyLinkageAndACL(t *testing.T) {
	topo, err := SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// Alpha Embassy knows BetaCorp peer
	peerGW, err := topo.AlphaCorp.Embassy.GetPeerGateway("BetaCorp")
	if err != nil {
		t.Fatalf("expected Alpha Embassy to have BetaCorp peer gateway: %v", err)
	}
	if peerGW != topo.BetaCorp.Embassy {
		t.Errorf("expected peer gateway to point to BetaCorp Embassy")
	}

	// Beta Embassy knows AlphaCorp peer
	peerGWBack, err := topo.BetaCorp.Embassy.GetPeerGateway("AlphaCorp")
	if err != nil {
		t.Fatalf("expected Beta Embassy to have AlphaCorp peer gateway: %v", err)
	}
	if peerGWBack != topo.AlphaCorp.Embassy {
		t.Errorf("expected peer gateway to point to AlphaCorp Embassy")
	}

	// Inbound ACL checks on BetaCorp
	if err := topo.BetaCorp.Embassy.ACL.ValidateInbound("AlphaCorp", "get_product_quote"); err != nil {
		t.Errorf("expected get_product_quote to be allowed for AlphaCorp: %v", err)
	}
	if err := topo.BetaCorp.Embassy.ACL.ValidateInbound("AlphaCorp", "process_purchase_order"); err != nil {
		t.Errorf("expected process_purchase_order to be allowed for AlphaCorp: %v", err)
	}
	// admin_dump_database must be forbidden
	if err := topo.BetaCorp.Embassy.ACL.ValidateInbound("AlphaCorp", "admin_dump_database"); !errors.Is(err, models.ErrACLForbidden) {
		t.Errorf("expected ErrACLForbidden for admin_dump_database, got: %v", err)
	}
}
