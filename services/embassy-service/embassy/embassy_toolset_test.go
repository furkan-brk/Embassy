package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const testEncKey = "unit-test-master-key"

// seedMcpBase inserts a McpBase row as mcpbase-service would.
func seedMcpBase(t *testing.T, db *gorm.DB, name, url, legacyTokenEnc string) *models.McpBase {
	t.Helper()
	b := &models.McpBase{OwnerWallet: "0xowner", Name: name, McpURL: url, AuthTokenEnc: legacyTokenEnc}
	if err := db.Create(b).Error; err != nil {
		t.Fatalf("seed base: %v", err)
	}
	return b
}

func embassyDefs(t *testing.T, db *gorm.DB, tsID uint) []models.ToolDef {
	t.Helper()
	var defs []models.ToolDef
	db.Where("tool_set_id = ?", tsID).Order("id").Find(&defs)
	return defs
}

func TestSyncBaseCreateUpdateDeleteIdempotent(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	base := seedMcpBase(t, db, "ERP Node", srv.URL, "")
	ctx := context.Background()

	if err := svc.SyncBase(ctx, base, "Bearer node-tok", true); err != nil {
		t.Fatalf("SyncBase create: %v", err)
	}
	ts, err := svc.EmbassyToolSet(base.ID)
	if err != nil || ts == nil {
		t.Fatalf("EmbassyToolSet = %v, %v", ts, err)
	}
	if ts.Kind != KindEmbassy || ts.Slug != "erp-node" || ts.OwnerWallet != "0xowner" ||
		ts.Visibility != "private" || ts.McpURL != srv.URL || ts.AuthParamName != "Authorization" {
		t.Errorf("created toolset = %+v", ts)
	}
	if ts.CredentialEnc == "" || strings.Contains(ts.CredentialEnc, "node-tok") {
		t.Errorf("credential not encrypted: %q", ts.CredentialEnc)
	}
	if got := len(embassyDefs(t, db, ts.ID)); got != 2 {
		t.Fatalf("tool defs = %d, want 2", got)
	}
	if fake.lastAuth != "Bearer node-tok" {
		t.Errorf("node saw auth %q", fake.lastAuth)
	}

	// Idempotent: same input, nothing changes (revision id is the witness —
	// every UPDATE bumps it).
	rev := ts.RevisionID
	for i := 0; i < 2; i++ {
		if err := svc.SyncBase(ctx, base, "", true); err != nil {
			t.Fatalf("SyncBase rerun: %v", err)
		}
	}
	again, _ := svc.EmbassyToolSet(base.ID)
	if again.RevisionID != rev || again.CredentialEnc != ts.CredentialEnc {
		t.Errorf("rerun changed the row: rev %d→%d", rev, again.RevisionID)
	}
	var count int64
	db.Model(&models.ToolSet{}).Count(&count)
	if count != 1 {
		t.Errorf("toolsets = %d, want 1", count)
	}

	// Update: rename + new token keeps the slug (grants, /mcp/:slug survive).
	base.Name = "ERP Renamed"
	if err := svc.SyncBase(ctx, base, "Bearer rotated", false); err != nil {
		t.Fatalf("SyncBase update: %v", err)
	}
	upd, _ := svc.EmbassyToolSet(base.ID)
	if upd.Name != "ERP Renamed" || upd.Slug != "erp-node" {
		t.Errorf("updated toolset = %+v", upd)
	}
	if dec, _ := pkgcrypto.Decrypt(upd.CredentialEnc, testEncKey); dec != "Bearer rotated" {
		t.Errorf("credential after rotate = %q", dec)
	}

	// Delete: toolset + defs + grants gone; second delete is a no-op.
	db.Create(&models.AgentToolSetGrant{AgentID: 7, ToolSetID: upd.ID, OwnerWallet: "0xowner", ToolSetSlug: upd.Slug, Enabled: true})
	for i := 0; i < 2; i++ {
		if err := svc.RemoveBase(ctx, base.ID); err != nil {
			t.Fatalf("RemoveBase #%d: %v", i, err)
		}
	}
	if gone, _ := svc.EmbassyToolSet(base.ID); gone != nil {
		t.Error("toolset survived RemoveBase")
	}
	var leftovers int64
	db.Model(&models.ToolDef{}).Where("tool_set_id = ?", upd.ID).Count(&leftovers)
	var grants int64
	db.Model(&models.AgentToolSetGrant{}).Where("tool_set_id = ?", upd.ID).Count(&grants)
	if leftovers != 0 || grants != 0 {
		t.Errorf("leftover defs=%d grants=%d", leftovers, grants)
	}
}

// A node that is down still gets its row and credential (phase 1); only the
// tool import fails, and the next sync picks it up.
func TestSyncBaseUnreachableKeepsCredential(t *testing.T) {
	svc, db := newTestService(t)
	base := seedMcpBase(t, db, "Down", "http://127.0.0.1:1/mcp", "")
	if err := svc.SyncBase(context.Background(), base, "tok", true); err == nil {
		t.Fatal("expected tool import error for an unreachable node")
	}
	ts, _ := svc.EmbassyToolSet(base.ID)
	if ts == nil || ts.CredentialEnc == "" {
		t.Fatalf("row/credential not persisted before the failing phase: %+v", ts)
	}
	if got := len(embassyDefs(t, db, ts.ID)); got != 0 {
		t.Errorf("defs = %d, want 0", got)
	}
}

// The data migration path: an empty token moves the legacy ciphertext as is,
// never re-encrypts it (so reruns are no-ops), and never logs it.
func TestSyncBaseMigratesLegacyToken(t *testing.T) {
	svc, db := newTestService(t)
	legacy, err := pkgcrypto.Encrypt("legacy-secret", testEncKey)
	if err != nil {
		t.Fatal(err)
	}
	base := seedMcpBase(t, db, "Legacy", "http://legacy.example.com/mcp", legacy)
	broken := seedMcpBase(t, db, "Broken", "http://broken.example.com/mcp", "not-a-valid-envelope")

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	if err := svc.SyncBase(context.Background(), base, "", false); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	ts, _ := svc.EmbassyToolSet(base.ID)
	if ts.CredentialEnc != legacy || ts.AuthType != "api_key" {
		t.Errorf("legacy token not moved: %+v", ts)
	}
	rev := ts.RevisionID
	if err := svc.SyncBase(context.Background(), base, "", false); err != nil {
		t.Fatal(err)
	}
	if again, _ := svc.EmbassyToolSet(base.ID); again.RevisionID != rev {
		t.Error("second migration changed the row")
	}

	// Undecryptable legacy token: this row fails alone, without leaking it.
	err = svc.SyncBase(context.Background(), broken, "", false)
	if err == nil || strings.Contains(err.Error(), "not-a-valid-envelope") {
		t.Fatalf("broken row err = %v", err)
	}
	if ts, _ := svc.EmbassyToolSet(broken.ID); ts != nil {
		t.Error("broken row must not get a toolset with a bogus credential")
	}
	if strings.Contains(logs.String(), "legacy-secret") || strings.Contains(logs.String(), legacy) {
		t.Error("token material reached the log")
	}
}

// A native_mcp toolset the owner imported against the same node is adopted,
// so the node does not appear twice in /toolsets.
func TestSyncBaseAdoptsExistingNativeImport(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	native, _ := importNativeToolSet(t, svc, srv.URL, nil)
	base := seedMcpBase(t, db, "Same Node", srv.URL, "")

	if err := svc.SyncBase(context.Background(), base, "", true); err != nil {
		t.Fatalf("SyncBase: %v", err)
	}
	sets, err := svc.VisibleToolSets("0xowner")
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 1 {
		t.Fatalf("visible toolsets = %d, want 1 (no duplicate catalog)", len(sets))
	}
	got := sets[0]
	if got.ID != native.ID || got.Kind != KindEmbassy || got.McpBaseID == nil || *got.McpBaseID != base.ID {
		t.Errorf("adopted toolset = %+v", got)
	}
	raw, _ := json.Marshal(got)
	if !strings.Contains(string(raw), `"kind":"embassy"`) || !strings.Contains(string(raw), `"mcp_base_id":`) {
		t.Errorf("list JSON lacks kind/base id: %s", raw)
	}
}

// Kind=="embassy" runs through the native MCP path: same quota + spend tail.
func TestExecutorEmbassyKindQuotaAndSpend(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	base := seedMcpBase(t, db, "Exec Node", srv.URL, "")
	if err := svc.SyncBase(context.Background(), base, "node-tok", true); err != nil {
		t.Fatal(err)
	}
	ts, _ := svc.EmbassyToolSet(base.ID)
	db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("daily_credit_quota", 1)
	ts.DailyCreditQuota = 1
	defs := embassyDefs(t, db, ts.ID)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 10})
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_create", map[string]any{"title": "x"}, 0)
	if err != nil || res.IsError {
		t.Fatalf("first call: %+v %v", res, err)
	}
	if fake.lastAuth != "node-tok" {
		t.Errorf("node saw auth %q, want the toolset credential", fake.lastAuth)
	}
	res, _ = exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 0)
	if !res.IsError || !strings.Contains(res.Content[0].Text, "quota") {
		t.Fatalf("second call should hit the quota: %+v", res)
	}
	if got := atomic.LoadInt32(&fake.calls); got != 1 {
		t.Errorf("node called %d times, want 1", got)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 9 {
		t.Errorf("credits = %d, want 9 (one charged call)", user.Credits)
	}
}

func TestDeleteToolSetRefusesBaseManaged(t *testing.T) {
	svc, db := newTestService(t)
	base := seedMcpBase(t, db, "Managed", "http://managed.example.com/mcp", "")
	if err := svc.SyncBase(context.Background(), base, "", false); err != nil {
		t.Fatal(err)
	}
	ts, _ := svc.EmbassyToolSet(base.ID)
	if err := svc.DeleteToolSet("0xowner", ts.Slug, false); !errors.Is(err, ErrManagedByBase) {
		t.Fatalf("err = %v, want ErrManagedByBase", err)
	}
	if statusFor(ErrManagedByBase) != http.StatusConflict {
		t.Error("ErrManagedByBase should map to 409")
	}
}

func TestInternalSyncRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	base := seedMcpBase(t, db, "Wire", srv.URL, "")
	r := gin.New()
	RegisterInternalRoutes(r.Group("/internal"), NewHandler(svc, nil, nil, nil))

	body, _ := json.Marshal(EmbassySyncRequest{BaseID: base.ID, OwnerWallet: "0xowner", Name: "Wire",
		McpURL: srv.URL, Token: "t", Introspect: true})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/internal/embassy-sync", bytes.NewReader(body)))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"synced":true`) {
		t.Fatalf("sync = %d %s", w.Code, w.Body.String())
	}
	if ts, _ := svc.EmbassyToolSet(base.ID); ts == nil {
		t.Fatal("no toolset after internal sync")
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/internal/embassy-sync", strings.NewReader(`{}`)))
	if w.Code != http.StatusBadRequest {
		t.Errorf("empty payload = %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/internal/embassy-sync/"+jsonUint(base.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("remove = %d %s", w.Code, w.Body.String())
	}
	if ts, _ := svc.EmbassyToolSet(base.ID); ts != nil {
		t.Error("toolset survived internal remove")
	}
}

func jsonUint(v uint) string { b, _ := json.Marshal(v); return string(b) }
