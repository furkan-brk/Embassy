package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestExternalMCP(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	sql.SetMaxOpenConns(1)
	defer sql.Close()
	ctx := context.Background()
	if _, err = embassydb.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	proj, resolver, auth, audit := buildTestRoleFixture(t, false)
	key, wallet := newTestWalletKey(t)
	if err = proj.SetFinalizedOfficer(testNodeOperatorWallet, wallet, true); err != nil {
		t.Fatal(err)
	}
	e := &ExternalMCP{DB: db}
	e.Router = NewDashboardRouter(RouterConfig{Resolver: resolver, Auth: auth, Audit: audit, External: e})
	panel := func(who string, body map[string]any, status int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", externalPanel, bytes.NewReader(b))
		w := httptest.NewRecorder()
		e.Router.ServeHTTP(w, r.WithContext(WithAuthClaims(ctx, &AuthClaims{Wallet: who})))
		if w.Code != status {
			t.Fatalf("panel %v: %d %s", body["op"], w.Code, w.Body)
		}
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	rpc := func(client, name string, args map[string]any) string {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
		r := httptest.NewRequest("POST", "https://localhost/external/mcp", bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Authorization", "Bearer "+strings.Repeat("a", 64))
		r.Header.Set("X-Embassy-Client", client)
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("mcp %s: %d %s", name, w.Code, w.Body)
		}
		return w.Body.String()
	}
	if !strings.Contains(rpc("codex", connectTool, nil), "wallet_required") {
		t.Fatal("no pairing")
	}
	var d device
	if err := db.First(&d).Error; err != nil {
		t.Fatal(err)
	}
	fields := map[string]any{"op": "message", "id": d.ID, "code": d.Challenge[:8], "grants": []string{"read", "write", "reports"}}
	message := panel(wallet, fields, 200)["message"].(string)
	sig, _ := walletauth.SignPersonalMessage(key, message)
	fields["op"] = "authorize"
	fields["signature"] = sig
	fields["grants"] = []string{"read"}
	panel(wallet, fields, 403)
	fields["grants"] = []string{"read", "write", "reports"}
	panel(wallet, fields, 200)
	panel(wallet, fields, 403)
	panel(testAdminWallet, map[string]any{"op": "revoke", "id": d.ID}, 404)
	if out := panel(wallet, map[string]any{"op": "list"}, 200); out["enabled"] != true || out["download"] != false || len(out["devices"].([]any)) != 1 {
		t.Fatal(out)
	}
	panel(wallet, map[string]any{"op": "installer"}, 404)
	if err = db.First(&d).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if delta := d.AccessUntil - now; delta < access-5 || delta > access || d.RememberUntil-now < remember-5 {
		t.Fatal(d.AccessUntil, d.RememberUntil)
	}
	if out := rpc("codex", "embassy_node_identity", nil); !strings.Contains(out, "content") || strings.Contains(out, "isError") {
		t.Fatal(out)
	}
	if out := rpc("claude-code", "embassy_node_identity", nil); strings.Contains(out, "content") {
		t.Fatal(out)
	}
	report := map[string]any{"id": "r1"}
	if out := rpc("codex", "embassy_report_content", report); !strings.Contains(out, "reportId") {
		t.Fatal(out)
	}
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, wallet, false); err != nil {
		t.Fatal(err)
	}
	if out := rpc("codex", "embassy_report_content", report); strings.Contains(out, "reportId") {
		t.Fatal("revoked officer still has access")
	}
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, wallet, true); err != nil {
		t.Fatal(err)
	}
	if out := rpc("codex", "embassy_report_decide", map[string]any{"id": "r1", "decision": "approve", "signature": "bad"}); strings.Contains(out, "panelPath") {
		t.Fatal("MCP must never accept a wallet signature")
	}
	if out := rpc("codex", "embassy_report_decide", map[string]any{"id": "r1", "decision": "approve"}); !strings.Contains(out, "/external/review/") {
		t.Fatal(out)
	}
	var op operation
	if db.First(&op).Error != nil {
		t.Fatal("review missing")
	}
	claim := map[string]any{"op": "claim", "id": op.ID}
	panel(testAdminWallet, claim, 403)
	panel(wallet, claim, 200)
	panel(wallet, claim, 409)
	panel(wallet, map[string]any{"op": "finish", "id": op.ID, "state": "cancelled"}, 200)
	if out := rpc("codex", statusTool, map[string]any{"id": op.ID}); !strings.Contains(out, "cancelled") {
		t.Fatal(out)
	}
	db.Model(&op).Update("expires", now-1)
	panel(wallet, map[string]any{"op": "review", "id": op.ID}, 403)
	db.Model(&d).Update("access_until", now-1)
	if out := rpc("codex", "embassy_node_identity", nil); strings.Contains(out, "content") {
		t.Fatal(out)
	}
	rpc("codex", connectTool, nil)
	if db.First(&d).Error != nil || !d.allows("reports") || d.Challenge == "" {
		t.Fatal("grants not remembered")
	}
	db.Model(&d).Updates(map[string]any{"remember_until": now - 1, "challenge_until": now - 1})
	rpc("codex", connectTool, nil)
	var fresh device
	if db.First(&fresh).Error != nil || fresh.ID == d.ID || fresh.Grants != "[]" || fresh.Wallet != "" {
		t.Fatal("expired device retained permissions")
	}
	deny := map[string]any{"op": "deny", "id": fresh.ID, "code": "00000000"}
	panel(wallet, deny, 403)
	deny["code"] = fresh.Challenge[:8]
	panel(wallet, deny, 200)
	deny["op"] = "view"
	panel(wallet, deny, 403)
	rpc("codex", connectTool, nil)
	fresh = device{} // an unpaired device starts over with a new request
	if db.First(&fresh).Error != nil || fresh.Challenge == "" {
		t.Fatal("no new request after a denied one")
	}
	fields["id"] = fresh.ID
	fields["code"] = fresh.Challenge[:8]
	fields["grants"] = []string{"read"}
	fields["op"] = "message"
	message = panel(wallet, fields, 200)["message"].(string)
	fields["signature"], err = walletauth.SignPersonalMessage(key, message)
	if err != nil {
		t.Fatal(err)
	}
	fields["op"] = "authorize"
	panel(wallet, fields, 200)
	if out := rpc("codex", "embassy_report_content", report); strings.Contains(out, "reportId") {
		t.Fatal("read-only grant exposed report contents")
	}
	panel(wallet, map[string]any{"op": "revoke", "id": fresh.ID}, 200)
	var count int64
	db.Model(&device{}).Count(&count)
	if count != 0 {
		t.Fatal("revocation failed")
	}
}

func TestExternalMCPSetup(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	dir := t.TempDir()
	setup := ExternalSetup{Node: "https://localhost:8090", Bridge: filepath.Join(dir, "embassy-mcp.exe"), CA: filepath.Join(dir, "ca.pem")}
	ask := func(cfg RouterConfig, op string) (int, map[string]any) {
		cfg.Resolver, cfg.Auth, cfg.Audit = resolver, auth, audit
		r := httptest.NewRequest("POST", externalPanel, strings.NewReader(`{"op":"`+op+`"}`))
		w := httptest.NewRecorder()
		NewDashboardRouter(cfg).ServeHTTP(w, r.WithContext(WithAuthClaims(context.Background(), &AuthClaims{Wallet: testAdminWallet})))
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	if code, out := ask(RouterConfig{ExternalSetup: setup}, "list"); code != 200 || out["enabled"] != false || out["node"] != setup.Node {
		t.Fatal(code, out)
	}
	if setup.canDownload() {
		t.Fatal("no program in this image")
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("cert")})
	secret := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("key")})
	if os.WriteFile(setup.Bridge, []byte("program"), 0o600) != nil || os.WriteFile(setup.CA, append(secret, cert...), 0o600) != nil {
		t.Fatal("write")
	}
	file, ok := setup.installer()
	if want := "program" + SetupCAMark + string(cert); !ok || string(file) != want {
		t.Fatalf("%v %q", ok, file)
	}
	if _, ok = (ExternalSetup{Bridge: setup.Bridge, CA: setup.CA}).installer(); ok {
		t.Fatal("a node no app can reach must not offer the program")
	}
}
