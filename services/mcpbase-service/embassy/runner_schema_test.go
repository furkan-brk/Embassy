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
	if report.State != StateReportFailed || report.FailureReason != FailOutputSchema {
		t.Fatalf("state = %q reason %q, want failed/output_schema (never in the approval list)", report.State, report.FailureReason)
	}
	if len(report.Violations) != 1 || report.Violations[0] != (llm.Violation{Path: "$.qty", Kind: "type"}) {
		t.Fatalf("violations = %+v", report.Violations)
	}
	if strings.Contains(report.Summary+report.OutputJSON, "many") {
		t.Fatalf("a failed report must not keep its output: %+v", report)
	}
	if provider.calls != 2 {
		t.Fatalf("model calls = %d, want 2 (answer + one repair turn)", provider.calls)
	}
}
