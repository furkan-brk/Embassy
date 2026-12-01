package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func sqliteDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?_pragma=foreign_keys(1)"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	return db
}

// F-STO-06/07/09 + F-GW-05/09 end to end on a node: every audit event lands
// in the hash-chained log; embassyctl audit verify/export (admin MCP) and the
// dashboard read it; the SSE replay comes from the log; a tampered row is
// caught by embassyctl.
func TestNodeAudit_ChainedLogThroughEmbassyctlAndDashboard(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
	n, _ := newNodeAPI()
	if err := n.openKeys(ctx, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	db := sqliteDB(t)
	if err := n.useAuditDB(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i, ev := range []string{gateway.AuditEventLogin, gateway.AuditEventReportApproved, gateway.AuditEventLinkActivated} {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: ev, Actor: "0xabc", PayloadRefs: map[string]string{"i": string(rune('0' + i))}})
	}
	n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventHealthAlert}) // no actor -> "system"
	if head, _, _ := n.auditLog.Head(ctx); head != 4 {
		t.Fatalf("head = %d, want 4 persisted events", head)
	}
	if st := n.withDBProbe(gateway.HealthProbes{}).DB(ctx); st != gateway.HealthStatusOK {
		t.Fatalf("db probe = %v", st)
	}
	// SSE replay reads the chain (indexes survive a restart).
	if rep := n.audit.EntriesAfter(2); len(rep) != 2 || rep[0].Idx != 3 {
		t.Fatalf("replay: %+v", rep)
	}

	admin := embassy.NewAdminHandler(nil, nil, "ollama", "m")
	admin.EnableMaintenanceTools(true)
	n.wireAdminAudit(admin)
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/mcp", serveMCP(admin, "admin-token"))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	run := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := embassy.RunCLI(ctx, append([]string{"--json"}, args...),
			embassy.CtlConfig{AdminURL: srv.URL + "/admin/mcp", AdminToken: "admin-token"}, &out, &errOut)
		return code, out.String(), errOut.String()
	}

	code, out, errOut := run("audit", "verify")
	if code != 0 || !strings.Contains(out, `"valid":true`) || !strings.Contains(out, `"checkedCount":4`) {
		t.Fatalf("verify: %d %s %s", code, out, errOut)
	}
	code, out, errOut = run("audit", "export", "--format", "csv")
	if code != 0 {
		t.Fatalf("export: %d %s %s", code, out, errOut)
	}
	var exp struct {
		Bundle embassydb.SignedExport `json:"bundle"`
	}
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &exp); err != nil {
		t.Fatalf("export output: %v\n%s", err, out)
	}
	pub, _ := n.wizard.Vault().PublicKey(embassyports.PurposePeerSigning)
	if err := embassydb.VerifySignedExport(exp.Bundle, pub); err != nil {
		t.Fatalf("exported bundle does not verify against the node key: %v", err)
	}
	if exp.Bundle.PublicKey != base64.StdEncoding.EncodeToString(pub) || exp.Bundle.Manifest.Format != "csv" {
		t.Fatalf("bundle: %+v", exp.Bundle.Manifest)
	}
	// Offline check of the file an auditor receives (embassyctl audit verify-export).
	file := filepath.Join(t.TempDir(), "audit.json")
	if code, _, errOut := run("audit", "export", "--format", "json", "--out", file); code != 0 {
		t.Fatalf("export --out: %d %s", code, errOut)
	}
	pin := base64.StdEncoding.EncodeToString(pub)
	if code, out, errOut := run("audit", "verify-export", "--file", file, "--pubkey", pin); code != 0 || !strings.Contains(out, "export valid") {
		t.Fatalf("verify-export: %d %s %s", code, out, errOut)
	}
	raw, _ := os.ReadFile(file)
	_ = os.WriteFile(file, bytes.Replace(raw, []byte("0xabc"), []byte("0xevil"), 1), 0o600)
	if code, _, _ := run("audit", "verify-export", "--file", file, "--pubkey", pin); code != 3 {
		t.Fatalf("edited export: exit %d, want 3", code)
	}

	// Dashboard query reads the chained log (and the verify/export events).
	ports := gateway.NewEmbassyPorts(gateway.EmbassyPortsConfig{Audit: n.audit, Integrity: n.integrity()})
	res, err := ports.Audit.QueryEntries(ctx, "", "", "", "", "")
	if err != nil || res["integrity"] != "hash_chained" {
		t.Fatalf("query: %v %v", res, err)
	}
	// Paging through the REST port: limit 2, follow next_after to the end.
	pager := ports.Audit.(interface {
		QueryEntriesPage(context.Context, string, string, string, string, string, int64, int) (map[string]any, error)
	})
	var paged []int64
	after := int64(0)
	for {
		pg, err := pager.QueryEntriesPage(ctx, "", "", "", "", "", after, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range pg["entries"].([]embassyports.AuditEntry) {
			paged = append(paged, e.Idx)
		}
		next, ok := pg["next_after"].(int64)
		if !ok {
			break
		}
		after = next
	}
	if len(paged) != len(res["entries"].([]embassyports.AuditEntry)) || paged[0] != 1 {
		t.Fatalf("paging: %v", paged)
	}
	entries := res["entries"].([]embassyports.AuditEntry)
	var types []string
	for _, e := range entries {
		types = append(types, e.EventType)
	}
	if !strings.Contains(strings.Join(types, ","), "INTEGRITY_VERIFIED") || !strings.Contains(strings.Join(types, ","), "EXPORT_CREATED") {
		t.Fatalf("verify/export not audited: %v", types)
	}

	// An attacker edits row 2 behind the database guard: embassyctl reports it.
	if err := db.Exec("DROP TRIGGER embassy_audit_entries_no_update").Error; err != nil {
		t.Fatal(err)
	}
	db.Exec(`UPDATE embassy_audit_entries SET actor = '0xevil' WHERE idx = 2`)
	code, out, _ = run("audit", "verify")
	if code != 3 || !strings.Contains(out, `"valid":false`) || !strings.Contains(out, `"firstBrokenIdx":2`) {
		t.Fatalf("tamper not reported: %d %s", code, out)
	}
	if last, _ := n.auditLog.Query(ctx, embassyports.AuditFilter{EventType: gateway.AuditEventIntegrityFailure}); len(last) != 1 {
		t.Fatalf("INTEGRITY_FAILURE not audited: %d", len(last))
	}
}

// Production refuses an in-memory audit trail.
func TestNodeAudit_ProductionNeedsDatabase(t *testing.T) {
	clearKeyEnv(t)
	t.Setenv("EMBASSY_DB_DSN", "")
	t.Setenv("EMBASSY_ENV", "production")
	n, _ := newNodeAPI()
	if err := n.openAuditLog(context.Background()); err == nil {
		t.Fatal("production started without a persistent audit log")
	}
	t.Setenv("EMBASSY_ENV", "")
	if err := n.openAuditLog(context.Background()); err != nil || n.auditLog != nil {
		t.Fatalf("dev without DSN: %v", err)
	}
	// Without the log, verify/export are explicit errors, not a fake "valid".
	ports := gateway.NewEmbassyPorts(gateway.EmbassyPortsConfig{Audit: n.audit, Integrity: n.integrity()})
	if _, err := ports.Audit.VerifyIntegrity(context.Background(), "x", nil); err == nil {
		t.Fatal("verify without a log succeeded")
	}
}

// F-STO-07: the scheduled check holds delivery and raises an alert on a
// broken chain, and lifts the hold once the chain verifies again.
func TestNodeAudit_IntegrityMonitorHoldsDelivery(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	n, _ := newNodeAPI()
	db := sqliteDB(t)
	if err := n.useAuditDB(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventLogin, Actor: "0xabc"})
	}
	n.checkIntegrity(ctx)
	if h := n.deliveryHold(); h != "" {
		t.Fatalf("hold on a valid chain: %q", h)
	}
	db.Exec("DROP TRIGGER embassy_audit_entries_no_update")
	db.Exec(`UPDATE embassy_audit_entries SET actor = '0xevil' WHERE idx = 2`)
	n.checkIntegrity(ctx)
	if h := n.deliveryHold(); !strings.Contains(h, "entry 2") {
		t.Fatalf("hold = %q", h)
	}
	alerts, _ := n.auditLog.Query(ctx, embassyports.AuditFilter{EventType: gateway.AuditEventHealthAlert})
	fails, _ := n.auditLog.Query(ctx, embassyports.AuditFilter{EventType: gateway.AuditEventIntegrityFailure})
	if len(alerts) != 1 || len(fails) != 1 || alerts[0].PayloadRefs["component"] != "audit" {
		t.Fatalf("alerts %d failures %d", len(alerts), len(fails))
	}
	db.Exec(`UPDATE embassy_audit_entries SET actor = '0xabc' WHERE idx = 2`)
	n.checkIntegrity(ctx)
	if h := n.deliveryHold(); h != "" {
		t.Fatalf("hold not lifted: %q", h)
	}
}
