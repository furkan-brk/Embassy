package gateway

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
)

func TestFGW09_GatewayAdminMCPFacadeAndEmbassyCtlIntegration(t *testing.T) {
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	if err := store.SaveReport(embassy.Report{
		UID:     "rep-gw-dead-1",
		State:   embassy.StateReportDead,
		Status:  embassy.StatusSuccess,
		Summary: "Gateway dead report",
	}); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}

	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	ports := NewMockPorts(auditRec)
	admin := embassy.NewAdminHandler(store, nil, "ollama", "llama3.1:8b")
	facade := NewAdminMCPFacade(admin, &ports, auditRec, true /* prodMode */)

	router := NewDashboardRouter(RouterConfig{
		Auth:            auth,
		Resolver:        resolver,
		Ports:           ports,
		Audit:           auditRec,
		AdminMCPHandler: facade,
	})
	srv := httptest.NewServer(router)
	defer srv.Close()

	now := time.Now().UTC()
	operatorToken, err := auth.mintJWT(testAdminWallet, string(RoleOperator), now, now, now.Add(15*time.Minute))
	if err != nil {
		t.Fatalf("mintJWT: %v", err)
	}

	// Exercise embassyctl CLI against DashboardRouter's /admin/mcp endpoint.
	ctlCfg := embassy.CtlConfig{
		AdminURL:   srv.URL + "/admin/mcp",
		AdminToken: operatorToken,
		HTTPClient: srv.Client(),
	}
	run := func(args ...string) (int, string, string) {
		var outBuf, errBuf bytes.Buffer
		code := embassy.RunCLI(context.Background(), args, ctlCfg, &outBuf, &errBuf)
		return code, strings.TrimSpace(outBuf.String()), strings.TrimSpace(errBuf.String())
	}

	if code, out, errOut := run("status", "--json"); code != 0 || !strings.Contains(out, `"dead":1`) {
		t.Fatalf("embassyctl status failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := run("outbox", "retry", "rep-gw-dead-1"); code != 0 || !strings.Contains(out, `"requeued"`) {
		t.Fatalf("embassyctl outbox retry failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := run("audit", "verify"); code != 0 || (!strings.Contains(out, `"valid":true`) && !strings.Contains(out, `"verified":true`)) {
		t.Fatalf("embassyctl audit verify failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := run("audit", "export", "--format", "csv"); code != 0 || !strings.Contains(out, `"format":"csv"`) {
		t.Fatalf("embassyctl audit export failed: code=%d out=%s err=%s", code, out, errOut)
	}
	backupPath := filepath.Join(t.TempDir(), "gw-backup.json")
	if code, out, errOut := run("backup", "--dest", backupPath); code != 0 || !strings.Contains(out, `"reports":1`) {
		t.Fatalf("embassyctl backup failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := run("restore", backupPath); code != 0 || !strings.Contains(out, `"restored_reports":1`) {
		t.Fatalf("embassyctl restore failed: code=%d out=%s err=%s", code, out, errOut)
	}

	// Verify Plan §6.1 dot-alias JSON-RPC method ("node.health") also works on /admin/mcp
	aliasReq := `{"jsonrpc":"2.0","id":7,"method":"node.health","params":{}}`
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/admin/mcp", strings.NewReader(aliasReq))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+operatorToken)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /admin/mcp alias: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("alias status = %d, want 200", resp.StatusCode)
	}

	// Verify audit trail recorded INTEGRITY_VERIFIED and EXPORT_CREATED
	events := auditRec.Events()
	var sawVerify, sawExport bool
	for _, ev := range events {
		if ev.EventType == AuditEventIntegrityVerified {
			sawVerify = true
		}
		if ev.EventType == AuditEventExportCreated {
			sawExport = true
		}
	}
	if !sawVerify || !sawExport {
		t.Fatalf("expected INTEGRITY_VERIFIED and EXPORT_CREATED in audit recorder, got %+v", events)
	}
}
