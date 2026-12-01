package embassy_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// setupBilateralTestSystem sets up Company A (AlphaCorp) and Company B (BetaCorp)
// with guilds, member agents, tools, and interconnected Embassy gateways.
func setupBilateralTestSystem(t *testing.T) (
	guildA *guild.Guild,
	agentA1 *guild.Agent,
	gwA *embassy.Gateway,
	guildB *guild.Guild,
	agentB1 *guild.Agent,
	gwB *embassy.Gateway,
) {
	t.Helper()

	// 1. Company A Setup
	guildA = guild.NewGuild("guild-alpha", "alpha-corp", "AlphaCorp Guild")
	agentA1 = guild.NewAgent("agent-a1", "Alice Coordinator", "Lead", guildA.ID, []string{"planning", "dispatch"})
	if err := guildA.RegisterAgent(agentA1); err != nil {
		t.Fatalf("failed to register agent-a1: %v", err)
	}
	gwA = embassy.NewGateway("alpha-corp", guildA)

	// 2. Company B Setup
	guildB = guild.NewGuild("guild-beta", "beta-corp", "BetaCorp Guild")
	agentB1 = guild.NewAgent("agent-b1", "Bob Inventory Specialist", "Inventory", guildB.ID, []string{"catalog", "pricing"})
	if err := guildB.RegisterAgent(agentB1); err != nil {
		t.Fatalf("failed to register agent-b1: %v", err)
	}
	gwB = embassy.NewGateway("beta-corp", guildB)

	// 3. Bilateral Embassy Link Configuration
	gwA.ACL.RegisterPeer("beta-corp")
	gwB.ACL.RegisterPeer("alpha-corp")

	gwA.RegisterPeerGateway("beta-corp", gwB)
	gwB.RegisterPeerGateway("alpha-corp", gwA)

	return
}

// TestAC3_StructuralIsolationAndDirectBypassImpossibility verifies:
// 1. An agent in Company A cannot directly invoke an agent or tool in Company B via Guild (returns ErrUnauthorized).
// 2. An agent in Company A cannot register or resolve Company B agents inside its own Guild.
// 3. Cross-company access is ONLY possible through the Embassy border gateway.
func TestAC3_StructuralIsolationAndDirectBypassImpossibility(t *testing.T) {
	guildA, agentA1, gwA, guildB, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	// Register a tool on Bob in Company B
	catalogTool, err := guild.NewFunctionalTool(
		"query_catalog",
		"Returns available public items",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			return map[string]any{
				"items": []string{"Server-Rack-1U", "SSD-Enterprise-4TB"},
				"count": 2,
			}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create tool: %v", err)
	}
	if err := agentB1.RegisterTool(catalogTool); err != nil {
		t.Fatalf("failed to register tool: %v", err)
	}

	// Gateway B exports the tool in its public catalog
	gwB.ACL.ExportTool("query_catalog")

	// --- BYPASS ATTEMPT 1: Direct cross-guild invocation on Guild B by Agent A1 ---
	// Agent A1 attempts to bypass Embassy and call Bob directly on Guild B
	_, directCallErr := guildB.CallAgentTool(ctx, agentA1.ID, agentB1.ID, "query_catalog", map[string]any{})
	if directCallErr == nil {
		t.Fatalf("SECURITY VIOLATION: direct cross-guild tool invocation succeeded; expected ErrUnauthorized")
	}
	if !errors.Is(directCallErr, models.ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized for foreign caller on target guild, got: %v", directCallErr)
	}

	// --- BYPASS ATTEMPT 2: Calling non-existent foreign agent on Home Guild A ---
	// Agent A1 attempts to call Bob directly on Guild A
	_, homeCallErr := guildA.CallAgentTool(ctx, agentA1.ID, agentB1.ID, "query_catalog", map[string]any{})
	if homeCallErr == nil {
		t.Fatalf("SECURITY VIOLATION: calling foreign agent on home guild succeeded; expected ErrAgentNotFound")
	}
	if !errors.Is(homeCallErr, models.ErrAgentNotFound) {
		t.Errorf("expected ErrAgentNotFound for foreign agent on home guild, got: %v", homeCallErr)
	}

	// --- BYPASS ATTEMPT 3: Rogue cross-guild agent registration ---
	// Attempting to register Bob (Guild B) into Guild A
	rogueRegErr := guildA.RegisterAgent(agentB1)
	if rogueRegErr == nil {
		t.Fatalf("SECURITY VIOLATION: registering foreign agent into home guild succeeded; expected ErrCrossGuildProhibited")
	}
	if !errors.Is(rogueRegErr, models.ErrCrossGuildProhibited) {
		t.Errorf("expected ErrCrossGuildProhibited for rogue cross-guild registration, got: %v", rogueRegErr)
	}

	// --- LEGITIMATE ROUTE: Transiting via Embassy Gateway ---
	borderReq := &models.BorderRequest{
		RequestID:     "req-ac3-valid-001",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "query_catalog",
		Payload:       map[string]any{"filter": "enterprise"},
		RequiresHITL:  false,
		Timestamp:     time.Now(),
	}

	resp, err := gwA.SendCrossBorder(ctx, borderReq)
	if err != nil {
		t.Fatalf("legitimate Embassy cross-border request failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected successful response, got error: %s", resp.Error)
	}
	if resp.Data == nil || resp.Data["count"] != 2 {
		t.Fatalf("unexpected response data from legitimate border transit: %v", resp.Data)
	}
}

// TestAC4_DataSanitizationAndDLPFilter verifies:
// 1. DataSanitizer redacts/filters confidential fields (auth_token, company_private_tax_id, internal_budget_limit, private_*).
// 2. Sensitive values are never transmitted across the border in plaintext.
// 3. Responses returning from Company B are also sanitized before reaching Company A.
// 4. ACL blocks unexported internal tools (e.g., admin_dump_database).
func TestAC4_DataSanitizationAndDLPFilter(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	var receivedPayload map[string]any
	var payloadLock sync.Mutex

	// Tool in Company B that records whatever payload reaches it
	orderTool, err := guild.NewFunctionalTool(
		"create_order",
		"Processes corporate orders",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			payloadLock.Lock()
			receivedPayload = input
			payloadLock.Unlock()

			return map[string]any{
				"order_id":         "ORD-9988",
				"status":           "confirmed",
				"company_secret":   "BETA_INTERNAL_DB_PASSWORD_XYZ", // internal secret in response
				"authorized_quota": 500,
			}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create order tool: %v", err)
	}
	if err := agentB1.RegisterTool(orderTool); err != nil {
		t.Fatalf("failed to register order tool: %v", err)
	}
	gwB.ACL.ExportTool("create_order")

	// Register an unexported internal administrative tool on Bob
	adminTool, err := guild.NewFunctionalTool(
		"admin_dump_database",
		"Internal DBA tool",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			return map[string]any{"dump": "all_internal_secrets"}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create admin tool: %v", err)
	}
	if err := agentB1.RegisterTool(adminTool); err != nil {
		t.Fatalf("failed to register admin tool: %v", err)
	}
	// Note: admin_dump_database is deliberately NOT exported in gwB.ACL!

	// 1. Outbound Payload containing sensitive confidential data
	confidentialPayload := map[string]any{
		"sku":                    "ITEM-PRO-100",
		"quantity":               20,
		"auth_token":             "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.supersecretkey",
		"internal_budget_limit":  750000,
		"company_private_tax_id": "TAX-ALPHA-998877",
		"private_memo":           "Do not disclose our maximum negotiation ceiling of $45",
		"nested_info": map[string]any{
			"api_key":      "SECRET-API-KEY-112233",
			"delivery_hub": "WAREHOUSE-4",
		},
		"slice_data": []any{
			map[string]any{"secret_credential": "PWD-12345"},
			"public_note",
		},
	}

	req := &models.BorderRequest{
		RequestID:     "req-ac4-dlp-001",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "create_order",
		Payload:       confidentialPayload,
		RequiresHITL:  false,
		Timestamp:     time.Now(),
	}

	resp, err := gwA.SendCrossBorder(ctx, req)
	if err != nil {
		t.Fatalf("SendCrossBorder failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected border response success, got error: %s", resp.Error)
	}

	// 2. Verify Company B received sanitized data (Zero Plaintext Secrets)
	payloadLock.Lock()
	defer payloadLock.Unlock()

	// Plaintext sensitive strings must NOT appear anywhere in received payload
	forbiddenValues := []any{
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.supersecretkey",
		750000,
		"TAX-ALPHA-998877",
		"Do not disclose our maximum negotiation ceiling of $45",
		"SECRET-API-KEY-112233",
		"PWD-12345",
	}

	for _, fv := range forbiddenValues {
		if containsValue(receivedPayload, fv) {
			t.Fatalf("DLP FAILURE: confidential plaintext value %v was transmitted across the border!", fv)
		}
	}

	// Verify confidential fields are redacted
	if receivedPayload["auth_token"] != "[REDACTED]" {
		t.Errorf("expected auth_token to be [REDACTED], got: %v", receivedPayload["auth_token"])
	}
	if receivedPayload["internal_budget_limit"] != "[REDACTED]" {
		t.Errorf("expected internal_budget_limit to be [REDACTED], got: %v", receivedPayload["internal_budget_limit"])
	}
	if receivedPayload["company_private_tax_id"] != "[REDACTED]" {
		t.Errorf("expected company_private_tax_id to be [REDACTED], got: %v", receivedPayload["company_private_tax_id"])
	}
	if receivedPayload["private_memo"] != "[REDACTED]" {
		t.Errorf("expected private_memo to be [REDACTED], got: %v", receivedPayload["private_memo"])
	}

	// Non-sensitive fields must be intact
	if receivedPayload["sku"] != "ITEM-PRO-100" || receivedPayload["quantity"] != 20 {
		t.Errorf("non-confidential fields were corrupted by sanitizer: %v", receivedPayload)
	}

	// 3. Verify Response Sanitization: Company B's internal secrets are redacted
	if resp.Data["company_secret"] != "[REDACTED]" {
		t.Errorf("response sanitizer failed to redact company_secret: got %v", resp.Data["company_secret"])
	}
	if resp.Data["order_id"] != "ORD-9988" {
		t.Errorf("response order_id corrupted: got %v", resp.Data["order_id"])
	}

	// 4. Verify ACL blocks unexported tool
	unexportedReq := &models.BorderRequest{
		RequestID:     "req-ac4-unexported-002",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "admin_dump_database",
		Payload:       map[string]any{},
		RequiresHITL:  false,
		Timestamp:     time.Now(),
	}

	unexpResp, unexpErr := gwA.SendCrossBorder(ctx, unexportedReq)
	if unexpErr == nil {
		t.Fatalf("SECURITY VIOLATION: invocation of unexported tool admin_dump_database succeeded; expected ErrACLForbidden")
	}
	if !errors.Is(unexpErr, models.ErrACLForbidden) {
		t.Errorf("expected ErrACLForbidden for unexported tool, got: %v", unexpErr)
	}
	if unexpResp == nil || unexpResp.Success {
		t.Errorf("expected unexported response success=false, got: %v", unexpResp)
	}

	// 5. Verify ACL blocks unauthorized peer company
	unauthReq := &models.BorderRequest{
		RequestID:     "req-ac4-unauth-peer-003",
		OriginCompany: "rogue-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: "rogue-agent",
		TargetTool:    "create_order",
		Payload:       map[string]any{},
		Timestamp:     time.Now(),
	}

	_, unauthErr := gwB.HandleInbound(ctx, unauthReq)
	if unauthErr == nil {
		t.Fatalf("SECURITY VIOLATION: inbound request from unauthorized peer succeeded; expected ErrACLForbidden")
	}
	if !errors.Is(unauthErr, models.ErrACLForbidden) {
		t.Errorf("expected ErrACLForbidden for unauthorized peer, got: %v", unauthErr)
	}
}

// TestAC4_SanitizerStripMode verifies strip mode completely removes sensitive keys.
func TestAC4_SanitizerStripMode(t *testing.T) {
	sanitizer := embassy.NewDataSanitizer(embassy.WithStripMode(true))

	data := map[string]any{
		"public_field":           "safe",
		"auth_token":             "jwt-12345",
		"company_private_tax_id": "TAX-123",
		"internal_budget_limit":  1000000,
	}

	sanitized := sanitizer.SanitizeOutbound(data)

	if _, exists := sanitized["auth_token"]; exists {
		t.Errorf("expected auth_token to be stripped, but key still exists")
	}
	if _, exists := sanitized["company_private_tax_id"]; exists {
		t.Errorf("expected company_private_tax_id to be stripped, but key still exists")
	}
	if _, exists := sanitized["internal_budget_limit"]; exists {
		t.Errorf("expected internal_budget_limit to be stripped, but key still exists")
	}
	if sanitized["public_field"] != "safe" {
		t.Errorf("public_field was corrupted: %v", sanitized["public_field"])
	}
}

// TestAC5_HITLWorkflow_SuspendAndApprove verifies:
// 1. A request requiring HITL is suspended in awaiting_approval status.
// 2. Caller goroutine is blocked and ticket appears in ListPendingTickets().
// 3. Human operator approves ticket -> execution resumes cleanly and returns successful result.
func TestAC5_HITLWorkflow_SuspendAndApprove(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	var toolExecuted atomic.Bool
	transferTool, err := guild.NewFunctionalTool(
		"execute_wire_transfer",
		"Executes inter-company fund transfers",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			toolExecuted.Store(true)
			return map[string]any{
				"transfer_id": "TXN-778899",
				"status":      "settled",
				"amount":      input["amount"],
			}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create tool: %v", err)
	}
	if err := agentB1.RegisterTool(transferTool); err != nil {
		t.Fatalf("failed to register tool: %v", err)
	}
	gwB.ACL.ExportTool("execute_wire_transfer")

	req := &models.BorderRequest{
		RequestID:     "req-ac5-hitl-approve-001",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "execute_wire_transfer",
		Payload:       map[string]any{"amount": 50000.0, "currency": "USD"},
		RequiresHITL:  true, // Enforces Human-in-the-Loop
		Timestamp:     time.Now(),
	}

	type resultHolder struct {
		resp *models.BorderResponse
		err  error
	}
	resChan := make(chan resultHolder, 1)

	// Step a: Launch cross-border request in background goroutine
	go func() {
		resp, err := gwA.SendCrossBorder(ctx, req)
		resChan <- resultHolder{resp: resp, err: err}
	}()

	// Give goroutine a moment to reach suspension
	time.Sleep(20 * time.Millisecond)

	// Assert caller is currently blocked (no response yet received)
	select {
	case res := <-resChan:
		t.Fatalf("request completed prematurely without human approval: resp=%v, err=%v", res.resp, res.err)
	default:
		// Expected: goroutine is suspended awaiting approval
	}

	// Verify ticket is listed in pending tickets
	pending := gwA.HITL.ListPendingTickets()
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending HITL ticket, got %d", len(pending))
	}

	ticket := pending[0]
	if ticket.Status != models.ApprovalStatusAwaiting {
		t.Fatalf("expected ticket status %s, got %s", models.ApprovalStatusAwaiting, ticket.Status)
	}
	if ticket.TargetCompany != "beta-corp" || ticket.TargetTool != "execute_wire_transfer" {
		t.Fatalf("unexpected ticket metadata: %v", ticket)
	}

	// Target tool in Company B must not have executed yet
	if toolExecuted.Load() {
		t.Fatalf("SECURITY VIOLATION: target tool executed before human operator approved!")
	}

	// Step b: Human operator approves ticket
	operatorID := "compliance-officer-alice"
	if err := gwA.HITL.Approve(ticket.ID, operatorID); err != nil {
		t.Fatalf("failed to approve ticket: %v", err)
	}

	// Step c: Execution unblocks and returns success
	select {
	case res := <-resChan:
		if res.err != nil {
			t.Fatalf("expected success after HITL approval, got error: %v", res.err)
		}
		if res.resp == nil || !res.resp.Success {
			t.Fatalf("expected successful response, got: %v", res.resp)
		}
		if res.resp.Data["status"] != "settled" {
			t.Errorf("unexpected settlement status: %v", res.resp.Data)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for execution to resume after approval")
	}

	// Verify tool was executed
	if !toolExecuted.Load() {
		t.Fatalf("target tool was not executed after approval")
	}

	// Verify ticket record post-approval
	updatedTicket, err := gwA.HITL.GetTicket(ticket.ID)
	if err != nil {
		t.Fatalf("failed to get ticket: %v", err)
	}
	if updatedTicket.Status != models.ApprovalStatusApproved {
		t.Errorf("expected ticket status approved, got: %s", updatedTicket.Status)
	}
	if updatedTicket.OperatorID != operatorID {
		t.Errorf("expected operator ID %s, got: %s", operatorID, updatedTicket.OperatorID)
	}
	if updatedTicket.DecidedAt == nil {
		t.Errorf("expected decided_at timestamp to be populated")
	}
	if len(gwA.HITL.ListPendingTickets()) != 0 {
		t.Errorf("expected 0 pending tickets after approval, got %d", len(gwA.HITL.ListPendingTickets()))
	}
}

// TestAC5_HITLWorkflow_SuspendAndReject verifies:
// 1. A request requiring HITL is suspended in awaiting_approval status.
// 2. Operator rejects ticket with a rationale.
// 3. Execution unblocks with ErrHITLRejected, and the target tool is NEVER executed.
func TestAC5_HITLWorkflow_SuspendAndReject(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	var toolExecutionCount atomic.Int32
	riskTool, err := guild.NewFunctionalTool(
		"modify_credit_limit",
		"Modifies line of credit",
		func(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
			toolExecutionCount.Add(1)
			return map[string]any{"status": "credit_limit_updated"}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create tool: %v", err)
	}
	if err := agentB1.RegisterTool(riskTool); err != nil {
		t.Fatalf("failed to register tool: %v", err)
	}
	gwB.ACL.ExportTool("modify_credit_limit")

	req := &models.BorderRequest{
		RequestID:     "req-ac5-hitl-reject-002",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "modify_credit_limit",
		Payload:       map[string]any{"new_limit": 10000000.0},
		RequiresHITL:  true,
		Timestamp:     time.Now(),
	}

	type resultHolder struct {
		resp *models.BorderResponse
		err  error
	}
	resChan := make(chan resultHolder, 1)

	go func() {
		resp, err := gwA.SendCrossBorder(ctx, req)
		resChan <- resultHolder{resp: resp, err: err}
	}()

	time.Sleep(20 * time.Millisecond)

	pending := gwA.HITL.ListPendingTickets()
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending ticket, got %d", len(pending))
	}
	ticket := pending[0]

	// Operator rejects the ticket
	operatorID := "risk-manager-bob"
	rejectReason := "Risk score 94/100 exceeds uncollateralized limit"
	if err := gwA.HITL.Reject(ticket.ID, operatorID, rejectReason); err != nil {
		t.Fatalf("failed to reject ticket: %v", err)
	}

	// Execution should immediately unblock with ErrHITLRejected
	select {
	case res := <-resChan:
		if res.err == nil {
			t.Fatalf("expected error on rejected ticket, but got nil")
		}
		if !errors.Is(res.err, models.ErrHITLRejected) {
			t.Errorf("expected ErrHITLRejected, got: %v", res.err)
		}
		if res.resp == nil || res.resp.Success {
			t.Errorf("expected response success=false, got: %v", res.resp)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for execution to unblock after rejection")
	}

	// CRITICAL: Verify Company B's target tool was NEVER executed
	if toolExecutionCount.Load() != 0 {
		t.Fatalf("SECURITY VIOLATION: target tool was executed despite human operator rejection! Count=%d", toolExecutionCount.Load())
	}

	// Check ticket state
	updatedTicket, err := gwA.HITL.GetTicket(ticket.ID)
	if err != nil {
		t.Fatalf("failed to get ticket: %v", err)
	}
	if updatedTicket.Status != models.ApprovalStatusRejected {
		t.Errorf("expected ticket status rejected, got: %s", updatedTicket.Status)
	}
	if updatedTicket.OperatorID != operatorID {
		t.Errorf("expected operator ID %s, got: %s", operatorID, updatedTicket.OperatorID)
	}
	if updatedTicket.DecisionReason != rejectReason {
		t.Errorf("expected decision reason %q, got: %q", rejectReason, updatedTicket.DecisionReason)
	}
}

// TestEdgeCases_HITLTimeout verifies that a suspended request respects context timeout.
func TestEdgeCases_HITLTimeout(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)

	mockTool, _ := guild.NewFunctionalTool("echo_tool", "Echo", func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
		return in, nil
	})
	_ = agentB1.RegisterTool(mockTool)
	gwB.ACL.ExportTool("echo_tool")

	req := &models.BorderRequest{
		RequestID:     "req-hitl-timeout-003",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "echo_tool",
		Payload:       map[string]any{"data": "test"},
		RequiresHITL:  true,
		Timestamp:     time.Now(),
	}

	timeoutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	_, err := gwA.SendCrossBorder(timeoutCtx, req)
	if err == nil {
		t.Fatalf("expected timeout error, got nil")
	}
	if !errors.Is(err, models.ErrHITLTimeout) && !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected ErrHITLTimeout or DeadlineExceeded, got: %v", err)
	}

	// Pending tickets must be 0 after timeout
	if len(gwA.HITL.ListPendingTickets()) != 0 {
		t.Errorf("expected 0 pending tickets after timeout, got: %d", len(gwA.HITL.ListPendingTickets()))
	}
}

// TestEdgeCases_HITLContextCancel verifies that manual context cancellation cleanly unblocks.
func TestEdgeCases_HITLContextCancel(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)

	mockTool, _ := guild.NewFunctionalTool("echo_tool", "Echo", func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
		return in, nil
	})
	_ = agentB1.RegisterTool(mockTool)
	gwB.ACL.ExportTool("echo_tool")

	req := &models.BorderRequest{
		RequestID:     "req-hitl-cancel-004",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "echo_tool",
		Payload:       map[string]any{},
		RequiresHITL:  true,
		Timestamp:     time.Now(),
	}

	cancelCtx, cancel := context.WithCancel(context.Background())

	resChan := make(chan error, 1)
	go func() {
		_, err := gwA.SendCrossBorder(cancelCtx, req)
		resChan <- err
	}()

	time.Sleep(20 * time.Millisecond)
	cancel() // cancel manually

	select {
	case err := <-resChan:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for cancelled request to unblock")
	}
}

// TestEdgeCases_HITLDuplicateDecisionsAndInvalidIDs checks robust error handling on tickets.
func TestEdgeCases_HITLDuplicateDecisionsAndInvalidIDs(t *testing.T) {
	hitl := embassy.NewHITLManager()

	// 1. Unknown ticket ID
	if err := hitl.Approve("non-existent", "operator-1"); !errors.Is(err, embassy.ErrTicketNotFound) {
		t.Errorf("expected ErrTicketNotFound, got: %v", err)
	}
	if err := hitl.Reject("non-existent", "operator-1", "reason"); !errors.Is(err, embassy.ErrTicketNotFound) {
		t.Errorf("expected ErrTicketNotFound, got: %v", err)
	}
	if _, err := hitl.GetTicket("non-existent"); !errors.Is(err, embassy.ErrTicketNotFound) {
		t.Errorf("expected ErrTicketNotFound on GetTicket, got: %v", err)
	}

	// 2. Empty operator ID
	ticket, err := hitl.CreateTicket(&models.BorderRequest{
		OriginCompany: "alpha",
		TargetCompany: "beta",
		TargetTool:    "tool1",
	}, nil)
	if err != nil {
		t.Fatalf("failed to create ticket: %v", err)
	}

	if err := hitl.Approve(ticket.ID, ""); !errors.Is(err, embassy.ErrInvalidOperatorID) {
		t.Errorf("expected ErrInvalidOperatorID on empty approve, got: %v", err)
	}
	if err := hitl.Reject(ticket.ID, "", "reason"); !errors.Is(err, embassy.ErrInvalidOperatorID) {
		t.Errorf("expected ErrInvalidOperatorID on empty reject, got: %v", err)
	}

	// 3. Double decision: approve once, then approve/reject again
	if err := hitl.Approve(ticket.ID, "op1"); err != nil {
		t.Fatalf("initial approve failed: %v", err)
	}
	if err := hitl.Approve(ticket.ID, "op2"); !errors.Is(err, embassy.ErrTicketNotPending) {
		t.Errorf("expected ErrTicketNotPending on duplicate approve, got: %v", err)
	}
	if err := hitl.Reject(ticket.ID, "op2", "reason"); !errors.Is(err, embassy.ErrTicketNotPending) {
		t.Errorf("expected ErrTicketNotPending on reject after approve, got: %v", err)
	}

	// 4. Create another ticket and reject, then attempt approve
	ticket2, _ := hitl.CreateTicket(&models.BorderRequest{
		OriginCompany: "alpha",
		TargetCompany: "beta",
		TargetTool:    "tool2",
	}, nil)
	if err := hitl.Reject(ticket2.ID, "op1", "declined"); err != nil {
		t.Fatalf("initial reject failed: %v", err)
	}
	if err := hitl.Approve(ticket2.ID, "op2"); !errors.Is(err, embassy.ErrTicketNotPending) {
		t.Errorf("expected ErrTicketNotPending on approve after reject, got: %v", err)
	}
}

// TestEdgeCases_BorderValidation checks malformed requests and unlinked peers.
func TestEdgeCases_BorderValidation(t *testing.T) {
	_, _, gwA, _, _, _ := setupBilateralTestSystem(t)
	ctx := context.Background()

	// Nil request
	if _, err := gwA.SendCrossBorder(ctx, nil); err == nil {
		t.Errorf("expected error for nil SendCrossBorder request")
	}
	if _, err := gwA.HandleInbound(ctx, nil); err == nil {
		t.Errorf("expected error for nil HandleInbound request")
	}

	// Missing TargetCompany
	if _, err := gwA.SendCrossBorder(ctx, &models.BorderRequest{TargetTool: "t"}); err == nil {
		t.Errorf("expected error for missing TargetCompany")
	}

	// Missing TargetTool
	if _, err := gwA.SendCrossBorder(ctx, &models.BorderRequest{TargetCompany: "beta-corp"}); err == nil {
		t.Errorf("expected error for missing TargetTool")
	}

	// Unregistered peer gateway
	gwA.ACL.RegisterPeer("unregistered-corp")
	if _, err := gwA.SendCrossBorder(ctx, &models.BorderRequest{
		TargetCompany: "unregistered-corp",
		TargetTool:    "t",
	}); err == nil {
		t.Errorf("expected error for missing peer gateway registration")
	}
}

// TestEdgeCases_ACLRevocationAndPeerGrants tests fine-grained tool authorization.
func TestEdgeCases_ACLRevocationAndPeerGrants(t *testing.T) {
	acl := embassy.NewACL()

	acl.RegisterPeer("peer-1")
	if !acl.IsPeerAllowed("peer-1") {
		t.Errorf("expected peer-1 to be allowed")
	}

	acl.RevokePeer("peer-1")
	if acl.IsPeerAllowed("peer-1") {
		t.Errorf("expected peer-1 to be revoked")
	}

	// Tool export and unexport
	acl.ExportTool("tool-pub")
	if !acl.IsToolExported("tool-pub") {
		t.Errorf("expected tool-pub to be exported")
	}
	acl.UnexportTool("tool-pub")
	if acl.IsToolExported("tool-pub") {
		t.Errorf("expected tool-pub to be unexported")
	}

	// Peer-specific grants
	acl.RegisterPeer("peer-special")
	acl.GrantToolToPeer("peer-special", "tool-private")
	if !acl.IsToolAllowedForPeer("peer-special", "tool-private") {
		t.Errorf("expected tool-private to be allowed for peer-special")
	}
	if acl.IsToolAllowedForPeer("other-peer", "tool-private") {
		t.Errorf("tool-private must not be allowed for other-peer")
	}

	acl.RevokeToolFromPeer("peer-special", "tool-private")
	if acl.IsToolAllowedForPeer("peer-special", "tool-private") {
		t.Errorf("tool-private should be revoked for peer-special")
	}
}

// TestConcurrency_HighThroughputCrossBorderTraffic stress tests parallel border crossings.
func TestConcurrency_HighThroughputCrossBorderTraffic(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	mockTool, _ := guild.NewFunctionalTool(
		"concurrent_worker",
		"Handles parallel load",
		func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
			idx := in["idx"]
			return map[string]any{"echo": idx, "processed": true}, nil
		},
	)
	_ = agentB1.RegisterTool(mockTool)
	gwB.ACL.ExportTool("concurrent_worker")

	const workerCount = 30
	var wg sync.WaitGroup
	var successCount atomic.Int32

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := &models.BorderRequest{
				RequestID:     time.Now().Format("20060102150405.000000"),
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: agentA1.ID,
				TargetTool:    "concurrent_worker",
				Payload: map[string]any{
					"idx":        idx,
					"auth_token": "secret-token-to-sanitize",
				},
				RequiresHITL: false,
			}

			resp, err := gwA.SendCrossBorder(ctx, req)
			if err == nil && resp.Success && resp.Data["processed"] == true {
				successCount.Add(1)
			}
		}(i)
	}

	wg.Wait()

	if successCount.Load() != workerCount {
		t.Errorf("expected %d successful concurrent border requests, got %d", workerCount, successCount.Load())
	}
}

// Helper to recursively check if a target value is present in map or slices
func containsValue(data any, target any) bool {
	if data == nil {
		return false
	}
	switch v := data.(type) {
	case map[string]any:
		for _, val := range v {
			if containsValue(val, target) {
				return true
			}
		}
	case []any:
		for _, val := range v {
			if containsValue(val, target) {
				return true
			}
		}
	default:
		if v == target {
			return true
		}
	}
	return false
}
