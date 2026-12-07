package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/mcp"
)

func newAdminTestHTTPServer(t *testing.T, admin *AdminHandler, token string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if token != "" {
			got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ConstantTimeTokenEqual(got, token) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		resp := mcp.HandleRaw(r.Context(), body, admin)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestEmbassyCtl_ProdModeHidesAndBlocksApproveReport verifies K-14 and Risk §6:
// in production mode, approve_report is omitted from tools/list AND rejected
// if called directly via tools/call.
func TestEmbassyCtl_ProdModeHidesAndBlocksApproveReport(t *testing.T) {
	store := newTestStore(t)
	seeded := seedReport(t, store, Report{State: StateReportPendingApproval, Status: StatusSuccess})

	admin := NewAdminHandler(store, nil, "ollama", "llama3.1:8b")
	admin.SetProductionMode(true)
	admin.EnableMaintenanceTools(true)

	var recordedEvents []string
	admin.SetAuditRecorder(func(_ context.Context, eventType string, _ map[string]string) {
		recordedEvents = append(recordedEvents, eventType)
	})

	tools, err := admin.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range tools {
		if tool.Name == ToolApproveReport {
			t.Fatalf("ToolApproveReport (%q) must NOT be listed in production mode (K-14)", tool.Name)
		}
	}

	res, err := admin.CallTool(context.Background(), ToolApproveReport, map[string]any{
		"report_id":   seeded.UID,
		"approved_by": "0x2222222222222222222222222222222222222222",
	})
	if err != nil {
		t.Fatalf("CallTool(approve_report): %v", err)
	}
	if !res.IsError || !strings.Contains(res.Content[0].Text, "ADMIN_CANNOT_APPROVE") {
		t.Fatalf("expected ADMIN_CANNOT_APPROVE error in prod mode, got %+v", res)
	}
	if len(recordedEvents) != 1 || recordedEvents[0] != "ACCESS_DENIED" {
		t.Fatalf("expected ACCESS_DENIED audit event on prod approve attempt, got %v", recordedEvents)
	}

	// Verify report remained pending_approval.
	after, ok, err := store.LoadReport(seeded.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport: ok=%v err=%v", ok, err)
	}
	if after.State != StateReportPendingApproval {
		t.Fatalf("report state mutated to %q despite prod block", after.State)
	}
}

// TestEmbassyCtl_EndToEnd exercises every required embassyctl
// subcommand over HTTP JSON-RPC (/admin/mcp):
//   - status
//   - reports (list, --state filter, --id / get detail)
//   - outbox retry <report_id>
//   - audit verify
//   - audit export (--format json|csv --out <file>)
//   - backup / restore (with gap report)
//   - absence/refusal of any approve subcommand
func TestEmbassyCtl_EndToEnd(t *testing.T) {
	store := newTestStore(t)
	if err := store.SaveAssignments([]Assignment{
		{ID: 1, AgentID: 10, AgentTitle: "StockWatcher", Enabled: true},
	}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	pendingRep := seedReport(t, store, Report{
		UID:          "rep-pending-01",
		AssignmentID: 1,
		AgentID:      10,
		Status:       StatusSuccess,
		State:        StateReportPendingApproval,
		Summary:      "Pending stock report",
		StartedAt:    time.Now().UTC().Add(-2 * time.Minute),
		FinishedAt:   time.Now().UTC().Add(-1 * time.Minute),
	})
	deadRep := seedReport(t, store, Report{
		UID:          "rep-dead-02",
		AssignmentID: 1,
		AgentID:      10,
		Status:       StatusSuccess,
		State:        StateReportDead,
		Attempts:     12,
		LastError:    "peer timeout",
		Summary:      "Dead outbox report",
		StartedAt:    time.Now().UTC().Add(-5 * time.Minute),
		FinishedAt:   time.Now().UTC().Add(-4 * time.Minute),
	})

	admin := NewAdminHandler(store, nil, "ollama", "llama3.1:8b")
	admin.SetProductionMode(true)
	admin.EnableMaintenanceTools(true)

	var auditTrail []string
	admin.SetAuditRecorder(func(_ context.Context, eventType string, _ map[string]string) {
		auditTrail = append(auditTrail, eventType)
	})
	// The node wires these to the hash-chained log (cmd/mcpbase/node_audit.go,
	// tested end to end there); here they check the CLI plumbing.
	admin.SetAuditHandlers(
		func(_ context.Context, args map[string]any) (any, error) {
			return map[string]any{"verified": true, "from": args["from"], "to": args["to"]}, nil
		},
		func(_ context.Context, args map[string]any) (any, error) {
			return map[string]any{"format": args["format"], "bundle": map[string]any{"signature": "sig"}}, nil
		},
	)

	const token = "super-secret-admin-token"
	srv := newAdminTestHTTPServer(t, admin, token)

	cfg := CtlConfig{
		AdminURL:   srv.URL, // normalizeAdminURL appends /admin/mcp automatically
		AdminToken: token,
		HTTPClient: srv.Client(),
	}

	runCtl := func(args ...string) (int, string, string) {
		var outBuf, errBuf bytes.Buffer
		code := RunCLI(context.Background(), args, cfg, &outBuf, &errBuf)
		return code, strings.TrimSpace(outBuf.String()), strings.TrimSpace(errBuf.String())
	}

	// 1. Step 1: embassyctl status
	code, out, errOut := runCtl("status")
	if code != 0 {
		t.Fatalf("status exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Assignments    : 1") || !strings.Contains(out, "pending_approval=1") || !strings.Contains(out, "dead=1") {
		t.Fatalf("unexpected status output:\n%s", out)
	}

	// 2. Step 1: embassyctl reports (all, filtered, and single report)
	code, out, errOut = runCtl("reports", "--state", "pending_approval")
	if code != 0 {
		t.Fatalf("reports --state exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, pendingRep.UID) || strings.Contains(out, deadRep.UID) {
		t.Fatalf("reports --state pending_approval output wrong:\n%s", out)
	}

	code, out, errOut = runCtl("reports", "get", pendingRep.UID)
	if code != 0 {
		t.Fatalf("reports get exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Pending stock report") {
		t.Fatalf("reports get output missing summary:\n%s", out)
	}

	// 3. No approve command allowed in embassyctl (K-14)
	code, _, errOut = runCtl("approve", pendingRep.UID)
	if code == 0 || !strings.Contains(errOut, "ADMIN_CANNOT_APPROVE") {
		t.Fatalf("expected embassyctl approve to fail with ADMIN_CANNOT_APPROVE, code=%d stderr=%s", code, errOut)
	}
	code, _, errOut = runCtl("reports", "approve", pendingRep.UID)
	if code == 0 || !strings.Contains(errOut, "ADMIN_CANNOT_APPROVE") {
		t.Fatalf("expected embassyctl reports approve to fail with ADMIN_CANNOT_APPROVE, code=%d stderr=%s", code, errOut)
	}

	// 4. Step 2: embassyctl outbox retry <report_id>
	code, out, errOut = runCtl("outbox", "retry", deadRep.UID)
	if code != 0 {
		t.Fatalf("outbox retry exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, `"result":"requeued"`) {
		t.Fatalf("unexpected outbox retry output: %s", out)
	}
	requeued, ok, err := store.LoadReport(deadRep.UID)
	if err != nil || !ok || requeued.State != StateReportApproved || requeued.Attempts != 0 {
		t.Fatalf("dead report not requeued properly: %+v", requeued)
	}

	// 5. Step 2: embassyctl audit verify & audit export
	code, out, errOut = runCtl("audit", "verify", "--from", "1", "--to", "50")
	if code != 0 {
		t.Fatalf("audit verify exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, `"verified":true`) {
		t.Fatalf("unexpected audit verify output: %s", out)
	}

	exportFile := filepath.Join(t.TempDir(), "audit-export.json")
	code, out, errOut = runCtl("audit", "export", "--format", "json", "--out", exportFile)
	if code != 0 {
		t.Fatalf("audit export exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, `"format":"json"`) {
		t.Fatalf("unexpected audit export output: %s", out)
	}
	if rawExport, err := os.ReadFile(exportFile); err != nil || !strings.Contains(string(rawExport), `"signature"`) {
		t.Fatalf("expected audit export file written at %s, err=%v", exportFile, err)
	}

	// 6. Step 2: embassyctl backup & restore (with gap detection)
	backupFile := filepath.Join(t.TempDir(), "node-backup.json")
	code, out, errOut = runCtl("backup", "--dest", backupFile)
	if code != 0 {
		t.Fatalf("backup exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, `"reports":2`) {
		t.Fatalf("unexpected backup output: %s", out)
	}

	// Simulate data loss by pointing a new empty store at the admin handler,
	// then running `embassyctl restore <backupFile>`.
	freshStore := newTestStore(t)
	admin.store = freshStore

	code, out, errOut = runCtl("restore", backupFile)
	if code != 0 {
		t.Fatalf("restore exited %d: stderr=%s", code, errOut)
	}
	if !strings.Contains(out, `"restored_reports":2`) || !strings.Contains(out, `"gap_detected":true`) {
		t.Fatalf("unexpected restore output: %s", out)
	}
	restoredReports, err := freshStore.ListReports(nil)
	if err != nil || len(restoredReports) != 2 {
		t.Fatalf("expected 2 reports in freshStore after restore, got %d (err=%v)", len(restoredReports), err)
	}

	if len(auditTrail) < 3 || auditTrail[0] != AuditOutboxRetried || auditTrail[1] != "INTEGRITY_VERIFIED" || auditTrail[2] != "EXPORT_CREATED" {
		t.Fatalf("expected retry, integrity and export audit events in order, got %v", auditTrail)
	}
}

// Without a hash-chained log the admin tools refuse instead of claiming a
// valid trail (F-GW-09).
func TestAdminAuditToolsWithoutLogRefuse(t *testing.T) {
	admin := NewAdminHandler(nil, nil, "ollama", "m")
	admin.EnableMaintenanceTools(true)
	for _, tool := range []string{ToolAuditVerify, ToolAuditExport} {
		res, err := admin.CallTool(context.Background(), tool, map[string]any{})
		if err != nil || res == nil || !res.IsError {
			t.Fatalf("%s without a log: %+v %v", tool, res, err)
		}
	}
}
