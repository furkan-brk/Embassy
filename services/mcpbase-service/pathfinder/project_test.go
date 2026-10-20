package pathfinder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanProject_FindsAndParsesSpecs(t *testing.T) {
	root := t.TempDir()
	const spec = `{
      "openapi": "3.0.0",
      "info": {"title": "Orders API", "version": "1.0"},
      "paths": {
        "/orders": {"get": {"operationId": "listOrders", "description": "List orders"}},
        "/orders/{id}": {"get": {"operationId": "getOrder", "description": "Get one order"}}
      }
    }`
	// A real spec, a spec inside a skipped dir, and a non-spec file.
	mustWrite(t, filepath.Join(root, "api", "openapi.json"), spec)
	mustWrite(t, filepath.Join(root, "node_modules", "pkg", "openapi.json"), spec)
	mustWrite(t, filepath.Join(root, "README.md"), "# not a spec")

	eng := New(Config{ProjectDir: root}, loopbackGuard())
	got := eng.scanProject()

	if len(got) != 1 {
		t.Fatalf("candidates = %d, want 1 (node_modules skipped): %+v", len(got), got)
	}
	c := got[0]
	if c.Kind != "spec_file" || c.Source != "project" {
		t.Fatalf("kind/source = %q/%q", c.Kind, c.Source)
	}
	if c.Name != "Orders API" {
		t.Fatalf("name = %q, want Orders API", c.Name)
	}
	if c.ToolCount != 2 {
		t.Fatalf("tool_count = %d, want 2", c.ToolCount)
	}
	if c.Suggested != "toolset" {
		t.Fatalf("suggested = %q, want toolset", c.Suggested)
	}
}

func TestExpandCIDRs(t *testing.T) {
	hosts := expandCIDRs([]string{"10.0.0.0/30"}, 100)
	if len(hosts) != 4 {
		t.Fatalf("len = %d, want 4 (a /30 has 4 addresses)", len(hosts))
	}

	// A single IP with no mask yields itself.
	one := expandCIDRs([]string{"192.168.1.5"}, 100)
	if len(one) != 1 || one[0] != "192.168.1.5" {
		t.Fatalf("single ip = %v", one)
	}

	// The limit caps a wide range.
	capped := expandCIDRs([]string{"10.0.0.0/8"}, 10)
	if len(capped) != 10 {
		t.Fatalf("len = %d, want 10 (capped)", len(capped))
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
