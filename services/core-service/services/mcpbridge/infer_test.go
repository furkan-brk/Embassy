package mcpbridge

import (
	"context"
	"strings"
	"testing"
)

func TestParseInferredTools(t *testing.T) {
	raw := "```json\n[{\"name\":\"get_user\",\"description\":\"d\",\"http_method\":\"get\",\"path_template\":\"/users/{id}\",\"input_schema\":{\"type\":\"object\",\"properties\":{\"id\":{\"type\":\"integer\",\"x-location\":\"path\"}}}}]\n```"
	tools, err := parseInferredTools(raw)
	if err != nil {
		t.Fatalf("parseInferredTools: %v", err)
	}
	if len(tools) != 1 || tools[0].HTTPMethod != "GET" || tools[0].Name != "get_user" {
		t.Errorf("tools = %+v", tools)
	}

	if _, err := parseInferredTools(`[{"name":"x","http_method":"TRACE","path_template":"/a"}]`); err == nil {
		t.Error("bad method must fail")
	}
	if _, err := parseInferredTools("not json"); err == nil {
		t.Error("garbage must fail")
	}
	if _, err := parseInferredTools("[]"); err == nil {
		t.Error("empty array must fail")
	}
}

type fakeInfer struct{ out string }

func (f fakeInfer) Complete(ctx context.Context, system, user string) (string, error) {
	return f.out, nil
}

func TestInferToolSetPendingApproval(t *testing.T) {
	svc, db := newTestService(t)
	_ = db
	ai := fakeInfer{out: `[{"name":"list_things","description":"d","http_method":"GET","path_template":"/things","input_schema":{"type":"object","properties":{}}}]`}

	ts, defs, err := svc.InferToolSet(context.Background(), "0xowner", InferRequest{
		Name: "Sample", BaseURL: "http://127.0.0.1:9",
		Samples: []EndpointSample{{Method: "GET", Path: "/things"}},
	}, ai)
	if err != nil {
		t.Fatalf("InferToolSet: %v", err)
	}
	if len(defs) != 1 || defs[0].Status != "pending" {
		t.Fatalf("inferred tools must be pending: %+v", defs)
	}

	// Pending tools are invisible to MCP tools/list and uncallable.
	session := &toolsetSession{ts: ts, defs: defs, exec: NewExecutor(svc, LocalSpendGate{}), wallet: "0xowner"}
	tools, _ := session.ListTools(context.Background())
	if len(tools) != 0 {
		t.Errorf("pending tool leaked into tools/list: %+v", tools)
	}
	res, err := session.CallTool(context.Background(), "list_things", map[string]any{})
	if err != nil || !res.IsError {
		t.Errorf("pending tool should be uncallable: res=%+v err=%v", res, err)
	}

	// Approve → active.
	def, err := svc.ApproveTool("0xowner", ts.Slug, defs[0].ID, false)
	if err != nil || def.Status != "active" {
		t.Fatalf("approve: def=%+v err=%v", def, err)
	}

	// Inference happy-path guard: malformed LLM output fails cleanly.
	if _, _, err := svc.InferToolSet(context.Background(), "0xowner", InferRequest{
		Name: "Bad", BaseURL: "http://127.0.0.1:9",
		Samples: []EndpointSample{{Method: "GET", Path: "/x"}},
	}, fakeInfer{out: "sorry, I cannot"}); err == nil || !strings.Contains(err.Error(), "unparseable") {
		t.Errorf("malformed inference output: %v", err)
	}
}
