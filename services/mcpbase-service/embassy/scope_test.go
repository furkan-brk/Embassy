package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
)

// NFR-X5 / F-MCP-07: an agreement assignment with an empty allow-list sees
// no tools, and a call the model makes anyway is refused without reaching
// the handler.
func TestRunner_AgreementEmptyAllowListAllowsNothing(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{
		toolUse("tu-1", "lookup", `{"q":"x"}`),
		endTurn("done"),
	}}
	handler := &fakeHandler{}
	r := NewRunner(provider, handler, newTestStore(t), 5, false)
	rep, err := r.RunAssignment(context.Background(), Assignment{ID: 1, AgreementID: "0xagr", Prompt: "p", DryRunUID: "dry"})
	if err != nil {
		t.Fatal(err)
	}
	if len(provider.toolsSeen[0]) != 0 {
		t.Fatalf("model saw tools: %+v", provider.toolsSeen[0])
	}
	if handler.callsSum != 0 {
		t.Fatal("a tool outside the (empty) allow-list was called")
	}
	if len(rep.ToolCalls) != 1 || rep.ToolCalls[0].Err != "denied" || !rep.ToolCalls[0].IsError || rep.ToolCalls[0].Seq != 1 {
		t.Fatalf("trace = %+v", rep.ToolCalls)
	}
	// A platform assignment (no agreement) keeps the old rule.
	provider2 := &fakeProvider{script: []*llm.Response{endTurn("ok")}}
	r2 := NewRunner(provider2, &fakeHandler{}, newTestStore(t), 5, false)
	if _, err := r2.RunAssignment(context.Background(), Assignment{ID: 2, Prompt: "p"}); err != nil {
		t.Fatal(err)
	}
	if len(provider2.toolsSeen[0]) != 1 {
		t.Fatalf("platform assignment tools = %+v", provider2.toolsSeen[0])
	}
}

// recordingCaller is an IMCPToolCaller that asks the runner's ScopeVerifier
// like toolgate.Caller does.
type recordingCaller struct {
	scope embassyports.IToolScopeVerifier
	runs  []string
	dec   []embassyports.ScopeDecision
}

func (c *recordingCaller) ListAllowedTools(context.Context, string) ([]embassyports.ToolDefinition, error) {
	return nil, nil
}

func (c *recordingCaller) CallTool(ctx context.Context, runID, toolID string, _ json.RawMessage) (embassyports.ToolExecutionResult, error) {
	c.runs = append(c.runs, runID)
	d, err := c.scope.IsToolInScope(ctx, embassyports.CallerContext{RunID: runID}, toolID)
	if err != nil {
		return embassyports.ToolExecutionResult{}, err
	}
	c.dec = append(c.dec, d)
	if !d.InScope {
		return embassyports.ToolExecutionResult{}, embassyports.ErrToolDenied
	}
	return embassyports.ToolExecutionResult{Content: json.RawMessage(`"rows: 3"`),
		Trace: embassyports.ToolTrace{Tool: toolID, Ms: 7}}, nil
}

func TestRunner_ToolCallerAndScopeVerifier(t *testing.T) {
	provider := &fakeProvider{script: []*llm.Response{
		toolUse("tu-1", "lookup", `{"q":"x"}`),
		toolUse("tu-2", "lookup", `{"q":"y"}`),
		endTurn("done"),
	}}
	handler := &fakeHandler{}
	r := NewRunner(provider, handler, newTestStore(t), 5, false)
	gateCalls := 0
	r.Gate = func(context.Context, Assignment, time.Time) error {
		gateCalls++
		if gateCalls >= 4 { // two start checks (before and after the slot) + first call pass; the agreement ends before the second call
			return errors.New("agreement expired")
		}
		return nil
	}
	rc := &recordingCaller{scope: ScopeVerifier{Runner: r}}
	r.ToolCaller = rc

	rep, err := r.RunAssignment(context.Background(), Assignment{ID: 3, AgreementID: "0xagr", AllowList: []string{"lookup"},
		Prompt: "p", DryRunUID: "dry"})
	if err != nil {
		t.Fatal(err)
	}
	if handler.callsSum != 0 {
		t.Fatal("ToolCaller set but the handler was called directly")
	}
	if len(rc.runs) != 2 || rc.runs[0] != rep.UID {
		t.Fatalf("run ids = %v, report %s", rc.runs, rep.UID)
	}
	if !rc.dec[0].InScope || rc.dec[1].InScope {
		t.Fatalf("decisions = %+v", rc.dec)
	}
	c0, c1 := rep.ToolCalls[0], rep.ToolCalls[1]
	if c0.Seq != 1 || c0.Ms != 7 || c0.IsError || c0.ResultSHA256 != sha256Hex([]byte("rows: 3")) {
		t.Fatalf("first call = %+v", c0)
	}
	if c1.Seq != 2 || !c1.IsError || c1.Err != "denied" {
		t.Fatalf("second call = %+v", c1)
	}
	if tr := c0.Trace(); tr.Tool != "lookup" || tr.ArgHash != c0.ArgsSHA256 || tr.ResultDigest != c0.ResultSHA256 {
		t.Fatalf("trace = %+v", tr)
	}
	// After the run, its id is no longer in scope.
	d, _ := ScopeVerifier{Runner: r}.IsToolInScope(context.Background(), embassyports.CallerContext{RunID: rep.UID}, "lookup")
	if d.InScope {
		t.Fatal("finished run still in scope")
	}
}

func TestScopeVerifier_Refusals(t *testing.T) {
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, newTestStore(t), 5, false)
	v := ScopeVerifier{Runner: r}
	ctx := context.Background()
	defer r.beginRun("run-a", Assignment{AgreementID: "0xa", AllowList: []string{"lookup"}}, false)()
	defer r.beginRun("run-empty", Assignment{AgreementID: "0xb"}, false)()
	cases := []struct {
		c    embassyports.CallerContext
		tool string
		ok   bool
	}{
		{embassyports.CallerContext{RunID: "run-a"}, "lookup", true},
		{embassyports.CallerContext{RunID: "run-a"}, "other", false},
		{embassyports.CallerContext{RunID: "run-a", AgreementID: "0xother"}, "lookup", false},
		{embassyports.CallerContext{RunID: "run-empty"}, "lookup", false},
		{embassyports.CallerContext{RunID: "ghost"}, "lookup", false},
		{embassyports.CallerContext{}, "lookup", false},
		{embassyports.CallerContext{JobID: "job-1"}, "lookup", false},
	}
	for _, tc := range cases {
		d, err := v.IsToolInScope(ctx, tc.c, tc.tool)
		if err != nil || d.InScope != tc.ok || (!d.InScope && d.Reason == "") {
			t.Errorf("%+v %s: %+v %v", tc.c, tc.tool, d, err)
		}
	}
}
