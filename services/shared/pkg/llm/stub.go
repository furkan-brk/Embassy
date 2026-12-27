// Provider for tests and demos that needs no model.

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

func (s *StubProvider) Complete(ctx context.Context, _, prompt string) (string, error) {
	if rf, ok := ResponseFormatFromContext(ctx); ok {
		if schema := rf.EffectiveSchema(); len(schema) > 0 {
			if b, err := stubJSONFromSchema(schema); err == nil {
				return string(b), nil
			}
		}
	}
	if strings.TrimSpace(prompt) == "" {
		return `{"status":"ok","mode":"stub"}`, nil
	}
	return `{"status":"ok","mode":"stub"}`, nil
}

func (s *StubProvider) CompleteWithTools(ctx context.Context, _ string, msgs []Message, tools []Tool) (*Response, error) {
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

	if rf, ok := ResponseFormatFromContext(ctx); ok {
		if schema := rf.EffectiveSchema(); len(schema) > 0 {
			if b, err := stubJSONFromSchema(schema); err == nil {
				return &Response{
					StopReason: "end_turn",
					Content:    []ContentBlock{{Type: "text", Text: string(b)}},
				}, nil
			}
		}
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

func stubJSONFromSchema(schemaRaw json.RawMessage) ([]byte, error) {
	var schema map[string]any
	if err := json.Unmarshal(schemaRaw, &schema); err != nil {
		return nil, err
	}
	val := stubValueForSchema(schema)
	return json.Marshal(val)
}

func stubValueForSchema(schema map[string]any) any {
	if enumVals, ok := schema["enum"].([]any); ok && len(enumVals) > 0 {
		return enumVals[0]
	}
	t, _ := schema["type"].(string)
	switch t {
	case "string":
		return "stub"
	case "integer", "number":
		return 0
	case "boolean":
		return true
	case "array":
		if items, ok := schema["items"].(map[string]any); ok {
			return []any{stubValueForSchema(items)}
		}
		return []any{}
	case "object", "":
		out := map[string]any{}
		if props, ok := schema["properties"].(map[string]any); ok {
			for k, v := range props {
				if propMap, ok := v.(map[string]any); ok {
					out[k] = stubValueForSchema(propMap)
				} else {
					out[k] = "stub"
				}
			}
		}
		return out
	default:
		return "stub"
	}
}
