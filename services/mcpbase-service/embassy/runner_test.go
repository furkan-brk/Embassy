package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

// fakeProvider replays a scripted sequence of responses, one per call, and
// records the tools it was offered on each round.
type fakeProvider struct {
	script    []*llm.Response
	err       error
	calls     int
	toolsSeen [][]llm.Tool
	systems   []string
}

func (f *fakeProvider) Name() string  { return "fake" }
func (f *fakeProvider) Model() string { return "fake-model" }

func (f *fakeProvider) Complete(context.Context, string, string) (string, error) {
	return "", errors.New("not used")
}

func (f *fakeProvider) CompleteWithTools(_ context.Context, system string, _ []llm.Message, tools []llm.Tool) (*llm.Response, error) {
	f.calls++
	f.toolsSeen = append(f.toolsSeen, tools)
	f.systems = append(f.systems, system)
	if f.err != nil {
		return nil, f.err
	}
	if len(f.script) == 0 {
		return endTurn("out of script"), nil
	}
	next := f.script[0]
	if len(f.script) > 1 {
		f.script = f.script[1:]
	}
	return next, nil
}

func endTurn(text string) *llm.Response {
	return &llm.Response{StopReason: "end_turn", Content: []llm.ContentBlock{{Type: "text", Text: text}}}
}

func toolUse(id, name, input string) *llm.Response {
	return &llm.Response{
		StopReason: "tool_use",
		Content: []llm.ContentBlock{
			{Type: "text", Text: "calling " + name},
			{Type: "tool_use", ID: id, Name: name, Input: json.RawMessage(input)},
		},
	}
}

// fakeHandler is a minimal mcp.Handler with one tool.
type fakeHandler struct {
	result   *mcp.CallResult
	callErr  error
	listErr  error
	gotArgs  map[string]any
	gotName  string
	callsSum int
}

func (h *fakeHandler) ServerName() string { return "fake-embassy" }

func (h *fakeHandler) ListTools(context.Context) ([]mcp.Tool, error) {
	if h.listErr != nil {
		return nil, h.listErr
	}
	return []mcp.Tool{{
		Name:        "lookup",
		Description: "look something up",
		InputSchema: json.RawMessage(`{"type":"object"}`),
	}}, nil
}

func (h *fakeHandler) CallTool(_ context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	h.callsSum++
	h.gotName = name
	h.gotArgs = args
	if h.callErr != nil {
		return nil, h.callErr
	}
	if h.result != nil {
		return h.result, nil
	}
	return mcp.TextResult("tool output", false), nil
}

func newTestStore(t *testing.T) *FileStore {
	t.Helper()
	s, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return s
}

func TestRecoverInterruptedRunsWithLockedVault(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	locked := false
	store.SetSealer(KeySealer{Key: func() ([]byte, error) {
		if locked {
			return nil, errors.New("vault locked")
		}
		return make([]byte, 32), nil
	}})
	completed := seedReport(t, store, Report{State: StateReportDelivered, Summary: "sealed report"})
	running := seedReport(t, store, Report{State: StateReportRunning, Status: StatusRunning, AssignmentID: 7})
	locked = true

	runner := NewRunner(nil, nil, store, 0, false)
	var events int
	runner.Audit = func(_ context.Context, event string, refs map[string]string) {
		events++
		if event != "RUN_FAILED" || refs["report_uid"] != running.UID || refs["reason"] != FailInterrupted {
			t.Errorf("unexpected audit event: %s %v", event, refs)
		}
	}
	for range 2 {
		if err := runner.RecoverInterrupted(ctx); err != nil {
			t.Fatal(err)
		}
	}
	got, ok, err := store.LoadReport(running.UID)
	if err != nil || !ok || got.State != StateReportFailed || got.Status != StatusFailed || got.FailureReason != FailInterrupted || got.FinishedAt.Equal(time.Time{}) || got.AssignmentID != 7 || events != 1 {
		t.Fatalf("recovery = %+v, found=%v, err=%v, audit events=%d", got, ok, err, events)
	}
	locked = false
	got, ok, err = store.LoadReport(completed.UID)
	if err != nil || !ok || got.State != StateReportDelivered || got.Summary != "sealed report" {
		t.Fatalf("completed report = %+v, found=%v, err=%v", got, ok, err)
	}
}

func TestRunAssignmentRecordsToolCall(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{
		toolUse("tu-1", "lookup", `{"q":"invoices"}`),
		endTurn("found three invoices"),
	}}
	handler := &fakeHandler{}
	store := newTestStore(t)
	r := NewRunner(provider, handler, store, 5, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 7, AgentID: 42, PromptVersion: 3, Prompt: "audit the invoices"})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}

	if report.Status != StatusSuccess {
		t.Fatalf("status = %q, want %q", report.Status, StatusSuccess)
	}
	if report.State != StateReportPendingApproval {
		t.Fatalf("state = %q, want %q", report.State, StateReportPendingApproval)
	}
	if len(report.ToolCalls) != 1 {
		t.Fatalf("tool calls = %d, want 1", len(report.ToolCalls))
	}
	call := report.ToolCalls[0]
	if call.Name != "lookup" || call.ArgsSHA256 != sha256Hex([]byte(`{"q":"invoices"}`)) || call.ArgsBytes != 16 ||
		call.ResultSHA256 != sha256Hex([]byte("tool output")) || call.ResultBytes != 11 || call.IsError {
		t.Fatalf("unexpected tool call record: %+v", call)
	}
	if handler.gotArgs["q"] != "invoices" {
		t.Fatalf("handler args = %v, want q=invoices", handler.gotArgs)
	}
	if report.Summary != "found three invoices" {
		t.Fatalf("summary = %q", report.Summary)
	}
	if report.Provider != "fake" || report.Model != "fake-model" {
		t.Fatalf("provider/model = %q/%q", report.Provider, report.Model)
	}
	if report.AssignmentID != 7 || report.AgentID != 42 || report.PromptVersion != 3 {
		t.Fatalf("assignment identity not carried: %+v", report)
	}
	if report.FinishedAt.Before(report.StartedAt) {
		t.Fatal("finished before started")
	}
	// The agent prompt must be the system prompt, not a user turn.
	if provider.systems[0] != "audit the invoices" {
		t.Fatalf("system = %q, want the assignment prompt", provider.systems[0])
	}
	// OutputJSON is always valid JSON; a plain-text summary is encoded.
	if report.OutputJSON != `"found three invoices"` {
		t.Fatalf("output json = %q", report.OutputJSON)
	}

	stored, ok, err := store.LoadReport(report.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport: ok=%v err=%v", ok, err)
	}
	if len(stored.ToolCalls) != 1 || stored.Summary != report.Summary {
		t.Fatalf("stored report diverges: %+v", stored)
	}
}

func TestRunAssignmentTurnBudgetForcesSummary(t *testing.T) {
	// The script never ends the turn, so the loop must exhaust its budget.
	provider := &fakeProvider{script: []*llm.Response{toolUse("tu", "lookup", `{}`)}}
	store := newTestStore(t)
	r := NewRunner(provider, &fakeHandler{}, store, 2, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.Status != StatusSuccess {
		t.Fatalf("status = %q, want %q", report.Status, StatusSuccess)
	}
	if !strings.Contains(report.LastError, "budget") {
		t.Fatalf("last error = %q, want a turn-budget note", report.LastError)
	}
	if len(report.ToolCalls) != 2 {
		t.Fatalf("tool calls = %d, want one per turn", len(report.ToolCalls))
	}
	// 2 tool rounds plus the final tool-less summary round.
	if provider.calls != 3 {
		t.Fatalf("provider calls = %d, want 3", provider.calls)
	}
	if len(provider.toolsSeen[2]) != 0 {
		t.Fatalf("summary round was offered tools: %v", provider.toolsSeen[2])
	}
}

func TestRunAssignmentProviderErrorFails(t *testing.T) {
	provider := &fakeProvider{err: errors.New("connection refused")}
	store := newTestStore(t)
	r := NewRunner(provider, &fakeHandler{}, store, 3, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.Status != StatusFailed {
		t.Fatalf("status = %q, want %q", report.Status, StatusFailed)
	}
	if !strings.Contains(report.LastError, "connection refused") || report.FailureReason != FailModelError {
		t.Fatalf("last error = %q reason %q, want the provider error", report.LastError, report.FailureReason)
	}
	if report.State != StateReportFailed {
		t.Fatalf("state = %q", report.State)
	}
	if _, ok, _ := store.LoadReport(report.UID); !ok {
		t.Fatal("failed run was not persisted")
	}
}

func TestRunAssignmentAutoApprove(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{endTurn("done")}}
	r := NewRunner(provider, &fakeHandler{}, newTestStore(t), 3, true)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.State != StateReportApproved {
		t.Fatalf("state = %q, want %q", report.State, StateReportApproved)
	}
}

func TestRunAssignmentToolErrorIsRecordedNotFatal(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{
		toolUse("tu-1", "lookup", `{}`),
		endTurn("recovered"),
	}}
	handler := &fakeHandler{callErr: errors.New("upstream down")}
	r := NewRunner(provider, handler, newTestStore(t), 3, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.Status != StatusSuccess {
		t.Fatalf("status = %q, want the run to continue past a tool failure", report.Status)
	}
	if len(report.ToolCalls) != 1 || !report.ToolCalls[0].IsError {
		t.Fatalf("tool failure not recorded: %+v", report.ToolCalls)
	}
	if report.ToolCalls[0].ResultBytes == 0 || report.TraceDigest == "" {
		t.Fatalf("tool result digest missing: %+v", report.ToolCalls[0])
	}
}

func TestRunAssignmentListToolsFailure(t *testing.T) {
	r := NewRunner(&fakeProvider{}, &fakeHandler{listErr: errors.New("no tools")}, newTestStore(t), 3, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.Status != StatusFailed || report.State != StateReportFailed || !strings.Contains(report.LastError, "no tools") {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestRunAssignmentAssignmentMaxTurnsWins(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{toolUse("tu", "lookup", `{}`)}}
	r := NewRunner(provider, &fakeHandler{}, newTestStore(t), 9, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1, MaxTurns: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if len(report.ToolCalls) != 1 {
		t.Fatalf("tool calls = %d, want the assignment's 1-turn budget to win", len(report.ToolCalls))
	}
}

func TestRunAssignmentJSONSummaryPassesThrough(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{endTurn(`{"invoices":3}`)}}
	r := NewRunner(provider, &fakeHandler{}, newTestStore(t), 3, false)

	report, err := r.RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if report.OutputJSON != `{"invoices":3}` {
		t.Fatalf("output json = %q, want the structured summary verbatim", report.OutputJSON)
	}
}

// F-GW-10: a report that starts waiting for approval reports the pending
// count; an auto-approved one does not.
func TestRunAssignmentNotifiesPendingCount(t *testing.T) {
	store := newTestStore(t)
	var got []int
	r := NewRunner(&fakeProvider{script: []*llm.Response{endTurn("done")}}, &fakeHandler{}, store, 3, false)
	r.OnReportPending = func(_ context.Context, pending int) { got = append(got, pending) }

	for i := 0; i < 2; i++ {
		if _, err := r.RunAssignment(context.Background(), Assignment{ID: 1}); err != nil {
			t.Fatalf("RunAssignment: %v", err)
		}
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("pending counts = %v, want [1 2]", got)
	}

	auto := NewRunner(&fakeProvider{script: []*llm.Response{endTurn("done")}}, &fakeHandler{}, newTestStore(t), 3, true)
	auto.OnReportPending = func(context.Context, int) { t.Fatal("auto-approved report must not trigger the approval push") }
	if _, err := auto.RunAssignment(context.Background(), Assignment{ID: 1}); err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
}
