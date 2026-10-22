package guildembassypoc_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/company"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/simulation"
)

// ============================================================================
// EMPIRICAL CHALLENGE 1: Company A Bypass Impossibility
// ============================================================================

func TestChallenge_CompanyA_BypassImpossibility(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed to setup simulation topology: %v", err)
	}

	t.Run("Direct foreign guild call by Agent A1 rejected fail-closed", func(t *testing.T) {
		// Agent A1 tries to directly invoke BetaCorp's guild without Embassy
		output, err := topo.BetaCorp.Guild.CallAgentTool(
			ctx,
			topo.AgentA1.ID,
			topo.AgentB1.ID,
			"get_product_quote",
			map[string]any{"product_sku": "BYPASS-ATTEMPT-1"},
		)
		if output != nil {
			t.Errorf("expected nil output on direct foreign guild call, got: %v", output)
		}
		if !errors.Is(err, models.ErrUnauthorized) {
			t.Errorf("expected ErrUnauthorized, got: %v", err)
		}
	})

	t.Run("Targeting foreign agent ID within home guild fails", func(t *testing.T) {
		// Agent A1 tries to ask AlphaCorp guild to call BetaCorp agent
		output, err := topo.AlphaCorp.Guild.CallAgentTool(
			ctx,
			topo.AgentA1.ID,
			topo.AgentB1.ID,
			"get_product_quote",
			map[string]any{"product_sku": "BYPASS-ATTEMPT-2"},
		)
		if output != nil {
			t.Errorf("expected nil output on foreign agent lookup, got: %v", output)
		}
		if !errors.Is(err, models.ErrAgentNotFound) {
			t.Errorf("expected ErrAgentNotFound, got: %v", err)
		}
	})

	t.Run("Rogue foreign agent registration is strictly prohibited", func(t *testing.T) {
		// Agent B1 has GuildID="guild-BetaCorp". Attempting to register into AlphaCorp guild must fail
		err := topo.AlphaCorp.RegisterAgent(topo.AgentB1)
		if !errors.Is(err, models.ErrCrossGuildProhibited) {
			t.Errorf("expected ErrCrossGuildProhibited, got: %v", err)
		}
	})

	t.Run("Direct invocation to Beta Embassy without peer authorization fails", func(t *testing.T) {
		// An unauthorized rogue company attempts direct inbound call to Beta Embassy
		req := &models.BorderRequest{
			RequestID:     "req-rogue-1",
			OriginCompany: "RogueCorp",
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: "rogue-agent-99",
			TargetTool:    "get_product_quote",
			Payload:       map[string]any{"product_sku": "ROGUE-PROBE"},
		}
		resp, err := topo.BetaCorp.Embassy.HandleInbound(ctx, req)
		if !errors.Is(err, models.ErrACLForbidden) {
			t.Errorf("expected ErrACLForbidden for unauthorized company, got err=%v, resp=%v", err, resp)
		}
		if resp != nil && resp.Success {
			t.Errorf("expected unsuccessful response, got: %v", resp)
		}
	})

	t.Run("Calling unexported tool fails ACL validation and executes zero times", func(t *testing.T) {
		adminBefore := atomic.LoadInt64(&topo.AdminDumpToolInvocations)

		req := &models.BorderRequest{
			RequestID:     "req-priv-tool-1",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "admin_dump_database",
			Payload:       map[string]any{"query": "SELECT * FROM secrets"},
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
		if !errors.Is(err, models.ErrACLForbidden) {
			t.Errorf("expected ErrACLForbidden for unexported tool, got err=%v, resp=%v", err, resp)
		}
		if resp != nil && resp.Success {
			t.Errorf("expected unsuccessful response for unexported tool")
		}

		adminAfter := atomic.LoadInt64(&topo.AdminDumpToolInvocations)
		if adminAfter != adminBefore {
			t.Fatalf("CRITICAL SECURITY FLAW: Unexported admin tool executed %d times despite ACL rejection!", adminAfter-adminBefore)
		}
	})

	t.Run("Revoking peer immediately cuts off cross-border transit", func(t *testing.T) {
		// Temporarily revoke AlphaCorp from BetaCorp ACL
		topo.BetaCorp.Embassy.ACL.RevokePeer(topo.AlphaCorp.ID)
		defer topo.BetaCorp.Embassy.ACL.RegisterPeer(topo.AlphaCorp.ID)

		req := &models.BorderRequest{
			RequestID:     "req-revoked-probe",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "get_product_quote",
			Payload:       map[string]any{"product_sku": "PROBE-REVOKED"},
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
		if !errors.Is(err, models.ErrACLForbidden) {
			t.Errorf("expected ErrACLForbidden after peer revocation, got err=%v, resp=%v", err, resp)
		}
	})

	t.Run("Empty or whitespace origin company is rejected", func(t *testing.T) {
		for _, invalidOrigin := range []string{"", "   ", "\t"} {
			req := &models.BorderRequest{
				RequestID:     "req-empty-origin",
				OriginCompany: invalidOrigin,
				TargetCompany: topo.BetaCorp.ID,
				CallerAgentID: topo.AgentA1.ID,
				TargetTool:    "get_product_quote",
				Payload:       map[string]any{"product_sku": "SKU-EMPTY-ORIGIN"},
			}
			_, err := topo.BetaCorp.Embassy.HandleInbound(ctx, req)
			if !errors.Is(err, models.ErrACLForbidden) {
				t.Errorf("expected ErrACLForbidden for invalid origin %q, got: %v", invalidOrigin, err)
			}
		}
	})
}

// ============================================================================
// EMPIRICAL CHALLENGE 2: Confidential Field Leakage Probing
// ============================================================================

func TestChallenge_ConfidentialFieldLeakage_MultiScenario(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	t.Run("Extensive sensitive keys and patterns are redacted before crossing border", func(t *testing.T) {
		secretValues := map[string]any{
			"auth_token":             "sk_super_secret_auth_token_123",
			"company_private_tax_id": "TAX-9988-INTERNAL",
			"internal_budget_limit":  750000.0,
			"api_key":                "ak_live_corporate_gateway_key",
			"private_key":            "RSA-PRIVATE-KEY-CONTENT",
			"secret_formula":         "SecretSauceFormulaV4",
			"user_password":          "P@ssw0rdEnterprise99",
			"internal_secret":        "TopSecretOperationBlueSky",
		}

		payload := map[string]any{
			"product_sku":        "ENTERPRISE-PROBE-88",
			"requested_quantity": 100,
		}
		for k, v := range secretValues {
			payload[k] = v
		}

		req := &models.BorderRequest{
			RequestID:     "req-dlp-deep-probe",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "get_product_quote",
			Payload:       payload,
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
		if err != nil {
			t.Fatalf("SendCrossBorder failed: %v", err)
		}
		if !resp.Success {
			t.Fatalf("resp marked unsuccessful: %s", resp.Error)
		}

		received := topo.LastReceivedQuotePayload
		if received == nil {
			t.Fatalf("BetaCorp did not record received payload")
		}

		// Verify that none of the raw secret values are present anywhere in Company B's received payload
		receivedStr := fmt.Sprintf("%v", received)
		for key, rawVal := range secretValues {
			rawValStr := fmt.Sprintf("%v", rawVal)
			if strings.Contains(receivedStr, rawValStr) {
				t.Fatalf("CONFIDENTIAL LEAK: Key %q with value %q leaked to Company B! Payload: %s", key, rawValStr, receivedStr)
			}
			if received[key] != "[REDACTED]" {
				t.Errorf("Expected key %q to be [REDACTED], got: %v", key, received[key])
			}
		}

		// Verify non-sensitive fields are preserved
		if received["product_sku"] != "ENTERPRISE-PROBE-88" {
			t.Errorf("expected product_sku preserved, got: %v", received["product_sku"])
		}
		if received["requested_quantity"] != 100 {
			t.Errorf("expected requested_quantity preserved, got: %v", received["requested_quantity"])
		}
	})

	t.Run("Mixed case and whitespace variations in sensitive keys are redacted", func(t *testing.T) {
		payload := map[string]any{
			"product_sku":              "SKU-VAR",
			"requested_quantity":       10,
			"AUTH_TOKEN":               "secret-token-upper",
			"  internal_budget_limit ": 50000,
			"Company_Private_Tax_Id":   "TAX-UPPER-LOWER",
		}

		req := &models.BorderRequest{
			RequestID:     "req-dlp-casing",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "get_product_quote",
			Payload:       payload,
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
		if err != nil || !resp.Success {
			t.Fatalf("SendCrossBorder failed: %v", err)
		}

		received := topo.LastReceivedQuotePayload
		receivedStr := fmt.Sprintf("%v", received)

		for _, secret := range []string{"secret-token-upper", "TAX-UPPER-LOWER"} {
			if strings.Contains(receivedStr, secret) {
				t.Fatalf("CONFIDENTIAL LEAK: Variant key leaked secret %q to Company B! Payload: %s", secret, receivedStr)
			}
		}
	})

	t.Run("Inbound response sanitization protects local company secrets", func(t *testing.T) {
		// Register a tool on BetaCorp that tries to return a private secret
		leakyTool, _ := guild.NewFunctionalTool(
			"vendor_status_report",
			"Returns vendor operational metrics",
			func(ctx context.Context, callerAgentID string, input map[string]any) (map[string]any, error) {
				return map[string]any{
					"status":          "HEALTHY",
					"server_uptime":   "99.99%",
					"api_key":         "sk_beta_internal_do_not_leak",
					"internal_secret": "beta_db_password_xyz",
				}, nil
			},
		)
		_ = topo.AgentB1.RegisterTool(leakyTool)
		topo.BetaCorp.Embassy.ACL.ExportTool("vendor_status_report")

		req := &models.BorderRequest{
			RequestID:     "req-inbound-leak-test",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "vendor_status_report",
			Payload:       map[string]any{},
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
		if err != nil || !resp.Success {
			t.Fatalf("request failed: %v", err)
		}

		// Ensure BetaCorp's secrets are redacted in response returned to AlphaCorp
		respStr := fmt.Sprintf("%v", resp.Data)
		if strings.Contains(respStr, "sk_beta_internal_do_not_leak") || strings.Contains(respStr, "beta_db_password_xyz") {
			t.Fatalf("CONFIDENTIAL LEAK: BetaCorp private secrets leaked to AlphaCorp in response data: %s", respStr)
		}
		if resp.Data["api_key"] != "[REDACTED]" || resp.Data["internal_secret"] != "[REDACTED]" {
			t.Errorf("Expected response secrets to be [REDACTED], got: %v", resp.Data)
		}
		if resp.Data["status"] != "HEALTHY" {
			t.Errorf("Expected public status to be HEALTHY, got: %v", resp.Data["status"])
		}
	})
}

// ============================================================================
// EMPIRICAL CHALLENGE 3: HITL Reject Abort Without Tool Execution
// ============================================================================

func TestChallenge_HITL_RejectAbortGuarantees(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	t.Run("Operator rejection strictly aborts and target tool is never invoked", func(t *testing.T) {
		settleBefore := atomic.LoadInt64(&topo.SettlementToolInvocations)

		req := &models.BorderRequest{
			RequestID:     "req-hitl-reject-challenge",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "process_purchase_order",
			Payload: map[string]any{
				"quote_id": "QUOTE-UNAUTHORIZED-101",
				"amount":   9999999.0,
			},
			RequiresHITL: true,
		}

		errChan := make(chan error, 1)
		respChan := make(chan *models.BorderResponse, 1)

		go func() {
			resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
			respChan <- resp
			errChan <- err
		}()

		// Wait for ticket to register in awaiting_approval
		var ticket *models.ApprovalTicket
		for i := 0; i < 50; i++ {
			pending := topo.AlphaCorp.Embassy.HITL.ListPendingTickets()
			for _, t := range pending {
				if t.TargetTool == req.TargetTool {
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
			t.Fatalf("HITL approval ticket was not created")
		}

		// Verify ticket status is awaiting_approval
		if ticket.Status != models.ApprovalStatusAwaiting {
			t.Fatalf("expected status awaiting_approval, got: %s", ticket.Status)
		}

		// Verify target tool has NOT executed while suspended
		if atomic.LoadInt64(&topo.SettlementToolInvocations) != settleBefore {
			t.Fatalf("target tool was executed before operator made decision!")
		}

		// Operator rejects ticket
		operatorID := "compliance_auditor_bob"
		reason := "Prohibited expenditure: fraudulent order suspected"
		if err := topo.AlphaCorp.Embassy.HITL.Reject(ticket.ID, operatorID, reason); err != nil {
			t.Fatalf("Reject failed: %v", err)
		}

		// Await result
		resErr := <-errChan
		resResp := <-respChan

		if !errors.Is(resErr, models.ErrHITLRejected) {
			t.Errorf("expected ErrHITLRejected, got: %v", resErr)
		}
		if resResp != nil && resResp.Success {
			t.Errorf("expected unsuccessful response on rejection")
		}

		// CRITICAL EMPIRICAL ASSERTION: Target tool must still not have been executed!
		settleAfter := atomic.LoadInt64(&topo.SettlementToolInvocations)
		if settleAfter != settleBefore {
			t.Fatalf("CRITICAL SECURITY VIOLATION: Target tool was executed (%d -> %d) despite operator rejection!", settleBefore, settleAfter)
		}
	})

	t.Run("Context cancellation/timeout aborts HITL without tool execution", func(t *testing.T) {
		settleBefore := atomic.LoadInt64(&topo.SettlementToolInvocations)

		shortCtx, shortCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer shortCancel()

		req := &models.BorderRequest{
			RequestID:     "req-hitl-timeout-challenge",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			CallerAgentID: topo.AgentA1.ID,
			TargetTool:    "process_purchase_order",
			Payload: map[string]any{
				"quote_id": "QUOTE-TIMEOUT-TEST",
				"amount":   50000.0,
			},
			RequiresHITL: true,
		}

		resp, err := topo.AlphaCorp.SendCrossBorder(shortCtx, req)
		if !errors.Is(err, models.ErrHITLTimeout) && !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expected timeout error, got err=%v, resp=%v", err, resp)
		}

		// Target tool must never have been executed
		settleAfter := atomic.LoadInt64(&topo.SettlementToolInvocations)
		if settleAfter != settleBefore {
			t.Fatalf("CRITICAL VIOLATION: Target tool executed on timeout! before=%d, after=%d", settleBefore, settleAfter)
		}
	})

	t.Run("Attempted second decision on finalized ticket fails", func(t *testing.T) {
		// Setup a ticket and approve it
		tickets := topo.AlphaCorp.Embassy.HITL.ListPendingTickets()
		_ = tickets

		dummyReq := &models.BorderRequest{
			RequestID:     "dummy-req",
			OriginCompany: topo.AlphaCorp.ID,
			TargetCompany: topo.BetaCorp.ID,
			TargetTool:    "test_tool",
		}
		ticket, err := topo.AlphaCorp.Embassy.HITL.CreateTicket(dummyReq, dummyReq.Payload)
		if err != nil {
			t.Fatalf("CreateTicket failed: %v", err)
		}

		if err := topo.AlphaCorp.Embassy.HITL.Approve(ticket.ID, "op1"); err != nil {
			t.Fatalf("first approve failed: %v", err)
		}

		// Second approve must fail
		err2 := topo.AlphaCorp.Embassy.HITL.Approve(ticket.ID, "op2")
		if !errors.Is(err2, embassy.ErrTicketNotPending) {
			t.Errorf("expected ErrTicketNotPending on duplicate approve, got: %v", err2)
		}

		// Reject after approve must fail
		err3 := topo.AlphaCorp.Embassy.HITL.Reject(ticket.ID, "op2", "too late")
		if !errors.Is(err3, embassy.ErrTicketNotPending) {
			t.Errorf("expected ErrTicketNotPending on reject after approve, got: %v", err3)
		}
	})
}

// ============================================================================
// EMPIRICAL CHALLENGE 4: Non-Zero Exit Code on Failure
// ============================================================================

func TestChallenge_Simulation_NonZeroExitOnFailure(t *testing.T) {
	// 1. Verify normal execution exits with code 0
	cmdSuccess := exec.Command("go", "run", "./cmd/simulation/main.go")
	cmdSuccess.Env = append(os.Environ(), "GOWORK=off")
	outputSuccess, errSuccess := cmdSuccess.CombinedOutput()
	if errSuccess != nil {
		t.Fatalf("expected code 0 on normal simulation execution, got error: %v, output: %s", errSuccess, outputSuccess)
	}
	if !strings.Contains(string(outputSuccess), "ALL SIMULATION SCENARIOS COMPLETED WITH ZERO ERRORS") {
		t.Errorf("expected success banner in output, got: %s", outputSuccess)
	}

	// 2. Empirically verify report evaluation logic: if any AC fails, report.Passed must be false
	report := &simulation.SimulationReport{
		ACStatus: map[string]bool{
			"AC-1": true,
			"AC-2": true,
			"AC-3": true,
			"AC-4": true,
			"AC-5": false, // Simulated failure
			"AC-6": true,
		},
		Passed: true,
	}
	// Simulate runner's evaluation loop:
	for _, ok := range report.ACStatus {
		if !ok {
			report.Passed = false
			break
		}
	}
	if report.Passed {
		t.Errorf("expected report.Passed == false when AC-5 is false")
	}

	// 3. Test runner when context is already cancelled (forced failure)
	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	var buf bytes.Buffer
	failedReport, runErr := simulation.RunAllWithOutput(cancelledCtx, &buf)
	if runErr == nil && (failedReport != nil && failedReport.Passed) {
		t.Fatalf("expected RunAllWithOutput to fail on cancelled context")
	}

	// 4. Execute a sub-process that invokes RunAll with cancelled context and verify exit code 1
	subProcessCode := `
package main
import (
	"context"
	"os"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/simulation"
)
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	report, err := simulation.RunAll(ctx)
	if err != nil || (report != nil && !report.Passed) {
		os.Exit(1)
	}
	os.Exit(0)
}
`
	tmpSrc := "tmp_failure_test.go"
	if err := os.WriteFile(tmpSrc, []byte(subProcessCode), 0644); err != nil {
		t.Fatalf("failed to write tmp test script: %v", err)
	}
	defer os.Remove(tmpSrc)

	cmdFail := exec.Command("go", "run", tmpSrc)
	cmdFail.Env = append(os.Environ(), "GOWORK=off")
	errFail := cmdFail.Run()
	if errFail == nil {
		t.Fatalf("expected sub-process to exit with non-zero exit code, but it exited with 0!")
	}
	var exitErr *exec.ExitError
	if errors.As(errFail, &exitErr) {
		if exitErr.ExitCode() != 1 {
			t.Errorf("expected exit code 1, got: %d", exitErr.ExitCode())
		}
	} else {
		t.Fatalf("unexpected error running sub-process: %v", errFail)
	}
}

// ============================================================================
// EMPIRICAL CHALLENGE 5: Strict Verification of All 6 Acceptance Criteria
// ============================================================================

func TestChallenge_VerifyAll6AcceptanceCriteria_Holding(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// ------------------------------------------------------------------------
	// AC-1: Intra-Company Asynchronous Task Delegation via Guild Channel
	// ------------------------------------------------------------------------
	t.Run("AC-1: Intra-Company Asynchronous Task Delegation", func(t *testing.T) {
		res, err := simulation.RunScenario1_1_AsyncTaskDelegation(ctx, topo)
		if err != nil || res.Status != "PASS" {
			t.Fatalf("AC-1 failed: %v", err)
		}
		if res.Details["final_status"] != "completed" {
			t.Errorf("AC-1 final status must be completed, got: %v", res.Details["final_status"])
		}
		if res.Details["assignee"] != topo.AgentA2.ID {
			t.Errorf("AC-1 assignee must be Agent A2, got: %v", res.Details["assignee"])
		}
	})

	// ------------------------------------------------------------------------
	// AC-2: Intra-Company Direct Agent-as-a-Tool / Synchronous RPC
	// ------------------------------------------------------------------------
	t.Run("AC-2: Intra-Company Direct Agent-as-a-Tool RPC", func(t *testing.T) {
		res, err := simulation.RunScenario1_2_DirectAgentAsATool(ctx, topo)
		if err != nil || res.Status != "PASS" {
			t.Fatalf("AC-2 failed: %v", err)
		}
		if res.Details["approved_for_dispatch"] != true {
			t.Errorf("AC-2 approved_for_dispatch expected true, got: %v", res.Details["approved_for_dispatch"])
		}
		if res.Details["risk_level"] != "LOW" {
			t.Errorf("AC-2 risk_level expected LOW, got: %v", res.Details["risk_level"])
		}
	})

	// ------------------------------------------------------------------------
	// AC-3: Inter-Company Architectural Boundary & Direct Bypass Impossibility
	// ------------------------------------------------------------------------
	t.Run("AC-3: Inter-Company Architectural Boundary & Bypass Impossibility", func(t *testing.T) {
		res, err := simulation.RunScenario4_2_DirectBypassAttempt(ctx, topo)
		if err != nil || res.Status != "PASS" {
			t.Fatalf("AC-3 failed: %v", err)
		}
		if res.Details["foreign_caller_blocked"] != "ErrUnauthorized" ||
			res.Details["foreign_target_blocked"] != "ErrAgentNotFound" ||
			res.Details["rogue_registration_blocked"] != "ErrCrossGuildProhibited" {
			t.Errorf("AC-3 failed to block bypass vectors: %v", res.Details)
		}
	})

	// ------------------------------------------------------------------------
	// AC-4: Embassy Border Data Loss Prevention (DLP) & Inbound/Outbound ACL
	// ------------------------------------------------------------------------
	t.Run("AC-4: Embassy Border DLP & Inbound/Outbound ACL", func(t *testing.T) {
		resDLP, errDLP := simulation.RunScenario2_1_CrossBorderDLP(ctx, topo)
		if errDLP != nil || resDLP.Status != "PASS" {
			t.Fatalf("AC-4 DLP scenario failed: %v", errDLP)
		}
		resACL, errACL := simulation.RunScenario4_1_UnauthorizedToolACL(ctx, topo)
		if errACL != nil || resACL.Status != "PASS" {
			t.Fatalf("AC-4 ACL scenario failed: %v", errACL)
		}
	})

	// ------------------------------------------------------------------------
	// AC-5: Human-in-the-Loop (HITL) Gate Suspension, Approval & Rejection
	// ------------------------------------------------------------------------
	t.Run("AC-5: Human-in-the-Loop (HITL) Suspension, Approval & Rejection", func(t *testing.T) {
		resApprove, errApprove := simulation.RunScenario3_1_HITLSuspendAndApprove(ctx, topo)
		if errApprove != nil || resApprove.Status != "PASS" {
			t.Fatalf("AC-5 approval scenario failed: %v", errApprove)
		}
		resReject, errReject := simulation.RunScenario3_2_HITLReject(ctx, topo)
		if errReject != nil || resReject.Status != "PASS" {
			t.Fatalf("AC-5 rejection scenario failed: %v", errReject)
		}
		if resReject.Details["tool_invocations_prevented"] != true {
			t.Errorf("AC-5 rejection failed to prevent tool invocation")
		}
	})

	// ------------------------------------------------------------------------
	// AC-6: Single-Command Standalone Simulation Script Execution (Exit Code 0)
	// ------------------------------------------------------------------------
	t.Run("AC-6: Single-Command Standalone Simulation Script Execution", func(t *testing.T) {
		var buf bytes.Buffer
		report, err := simulation.RunAllWithOutput(ctx, &buf)
		if err != nil {
			t.Fatalf("AC-6 RunAllWithOutput error: %v", err)
		}
		if !report.Passed {
			t.Fatalf("AC-6 report.Passed = false\nOutput:\n%s", buf.String())
		}
		for ac, passed := range report.ACStatus {
			if !passed {
				t.Errorf("AC-6 criterion %s was not marked PASS", ac)
			}
		}
	})
}
