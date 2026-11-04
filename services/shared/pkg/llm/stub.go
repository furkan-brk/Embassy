package llm

import (
	"context"
	"encoding/json"
	"strings"
)

// StubProvider is a deterministic, zero-network Provider used when
// LLM_MODE=stub or EMBASSY_LLM_MODE=stub (EMBASSY_NIHAI_PLAN.md §12.2 & R17).
// On the first tool-enabled turn (when no tool_result is in history yet), if
// tools are offered it invokes the first non-discovery tool (or the first tool)
// with `{}`; once a tool_result is present in the transcript, it returns a
// deterministic JSON summary.
type StubProvider struct {
	model string
}

// NewStub constructs a deterministic StubProvider.
func NewStub(model string) *StubProvider {
	model = strings.TrimSpace(model)
	if model == "" {
		model = "stub-local"
	}
	return &StubProvider{model: model}
}

func (s *StubProvider) Name() string  { return "stub" }
func (s *StubProvider) Model() string { return s.model }

func (s *StubProvider) Complete(_ context.Context, _, prompt string) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return `{"status":"ok","mode":"stub"}`, nil
	}
	return `{"status":"ok","mode":"stub"}`, nil
}

func (s *StubProvider) CompleteWithTools(_ context.Context, _ string, msgs []Message, tools []Tool) (*Response, error) {
	hasToolResult := false
	var lastResult string
	for _, m := range msgs {
		for _, b := range blocksOf(m.Content) {
			if b.Type == "tool_result" {
				hasToolResult = true
				lastResult = b.Content
			}
		}
	}

	if !hasToolResult && len(tools) > 0 {
		chosen := tools[0]
		for _, t := range tools {
			if t.Name != "describe_project" && t.Name != "pathfinder_discover" && t.Name != "discover_services" {
				chosen = t
				break
			}
		}
		return &Response{
			StopReason: "tool_use",
			Content: []ContentBlock{{
				Type:  "tool_use",
				ID:    "stub_call_1",
				Name:  chosen.Name,
				Input: json.RawMessage(`{}`),
			}},
		}, nil
	}

	summary := map[string]any{
		"status":      "ok",
		"mode":        "stub",
		"model":       s.model,
		"tool_called": hasToolResult,
	}
	if lastResult != "" {
		summary["last_tool_digest_len"] = len(lastResult)
	}
	b, _ := json.Marshal(summary)
	return &Response{
		StopReason: "end_turn",
		Content:    []ContentBlock{{Type: "text", Text: string(b)}},
	}, nil
}
