package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/agenttale/mcpbase-service/pathfinder"
	"github.com/agenttale/shared/pkg/netguard"
)

func TestPathfinderEnv_NewNameWinsLegacyFallsBack(t *testing.T) {
	t.Setenv("PATHFINDER_SCAN_PORTS", "8080")
	t.Setenv("DISCOVER_SCAN_PORTS", "9090")
	if got := pathfinderEnv("SCAN_PORTS"); got != "8080" {
		t.Fatalf("PATHFINDER_ set: got %q, want 8080", got)
	}

	t.Setenv("PATHFINDER_PROJECT_DIR", "")
	t.Setenv("DISCOVER_PROJECT_DIR", "/legacy")
	if got := pathfinderEnv("PROJECT_DIR"); got != "/legacy" {
		t.Fatalf("only DISCOVER_ set: got %q, want /legacy", got)
	}
}

func TestBuildPathfinderEngine_LegacyEnvStillEnables(t *testing.T) {
	t.Setenv("DISCOVER_PROJECT_DIR", t.TempDir())
	eng, err := buildPathfinderEngine()
	if err != nil {
		t.Fatal(err)
	}
	if !eng.Enabled() {
		t.Fatal("an embassy configured only with DISCOVER_PROJECT_DIR must still enable Pathfinder")
	}
}

func TestAsCIDR(t *testing.T) {
	for in, want := range map[string]string{
		"10.0.0.5":    "10.0.0.5/32",
		"fd00::1":     "fd00::1/128",
		"10.0.0.0/24": "10.0.0.0/24",
		"garbage":     "garbage",
	} {
		if got := asCIDR(in); got != want {
			t.Errorf("asCIDR(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestPathfinderTool_AdvertisedAndLegacyAlias: tools/list advertises only the
// new name, and CallTool answers both the new name and the pre-rename
// discover_services alias with the same candidate JSON.
func TestPathfinderTool_AdvertisedAndLegacyAlias(t *testing.T) {
	h := testBaseHandler()
	h.disc = pathfinder.New(pathfinder.Config{ProjectDir: t.TempDir()}, netguard.New(nil))

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var names []string
	for _, tl := range tools {
		names = append(names, tl.Name)
	}
	if !containsName(names, pathfinderToolName) {
		t.Fatalf("tools/list = %v, want %s", names, pathfinderToolName)
	}
	if containsName(names, legacyDiscoverToolName) {
		t.Fatalf("tools/list = %v, legacy name must not be advertised", names)
	}

	for _, name := range []string{pathfinderToolName, legacyDiscoverToolName} {
		res, err := h.CallTool(context.Background(), name, nil)
		if err != nil {
			t.Fatalf("CallTool(%s): %v", name, err)
		}
		if res.IsError {
			t.Fatalf("CallTool(%s) isError: %s", name, res.Content[0].Text)
		}
		var cands []json.RawMessage
		if err := json.Unmarshal([]byte(res.Content[0].Text), &cands); err != nil {
			t.Fatalf("CallTool(%s) result is not a candidate list: %v", name, err)
		}
	}
}

func TestPathfinderTool_HiddenWhenDisabled(t *testing.T) {
	h := testBaseHandler()
	h.disc = pathfinder.New(pathfinder.Config{}, netguard.New(nil))
	tools, _ := h.ListTools(context.Background())
	for _, tl := range tools {
		if tl.Name == pathfinderToolName || tl.Name == legacyDiscoverToolName {
			t.Fatalf("discovery tool %q listed with no source enabled", tl.Name)
		}
	}
}

func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
