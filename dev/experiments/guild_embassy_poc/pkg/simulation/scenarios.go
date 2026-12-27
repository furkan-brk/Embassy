// The scenarios of the experiment.

package simulation

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/company"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// ScenarioResult represents the outcome of an individual simulation scenario.
type ScenarioResult struct {
	Phase       int           `json:"phase"`
	ScenarioID  string        `json:"scenario_id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Status      string        `json:"status"` // "PASS" or "FAIL"
	Duration    time.Duration `json:"duration"`
	Details     map[string]any `json:"details,omitempty"`
	Error       error         `json:"-"`
}

// RunScenario1_1_AsyncTaskDelegation executes Scenario 1.1:
// Asynchronous task delegation via Channel: Agent A1 creates task, Agent A2 claims it via
// atomic CAS, updates state (pending -> claimed -> in_progress -> completed), and completes it.
func RunScenario1_1_AsyncTaskDelegation(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       1,
		ScenarioID:  "SCENARIO-1.1",
		Title:       "Async Task Delegation & State Machine",
		Description: "Agent A1 broadcasts audit task via Guild Channel; Agent A2 claims via atomic CAS and completes work",
		Details:     make(map[string]any),
	}

	taskID := fmt.Sprintf("task-fin-audit-%d", time.Now().UnixNano())
	task := &models.Task{
		ID:                   taskID,
		Title:                "Q3 Enterprise Financial & Risk Audit",
		Description:          "Perform comprehensive risk and budget audit on foreign vendor procurement",
		CreatorID:            topo.AgentA1.ID,
		RequiredCapabilities: []string{"risk_analysis"},
		Payload: map[string]any{
			"quarter":            "Q3",
			"fiscal_year":        2026,
			"target_expenditure": 50000.0,
		},
	}

	// Agent A2 subscribes to the Guild channel
	taskSub, unsub := topo.AlphaCorp.Guild.Channel.SubscribeTasks()
	defer unsub()

	// Agent A1 publishes task
	if err := topo.AlphaCorp.Guild.PublishTask(task); err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to publish task: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Agent A2 receives the task asynchronously via channel
	select {
	case received := <-taskSub:
		if received.ID != taskID {
			// Skip other tasks if any
		}
		if received.Status != models.TaskStatusPending {
			res.Status = "FAIL"
			res.Error = fmt.Errorf("expected received task in pending state, got: %s", received.Status)
			res.Duration = time.Since(start)
			return res, res.Error
		}
	case <-time.After(2 * time.Second):
		res.Status = "FAIL"
		res.Error = errors.New("timeout waiting for task notification on guild channel")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Agent A2 atomically claims task via CAS
	claimed, err := topo.AlphaCorp.Guild.ClaimTask(taskID, topo.AgentA2.ID)
	if err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to claim task: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}
	if claimed.Status != models.TaskStatusClaimed || claimed.AssigneeID != topo.AgentA2.ID {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexpected task status after claim: status=%s, assignee=%s", claimed.Status, claimed.AssigneeID)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Verify CAS mutual exclusion: secondary claim must fail with ErrTaskAlreadyClaimed
	_, dupErr := topo.AlphaCorp.Guild.ClaimTask(taskID, topo.AgentA1.ID)
	if !errors.Is(dupErr, models.ErrTaskAlreadyClaimed) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrTaskAlreadyClaimed on duplicate claim, got: %v", dupErr)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Agent A2 transitions task to in_progress
	inProg, err := topo.AlphaCorp.Guild.StartTask(taskID, topo.AgentA2.ID)
	if err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to start task: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}
	if inProg.Status != models.TaskStatusInProgress {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected task status in_progress, got: %s", inProg.Status)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Agent A2 completes work
	auditResult := map[string]any{
		"audit_status":       "APPROVED",
		"risk_factor":        "LOW",
		"authorized_budget":  50000.0,
		"compliance_officer": "agent-a2-data-specialist",
	}
	if err := topo.AlphaCorp.Guild.CompleteTask(taskID, topo.AgentA2.ID, auditResult); err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to complete task: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Verify final state
	finalTask, err := topo.AlphaCorp.Guild.GetTask(taskID)
	if err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to retrieve finalized task: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}
	if finalTask.Status != models.TaskStatusCompleted || finalTask.CompletedAt == nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("task not in completed state: status=%s", finalTask.Status)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["task_id"] = taskID
	res.Details["final_status"] = string(finalTask.Status)
	res.Details["revision_id"] = finalTask.RevisionID
	res.Details["assignee"] = finalTask.AssigneeID
	return res, nil
}

// RunScenario1_2_DirectAgentAsATool executes Scenario 1.2:
// Direct Agent-as-a-Tool / In-Guild RPC: Agent A1 synchronously invokes Agent A2's
// calculate_risk_score tool via Guild.CallAgentTool and integrates result into workflow.
func RunScenario1_2_DirectAgentAsATool(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       1,
		ScenarioID:  "SCENARIO-1.2",
		Title:       "Direct Agent-as-a-Tool (In-Guild RPC)",
		Description: "Agent A1 invokes Agent A2's calculate_risk_score tool via synchronous in-guild RPC",
		Details:     make(map[string]any),
	}

	input := map[string]any{
		"transaction_type": "cross_border_purchase",
		"estimated_amount": 21250.0,
		"partner":          "BetaCorp",
	}

	output, err := topo.AlphaCorp.Guild.CallAgentTool(
		ctx,
		topo.AgentA1.ID,
		topo.AgentA2.ID,
		"calculate_risk_score",
		input,
	)
	if err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("failed to call calculate_risk_score: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	riskScore, ok := output["risk_score"].(int)
	if !ok || riskScore != 15 {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexpected risk_score output: %v", output["risk_score"])
		res.Duration = time.Since(start)
		return res, res.Error
	}

	riskLevel, _ := output["risk_level"].(string)
	approved, _ := output["approved_for_dispatch"].(bool)
	if riskLevel != "LOW" || !approved {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexpected risk evaluation: level=%s, approved=%v", riskLevel, approved)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	if atomic.LoadInt64(&topo.RiskToolInvocations) == 0 {
		res.Status = "FAIL"
		res.Error = errors.New("risk tool execution counter was not incremented")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["caller"] = topo.AgentA1.ID
	res.Details["target"] = topo.AgentA2.ID
	res.Details["tool"] = "calculate_risk_score"
	res.Details["risk_score"] = riskScore
	res.Details["risk_level"] = riskLevel
	res.Details["approved_for_dispatch"] = approved
	return res, nil
}

// RunScenario2_1_CrossBorderDLP executes Scenario 2.1:
// Cross-Border Request with DLP Filtering: Agent A1 requests quote from Company B's Agent B1 via Embassy.
// Payload contains confidential fields (internal_budget_limit, company_private_tax_id, auth_token).
// Alpha Embassy filters/redacts them so Company B never receives plaintext secrets.
// Inbound ACL verifies origin and executes get_product_quote.
func RunScenario2_1_CrossBorderDLP(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       2,
		ScenarioID:  "SCENARIO-2.1",
		Title:       "Cross-Border Embassy Transit & DLP Data Isolation",
		Description: "Agent A1 requests quote from BetaCorp Agent B1 via Embassy; confidential secrets redacted by DLP before crossing border",
		Details:     make(map[string]any),
	}

	secretBudget := "$50,000"
	secretTaxID := "TAX-US-9912"
	secretToken := "sk_internal_secret_9988"

	req := &models.BorderRequest{
		RequestID:     fmt.Sprintf("req-quote-%d", time.Now().UnixNano()),
		OriginCompany: topo.AlphaCorp.ID,
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "get_product_quote",
		Payload: map[string]any{
			"product_sku":            "WIDGET-99",
			"requested_quantity":     500,
			"internal_budget_limit":  secretBudget,
			"company_private_tax_id": secretTaxID,
			"auth_token":             secretToken,
		},
		RequiresHITL: false,
	}

	resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
	if err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("cross-border request failed: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	if !resp.Success {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("cross-border response was unsuccessful: %s", resp.Error)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// 1. Verify received payload at Company B to confirm DLP redaction
	received := topo.GetLastReceivedQuotePayload()
	if received == nil {
		res.Status = "FAIL"
		res.Error = errors.New("target company tool did not record received payload")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Plaintext secrets must NEVER be received by Company B
	if received["internal_budget_limit"] == secretBudget ||
		received["company_private_tax_id"] == secretTaxID ||
		received["auth_token"] == secretToken {
		res.Status = "FAIL"
		res.Error = errors.New("CRITICAL DLP LEAK: Plaintext secrets were delivered across the border to Company B")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Sensitive keys must be redacted
	if received["internal_budget_limit"] != "[REDACTED]" ||
		received["company_private_tax_id"] != "[REDACTED]" ||
		received["auth_token"] != "[REDACTED]" {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected sensitive fields to be [REDACTED], got: budget=%v, tax_id=%v, token=%v",
			received["internal_budget_limit"], received["company_private_tax_id"], received["auth_token"])
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Non-sensitive fields must arrive intact
	if received["product_sku"] != "WIDGET-99" || received["requested_quantity"] != 500 {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("non-sensitive payload was corrupted during transit: %v", received)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// 2. Verify returned quote data
	quoteID, _ := resp.Data["quote_id"].(string)
	totalAmount, _ := resp.Data["total_amount"].(float64)
	if quoteID == "" || totalAmount != 21250.0 {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexpected quote response data: quote_id=%s, total=%v", quoteID, totalAmount)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["request_id"] = req.RequestID
	res.Details["target_tool"] = req.TargetTool
	res.Details["quote_id"] = quoteID
	res.Details["total_amount"] = totalAmount
	res.Details["dlp_redacted_fields"] = []string{"internal_budget_limit", "company_private_tax_id", "auth_token"}
	return res, nil
}

// RunScenario3_1_HITLSuspendAndApprove executes Scenario 3.1:
// Suspended Transaction & Explicit Operator Approval:
// Agent A1 initiates high-value purchase order ($21,250) to Company B's Agent B2 requiring HITL (RequiresHITL = true).
// Request suspends in awaiting_approval. Simulation inspects pending queue, validates suspended state,
// then operator compliance_officer_alice calls Approve(). Request unblocks, crosses border,
// executes on Agent B2, and returns settlement confirmation.
func RunScenario3_1_HITLSuspendAndApprove(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       3,
		ScenarioID:  "SCENARIO-3.1",
		Title:       "HITL Border Gate: Suspension & Operator Approval",
		Description: "High-value purchase order ($21,250) suspends in awaiting_approval; operator approves and order completes",
		Details:     make(map[string]any),
	}

	req := &models.BorderRequest{
		RequestID:     fmt.Sprintf("req-po-settle-%d", time.Now().UnixNano()),
		OriginCompany: topo.AlphaCorp.ID,
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "process_purchase_order",
		Payload: map[string]any{
			"quote_id":   "QUOTE-BETA-7781",
			"amount":     21250.0,
			"vendor_sku": "WIDGET-99",
		},
		RequiresHITL: true,
	}

	type callResult struct {
		resp *models.BorderResponse
		err  error
	}
	resChan := make(chan callResult, 1)

	// Send request in background goroutine — it must suspend awaiting human approval
	go func() {
		r, e := topo.AlphaCorp.SendCrossBorder(ctx, req)
		resChan <- callResult{resp: r, err: e}
	}()

	// Allow goroutine to reach suspension
	var ticket *models.ApprovalTicket
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tickets := topo.AlphaCorp.Embassy.HITL.ListPendingTickets()
		for _, t := range tickets {
			if t.TargetTool == req.TargetTool && t.OriginCompany == req.OriginCompany && t.CallerAgentID == req.CallerAgentID {
				ticket = t
				break
			}
		}
		if ticket != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if ticket == nil {
		res.Status = "FAIL"
		res.Error = errors.New("approval ticket was not found in pending queue")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Verify suspended state: call must NOT have returned yet
	select {
	case earlyRes := <-resChan:
		res.Status = "FAIL"
		res.Error = fmt.Errorf("request proceeded without human approval: resp=%v, err=%v", earlyRes.resp, earlyRes.err)
		res.Duration = time.Since(start)
		return res, res.Error
	default:
		// Expected: still suspended
	}

	// Verify ticket status
	if ticket.Status != models.ApprovalStatusAwaiting {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ticket status awaiting_approval, got: %s", ticket.Status)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Operator compliance_officer_alice inspects and approves
	operatorID := "compliance_officer_alice"
	if err := topo.AlphaCorp.Embassy.HITL.Approve(ticket.ID, operatorID); err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("operator failed to approve ticket: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Await unblocked completion
	var finalRes callResult
	select {
	case finalRes = <-resChan:
	case <-time.After(3 * time.Second):
		res.Status = "FAIL"
		res.Error = errors.New("timed out waiting for approved request to complete")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	if finalRes.err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("approved request returned unexpected error: %w", finalRes.err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	if !finalRes.resp.Success {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("approved request response marked unsuccessful: %s", finalRes.resp.Error)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	confCode, _ := finalRes.resp.Data["confirmation_code"].(string)
	settleStatus, _ := finalRes.resp.Data["status"].(string)
	if confCode != "TX-SETTLE-OK-8841" || settleStatus != "SETTLED" {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexpected settlement data: code=%s, status=%s", confCode, settleStatus)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["ticket_id"] = ticket.ID
	res.Details["operator_id"] = operatorID
	res.Details["confirmation_code"] = confCode
	res.Details["settle_status"] = settleStatus
	return res, nil
}

// RunScenario3_2_HITLReject executes Scenario 3.2:
// Operator Rejection: High-risk unauthorized order is attempted. Operator calls Reject().
// Caller receives ErrHITLRejected, and target tool is NOT executed.
func RunScenario3_2_HITLReject(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       3,
		ScenarioID:  "SCENARIO-3.2",
		Title:       "HITL Border Gate: Operator Rejection & Fail-Closed Abort",
		Description: "High-risk unauthorized order is intercepted; operator rejects and target tool is never executed",
		Details:     make(map[string]any),
	}

	settleCallsBefore := atomic.LoadInt64(&topo.SettlementToolInvocations)

	req := &models.BorderRequest{
		RequestID:     fmt.Sprintf("req-fraud-po-%d", time.Now().UnixNano()),
		OriginCompany: topo.AlphaCorp.ID,
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "process_purchase_order",
		Payload: map[string]any{
			"quote_id":   "QUOTE-UNAUTHORIZED-9999",
			"amount":     999999.0,
			"vendor_sku": "HIGH-RISK-PROHIBITED-ASSET",
		},
		RequiresHITL: true,
	}

	type callResult struct {
		resp *models.BorderResponse
		err  error
	}
	resChan := make(chan callResult, 1)

	go func() {
		r, e := topo.AlphaCorp.SendCrossBorder(ctx, req)
		resChan <- callResult{resp: r, err: e}
	}()

	// Wait for ticket to be registered
	var ticket *models.ApprovalTicket
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tickets := topo.AlphaCorp.Embassy.HITL.ListPendingTickets()
		for _, t := range tickets {
			if t.TargetTool == req.TargetTool && t.OriginCompany == req.OriginCompany && t.CallerAgentID == req.CallerAgentID {
				ticket = t
				break
			}
		}
		if ticket != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if ticket == nil {
		res.Status = "FAIL"
		res.Error = errors.New("approval ticket was not found for rejection scenario")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	operatorID := "compliance_officer_alice"
	rejectReason := "Unauthorized expenditure: exceeds quarterly discretionary threshold"
	if err := topo.AlphaCorp.Embassy.HITL.Reject(ticket.ID, operatorID, rejectReason); err != nil {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("operator failed to reject ticket: %w", err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Await unblocked rejection response
	var finalRes callResult
	select {
	case finalRes = <-resChan:
	case <-time.After(3 * time.Second):
		res.Status = "FAIL"
		res.Error = errors.New("timed out waiting for rejected request to abort")
		res.Duration = time.Since(start)
		return res, res.Error
	}

	if !errors.Is(finalRes.err, models.ErrHITLRejected) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrHITLRejected, got: %v", finalRes.err)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// Verify target tool was NEVER executed on BetaCorp
	settleCallsAfter := atomic.LoadInt64(&topo.SettlementToolInvocations)
	if settleCallsAfter != settleCallsBefore {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("target tool was executed despite rejection! before=%d, after=%d", settleCallsBefore, settleCallsAfter)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["ticket_id"] = ticket.ID
	res.Details["operator_id"] = operatorID
	res.Details["reject_reason"] = rejectReason
	res.Details["tool_invocations_prevented"] = true
	return res, nil
}

// RunScenario4_1_UnauthorizedToolACL executes Scenario 4.1:
// Unauthorized Tool Access: Agent A1 attempts to invoke unexported internal tool admin_dump_database on Company B.
// Beta Embassy ACL strictly blocks with ErrACLForbidden.
func RunScenario4_1_UnauthorizedToolACL(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       4,
		ScenarioID:  "SCENARIO-4.1",
		Title:       "Border Security: Unauthorized Tool ACL Blocking",
		Description: "Agent A1 attempts to invoke unexported internal tool admin_dump_database; Beta Embassy blocks with ErrACLForbidden",
		Details:     make(map[string]any),
	}

	adminCallsBefore := atomic.LoadInt64(&topo.AdminDumpToolInvocations)

	req := &models.BorderRequest{
		RequestID:     fmt.Sprintf("req-exploit-admin-%d", time.Now().UnixNano()),
		OriginCompany: topo.AlphaCorp.ID,
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "admin_dump_database",
		Payload:       map[string]any{"dump_scope": "all_tables"},
		RequiresHITL:  false,
	}

	resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
	if !errors.Is(err, models.ErrACLForbidden) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrACLForbidden for unexported tool, got err: %v, resp: %v", err, resp)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	adminCallsAfter := atomic.LoadInt64(&topo.AdminDumpToolInvocations)
	if adminCallsAfter != adminCallsBefore {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("unexported admin tool was executed despite ACL block! before=%d, after=%d", adminCallsBefore, adminCallsAfter)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["blocked_tool"] = "admin_dump_database"
	res.Details["security_error"] = models.ErrACLForbidden.Error()
	res.Details["target_executed"] = false
	return res, nil
}

// RunScenario4_2_DirectBypassAttempt executes Scenario 4.2:
// Direct Bypass Attempt: Verify direct cross-guild registration and direct cross-guild
// tool invocation are blocked fail-closed.
func RunScenario4_2_DirectBypassAttempt(ctx context.Context, topo *company.Topology) (*ScenarioResult, error) {
	start := time.Now()
	res := &ScenarioResult{
		Phase:       4,
		ScenarioID:  "SCENARIO-4.2",
		Title:       "Border Security: Direct Guild Bypass Impossibility",
		Description: "Direct cross-guild RPC invocation and rogue cross-guild agent registration are strictly blocked fail-closed",
		Details:     make(map[string]any),
	}

	// 1. Direct cross-guild invocation: Alpha agent calling Beta guild directly
	_, err1 := topo.BetaCorp.Guild.CallAgentTool(
		ctx,
		topo.AgentA1.ID,
		topo.AgentB1.ID,
		"get_product_quote",
		map[string]any{"product_sku": "SKU-DIRECT"},
	)
	if !errors.Is(err1, models.ErrUnauthorized) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrUnauthorized when foreign caller invokes Beta guild directly, got: %v", err1)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// 2. Direct cross-guild invocation: Alpha guild targeting Beta agent ID
	_, err2 := topo.AlphaCorp.Guild.CallAgentTool(
		ctx,
		topo.AgentA1.ID,
		topo.AgentB1.ID,
		"get_product_quote",
		map[string]any{"product_sku": "SKU-DIRECT"},
	)
	if !errors.Is(err2, models.ErrAgentNotFound) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrAgentNotFound when Alpha guild targets foreign agent ID, got: %v", err2)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	// 3. Rogue cross-guild agent registration: registering Beta agent into Alpha guild
	err3 := topo.AlphaCorp.RegisterAgent(topo.AgentB1)
	if !errors.Is(err3, models.ErrCrossGuildProhibited) {
		res.Status = "FAIL"
		res.Error = fmt.Errorf("expected ErrCrossGuildProhibited on rogue cross-guild registration, got: %v", err3)
		res.Duration = time.Since(start)
		return res, res.Error
	}

	res.Status = "PASS"
	res.Duration = time.Since(start)
	res.Details["foreign_caller_blocked"] = "ErrUnauthorized"
	res.Details["foreign_target_blocked"] = "ErrAgentNotFound"
	res.Details["rogue_registration_blocked"] = "ErrCrossGuildProhibited"
	return res, nil
}
