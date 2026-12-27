// One company in the experiment: its guild, its agents and its border
// gateway.

package company

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// Company represents an enterprise boundary encapsulating an internal Guild
// and an external Embassy border gateway.
type Company struct {
	ID      string
	Name    string
	Guild   *guild.Guild
	Embassy *embassy.Gateway
}

// NewCompany creates a new Company instance with its own internal Guild and Embassy gateway.
func NewCompany(id, name string) *Company {
	gID := fmt.Sprintf("guild-%s", id)
	gName := fmt.Sprintf("%s Guild", name)
	localGuild := guild.NewGuild(gID, id, gName)
	localEmbassy := embassy.NewGateway(id, localGuild)

	return &Company{
		ID:      id,
		Name:    name,
		Guild:   localGuild,
		Embassy: localEmbassy,
	}
}

// RegisterAgent registers an agent into this company's internal Guild.
func (c *Company) RegisterAgent(agent *guild.Agent) error {
	if c.Guild == nil {
		return errors.New("company guild is not initialized")
	}
	return c.Guild.RegisterAgent(agent)
}

// GetAgent retrieves an agent from this company's internal Guild.
func (c *Company) GetAgent(agentID string) (*guild.Agent, error) {
	if c.Guild == nil {
		return nil, errors.New("company guild is not initialized")
	}
	return c.Guild.GetAgent(agentID)
}

// ListAgents lists all agents in this company's internal Guild.
func (c *Company) ListAgents() []*guild.Agent {
	if c.Guild == nil {
		return nil
	}
	return c.Guild.ListAgents()
}

// SendCrossBorder dispatches a request through this company's Embassy gateway.
func (c *Company) SendCrossBorder(ctx context.Context, req *models.BorderRequest) (*models.BorderResponse, error) {
	if c.Embassy == nil {
		return nil, errors.New("company embassy gateway is not initialized")
	}
	if req != nil {
		req.OriginCompany = c.ID
	}
	return c.Embassy.SendCrossBorder(ctx, req)
}

// Topology encapsulates the complete two-company simulation environment.
type Topology struct {
	AlphaCorp *Company
	BetaCorp  *Company

	AgentA1 *guild.Agent // Coordinator
	AgentA2 *guild.Agent // Data Specialist
	AgentB1 *guild.Agent // Vendor Rep
	AgentB2 *guild.Agent // Settlement Engine

	// Counters and audit probes to verify real execution logic without mocking
	RiskToolInvocations       int64
	QuoteToolInvocations      int64
	SettlementToolInvocations int64
	AdminDumpToolInvocations  int64

	probeMu                       sync.RWMutex
	LastReceivedQuotePayload      map[string]any
	LastReceivedSettlementPayload map[string]any
}

// GetLastReceivedQuotePayload returns a thread-safe cloned copy of the last received quote payload.
func (t *Topology) GetLastReceivedQuotePayload() map[string]any {
	t.probeMu.RLock()
	defer t.probeMu.RUnlock()

	if t.LastReceivedQuotePayload == nil {
		return nil
	}
	clone := make(map[string]any, len(t.LastReceivedQuotePayload))
	for k, v := range t.LastReceivedQuotePayload {
		clone[k] = v
	}
	return clone
}

// GetLastReceivedSettlementPayload returns a thread-safe cloned copy of the last received settlement payload.
func (t *Topology) GetLastReceivedSettlementPayload() map[string]any {
	t.probeMu.RLock()
	defer t.probeMu.RUnlock()

	if t.LastReceivedSettlementPayload == nil {
		return nil
	}
	clone := make(map[string]any, len(t.LastReceivedSettlementPayload))
	for k, v := range t.LastReceivedSettlementPayload {
		clone[k] = v
	}
	return clone
}

// SetupCompanies initializes and returns the two simulated enterprises:
// Company A ("AlphaCorp") and Company B ("BetaCorp") linked via bilateral Embassy gateways.
func SetupCompanies() (*Company, *Company, error) {
	topo, err := SetupSimulationTopology()
	if err != nil {
		return nil, nil, err
	}
	return topo.AlphaCorp, topo.BetaCorp, nil
}

// SetupSimulationTopology builds and cross-links the complete enterprise topology
// according to Milestone 3 requirements with structural isolation and real tools.
func SetupSimulationTopology() (*Topology, error) {
	topo := &Topology{}

	// 1. Company A ("AlphaCorp")
	alpha := NewCompany("AlphaCorp", "Alpha Corporation")

	// Agent A1: Coordinator
	agentA1 := guild.NewAgent(
		"agent-a1-coordinator",
		"Coordinator Agent A1",
		"coordinator",
		alpha.Guild.ID,
		[]string{"task_dispatch", "workflow_coordination"},
	)
	if err := alpha.RegisterAgent(agentA1); err != nil {
		return nil, fmt.Errorf("failed to register agent A1: %w", err)
	}

	// Agent A2: Data Specialist
	agentA2 := guild.NewAgent(
		"agent-a2-data-specialist",
		"Data Specialist Agent A2",
		"data_specialist",
		alpha.Guild.ID,
		[]string{"risk_analysis", "data_verification"},
	)

	// Tool: calculate_risk_score
	riskTool, err := guild.NewFunctionalTool(
		"calculate_risk_score",
		"Calculates financial and operational risk scores for proposed transactions",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			atomic.AddInt64(&topo.RiskToolInvocations, 1)

			var amount float64
			if a, ok := input["estimated_amount"]; ok {
				switch v := a.(type) {
				case float64:
					amount = v
				case int:
					amount = float64(v)
				case int64:
					amount = float64(v)
				}
			}

			// Genuine risk calculation logic
			score := 10
			if amount > 10000 {
				score += 5
			}
			if amount > 50000 {
				score += 30
			}

			level := "LOW"
			if score > 30 {
				level = "HIGH"
			} else if score > 20 {
				level = "MEDIUM"
			}

			return map[string]any{
				"risk_score":            score,
				"risk_level":            level,
				"approved_for_dispatch": score < 40,
				"calculated_at":         time.Now().UTC().Format(time.RFC3339),
			}, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create risk tool: %w", err)
	}
	if err := agentA2.RegisterTool(riskTool); err != nil {
		return nil, fmt.Errorf("failed to register risk tool on agent A2: %w", err)
	}
	if err := alpha.RegisterAgent(agentA2); err != nil {
		return nil, fmt.Errorf("failed to register agent A2: %w", err)
	}

	// 2. Company B ("BetaCorp")
	beta := NewCompany("BetaCorp", "Beta Corporation")

	// Agent B1: Vendor Representative
	agentB1 := guild.NewAgent(
		"agent-b1-vendor-rep",
		"Vendor Rep Agent B1",
		"vendor_rep",
		beta.Guild.ID,
		[]string{"product_catalog"},
	)

	// Tool: get_product_quote
	quoteTool, err := guild.NewFunctionalTool(
		"get_product_quote",
		"Retrieves product catalog pricing and generates formal quotes",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			atomic.AddInt64(&topo.QuoteToolInvocations, 1)

			// Capture received input copy for DLP verification
			receivedCopy := make(map[string]any)
			for k, v := range input {
				receivedCopy[k] = v
			}
			topo.probeMu.Lock()
			topo.LastReceivedQuotePayload = receivedCopy
			topo.probeMu.Unlock()

			sku, _ := input["product_sku"].(string)
			if sku == "" {
				sku = "DEFAULT-SKU"
			}

			qty := 1.0
			if q, ok := input["requested_quantity"]; ok {
				switch v := q.(type) {
				case float64:
					qty = v
				case int:
					qty = float64(v)
				case int64:
					qty = float64(v)
				}
			}

			unitPrice := 42.50
			total := unitPrice * qty

			return map[string]any{
				"quote_id":     fmt.Sprintf("QUOTE-BETA-%d", 7781),
				"product_sku":  sku,
				"unit_price":   fmt.Sprintf("$%.2f", unitPrice),
				"quantity":     qty,
				"total_amount": total,
				"currency":     "USD",
				"issued_at":    time.Now().UTC().Format(time.RFC3339),
			}, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create quote tool: %w", err)
	}
	if err := agentB1.RegisterTool(quoteTool); err != nil {
		return nil, fmt.Errorf("failed to register quote tool on agent B1: %w", err)
	}
	if err := beta.RegisterAgent(agentB1); err != nil {
		return nil, fmt.Errorf("failed to register agent B1: %w", err)
	}

	// Agent B2: Settlement Engine
	agentB2 := guild.NewAgent(
		"agent-b2-settlement-engine",
		"Settlement Engine Agent B2",
		"settlement_engine",
		beta.Guild.ID,
		[]string{"financial_settlement"},
	)

	// Tool: process_purchase_order
	settlementTool, err := guild.NewFunctionalTool(
		"process_purchase_order",
		"Executes binding purchase order financial settlement across borders",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			atomic.AddInt64(&topo.SettlementToolInvocations, 1)

			receivedCopy := make(map[string]any)
			for k, v := range input {
				receivedCopy[k] = v
			}
			topo.probeMu.Lock()
			topo.LastReceivedSettlementPayload = receivedCopy
			topo.probeMu.Unlock()

			var amount float64
			if a, ok := input["amount"]; ok {
				switch v := a.(type) {
				case float64:
					amount = v
				case int:
					amount = float64(v)
				}
			}
			quoteID, _ := input["quote_id"].(string)

			return map[string]any{
				"confirmation_code": "TX-SETTLE-OK-8841",
				"status":            "SETTLED",
				"quote_id":          quoteID,
				"settled_amount":    amount,
				"currency":          "USD",
				"settled_at":        time.Now().UTC().Format(time.RFC3339),
			}, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create settlement tool: %w", err)
	}
	if err := agentB2.RegisterTool(settlementTool); err != nil {
		return nil, fmt.Errorf("failed to register settlement tool on agent B2: %w", err)
	}

	// Internal unexported tool on BetaCorp (to test ACL negative blocking)
	adminDumpTool, err := guild.NewFunctionalTool(
		"admin_dump_database",
		"Internal privileged database dump tool (Restricted to internal operators)",
		func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
			atomic.AddInt64(&topo.AdminDumpToolInvocations, 1)
			return map[string]any{
				"status":  "DUMPED",
				"records": 50000,
			}, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create admin dump tool: %w", err)
	}
	if err := agentB2.RegisterTool(adminDumpTool); err != nil {
		return nil, fmt.Errorf("failed to register admin dump tool: %w", err)
	}

	if err := beta.RegisterAgent(agentB2); err != nil {
		return nil, fmt.Errorf("failed to register agent B2: %w", err)
	}

	// 3. Embassy ACL Configurations
	// AlphaCorp Embassy ACL: authorize outbound calls to BetaCorp
	alpha.Embassy.ACL.RegisterPeer("BetaCorp")

	// BetaCorp Embassy ACL: authorize inbound calls from AlphaCorp and whitelist exported tools
	beta.Embassy.ACL.RegisterPeer("AlphaCorp")
	beta.Embassy.ACL.ExportTool("get_product_quote")
	beta.Embassy.ACL.ExportTool("process_purchase_order")
	// Notice: "admin_dump_database" is intentionally NOT exported!

	// 4. Bilateral Cross-linking between Embassy Gateways
	alpha.Embassy.RegisterPeerGateway("BetaCorp", beta.Embassy)
	beta.Embassy.RegisterPeerGateway("AlphaCorp", alpha.Embassy)

	// Populate topology
	topo.AlphaCorp = alpha
	topo.BetaCorp = beta
	topo.AgentA1 = agentA1
	topo.AgentA2 = agentA2
	topo.AgentB1 = agentB1
	topo.AgentB2 = agentB2

	return topo, nil
}
