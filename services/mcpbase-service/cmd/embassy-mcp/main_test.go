package main

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestCallParamsDropClientMeta(t *testing.T) {
	var p mcp.CallToolParamsRaw
	in := `{"name":"get","arguments":{"sku":"SKU-101"},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}`
	if err := json.Unmarshal([]byte(in), &p); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(callParams(&p))
	if want := `{"arguments":{"sku":"SKU-101"},"name":"get"}`; err != nil || string(got) != want {
		t.Fatalf("got %s, %v; want %s", got, err, want)
	}
	got, _ = json.Marshal(callParams(&mcp.CallToolParamsRaw{Name: "get"}))
	if want := `{"name":"get"}`; string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestOrigins(t *testing.T) {
	for _, tc := range []struct {
		raw          string
		local, panel bool
	}{
		{"https://localhost:8090", true, true},
		{"http://127.0.0.1:18443", true, true},
		{"https://node-b.agenttale.com.tr", false, true},
		{"http://node-b.agenttale.com.tr", false, false},
		{"https://node-b.agenttale.com.tr/", false, false},
		{"https://node-b.agenttale.com.tr?x=1", false, false},
		{"https://user@node-b.agenttale.com.tr", false, false},
		{"javascript:alert(1)", false, false},
		{"https://", false, false},
		{"", false, false},
	} {
		if got := local(tc.raw); got != tc.local {
			t.Errorf("local(%q) = %v", tc.raw, got)
		}
		if got := panelOrigin(tc.raw); got != tc.panel {
			t.Errorf("panelOrigin(%q) = %v", tc.raw, got)
		}
	}
}
