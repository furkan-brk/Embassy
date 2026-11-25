package embassy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

// seedReport writes r directly into store, defaulting UID/SchemaVersion if the
// caller left them zero, and returns the report actually stored.
func seedReport(t *testing.T, store Store, r Report) Report {
	t.Helper()
	if r.UID == "" {
		r.UID = NewUID()
	}
	if err := store.SaveReport(r); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}
	return r
}

func mustDecode(t *testing.T, text string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}
}

func TestAdminListToolsAreNotOnTheProjectHandler(t *testing.T) {
	admin := NewAdminHandler(newTestStore(t), nil, "fake", "fake-model")
	adminTools, err := admin.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(adminTools) != 8 {
		t.Fatalf("admin tool count = %d, want 8", len(adminTools))
	}

	project := &fakeHandler{}
	projectTools, err := project.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	adminNames := map[string]bool{}
	for _, tool := range adminTools {
		adminNames[tool.Name] = true
	}
	for _, tool := range projectTools {
		if adminNames[tool.Name] {
			t.Fatalf("project handler unexpectedly exposes admin tool %q", tool.Name)
		}
	}
	// AdminHandler and the project baseHandler are two independent mcp.Handler
	// implementations mounted on two different routes/tokens (see
	// cmd/mcpbase's wiring) — there is no shared registry an admin tool could
	// leak through, which this disjointness check documents in code.
}

func TestAdminListReportsFiltersByState(t *testing.T) {
	store := newTestStore(t)
	seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusSuccess, AssignmentID: 1})
	seedReport(t, store, Report{State: StateReportApproved, Status: StatusSuccess, AssignmentID: 2})
	seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusFailed, AssignmentID: 3})

	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolListReports, map[string]any{"state": string(StateReportPendingApproval)})
	if err != nil || res.IsError {
		t.Fatalf("list_reports: err=%v res=%+v", err, res)
	}
	var body struct {
		Reports []reportSummary `json:"reports"`
		Count   int             `json:"count"`
	}
	mustDecode(t, res.Content[0].Text, &body)
	if body.Count != 2 {
		t.Fatalf("count = %d, want 2 pending_approval reports", body.Count)
	}
	for _, r := range body.Reports {
		if r.State != StateReportPendingApproval {
			t.Fatalf("filter leaked state %q", r.State)
		}
	}

	all, err := admin.CallTool(context.Background(), ToolListReports, map[string]any{})
	if err != nil || all.IsError {
		t.Fatalf("list_reports (no filter): err=%v res=%+v", err, all)
	}
	var allBody struct {
		Count int `json:"count"`
	}
	mustDecode(t, all.Content[0].Text, &allBody)
	if allBody.Count != 3 {
		t.Fatalf("unfiltered count = %d, want 3", allBody.Count)
	}
}

func TestAdminGetReportUncroppedAndNotFound(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{
		State:  StateReportPendingApproval,
		Status: StatusSuccess,
		ToolCalls: []ToolCall{
			{Name: "lookup", ArgsSHA256: strings.Repeat("a", 64), ArgsBytes: 16, ResultSHA256: strings.Repeat("b", 64), ResultBytes: 1000, IsError: false},
		},
	})
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolGetReport, map[string]any{"report_id": seeded.UID})
	if err != nil || res.IsError {
		t.Fatalf("get_report: err=%v res=%+v", err, res)
	}
	var got Report
	mustDecode(t, res.Content[0].Text, &got)
	if len(got.ToolCalls) != 1 || got.ToolCalls[0].ResultBytes != 1000 || got.ToolCalls[0].ResultSHA256 != strings.Repeat("b", 64) {
		t.Fatalf("get_report cropped the tool call, want it verbatim: %+v", got.ToolCalls)
	}

	missing, err := admin.CallTool(context.Background(), ToolGetReport, map[string]any{"report_id": "does-not-exist"})
	if err != nil {
		t.Fatalf("get_report (missing): %v", err)
	}
	if !missing.IsError {
		t.Fatal("get_report on a missing uid should be IsError")
	}
}

func TestAdminApproveReportCASSucceedsOnceThenRefuses(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusSuccess})
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolApproveReport, map[string]any{
		"report_id": seeded.UID, "approved_by": "operator@acme",
	})
	if err != nil || res.IsError {
		t.Fatalf("approve_report: err=%v res=%+v", err, res)
	}
	stored, ok, err := store.LoadReport(seeded.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport after approve: ok=%v err=%v", ok, err)
	}
	if stored.State != StateReportApproved {
		t.Fatalf("state = %q, want approved", stored.State)
	}
	if stored.ApprovedBy != "operator@acme" || stored.ApprovedAt == nil {
		t.Fatalf("approval metadata not recorded: %+v", stored)
	}

	// A second approve on an already-approved report must be refused, and must
	// not clobber the first approval — this is the CAS guarantee.
	again, err := admin.CallTool(context.Background(), ToolApproveReport, map[string]any{
		"report_id": seeded.UID, "approved_by": "someone-else",
	})
	if err != nil {
		t.Fatalf("second approve_report: %v", err)
	}
	if !again.IsError {
		t.Fatal("approving a non-pending report should be IsError")
	}
	unchanged, _, err := store.LoadReport(seeded.UID)
	if err != nil {
		t.Fatalf("LoadReport: %v", err)
	}
	if unchanged.ApprovedBy != "operator@acme" {
		t.Fatalf("approved_by was overwritten by a refused CAS: %q", unchanged.ApprovedBy)
	}
}

func TestAdminRejectReportNeverDelivers(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusSuccess})
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolRejectReport, map[string]any{
		"report_id": seeded.UID, "reason": "hallucinated invoice numbers",
	})
	if err != nil || res.IsError {
		t.Fatalf("reject_report: err=%v res=%+v", err, res)
	}
	stored, _, err := store.LoadReport(seeded.UID)
	if err != nil {
		t.Fatalf("LoadReport: %v", err)
	}
	if stored.State != StateReportRejected {
		t.Fatalf("state = %q, want rejected", stored.State)
	}
	if stored.LastError != "hallucinated invoice numbers" {
		t.Fatalf("reason not recorded: %q", stored.LastError)
	}

	// Rejected reports are outside the Deliverer's pump filter (approved /
	// delivering only) — verified structurally: a rejected report is neither.
	if stored.State == StateReportApproved || stored.State == StateReportDelivering {
		t.Fatal("rejected report is deliverable, invariant broken")
	}
}

func TestAdminRetryReportRequeuesDeadReport(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{
		State: StateReportDead, Status: StatusSuccess,
		Attempts: 12, LastError: "500 from platform", NextAttemptAt: time.Now().Add(time.Hour),
	})
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolRetryReport, map[string]any{"report_id": seeded.UID})
	if err != nil || res.IsError {
		t.Fatalf("retry_report: err=%v res=%+v", err, res)
	}
	stored, _, err := store.LoadReport(seeded.UID)
	if err != nil {
		t.Fatalf("LoadReport: %v", err)
	}
	if stored.State != StateReportApproved {
		t.Fatalf("state = %q, want approved", stored.State)
	}
	if stored.Attempts != 0 || stored.LastError != "" {
		t.Fatalf("retry did not reset attempts/error: %+v", stored)
	}
	if !stored.NextAttemptAt.IsZero() {
		t.Fatalf("NextAttemptAt = %v, want zero (due immediately)", stored.NextAttemptAt)
	}

	// Retrying a report that is not dead is refused.
	other := seedReport(t, store, Report{State: StateReportDelivered, Status: StatusSuccess})
	refused, err := admin.CallTool(context.Background(), ToolRetryReport, map[string]any{"report_id": other.UID})
	if err != nil {
		t.Fatalf("retry_report (not dead): %v", err)
	}
	if !refused.IsError {
		t.Fatal("retrying a delivered report should be refused")
	}
}

func TestAdminRunAssignmentUsesTheRunnerAndPersists(t *testing.T) {
	store := newTestStore(t)
	if err := store.SaveAssignments([]Assignment{
		{ID: 9, AgentID: 4, AgentTitle: "Auditor", Prompt: "audit the invoices", MaxTurns: 3, Enabled: true},
	}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	provider := &fakeProvider{script: []*llm.Response{endTurn("all clear")}}
	runner := NewRunner(provider, &fakeHandler{}, store, 3, false)
	admin := NewAdminHandler(store, runner, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolRunAssignment, map[string]any{"assignment_id": float64(9)})
	if err != nil || res.IsError {
		t.Fatalf("run_assignment: err=%v res=%+v", err, res)
	}
	var body struct {
		UID    string `json:"uid"`
		Status string `json:"status"`
	}
	mustDecode(t, res.Content[0].Text, &body)
	if body.Status != StatusSuccess {
		t.Fatalf("status = %q", body.Status)
	}
	if _, ok, err := store.LoadReport(body.UID); err != nil || !ok {
		t.Fatalf("run_assignment result was not persisted: ok=%v err=%v", ok, err)
	}

	unknown, err := admin.CallTool(context.Background(), ToolRunAssignment, map[string]any{"assignment_id": float64(404)})
	if err != nil {
		t.Fatalf("run_assignment (unknown): %v", err)
	}
	if !unknown.IsError {
		t.Fatal("running an unknown assignment id should be IsError")
	}
}

func TestAdminRunAssignmentWithoutRunnerIsExplicit(t *testing.T) {
	store := newTestStore(t)
	if err := store.SaveAssignments([]Assignment{{ID: 1, Enabled: true}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	admin := NewAdminHandler(store, nil, "", "")

	res, err := admin.CallTool(context.Background(), ToolRunAssignment, map[string]any{"assignment_id": float64(1)})
	if err != nil {
		t.Fatalf("run_assignment: %v", err)
	}
	if !res.IsError {
		t.Fatal("run_assignment with no configured runner should report that plainly, not silently no-op")
	}
}

func TestAdminRunnerStatusCounts(t *testing.T) {
	store := newTestStore(t)
	seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusSuccess})
	seedReport(t, store, Report{State: StateReportApproved, Status: StatusSuccess})
	seedReport(t, store, Report{State: StateReportDelivering, Status: StatusSuccess})
	seedReport(t, store, Report{State: StateReportDelivered, Status: StatusSuccess})
	seedReport(t, store, Report{State: StateReportDead, Status: StatusFailed})
	seedReport(t, store, Report{State: StateReportRejected, Status: StatusFailed})
	if err := store.SaveAssignments([]Assignment{{ID: 1}, {ID: 2}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	admin := NewAdminHandler(store, nil, "openai-compat", "qwen2.5:14b")

	res, err := admin.CallTool(context.Background(), ToolRunnerStatus, map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("runner_status: err=%v res=%+v", err, res)
	}
	var body struct {
		Assignments     int    `json:"assignments"`
		Reports         int    `json:"reports"`
		PendingApproval int    `json:"pending_approval"`
		Rejected        int    `json:"rejected"`
		Outbox          int    `json:"outbox"`
		Delivered       int    `json:"delivered"`
		Dead            int    `json:"dead"`
		Provider        string `json:"provider"`
		Model           string `json:"model"`
		RunnerEnabled   bool   `json:"runner_enabled"`
	}
	mustDecode(t, res.Content[0].Text, &body)
	if body.Assignments != 2 || body.Reports != 6 {
		t.Fatalf("counts wrong: %+v", body)
	}
	if body.PendingApproval != 1 || body.Rejected != 1 || body.Delivered != 1 || body.Dead != 1 {
		t.Fatalf("per-state counts wrong: %+v", body)
	}
	// outbox = approved + delivering
	if body.Outbox != 2 {
		t.Fatalf("outbox = %d, want 2 (approved+delivering)", body.Outbox)
	}
	if body.Provider != "openai-compat" || body.Model != "qwen2.5:14b" {
		t.Fatalf("provider/model not reported: %+v", body)
	}
	if body.RunnerEnabled {
		t.Fatal("runner_enabled should be false when NewAdminHandler was given a nil runner")
	}
}

func TestAdminListAssignmentsReturnsStoredAssignments(t *testing.T) {
	store := newTestStore(t)
	next := time.Date(2026, 8, 14, 9, 0, 0, 0, time.UTC)
	last := time.Date(2026, 8, 13, 9, 0, 0, 0, time.UTC)
	if err := store.SaveAssignments([]Assignment{
		{ID: 1, AgentID: 4, AgentTitle: "Auditor", Schedule: "0 9 * * *", Enabled: true, NextRunAt: &next, LastRunAt: &last},
		{ID: 2, AgentID: 5, AgentTitle: "Reporter", Enabled: false},
	}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolListAssignments, map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("list_assignments: err=%v res=%+v", err, res)
	}
	var body struct {
		Assignments []Assignment `json:"assignments"`
		Count       int          `json:"count"`
	}
	mustDecode(t, res.Content[0].Text, &body)
	if body.Count != 2 || len(body.Assignments) != 2 {
		t.Fatalf("count = %d, assignments = %d, want 2 of each", body.Count, len(body.Assignments))
	}

	// The schedule bookkeeping is the whole point of the tool: without it the
	// operator cannot see when an assignment runs next.
	first := body.Assignments[0]
	if first.NextRunAt == nil || !first.NextRunAt.Equal(next) {
		t.Fatalf("next_run_at = %v, want %v", first.NextRunAt, next)
	}
	if first.LastRunAt == nil || !first.LastRunAt.Equal(last) {
		t.Fatalf("last_run_at = %v, want %v", first.LastRunAt, last)
	}
	if first.Schedule != "0 9 * * *" || first.AgentTitle != "Auditor" || !first.Enabled {
		t.Fatalf("assignment fields not carried through: %+v", first)
	}
	if body.Assignments[1].NextRunAt != nil || body.Assignments[1].LastRunAt != nil {
		t.Fatalf("unscheduled assignment should report nil runs: %+v", body.Assignments[1])
	}
}

func TestAdminListAssignmentsEmpty(t *testing.T) {
	admin := NewAdminHandler(newTestStore(t), nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolListAssignments, map[string]any{})
	if err != nil {
		t.Fatalf("list_assignments: %v", err)
	}
	if res.IsError {
		t.Fatalf("no assignments is an empty list, not an error: %+v", res)
	}
	var body struct {
		Assignments []Assignment `json:"assignments"`
		Count       int          `json:"count"`
	}
	mustDecode(t, res.Content[0].Text, &body)
	if body.Count != 0 || len(body.Assignments) != 0 {
		t.Fatalf("count = %d, assignments = %d, want 0", body.Count, len(body.Assignments))
	}
	// A nil slice would encode as null and break clients that iterate the field.
	if !strings.Contains(res.Content[0].Text, `"assignments":[]`) {
		t.Fatalf("empty assignments should encode as [], got %s", res.Content[0].Text)
	}
}

func TestAdminUnknownToolIsAnErrorResultNotAPanic(t *testing.T) {
	admin := NewAdminHandler(newTestStore(t), nil, "fake", "fake-model")
	res, err := admin.CallTool(context.Background(), "delete_everything", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Fatal("unknown tool should come back as an error result")
	}
}

func TestConstantTimeTokenEqual(t *testing.T) {
	if !ConstantTimeTokenEqual("secret-token", "secret-token") {
		t.Fatal("matching tokens should compare equal")
	}
	if ConstantTimeTokenEqual("wrong", "secret-token") {
		t.Fatal("mismatched tokens should not compare equal")
	}
	if ConstantTimeTokenEqual("", "secret-token") {
		t.Fatal("an empty presented token should never match")
	}
	if ConstantTimeTokenEqual("anything", "") {
		t.Fatal("an empty configured token should never match — that is a separate 'no token configured' decision")
	}
	if ConstantTimeTokenEqual("", "") {
		t.Fatal("two empty strings must not compare equal — otherwise a missing token accepts a missing header")
	}
}

// F-EXE-07: a failed run (e.g. output that broke its schema twice) cannot be
// approved and delivered; the operator rejects or re-runs it.
func TestAdminApproveReportRefusesFailedRun(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusFailed, LastError: "schema repair failed"})
	admin := NewAdminHandler(store, nil, "fake", "fake-model")

	res, err := admin.CallTool(context.Background(), ToolApproveReport, map[string]any{
		"report_id": seeded.UID, "approved_by": "operator@acme",
	})
	if err != nil {
		t.Fatalf("approve_report: %v", err)
	}
	if !res.IsError {
		t.Fatal("approving a failed run must be refused")
	}
	stored, _, _ := store.LoadReport(seeded.UID)
	if stored.State != StateReportPendingApproval || stored.ApprovedBy != "" {
		t.Fatalf("failed report changed: state=%q approvedBy=%q", stored.State, stored.ApprovedBy)
	}
}
