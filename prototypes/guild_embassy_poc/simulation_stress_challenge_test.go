package guildembassypoc_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/company"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/simulation"
)

// TestStress_RapidSimulationLoop executes the entire simulation runner 30 times sequentially
// to verify zero flakiness, zero memory corruption, and zero non-deterministic failures.
func TestStress_RapidSimulationLoop(t *testing.T) {
	const iterations = 30
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for i := 1; i <= iterations; i++ {
		report, err := simulation.RunAllWithOutput(ctx, io.Discard)
		if err != nil {
			t.Fatalf("[Iteration %d] simulation runner returned unexpected error: %v", i, err)
		}
		if !report.Passed {
			t.Fatalf("[Iteration %d] simulation report marked Passed = false", i)
		}
		for _, ac := range []string{"AC-1", "AC-2", "AC-3", "AC-4", "AC-5", "AC-6"} {
			if !report.ACStatus[ac] {
				t.Fatalf("[Iteration %d] Acceptance criterion %s failed", i, ac)
			}
		}
		if len(report.Results) != 7 {
			t.Fatalf("[Iteration %d] Expected 7 scenario results, got %d", i, len(report.Results))
		}
	}
}

// TestStress_ConcurrentSimulationRuns launches multiple simulation suites simultaneously
// in parallel goroutines to stress-test independent topology isolation and zero shared state leaks.
func TestStress_ConcurrentSimulationRuns(t *testing.T) {
	const parallelRuns = 10
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	errChan := make(chan error, parallelRuns)

	for i := 0; i < parallelRuns; i++ {
		wg.Add(1)
		go func(runIdx int) {
			defer wg.Done()
			var buf bytes.Buffer
			report, err := simulation.RunAllWithOutput(ctx, &buf)
			if err != nil {
				errChan <- fmt.Errorf("run %d failed: %w (output: %s)", runIdx, err, buf.String())
				return
			}
			if !report.Passed {
				errChan <- fmt.Errorf("run %d marked Passed = false", runIdx)
				return
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Errorf("concurrent simulation error: %v", err)
	}
}

// TestStress_HighVolumeCrossBorderThroughput stresses the Embassy gateway under 50 concurrent requests
// and empirically isolates whether the topology audit probe exhibits a data race.
func TestStress_HighVolumeCrossBorderThroughput(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	const reqCount = 50
	var wg sync.WaitGroup
	var successCount int64
	errChan := make(chan error, reqCount)

	for i := 0; i < reqCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := &models.BorderRequest{
				RequestID:     fmt.Sprintf("req-stress-%d", idx),
				OriginCompany: topo.AlphaCorp.ID,
				TargetCompany: topo.BetaCorp.ID,
				CallerAgentID: topo.AgentA1.ID,
				TargetTool:    "get_product_quote",
				Payload: map[string]any{
					"product_sku":        fmt.Sprintf("SKU-STRESS-%d", idx),
					"requested_quantity": idx + 1,
					"auth_token":         "secret-token-stress",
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
		t.Errorf("high volume request error: %v", err)
	}

	if atomic.LoadInt64(&successCount) != reqCount {
		t.Errorf("expected %d successes, got %d", reqCount, successCount)
	}
}

// TestStress_ConcurrentHITLSuspensionAndBulkResolution tests 20 concurrent HITL tickets
// being created, suspended, and concurrently approved or rejected by multiple operators.
func TestStress_ConcurrentHITLSuspensionAndBulkResolution(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	const ticketCount = 20
	var wg sync.WaitGroup
	var approvedSuccess int64
	var rejectedSuccess int64
	errChan := make(chan error, ticketCount)

	for i := 0; i < ticketCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := &models.BorderRequest{
				RequestID:     fmt.Sprintf("req-hitl-bulk-%d", idx),
				OriginCompany: topo.AlphaCorp.ID,
				TargetCompany: topo.BetaCorp.ID,
				CallerAgentID: topo.AgentA1.ID,
				TargetTool:    "process_purchase_order",
				Payload: map[string]any{
					"quote_id": fmt.Sprintf("QUOTE-%d", idx),
					"amount":   float64((idx + 1) * 1000),
				},
				RequiresHITL: true,
			}

			// Launch suspended call
			type resT struct {
				resp *models.BorderResponse
				err  error
			}
			ch := make(chan resT, 1)
			go func() {
				r, e := topo.AlphaCorp.SendCrossBorder(ctx, req)
				ch <- resT{resp: r, err: e}
			}()

			// Poll for ticket creation
			var ticket *models.ApprovalTicket
			for k := 0; k < 50; k++ {
				for _, tk := range topo.AlphaCorp.Embassy.HITL.ListPendingTickets() {
					if tk.Payload["quote_id"] == fmt.Sprintf("QUOTE-%d", idx) {
						ticket = tk
						break
					}
				}
				if ticket != nil {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}

			if ticket == nil {
				errChan <- fmt.Errorf("ticket for req %d never appeared in pending list", idx)
				return
			}

			// Even indices: Approve; Odd indices: Reject
			if idx%2 == 0 {
				if err := topo.AlphaCorp.Embassy.HITL.Approve(ticket.ID, "operator_bulk_approve"); err != nil {
					errChan <- fmt.Errorf("approve ticket %s error: %w", ticket.ID, err)
					return
				}
				res := <-ch
				if res.err != nil || !res.resp.Success {
					errChan <- fmt.Errorf("approved ticket %s had unexpected error: %v", ticket.ID, res.err)
					return
				}
				atomic.AddInt64(&approvedSuccess, 1)
			} else {
				if err := topo.AlphaCorp.Embassy.HITL.Reject(ticket.ID, "operator_bulk_reject", "bulk test rejection"); err != nil {
					errChan <- fmt.Errorf("reject ticket %s error: %w", ticket.ID, err)
					return
				}
				res := <-ch
				if !errors.Is(res.err, models.ErrHITLRejected) {
					errChan <- fmt.Errorf("rejected ticket %s expected ErrHITLRejected, got: %v", ticket.ID, res.err)
					return
				}
				atomic.AddInt64(&rejectedSuccess, 1)
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		t.Errorf("concurrent HITL error: %v", err)
	}

	if atomic.LoadInt64(&approvedSuccess) != ticketCount/2 {
		t.Errorf("expected %d approved, got %d", ticketCount/2, approvedSuccess)
	}
	if atomic.LoadInt64(&rejectedSuccess) != ticketCount/2 {
		t.Errorf("expected %d rejected, got %d", ticketCount/2, rejectedSuccess)
	}
}

// TestStress_HITLContextCancellationTimeout verifies that when client context cancels or times out
// while waiting for human approval, the waiting goroutine terminates promptly without leaking.
func TestStress_HITLContextCancellationTimeout(t *testing.T) {
	topo, err := company.SetupSimulationTopology()
	if err != nil {
		t.Fatalf("failed setup: %v", err)
	}

	shortCtx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	req := &models.BorderRequest{
		RequestID:     "req-timeout-test",
		OriginCompany: topo.AlphaCorp.ID,
		TargetCompany: topo.BetaCorp.ID,
		CallerAgentID: topo.AgentA1.ID,
		TargetTool:    "process_purchase_order",
		Payload:       map[string]any{"amount": 10000.0},
		RequiresHITL:  true,
	}

	start := time.Now()
	resp, err := topo.AlphaCorp.SendCrossBorder(shortCtx, req)
	elapsed := time.Since(start)

	if !errors.Is(err, models.ErrHITLTimeout) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected ErrHITLTimeout or DeadlineExceeded, got err: %v, resp: %v", err, resp)
	}
	if elapsed > 1*time.Second {
		t.Fatalf("request blocked for too long after context timeout: %v", elapsed)
	}
}

// TestStress_ConcurrentDoubleApprovalConflict tests that two operators racing to approve/reject
// the exact same ticket simultaneously results in exactly one winner and one ErrTicketNotPending.
func TestStress_ConcurrentDoubleApprovalConflict(t *testing.T) {
	mgr := embassy.NewHITLManager()
	req := &models.BorderRequest{
		RequestID:     "req-conflict-1",
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "agent-1",
		TargetTool:    "test_tool",
		RequiresHITL:  true,
	}

	ticket, err := mgr.CreateTicket(req, nil)
	if err != nil {
		t.Fatalf("failed to create ticket: %v", err)
	}

	const races = 10
	var successCount int64
	var conflictCount int64
	var wg sync.WaitGroup
	barrier := make(chan struct{})

	for i := 0; i < races; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-barrier
			err := mgr.Approve(ticket.ID, fmt.Sprintf("operator-%d", idx))
			if err == nil {
				atomic.AddInt64(&successCount, 1)
			} else if errors.Is(err, embassy.ErrTicketNotPending) {
				atomic.AddInt64(&conflictCount, 1)
			}
		}(i)
	}

	close(barrier)
	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected exactly 1 successful approval, got %d", successCount)
	}
	if conflictCount != races-1 {
		t.Errorf("expected %d conflict rejections, got %d", races-1, conflictCount)
	}
}
