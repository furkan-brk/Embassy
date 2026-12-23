package openapi

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// F-MCP-02 / F-FND-07: the synthetic WMS spec (OAS 3.1) imports cleanly into
// tools — the same path a node takes when an operator points it at wms-sim.
func TestParseWMSSimSpec(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "dev", "embassy", "wms-sim", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.HasUnsupportedRequiredParams {
		t.Fatal("wms-sim spec lost a required parameter during import")
	}
	var names []string
	for _, tool := range doc.Tools {
		names = append(names, tool.Name)
		if tool.HTTPMethod != "GET" {
			t.Errorf("%s: method %s", tool.Name, tool.HTTPMethod)
		}
		props, _ := tool.InputSchema["properties"].(map[string]any)
		// get_low_stock is a top-N list: it takes a limit but has no pages.
		if tool.Name == "get_low_stock" {
			if props["limit"] == nil {
				t.Errorf("%s: limit parameter missing from input schema: %v", tool.Name, props)
			}
			continue
		}
		if tool.Name != "get_stock" && (props["limit"] == nil || props["offset"] == nil) {
			t.Errorf("%s: pagination parameters missing from input schema: %v", tool.Name, props)
		}
	}
	sort.Strings(names)
	want := []string{"get_low_stock", "get_stock", "list_consignees", "list_shipments"}
	if len(names) != len(want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("tools = %v, want %v", names, want)
		}
	}
}
