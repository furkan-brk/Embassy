package mcpbridge

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
)

// fakeStdioRunner stands in for cmd/stdiorunner so the mcpbridge half can be
// tested without a Docker daemon. It records what it was asked to run, which
// is how these tests assert that the decrypted args/env actually reach the
// runner — and only the runner.
type fakeStdioRunner struct {
	tools       []StdioToolPreview
	serverName  string
	lastCommand string
	lastArgs    []string
	lastEnv     map[string]string
	lastToolSet string
	lastTool    string
	dropped     []string
	callResult  *mcp.CallResult
	ensureErr   error
}

func (f *fakeStdioRunner) EnsureSession(_ context.Context, toolSetID, command string, args []string, env map[string]string) (*StdioSessionResult, error) {
	if f.ensureErr != nil {
		return nil, f.ensureErr
	}
	f.lastToolSet, f.lastCommand, f.lastArgs, f.lastEnv = toolSetID, command, args, env
	return &StdioSessionResult{ToolSetID: toolSetID, ServerName: f.serverName, Tools: f.tools}, nil
}

func (f *fakeStdioRunner) CallTool(ctx context.Context, toolSetID, command string, args []string, env map[string]string, toolName string, _ map[string]any) (*mcp.CallResult, error) {
	if _, err := f.EnsureSession(ctx, toolSetID, command, args, env); err != nil {
		return nil, err
	}
	f.lastTool = toolName
	if f.callResult != nil {
		return f.callResult, nil
	}
	return mcp.TextResult("ok from "+toolName, false), nil
}

func (f *fakeStdioRunner) DropSession(_ context.Context, toolSetID string) error {
	f.dropped = append(f.dropped, toolSetID)
	return nil
}

func newStdioTestService(t *testing.T) (*Service, *fakeStdioRunner) {
	t.Helper()
	svc, _ := newTestService(t)
	runner := &fakeStdioRunner{
		serverName: "clickup",
		tools: []StdioToolPreview{
			{Name: "create_task", Description: "make one", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{Name: "list_tasks", InputSchema: nil},
		},
	}
	svc.SetStdioRunner(runner)
	return svc, runner
}

// The canonical `.mcp.json` entry from the feature request.
func clickupImport(svc *Service) (*models.ToolSet, error) {
	seedStdioPackage(nil, "npx", "mcp-remote", "0.1.0", true, `https://\S+`)
	return svc.ImportFromStdio(context.Background(), "0xowner", "ClickUp", "",
		"npx", []string{"-y", "mcp-remote@0.1.0", "https://mcp.clickup.com/mcp"},
		map[string]string{"CLICKUP_TOKEN": "pk_secret"}, nil)
}

func TestImportFromStdio_PersistsKindCommandAndEncryptedPayload(t *testing.T) {
	svc, runner := newStdioTestService(t)

	ts, err := clickupImport(svc)
	if err != nil {
		t.Fatalf("ImportFromStdio: %v", err)
	}
	if ts.Kind != KindStdioMCP {
		t.Fatalf("Kind = %q, want %q", ts.Kind, KindStdioMCP)
	}
	if ts.Command != "npx" {
		t.Fatalf("Command = %q", ts.Command)
	}
	if ts.Description != "clickup" {
		t.Fatalf("Description should default to the server name, got %q", ts.Description)
	}

	// The payload must be ciphertext, and must not carry the token in clear.
	if strings.Contains(ts.StdioPayloadEnc, "pk_secret") || strings.Contains(ts.StdioPayloadEnc, "mcp-remote") {
		t.Fatal("StdioPayloadEnc is not encrypted — plaintext args/env are visible")
	}
	plain, err := pkgcrypto.Decrypt(ts.StdioPayloadEnc, "unit-test-master-key")
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	var got StdioPayload
	if err := json.Unmarshal([]byte(plain), &got); err != nil {
		t.Fatalf("payload not JSON: %v", err)
	}
	if len(got.Args) != 3 || got.Args[2] != "https://mcp.clickup.com/mcp" {
		t.Fatalf("args round-trip = %v", got.Args)
	}
	if got.Env["CLICKUP_TOKEN"] != "pk_secret" {
		t.Fatalf("env round-trip = %v", got.Env)
	}

	// Tools came from the runner's tools/list, verbatim.
	_, defs, err := svc.GetBySlug(ts.Slug)
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	if len(defs) != 2 {
		t.Fatalf("tools = %d, want 2", len(defs))
	}
	if defs[0].InputSchema != `{"type":"object"}` {
		t.Fatalf("schema not stored verbatim: %s", defs[0].InputSchema)
	}
	if defs[1].InputSchema != emptyInputSchema {
		t.Fatalf("a nil schema should become the empty object schema, got %s", defs[1].InputSchema)
	}

	// The temporary validation sandbox must be dropped, not left running.
	if len(runner.dropped) != 1 || !strings.HasPrefix(runner.dropped[0], "import:") {
		t.Fatalf("validation sandbox not dropped: %v", runner.dropped)
	}
}

// Serialising the toolset must never expose the encrypted blob or the command
// payload — this is the same invariant CredentialEnc has.
func TestStdioToolSet_JSONHidesThePayload(t *testing.T) {
	svc, _ := newStdioTestService(t)
	ts, err := clickupImport(svc)
	if err != nil {
		t.Fatalf("ImportFromStdio: %v", err)
	}
	b, err := json.Marshal(ts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, forbidden := range []string{"stdio_payload_enc", "StdioPayloadEnc", ts.StdioPayloadEnc, "pk_secret"} {
		if strings.Contains(string(b), forbidden) {
			t.Fatalf("toolset JSON leaks %q: %s", forbidden, b)
		}
	}
	if !strings.Contains(string(b), `"command":"npx"`) {
		t.Fatalf("command should still be visible (it is not a secret): %s", b)
	}
}

func TestExecutorCallStdio_DecryptsAndReachesTheRunner(t *testing.T) {
	svc, runner := newStdioTestService(t)
	ts, err := clickupImport(svc)
	if err != nil {
		t.Fatalf("ImportFromStdio: %v", err)
	}
	_, defs, _ := svc.GetBySlug(ts.Slug)

	exec := NewExecutor(svc, nil)
	body, status, err := exec.callStdioMCP(context.Background(), ts, &defs[0], map[string]any{"title": "x"})
	if err != nil {
		t.Fatalf("callStdioMCP: %v", err)
	}
	if status != 200 || string(body) != "ok from create_task" {
		t.Fatalf("status=%d body=%q", status, body)
	}
	if runner.lastCommand != "npx" || len(runner.lastArgs) != 3 {
		t.Fatalf("runner got command=%q args=%v", runner.lastCommand, runner.lastArgs)
	}
	if runner.lastEnv["CLICKUP_TOKEN"] != "pk_secret" {
		t.Fatal("decrypted env did not reach the runner")
	}
	if runner.lastToolSet != stdioSessionKey(ts) {
		t.Fatalf("session key = %q, want the toolset id %q", runner.lastToolSet, stdioSessionKey(ts))
	}
}

// A tool-level MCP error is the server's answer: it becomes HTTP 400 so the
// call is charged like any other served call, exactly as native_mcp does.
func TestExecutorCallStdio_ToolErrorIsChargeable400(t *testing.T) {
	svc, runner := newStdioTestService(t)
	runner.callResult = mcp.TextResult("task not found", true)
	ts, _ := clickupImport(svc)
	_, defs, _ := svc.GetBySlug(ts.Slug)

	_, status, err := NewExecutor(svc, nil).callStdioMCP(context.Background(), ts, &defs[0], nil)
	if err != nil {
		t.Fatalf("a tool-level error must not be a Go error: %v", err)
	}
	if status != 400 {
		t.Fatalf("status = %d, want 400", status)
	}
}

// Without a runner configured, stdio toolsets must fail loudly rather than
// look like they worked.
func TestStdio_NoRunnerConfiguredFailsClearly(t *testing.T) {
	svc, _ := newTestService(t)
	if svc.StdioRunnerConfigured() {
		t.Fatal("a fresh service should have no stdio runner")
	}
	if _, err := clickupImport(svc); err == nil {
		t.Fatal("import succeeded with no runner")
	}
	ts := &models.ToolSet{Kind: KindStdioMCP, Command: "npx"}
	if _, _, err := NewExecutor(svc, nil).callStdioMCP(context.Background(), ts, &models.ToolDef{Name: "x"}, nil); err == nil {
		t.Fatal("call succeeded with no runner")
	}
}

func TestDeleteToolSet_TearsDownTheSandbox(t *testing.T) {
	svc, runner := newStdioTestService(t)
	ts, err := clickupImport(svc)
	if err != nil {
		t.Fatalf("ImportFromStdio: %v", err)
	}
	runner.dropped = nil

	if err := svc.DeleteToolSet("0xowner", ts.Slug, false); err != nil {
		t.Fatalf("DeleteToolSet: %v", err)
	}
	if len(runner.dropped) != 1 || runner.dropped[0] != stdioSessionKey(ts) {
		t.Fatalf("dropped = %v, want the toolset's own session key %q", runner.dropped, stdioSessionKey(ts))
	}
}
