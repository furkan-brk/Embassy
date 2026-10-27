package stdiorunner

// integration_test.go exercises the real thing: a real container running a
// real published MCP server over a real hijacked attach stream. It is gated
// exactly like shared/pkg/cachex's Redis tests — set the env var or it skips
// cleanly, so `go test ./...` stays green on a machine with no daemon.
//
//	DOCKER_INTEGRATION=1 go test ./embassy/stdiorunner/ -run Integration -v
//
// Server used: @modelcontextprotocol/server-everything, the MCP project's own
// reference server, which exists for exactly this purpose (it exposes trivial
// tools like "echo" and "add" and needs no credentials or network access of
// its own). First run downloads it through npx, hence the long timeout.

import (
	"context"
	"os"
	"testing"
	"time"
)

const everythingServer = "@modelcontextprotocol/server-everything"

func dockerManager(t *testing.T) *Manager {
	t.Helper()
	if os.Getenv("DOCKER_INTEGRATION") != "1" {
		t.Skip("set DOCKER_INTEGRATION=1 to run real Docker integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	m, err := NewManager(ctx, os.Getenv("DOCKER_HOST"))
	if err != nil {
		t.Skipf("Docker daemon unreachable: %v", err)
	}
	t.Cleanup(m.Shutdown)
	return m
}

func TestIntegration_RealSandboxListsAndCallsTools(t *testing.T) {
	m := dockerManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()

	spec := Spec{
		ToolSetID: "integration-everything",
		Command:   "npx",
		Args:      []string{"-y", everythingServer},
	}
	s, err := m.Ensure(ctx, spec)
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if len(s.tools) == 0 {
		t.Fatal("tools/list returned nothing from a live server")
	}
	if s.containerID == "" {
		t.Fatal("session has no container id — nothing was actually created")
	}
	t.Logf("server %q exposed %d tools in container %s", s.serverName, len(s.tools), short(s.containerID))

	// The container must really exist right now.
	ids, err := m.docker.ListByLabel(ctx, LabelToolSet)
	if err != nil {
		t.Fatalf("list containers: %v", err)
	}
	if !contains(ids, s.containerID) {
		t.Fatalf("labelled container %s not found in %v", short(s.containerID), ids)
	}

	// Second Ensure must reuse the session, not create a second container.
	s2, err := m.Ensure(ctx, spec)
	if err != nil {
		t.Fatalf("second Ensure: %v", err)
	}
	if s2.containerID != s.containerID {
		t.Fatalf("Ensure was not idempotent: %s vs %s", short(s.containerID), short(s2.containerID))
	}

	// Call a tool. "echo" is part of the everything server's surface.
	if hasTool(s, "echo") {
		res, err := m.CallTool(ctx, spec.ToolSetID, "echo", map[string]any{"message": "hello sandbox"})
		if err != nil {
			t.Fatalf("tools/call echo: %v", err)
		}
		if len(res.Content) == 0 {
			t.Fatal("echo returned no content")
		}
		t.Logf("echo → %q", res.Content[0].Text)
	} else {
		t.Logf("server exposes no 'echo' tool; skipped the call assertion")
	}

	// ...and it must be gone after Drop.
	if !m.Drop(spec.ToolSetID) {
		t.Fatal("Drop reported no session")
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		ids, err = m.docker.ListByLabel(ctx, LabelToolSet)
		if err == nil && !contains(ids, s.containerID) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("container %s still present 30s after Drop", short(s.containerID))
		}
		time.Sleep(time.Second)
	}
}

// A disallowed command must fail without any container coming into existence,
// against a real daemon too — not just against the fake.
func TestIntegration_DisallowedCommandCreatesNothing(t *testing.T) {
	m := dockerManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	before, _ := m.docker.ListByLabel(ctx, LabelToolSet)
	if _, err := m.Ensure(ctx, Spec{ToolSetID: "evil", Command: "bash", Args: []string{"-c", "id"}}); err == nil {
		t.Fatal("bash was executed against a real daemon")
	}
	after, _ := m.docker.ListByLabel(ctx, LabelToolSet)
	if len(after) != len(before) {
		t.Fatalf("container count changed (%d → %d) for a rejected command", len(before), len(after))
	}
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func hasTool(s *session, name string) bool {
	for _, t := range s.tools {
		if t.Name == name {
			return true
		}
	}
	return false
}
