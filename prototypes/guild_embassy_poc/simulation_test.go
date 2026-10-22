package guildembassypoc_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/company"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/simulation"
)

// TestE2E_FullSimulationRunner verifies that the entire standalone simulation suite
// executes cleanly end-to-end and satisfies all 6 acceptance criteria (AC-1 to AC-6).
func TestE2E_FullSimulationRunner(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var buf bytes.Buffer
	report, err := simulation.RunAllWithOutput(ctx, &buf)
	if err != nil {
		t.Fatalf("simulation runner failed: %v\nOutput:\n%s", err, buf.String())
	}

	if !report.Passed {
		t.Fatalf("expected report.Passed = true, got false\nOutput:\n%s", buf.String())
	}

	// Verify all 6 ACs are explicitly true
	requiredACs := []string{"AC-1", "AC-2", "AC-3", "AC-4", "AC-5", "AC-6"}
	for _, ac := range requiredACs {
		if !report.ACStatus[ac] {
			t.Errorf("acceptance criterion %s was not marked PASS in report", ac)
		}
	}

	if len(report.Results) != 7 {
		t.Errorf("expected 7 scenario results, got %d", len(report.Results))
	}

	for _, sc := range report.Results {
		if sc.Status != "PASS" {
			t.Errorf("scenario %s (%s) failed: %v", sc.ScenarioID, sc.Title, sc.Error)
		}
	}
}

// TestE2E_Phase1_IntraCompanyCollaboration verifies Requirement R1:
// Asynchronous task delegation via Channel and direct synchronous Agent-as-a-Tool RPC.
func TestE2E_Phase1_IntraCompanyCollaboration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// 1. Scenario 1.1: Async task delegation
	res1, err := simulation.RunScenario1_1_AsyncTaskDelegation(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 1.1 error: %v", err)
	}
	if res1.Status != "PASS" {
		t.Errorf("scenario 1.1 status expected PASS, got: %s", res1.Status)
	}

	// 2. Scenario 1.2: Direct Agent-as-a-Tool
	res2, err := simulation.RunScenario1_2_DirectAgentAsATool(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 1.2 error: %v", err)
	}
	if res2.Status != "PASS" {
		t.Errorf("scenario 1.2 status expected PASS, got: %s", res2.Status)
	}
}

// TestE2E_Phase2_InterCompanyDLP verifies Requirement R2:
// Embassy border gateway intercepts outbound packets and redacts confidential data
// before delivering payload across the corporate boundary to Company B.
func TestE2E_Phase2_InterCompanyDLP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	res, err := simulation.RunScenario2_1_CrossBorderDLP(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 2.1 error: %v", err)
	}
	if res.Status != "PASS" {
		t.Errorf("scenario 2.1 status expected PASS, got: %s", res.Status)
	}

	// Direct inspection: ensure Company B received payload copy contains [REDACTED]
	received := topo.GetLastReceivedQuotePayload()
	if received == nil {
		t.Fatalf("expected non-nil received payload")
	}

	if received["internal_budget_limit"] != "[REDACTED]" {
		t.Errorf("expected internal_budget_limit to be [REDACTED], got: %v", received["internal_budget_limit"])
	}
	if received["company_private_tax_id"] != "[REDACTED]" {
		t.Errorf("expected company_private_tax_id to be [REDACTED], got: %v", received["company_private_tax_id"])
	}
	if received["auth_token"] != "[REDACTED]" {
		t.Errorf("expected auth_token to be [REDACTED], got: %v", received["auth_token"])
	}
	if received["product_sku"] != "WIDGET-99" {
		t.Errorf("expected product_sku to be preserved, got: %v", received["product_sku"])
	}
}

// TestE2E_Phase3_HITLWorkflows verifies Requirement R2:
// Sensitive cross-border operations pause in awaiting_approval status and resume
// only upon operator decision (Approve or Reject).
func TestE2E_Phase3_HITLWorkflows(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// Scenario 3.1: Approval workflow
	res1, err := simulation.RunScenario3_1_HITLSuspendAndApprove(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 3.1 error: %v", err)
	}
	if res1.Status != "PASS" {
		t.Errorf("scenario 3.1 status expected PASS, got: %s", res1.Status)
	}

	// Direct inspection: ensure Company B settlement payload was captured thread-safely
	settleReceived := topo.GetLastReceivedSettlementPayload()
	if settleReceived == nil {
		t.Errorf("expected non-nil settlement payload after scenario 3.1 approval")
	}

	// Scenario 3.2: Rejection workflow
	res2, err := simulation.RunScenario3_2_HITLReject(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 3.2 error: %v", err)
	}
	if res2.Status != "PASS" {
		t.Errorf("scenario 3.2 status expected PASS, got: %s", res2.Status)
	}
}

// TestE2E_Phase4_BorderSecurityAndBypass verifies Requirement R2:
// Unexported internal tools are strictly blocked by ACL and direct bypass attempts fail closed.
func TestE2E_Phase4_BorderSecurityAndBypass(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	// Scenario 4.1: Unauthorized tool ACL blocking
	res1, err := simulation.RunScenario4_1_UnauthorizedToolACL(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 4.1 error: %v", err)
	}
	if res1.Status != "PASS" {
		t.Errorf("scenario 4.1 status expected PASS, got: %s", res1.Status)
	}

	// Scenario 4.2: Direct cross-guild bypass impossibility
	res2, err := simulation.RunScenario4_2_DirectBypassAttempt(ctx, topo)
	if err != nil {
		t.Fatalf("scenario 4.2 error: %v", err)
	}
	if res2.Status != "PASS" {
		t.Errorf("scenario 4.2 status expected PASS, got: %s", res2.Status)
	}
}

// TestConcurrency_CrossBorderThroughput verifies thread-safety and race freedom
// across 20 concurrent cross-border quote requests between AlphaCorp and BetaCorp.
func TestConcurrency_CrossBorderThroughput(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	const concurrentRequests = 20
	var wg sync.WaitGroup
	var successCount int64
	errChan := make(chan error, concurrentRequests)

	for i := 0; i < concurrentRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := &models.BorderRequest{
				RequestID:     topo.AlphaCorp.ID,
				OriginCompany: topo.AlphaCorp.ID,
				TargetCompany: topo.BetaCorp.ID,
				CallerAgentID: topo.AgentA1.ID,
				TargetTool:    "get_product_quote",
				Payload: map[string]any{
					"product_sku":            "WIDGET-99",
					"requested_quantity":     idx + 1,
					"auth_token":             "sk_concurrent_secret",
					"internal_budget_limit":  "$99,999",
					"company_private_tax_id": "TAX-CONCURRENT",
				},
				RequiresHITL: false,
			}

			resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
			if err != nil {
				errChan <- err
				return
			}
			if !resp.Success {
				errChan <- errors.New("unsuccessful response")
				return
			}
			atomic.AddInt64(&successCount, 1)
		}(i)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Errorf("concurrent request error: %v", err)
	}

	if atomic.LoadInt64(&successCount) != concurrentRequests {
		t.Errorf("expected %d successful requests, got %d", concurrentRequests, successCount)
	}
}

// TestCompany_SendCrossBorder_EnforcesOriginCompany verifies that SendCrossBorder immutably stamps
// the authentic OriginCompany (c.ID), preventing caller origin spoofing.
func TestCompany_SendCrossBorder_EnforcesOriginCompany(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	req := &models.BorderRequest{
		RequestID:     "req-spoofed-origin-test",
		OriginCompany: "MaliciousSpoofedCompany", // Attempted spoof
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "get_product_quote",
		Payload: map[string]any{
			"product_sku":        "TEST-SKU-1",
			"requested_quantity": 5,
		},
	}

	resp, err := topo.AlphaCorp.SendCrossBorder(ctx, req)
	if err != nil {
		t.Fatalf("SendCrossBorder failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success, got: %s", resp.Error)
	}

	// Verify the request origin was overwritten and enforced to AlphaCorp
	if req.OriginCompany != topo.AlphaCorp.ID {
		t.Errorf("expected OriginCompany to be enforced to %q, got: %q", topo.AlphaCorp.ID, req.OriginCompany)
	}
}

// TestTopology_ProbeThreadSafety validates that GetLastReceivedQuotePayload and
// GetLastReceivedSettlementPayload are completely safe against concurrent writes and reads.
func TestTopology_ProbeThreadSafety(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	const goroutines = 20
	var wg sync.WaitGroup

	// Concurrently execute requests that write to probes while reading from getters
	for i := 0; i < goroutines; i++ {
		wg.Add(2)

		// Goroutine writing quote and settlement
		go func(idx int) {
			defer wg.Done()
			quoteReq := &models.BorderRequest{
				RequestID:     "req-probe-race-quote",
				OriginCompany: topo.AlphaCorp.ID,
				TargetCompany: topo.BetaCorp.ID,
				CallerAgentID: topo.AgentA1.ID,
				TargetTool:    "get_product_quote",
				Payload: map[string]any{
					"product_sku":        "SKU-RACE",
					"requested_quantity": idx + 1,
				},
			}
			_, _ = topo.AlphaCorp.SendCrossBorder(ctx, quoteReq)

			// Direct in-guild settlement tool invocation on Beta
			tool, err := topo.AgentB2.GetTool("process_purchase_order")
			if err == nil {
				_, _ = tool.Execute(ctx, "caller", map[string]any{
					"amount":   float64(idx * 100),
					"quote_id": "Q-RACE",
				})
			}
		}(i)

		// Goroutine reading probes concurrently
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = topo.GetLastReceivedQuotePayload()
				_ = topo.GetLastReceivedSettlementPayload()
			}
		}()
	}

	wg.Wait()

	quotePayload := topo.GetLastReceivedQuotePayload()
	if quotePayload == nil {
		t.Errorf("expected non-nil quotePayload")
	}
	settlePayload := topo.GetLastReceivedSettlementPayload()
	if settlePayload == nil {
		t.Errorf("expected non-nil settlePayload")
	}
}
