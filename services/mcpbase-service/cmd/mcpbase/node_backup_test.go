package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/embassydb"
)

// F-STO-11 on a node: `embassyctl backup` writes the file state and a
// database dump; the dump restores into an empty database and the gap report
// names the entries written after the backup.
func TestNodeBackup_StateAndDatabase(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	n, _ := newNodeAPI()
	db := sqliteDB(t)
	if err := n.useAuditDB(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventLogin, Actor: "0xabc"})
	}
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	admin := embassy.NewAdminHandler(store, nil, "ollama", "m")
	admin.EnableMaintenanceTools(true)
	n.wireAdminAudit(admin)
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/mcp", serveMCP(admin, "admin-token"))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "node-backup.json")
	var out, errOut bytes.Buffer
	code := embassy.RunCLI(ctx, []string{"--json", "backup", "--dest", dest},
		embassy.CtlConfig{AdminURL: srv.URL + "/admin/mcp", AdminToken: "admin-token"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), `"audit_head_idx":6`) {
		t.Fatalf("backup: %d %s %s", code, out.String(), errOut.String())
	}
	for _, p := range []string{dest, dest + ".db.json"} {
		if fi, err := os.Stat(p); err != nil || fi.Size() == 0 {
			t.Fatalf("%s: %v", p, err)
		}
	}
	// The backup itself is audited (entry 7), then the node writes more.
	n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventLogin, Actor: "0xabc"})
	head, _, _ := n.auditLog.Head(ctx)
	if head != 8 {
		t.Fatalf("head after backup = %d", head)
	}

	target := sqliteDB(t)
	if _, err := embassydb.Migrate(ctx, target); err != nil {
		t.Fatal(err)
	}
	rep, err := embassydb.RestoreFile(ctx, target, dest+".db.json", embassydb.RestoreOptions{ExpectedHeadIdx: head})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Verify.Valid || rep.RestoredHeadIdx != 6 || rep.MissingFromIdx != 7 || rep.MissingToIdx != 8 || !rep.GapDetected {
		t.Fatalf("gap report: %+v", rep)
	}
}
