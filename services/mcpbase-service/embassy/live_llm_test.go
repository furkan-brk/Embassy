package embassy

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

// stockTool is a one-tool WMS stand-in with fixed data.
type stockTool struct{ calls []string }

func (s *stockTool) ServerName() string { return "wms-live" }
func (s *stockTool) ListTools(context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{{Name: "get_stock", Description: "Returns the available quantity of one SKU.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"}},"required":["sku"]}`)}}, nil
}
func (s *stockTool) CallTool(_ context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	s.calls = append(s.calls, name)
	return mcp.TextResult(`{"sku":"SKU-101","available":19,"status":"in_stock"}`, false), nil
}

// F-EXE-01 live: the real local model (Ollama, OpenAI-compatible) runs one
// assignment through the Runner — tool call, schema check, egress — with
// the production turn limits. Set EMBASSY_LIVE_LLM_URL (e.g.
// http://ollama:11434/v1) and EMBASSY_LIVE_LLM_MODEL.
func TestLive_LocalModelToolCall(t *testing.T) {
	base, model := os.Getenv("EMBASSY_LIVE_LLM_URL"), os.Getenv("EMBASSY_LIVE_LLM_MODEL")
	if base == "" || model == "" {
		t.Skip("EMBASSY_LIVE_LLM_URL / EMBASSY_LIVE_LLM_MODEL not set")
	}
	old := turnTimeout
	turnTimeout = 5 * time.Minute // CPU inference
	defer func() { turnTimeout = old }()
	p, err := llm.NewOpenAICompat(base, model, "")
	if err != nil {
		t.Fatal(err)
	}
	tools := &stockTool{}
	r := NewRunner(p, tools, newTestStore(t), 3, false)
	schema := json.RawMessage(`{"type":"object","required":["sku","available"],"properties":{"sku":{"type":"string"},"available":{"type":"integer"}}}`)
	start := time.Now()
	rep, err := r.RunAssignment(context.Background(), Assignment{ID: 1, Prompt: "You report stock levels. Use the get_stock tool for SKU-101. " +
		"First call the tool. Only then give the final answer: one JSON object {\"sku\":\"SKU-101\",\"available\":<number>}, no other text.", OutputSchema: schema, Format: "json"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("model=%s took=%s status=%s state=%s tool_calls=%d failure=%q violations=%v summary=%s",
		model, time.Since(start).Round(time.Second), rep.Status, rep.State, len(rep.ToolCalls), rep.FailureReason, rep.Violations, rep.Summary)
	if len(tools.calls) == 0 {
		t.Fatal("the model never called the tool")
	}
	if rep.Status != StatusSuccess || rep.ContentHash == "" {
		t.Fatalf("run did not produce a valid report: %+v", rep)
	}
	var result struct {
		SKU       string `json:"sku"`
		Available int    `json:"available"`
	}
	if err := json.Unmarshal([]byte(rep.Summary), &result); err != nil || result.SKU != "SKU-101" || result.Available != 19 {
		t.Fatalf("report did not match the stock tool result: %+v, %v", result, err)
	}
}
