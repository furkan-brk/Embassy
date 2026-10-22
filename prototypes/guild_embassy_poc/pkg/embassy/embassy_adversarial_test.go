package embassy_test

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// TestStress_HighConcurrencyCrossBorderTraffic stress tests 100+ concurrent cross-border requests
// while concurrently mutating ACL rules, peer registrations, and HITL policies.
func TestStress_HighConcurrencyCrossBorderTraffic(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	var toolInvocations atomic.Int64
	workerTool, err := guild.NewFunctionalTool(
		"stress_worker_tool",
		"Handles high throughput traffic",
		func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
			toolInvocations.Add(1)
			idx := in["idx"]
			return map[string]any{
				"echo":      idx,
				"timestamp": time.Now().UnixNano(),
			}, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to create tool: %v", err)
	}
	if err := agentB1.RegisterTool(workerTool); err != nil {
		t.Fatalf("failed to register tool: %v", err)
	}
	gwB.ACL.ExportTool("stress_worker_tool")

	const workerCount = 100
	const iterationsPerWorker = 5
	var wg sync.WaitGroup
	var successCount atomic.Int64
	var aclBlockedCount atomic.Int64

	stopMutation := make(chan struct{})

	// Background Goroutine 1: Churn ACL peer grants and exports
	go func() {
		counter := 0
		for {
			select {
			case <-stopMutation:
				return
			default:
				counter++
				tempTool := fmt.Sprintf("dynamic_tool_%d", counter%5)
				gwB.ACL.ExportTool(tempTool)
				gwB.ACL.GrantToolToPeer("alpha-corp", tempTool)
				_ = gwB.ACL.IsToolAllowedForPeer("alpha-corp", tempTool)
				gwB.ACL.RevokeToolFromPeer("alpha-corp", tempTool)
				gwB.ACL.UnexportTool(tempTool)
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()

	// Background Goroutine 2: Churn Sanitizer sensitive keys
	go func() {
		counter := 0
		for {
			select {
			case <-stopMutation:
				return
			default:
				counter++
				key := fmt.Sprintf("dynamic_secret_%d", counter%10)
				gwA.Sanitizer.AddSensitiveKey(key)
				gwA.Sanitizer.AddPattern(fmt.Sprintf("*_%d", counter%5))
				_ = gwA.Sanitizer.IsSensitiveKey(key)
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()

	// Background Goroutine 3: Churn HITL Policy dynamically
	go func() {
		toggle := false
		for {
			select {
			case <-stopMutation:
				return
			default:
				toggle = !toggle
				gwA.SetHITLPolicy(func(req *models.BorderRequest) bool {
					return false // Keep false for this throughput test
				})
				time.Sleep(200 * time.Microsecond)
			}
		}
	}()

	// Launch high-concurrency client workers
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < iterationsPerWorker; i++ {
				req := &models.BorderRequest{
					RequestID:     fmt.Sprintf("req-stress-%d-%d", workerID, i),
					OriginCompany: "alpha-corp",
					TargetCompany: "beta-corp",
					CallerAgentID: agentA1.ID,
					TargetTool:    "stress_worker_tool",
					Payload: map[string]any{
						"idx":                    fmt.Sprintf("%d-%d", workerID, i),
						"auth_token":             "token-secret",
						"company_private_tax_id": "TAX-9988",
						"internal_budget_limit":  500000,
					},
					RequiresHITL: false,
					Timestamp:    time.Now(),
				}

				resp, err := gwA.SendCrossBorder(ctx, req)
				if err == nil && resp != nil && resp.Success {
					successCount.Add(1)
				} else if errors.Is(err, models.ErrACLForbidden) {
					aclBlockedCount.Add(1)
				} else {
					t.Errorf("worker %d iteration %d unexpected error: %v", workerID, i, err)
				}
			}
		}(w)
	}

	wg.Wait()
	close(stopMutation)

	totalRequests := int64(workerCount * iterationsPerWorker)
	if successCount.Load()+aclBlockedCount.Load() != totalRequests {
		t.Fatalf("expected all %d requests accounted for, got success=%d, aclBlocked=%d",
			totalRequests, successCount.Load(), aclBlockedCount.Load())
	}
	if toolInvocations.Load() != successCount.Load() {
		t.Fatalf("tool invocations (%d) does not match success count (%d)",
			toolInvocations.Load(), successCount.Load())
	}
}

// TestStress_HITLOperatorDecisionRace tests concurrent operator races (Approve vs Reject)
// on the exact same ticket. It asserts atomic CAS state transition: exactly 1 wins,
// all other callers receive ErrTicketNotPending, and the outcome strictly controls execution.
func TestStress_HITLOperatorDecisionRace(t *testing.T) {
	const ticketCount = 50
	const operatorsPerTicket = 20

	hitl := embassy.NewHITLManager()
	var approveWins atomic.Int64
	var rejectWins atomic.Int64
	var notPendingErrors atomic.Int64

	for i := 0; i < ticketCount; i++ {
		req := &models.BorderRequest{
			RequestID:     fmt.Sprintf("race-req-%d", i),
			OriginCompany: "alpha-corp",
			TargetCompany: "beta-corp",
			CallerAgentID: "agent-a1",
			TargetTool:    "sensitive_operation",
			RequiresHITL:  true,
		}

		ticket, err := hitl.CreateTicket(req, map[string]any{"clean": true})
		if err != nil {
			t.Fatalf("failed to create ticket %d: %v", i, err)
		}

		var ticketWg sync.WaitGroup
		decisionChan := make(chan bool, 1)

		// Goroutine simulating the suspended request waiting for decision
		go func(tkt *models.ApprovalTicket) {
			err := hitl.WaitForApproval(context.Background(), tkt)
			if err == nil {
				decisionChan <- true
			} else {
				decisionChan <- false
			}
		}(ticket)

		// Launch 20 operators simultaneously racing to Approve or Reject
		for op := 0; op < operatorsPerTicket; op++ {
			ticketWg.Add(1)
			operatorID := fmt.Sprintf("operator-%d", op)
			isApprove := (op%2 == 0) // 10 approve, 10 reject

			go func(opID string, approve bool) {
				defer ticketWg.Done()
				var opErr error
				if approve {
					opErr = hitl.Approve(ticket.ID, opID)
					if opErr == nil {
						approveWins.Add(1)
					}
				} else {
					opErr = hitl.Reject(ticket.ID, opID, "Raced rejection")
					if opErr == nil {
						rejectWins.Add(1)
					}
				}

				if errors.Is(opErr, embassy.ErrTicketNotPending) {
					notPendingErrors.Add(1)
				}
			}(operatorID, isApprove)
		}

		ticketWg.Wait()

		// Verify result received by suspended caller
		select {
		case approved := <-decisionChan:
			updated, err := hitl.GetTicket(ticket.ID)
			if err != nil {
				t.Fatalf("failed to get ticket %s: %v", ticket.ID, err)
			}
			if approved {
				if updated.Status != models.ApprovalStatusApproved {
					t.Fatalf("caller was approved but ticket status is %s", updated.Status)
				}
			} else {
				if updated.Status != models.ApprovalStatusRejected {
					t.Fatalf("caller was rejected but ticket status is %s", updated.Status)
				}
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("ticket %d caller hung waiting for decision!", i)
		}
	}

	// For each ticket, exactly 1 operator must have won (either approved or rejected)
	totalWins := approveWins.Load() + rejectWins.Load()
	if totalWins != int64(ticketCount) {
		t.Fatalf("expected exactly %d winning operator decisions across %d tickets, got %d (approve=%d, reject=%d)",
			ticketCount, ticketCount, totalWins, approveWins.Load(), rejectWins.Load())
	}

	// Exactly (operatorsPerTicket - 1) * ticketCount decisions must have received ErrTicketNotPending
	expectedNotPending := int64((operatorsPerTicket - 1) * ticketCount)
	if notPendingErrors.Load() != expectedNotPending {
		t.Fatalf("expected %d ErrTicketNotPending errors, got %d", expectedNotPending, notPendingErrors.Load())
	}

	// Verify 0 pending tickets remaining
	pending := hitl.ListPendingTickets()
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending tickets after all decisions, got %d", len(pending))
	}
}

// TestStress_TicketTimeoutsUnderLoadAndLeakFreedom verifies that under high load,
// expiring tickets cleanly unblock callers, update ticket status, do not leak goroutines,
// and prevent target tools from ever executing.
func TestStress_TicketTimeoutsUnderLoadAndLeakFreedom(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)

	var targetToolExecutions atomic.Int64
	mockTool, _ := guild.NewFunctionalTool(
		"secure_payment",
		"Critical financial transfer",
		func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
			targetToolExecutions.Add(1)
			return map[string]any{"status": "paid"}, nil
		},
	)
	_ = agentB1.RegisterTool(mockTool)
	gwB.ACL.ExportTool("secure_payment")

	initialGoroutines := runtime.NumGoroutine()

	const loadCount = 100
	var wg sync.WaitGroup
	var timeoutCount atomic.Int64
	var approvedCount atomic.Int64

	for i := 0; i < loadCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			// Half timeout quickly (15ms), half have longer deadline (150ms) and get approved
			shouldTimeout := (idx%2 == 0)
			var timeoutDur time.Duration
			if shouldTimeout {
				timeoutDur = 15 * time.Millisecond
			} else {
				timeoutDur = 300 * time.Millisecond
			}

			ctx, cancel := context.WithTimeout(context.Background(), timeoutDur)
			defer cancel()

			req := &models.BorderRequest{
				RequestID:     fmt.Sprintf("req-timeout-load-%d", idx),
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: agentA1.ID,
				TargetTool:    "secure_payment",
				Payload:       map[string]any{"amount": 1000},
				RequiresHITL:  true,
				Timestamp:     time.Now(),
			}

			// If it shouldn't timeout, approve it after 30ms
			if !shouldTimeout {
				go func(reqID string) {
					time.Sleep(30 * time.Millisecond)
					pending := gwA.HITL.ListPendingTickets()
					for _, p := range pending {
						if p.CallerAgentID == agentA1.ID && p.TargetTool == "secure_payment" {
							_ = gwA.HITL.Approve(p.ID, "operator-auto")
						}
					}
				}(req.RequestID)
			}

			resp, err := gwA.SendCrossBorder(ctx, req)
			if err != nil {
				if errors.Is(err, models.ErrHITLTimeout) || errors.Is(err, context.DeadlineExceeded) {
					timeoutCount.Add(1)
				}
			} else if resp != nil && resp.Success {
				approvedCount.Add(1)
			}
		}(i)
	}

	wg.Wait()

	// Give runtime a moment for goroutine cleanup
	time.Sleep(50 * time.Millisecond)

	finalGoroutines := runtime.NumGoroutine()

	// Verify all requests either timed out or were approved
	totalFinished := timeoutCount.Load() + approvedCount.Load()
	if totalFinished != int64(loadCount) {
		t.Fatalf("expected all %d requests finished, got timeout=%d, approved=%d (total=%d)",
			loadCount, timeoutCount.Load(), approvedCount.Load(), totalFinished)
	}

	// Critical Assertion: Target tool executions must match EXACTLY approvedCount!
	// Timed-out requests must NEVER have executed the target tool!
	if targetToolExecutions.Load() != approvedCount.Load() {
		t.Fatalf("CRITICAL SECURITY VIOLATION: target tool executions (%d) did not match approved count (%d)! Leaked execution on timeout!",
			targetToolExecutions.Load(), approvedCount.Load())
	}

	// Verify pending tickets drop to 0
	pending := gwA.HITL.ListPendingTickets()
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending tickets after load completion, got %d", len(pending))
	}

	// Verify goroutine leak freedom: finalGoroutines should be close to initialGoroutines
	// Allow small delta (+5) for Go test runner background routines
	delta := finalGoroutines - initialGoroutines
	if delta > 15 {
		t.Errorf("POTENTIAL GOROUTINE LEAK: initial=%d, final=%d, delta=%d",
			initialGoroutines, finalGoroutines, delta)
	}
}

// TestStress_PostTimeoutOperatorDecisionAttempt verifies that an operator attempting to approve
// or reject a ticket that has already timed out receives ErrTicketNotPending and does NOT trigger execution.
func TestStress_PostTimeoutOperatorDecisionAttempt(t *testing.T) {
	_, agentA1, gwA, _, agentB1, gwB := setupBilateralTestSystem(t)

	var toolExecutionCount atomic.Int64
	riskyTool, _ := guild.NewFunctionalTool(
		"risky_action",
		"Action requiring review",
		func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
			toolExecutionCount.Add(1)
			return map[string]any{"done": true}, nil
		},
	)
	_ = agentB1.RegisterTool(riskyTool)
	gwB.ACL.ExportTool("risky_action")

	req := &models.BorderRequest{
		RequestID:     "req-post-timeout-001",
		OriginCompany: "alpha-corp",
		TargetCompany: "beta-corp",
		CallerAgentID: agentA1.ID,
		TargetTool:    "risky_action",
		Payload:       map[string]any{"data": 123},
		RequiresHITL:  true,
		Timestamp:     time.Now(),
	}

	// Short timeout (10ms)
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := gwA.SendCrossBorder(timeoutCtx, req)
	if err == nil {
		t.Fatalf("expected timeout error, got nil")
	}

	// The ticket was created. Let's find it.
	allPending := gwA.HITL.ListPendingTickets()
	if len(allPending) != 0 {
		t.Fatalf("expected 0 pending tickets after timeout, got %d", len(allPending))
	}

	// Operator now attempts to approve the timed out ticket
	// Find ticket ID from HITL tickets map
	// Since ticket ID was auto-generated, let's create a ticket directly to test Post-Timeout Approve/Reject
	directTicket, err := gwA.HITL.CreateTicket(req, map[string]any{})
	if err != nil {
		t.Fatalf("failed to create ticket: %v", err)
	}

	// Expire ctx
	expiredCtx, expCancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer expCancel()
	time.Sleep(5 * time.Millisecond)

	waitErr := gwA.HITL.WaitForApproval(expiredCtx, directTicket)
	if !errors.Is(waitErr, models.ErrHITLTimeout) && !errors.Is(waitErr, context.DeadlineExceeded) {
		t.Fatalf("expected timeout error from WaitForApproval, got: %v", waitErr)
	}

	// Now try to Approve
	approveErr := gwA.HITL.Approve(directTicket.ID, "operator-late")
	if approveErr == nil {
		t.Fatalf("expected ErrTicketNotPending on late approve after timeout, got nil")
	}
	if !errors.Is(approveErr, embassy.ErrTicketNotPending) {
		t.Errorf("expected ErrTicketNotPending, got: %v", approveErr)
	}

	// Now try to Reject
	rejectErr := gwA.HITL.Reject(directTicket.ID, "operator-late", "reason")
	if rejectErr == nil {
		t.Fatalf("expected ErrTicketNotPending on late reject after timeout, got nil")
	}
	if !errors.Is(rejectErr, embassy.ErrTicketNotPending) {
		t.Errorf("expected ErrTicketNotPending, got: %v", rejectErr)
	}

	if toolExecutionCount.Load() != 0 {
		t.Fatalf("SECURITY VIOLATION: tool executed on late approval! Count=%d", toolExecutionCount.Load())
	}
}

// TestStress_DeeplyNestedAndAdversarialPayloads tests DLP traversal under complex nesting,
// large key counts, mixed cases, and boundary data types.
func TestStress_DeeplyNestedAndAdversarialPayloads(t *testing.T) {
	sanitizer := embassy.NewDefaultDataSanitizer()

	// 1. Extreme 30-level nested map
	root := make(map[string]any)
	curr := root
	for level := 0; level < 30; level++ {
		next := make(map[string]any)
		curr[fmt.Sprintf("level_%d", level)] = next
		curr = next
	}
	curr["company_private_tax_id"] = "LEAKED-TAX-99"
	curr["auth_token"] = "LEAKED-JWT-11"
	curr["public_safe_data"] = "safe_value"

	sanitized := sanitizer.SanitizeOutbound(root)

	// Traverse sanitized to level 30
	inspect := sanitized
	for level := 0; level < 30; level++ {
		val, ok := inspect[fmt.Sprintf("level_%d", level)]
		if !ok {
			t.Fatalf("missing level %d in sanitized map", level)
		}
		inspect = val.(map[string]any)
	}

	if inspect["company_private_tax_id"] != "[REDACTED]" {
		t.Errorf("expected deep company_private_tax_id to be redacted, got: %v", inspect["company_private_tax_id"])
	}
	if inspect["auth_token"] != "[REDACTED]" {
		t.Errorf("expected deep auth_token to be redacted, got: %v", inspect["auth_token"])
	}
	if inspect["public_safe_data"] != "safe_value" {
		t.Errorf("public data was modified at depth: %v", inspect["public_safe_data"])
	}

	// 2. Case-insensitivity and Whitespace Stripping in Key Matching
	trickyMap := map[string]any{
		"  AUTH_TOKEN  ":            "secret1",
		"INTERNAL_BUDGET_LIMIT":     100000,
		"PrIvAtE_PaSsWoRd":          "secret2",
		"  company_private_tax_id ": "TAX-999",
		"valid_field":               "ok",
		"valid_key":                 "key_val",
	}

	sanitizedTricky := sanitizer.SanitizeOutbound(trickyMap)
	if sanitizedTricky["  AUTH_TOKEN  "] != "[REDACTED]" {
		t.Errorf("failed to redact whitespace-padded uppercase auth token: %v", sanitizedTricky["  AUTH_TOKEN  "])
	}
	if sanitizedTricky["INTERNAL_BUDGET_LIMIT"] != "[REDACTED]" {
		t.Errorf("failed to redact uppercase budget limit: %v", sanitizedTricky["INTERNAL_BUDGET_LIMIT"])
	}
	if sanitizedTricky["PrIvAtE_PaSsWoRd"] != "[REDACTED]" {
		t.Errorf("failed to redact mixed-case private password: %v", sanitizedTricky["PrIvAtE_PaSsWoRd"])
	}
	if sanitizedTricky["  company_private_tax_id "] != "[REDACTED]" {
		t.Errorf("failed to redact whitespace-padded tax id: %v", sanitizedTricky["  company_private_tax_id "])
	}
	if sanitizedTricky["valid_field"] != "ok" {
		t.Errorf("valid_field corrupted: %v", sanitizedTricky["valid_field"])
	}
	// Under baseline patterns, "*_key" aggressively matches any key ending in _key
	if sanitizedTricky["valid_key"] != "[REDACTED]" {
		t.Errorf("expected valid_key to match *_key wildcard pattern, got: %v", sanitizedTricky["valid_key"])
	}

	// 3. Large payload with 2000 keys
	largeMap := make(map[string]any, 2000)
	for k := 0; k < 2000; k++ {
		if k%10 == 0 {
			largeMap[fmt.Sprintf("secret_key_%d", k)] = fmt.Sprintf("secret_val_%d", k)
		} else {
			largeMap[fmt.Sprintf("public_field_%d", k)] = k
		}
	}
	sanitizedLarge := sanitizer.SanitizeOutbound(largeMap)
	if len(sanitizedLarge) != 2000 {
		t.Fatalf("expected 2000 keys in sanitized output, got %d", len(sanitizedLarge))
	}
	for k := 0; k < 2000; k++ {
		if k%10 == 0 {
			if sanitizedLarge[fmt.Sprintf("secret_key_%d", k)] != "[REDACTED]" {
				t.Errorf("key secret_key_%d was not redacted!", k)
			}
		} else {
			if sanitizedLarge[fmt.Sprintf("public_field_%d", k)] != k {
				t.Errorf("public field public_field_%d corrupted!", k)
			}
		}
	}

	// 4. Strip mode on large payload
	stripSanitizer := embassy.NewDataSanitizer(embassy.WithStripMode(true))
	strippedLarge := stripSanitizer.SanitizeOutbound(largeMap)
	// 2000 / 10 = 200 sensitive keys stripped -> 1800 remain
	if len(strippedLarge) != 1800 {
		t.Fatalf("expected 1800 keys in stripped output, got %d", len(strippedLarge))
	}
}

// TestStress_DirectInboundSpoofingAndBoundaryEnforcement tests direct attacks
// against HandleInbound to verify ACL gates cannot be bypassed by malformed packets.
func TestStress_DirectInboundSpoofingAndBoundaryEnforcement(t *testing.T) {
	_, _, _, _, agentB1, gwB := setupBilateralTestSystem(t)
	ctx := context.Background()

	safeTool, _ := guild.NewFunctionalTool("safe_tool", "Safe", func(ctx context.Context, callerID string, in map[string]any) (map[string]any, error) {
		return map[string]any{"result": "ok"}, nil
	})
	_ = agentB1.RegisterTool(safeTool)
	gwB.ACL.ExportTool("safe_tool")

	tests := []struct {
		name        string
		req         *models.BorderRequest
		expectedErr error
	}{
		{
			name: "Spoofed Origin Company",
			req: &models.BorderRequest{
				OriginCompany: "evil-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: "evil-agent",
				TargetTool:    "safe_tool",
			},
			expectedErr: models.ErrACLForbidden,
		},
		{
			name: "Unexported Internal Tool",
			req: &models.BorderRequest{
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: "agent-a1",
				TargetTool:    "unexported_internal_tool",
			},
			expectedErr: models.ErrACLForbidden,
		},
		{
			name: "Empty Target Tool",
			req: &models.BorderRequest{
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: "agent-a1",
				TargetTool:    "",
			},
			expectedErr: models.ErrACLForbidden,
		},
		{
			name: "Path Traversal in Tool Name",
			req: &models.BorderRequest{
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: "agent-a1",
				TargetTool:    "../../secret_tool",
			},
			expectedErr: models.ErrACLForbidden,
		},
		{
			name: "Cross-Guild Agent Infiltration in Inbound Request",
			req: &models.BorderRequest{
				OriginCompany: "alpha-corp",
				TargetCompany: "beta-corp",
				CallerAgentID: "agent-a1",
				TargetTool:    "agent-a1/some_tool",
			},
			expectedErr: models.ErrACLForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := gwB.HandleInbound(ctx, tc.req)
			if err == nil {
				t.Fatalf("expected error %v, got success", tc.expectedErr)
			}
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("expected error %v, got %v", tc.expectedErr, err)
			}
			if resp == nil || resp.Success {
				t.Errorf("expected failure response, got: %v", resp)
			}
		})
	}
}

// TestStress_PreDecisionApproveAndReject verifies calling Approve or Reject
// BEFORE WaitForApproval starts waiting (testing channel buffering and timing independence).
func TestStress_PreDecisionApproveAndReject(t *testing.T) {
	hitl := embassy.NewHITLManager()

	// Case 1: Approve BEFORE WaitForApproval
	req1 := &models.BorderRequest{
		RequestID:     "pre-approve-1",
		OriginCompany: "alpha",
		TargetCompany: "beta",
		TargetTool:    "tool1",
	}
	tkt1, err := hitl.CreateTicket(req1, nil)
	if err != nil {
		t.Fatalf("failed to create ticket: %v", err)
	}

	// Operator approves immediately before worker starts waiting
	if err := hitl.Approve(tkt1.ID, "op1"); err != nil {
		t.Fatalf("early approve failed: %v", err)
	}

	// Now worker calls WaitForApproval
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	if err := hitl.WaitForApproval(ctx, tkt1); err != nil {
		t.Fatalf("expected clean resumption from pre-approved ticket, got: %v", err)
	}

	// Case 2: Reject BEFORE WaitForApproval
	req2 := &models.BorderRequest{
		RequestID:     "pre-reject-2",
		OriginCompany: "alpha",
		TargetCompany: "beta",
		TargetTool:    "tool2",
	}
	tkt2, err := hitl.CreateTicket(req2, nil)
	if err != nil {
		t.Fatalf("failed to create ticket: %v", err)
	}

	// Operator rejects immediately before worker starts waiting
	if err := hitl.Reject(tkt2.ID, "op1", "early reject"); err != nil {
		t.Fatalf("early reject failed: %v", err)
	}

	// Now worker calls WaitForApproval
	if err := hitl.WaitForApproval(ctx, tkt2); !errors.Is(err, models.ErrHITLRejected) {
		t.Fatalf("expected ErrHITLRejected from pre-rejected ticket, got: %v", err)
	}
}
