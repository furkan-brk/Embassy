package embassy

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/llm"
)

// ADR-K15 guard: an agreement run with an allow-list that never calls a tool
// fails (the model answered from nothing); one that called a tool, and a
// platform run with no agreement, are unaffected.
func TestRunner_AgreementRunWithoutToolCallFails(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, p *fakeProvider, a Assignment) Report {
		t.Helper()
		r := NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false)
		rep, err := r.RunAssignment(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
	agreement := Assignment{ID: 1, AgreementID: "0xagr", AllowList: []string{"lookup"}, Prompt: "p", DryRunUID: "dry"}

	rep := run(t, &fakeProvider{script: []*llm.Response{endTurn("made up numbers")}}, agreement)
	if rep.Status != StatusFailed || rep.FailureReason != FailNoToolCall || rep.Summary != "" {
		t.Fatalf("no tool call: %+v", rep)
	}

	rep = run(t, &fakeProvider{script: []*llm.Response{toolUse("t1", "lookup", `{}`), endTurn("from the tool")}}, agreement)
	if rep.Status != StatusSuccess || len(rep.ToolCalls) != 1 {
		t.Fatalf("with a tool call: %+v", rep)
	}

	platform := Assignment{ID: 2, Prompt: "p"}
	rep = run(t, &fakeProvider{script: []*llm.Response{endTurn("plain answer")}}, platform)
	if rep.Status != StatusSuccess {
		t.Fatalf("platform run: %+v", rep)
	}
}
