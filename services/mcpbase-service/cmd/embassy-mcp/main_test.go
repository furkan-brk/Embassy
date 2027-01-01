package main

import "testing"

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
