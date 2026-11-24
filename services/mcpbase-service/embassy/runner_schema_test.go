package embassy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/llm"
)

// F-EXE-07: output that breaks its schema on the first answer and on the one
// repair turn ends as a failed run, which auto-approve must not deliver.
func TestRunAssignmentSchemaRepairFailureIsFailedAndNotAutoApproved(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{endTurn(`{"qty":"many"}`), endTurn(`{"qty":"still many"}`)}}
	r := NewRunner(provider, &fakeHandler{}, newTestStore(t), 3, true)

	report, err := r.RunAssignment(context.Background(), Assignment{
		ID:           1,
		OutputSchema: json.RawMessage(`{"type":"object","required":["qty"],"properties":{"qty":{"type":"integer"}}}`),
	})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.Status != StatusFailed {
		t.Fatalf("status = %q, want failed", report.Status)
	}
	if report.State != StateReportPendingApproval {
		t.Fatalf("state = %q, want pending_approval (auto-approve must skip failed runs)", report.State)
	}
	if !strings.Contains(report.LastError, "schema repair failed") {
		t.Fatalf("last error = %q, want the repair failure", report.LastError)
	}
	if provider.calls != 2 {
		t.Fatalf("model calls = %d, want 2 (answer + one repair turn)", provider.calls)
	}
}
