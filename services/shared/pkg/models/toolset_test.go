package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestToolSetJSONOmitsEmptyNativeMCPFields(t *testing.T) {
	b, err := json.Marshal(&ToolSet{Slug: "petstore", Kind: "openapi"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(b)
	if strings.Contains(got, "mcp_url") {
		t.Errorf("empty McpURL should be omitted, got %s", got)
	}
	if strings.Contains(got, "enabled_tools") {
		t.Errorf("empty EnabledTools should be omitted, got %s", got)
	}
	if !strings.Contains(got, `"kind":"openapi"`) {
		t.Errorf("kind should always be serialised, got %s", got)
	}
}

func TestToolSetEnabledToolsRoundTrip(t *testing.T) {
	in := &ToolSet{
		Slug:         "miro",
		Kind:         "native_mcp",
		McpURL:       "https://mcp.miro.com/rpc",
		EnabledTools: json.RawMessage(`["board_create","sticky_note_create"]`),
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var out ToolSet
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.Kind != "native_mcp" || out.McpURL != in.McpURL {
		t.Fatalf("kind/mcp_url lost in round trip: %+v", out)
	}

	var names []string
	if err := json.Unmarshal(out.EnabledTools, &names); err != nil {
		t.Fatalf("enabled_tools is not a JSON string array: %v", err)
	}
	if len(names) != 2 || names[0] != "board_create" || names[1] != "sticky_note_create" {
		t.Fatalf("unexpected enabled tools: %v", names)
	}
}
