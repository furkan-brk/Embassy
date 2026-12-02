package main

import (
	"context"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/canon"
)

func TestFeasibility_ListsMissingTools(t *testing.T) {
	ctx := context.Background()
	cat, err := toolgate.OpenCatalog(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	obj := map[string]any{"type": "object", "properties": map[string]any{"sku": map[string]any{"type": "string"}}}
	_, _ = cat.Sync(ctx, &openapi.Doc{Tools: []openapi.Tool{
		{Name: "get_stock", HTTPMethod: "GET", PathTemplate: "/stock", InputSchema: obj},
		{Name: "get_orders", HTTPMethod: "GET", PathTemplate: "/orders", InputSchema: obj},
		{Name: "list_consignees", HTTPMethod: "GET", PathTemplate: "/consignees",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"consignee_id": map[string]any{"type": "string"}}}},
	}}, "op")
	off := false
	if _, err := cat.Update(ctx, "get_orders", "op", nil, &off); err != nil {
		t.Fatal(err)
	}

	if w := toolFeasibility(cat, nil); len(w) != 0 {
		t.Fatalf("no list, one agent tool enabled: %v", w)
	}
	if w := toolFeasibility(cat, []string{"get_stock"}); len(w) != 0 {
		t.Fatalf("enabled tool: %v", w)
	}
	w := toolFeasibility(cat, []string{"get_stock", "get_orders", "list_consignees", "nope"})
	joined := strings.Join(w, "\n")
	for _, want := range []string{"get_orders: not enabled", "list_consignees: Confidential", "nope: not in"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %v", want, w)
		}
	}
	if len(w) != 3 {
		t.Fatalf("warnings = %v", w)
	}

	terms := canon.Terms{Conditions: map[string]any{"requiredTools": []any{"get_stock", " ", 7}}}
	if got := requiredTools(terms); len(got) != 1 || got[0] != "get_stock" {
		t.Fatalf("requiredTools = %v", got)
	}
}
