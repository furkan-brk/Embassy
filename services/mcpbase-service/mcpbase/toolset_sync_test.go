package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

// fakeSync stands in for *embassy.Service: it writes the linked ToolSet row
// the way embassy-service does (credential encrypted with the shared key) so
// mcpbase's read side is exercised against real rows.
type fakeSync struct {
	db       *gorm.DB
	key      string
	fail     error
	calls    []string
	removed  []uint
	failDrop bool
	tools    []string
}

func (f *fakeSync) SyncBase(_ context.Context, base *models.McpBase, token string, introspect bool) error {
	f.calls = append(f.calls, token)
	if f.fail != nil {
		return f.fail
	}
	var ts models.ToolSet
	err := f.db.Where("mcp_base_id = ?", base.ID).First(&ts).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		id := base.ID
		ts = models.ToolSet{Slug: "node-" + base.Name, Name: base.Name, OwnerWallet: base.OwnerWallet,
			BaseURL: base.McpURL, McpURL: base.McpURL, Kind: "embassy", McpBaseID: &id}
		if err := f.db.Create(&ts).Error; err != nil {
			return err
		}
	}
	enc := ""
	switch {
	case token != "":
		enc, _ = appcrypto.Encrypt(token, f.key)
	case ts.CredentialEnc == "":
		enc = base.AuthTokenEnc
	}
	if enc != "" {
		f.db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("credential_enc", enc)
	}
	if introspect {
		for _, n := range f.tools {
			var c int64
			f.db.Model(&models.ToolDef{}).Where("tool_set_id = ? AND name = ?", ts.ID, n).Count(&c)
			if c == 0 {
				f.db.Create(&models.ToolDef{ToolSetID: ts.ID, Name: n, Status: "active"})
			}
		}
	}
	return nil
}

func (f *fakeSync) RemoveBase(_ context.Context, baseID uint) error {
	f.removed = append(f.removed, baseID)
	if f.failDrop {
		return errors.New("embassy down")
	}
	return f.db.Where("mcp_base_id = ?", baseID).Delete(&models.ToolSet{}).Error
}

func TestCreateBaseSyncsToolSetAndStopsWritingLegacyToken(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{}, "test-key")
	fs := &fakeSync{db: db, key: "test-key", tools: []string{"list_orders"}}
	svc.SetToolSetSync(fs)
	ctx := context.Background()

	base, err := svc.CreateBase(ctx, testWallet, BaseInput{Name: "erp", McpURL: "http://erp.example.com/mcp", AuthToken: "tok-1"})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}
	if len(fs.calls) != 1 || fs.calls[0] != "tok-1" {
		t.Fatalf("sync calls = %v", fs.calls)
	}
	if !base.ToolSetSynced || base.ToolSetSlug != "node-erp" {
		t.Errorf("annotation = %q/%v", base.ToolSetSlug, base.ToolSetSynced)
	}
	var row models.McpBase
	db.First(&row, base.ID)
	if row.AuthTokenEnc != "" {
		t.Error("legacy AuthTokenEnc written although the toolset holds the token")
	}
	if tok, err := svc.nodeToken(ctx, &row); err != nil || tok != "tok-1" {
		t.Errorf("nodeToken = %q, %v (must come from the toolset credential)", tok, err)
	}

	// Update with a new token replaces the toolset credential.
	if _, err := svc.UpdateBase(ctx, base.ID, testWallet, BaseInput{Name: "erp", McpURL: "http://erp.example.com/mcp", AuthToken: "tok-2"}); err != nil {
		t.Fatalf("UpdateBase: %v", err)
	}
	if tok, _ := svc.nodeToken(ctx, &row); tok != "tok-2" {
		t.Errorf("token after update = %q", tok)
	}

	// Delete removes the toolset; a failing removal does not fail the delete.
	if err := svc.DeleteBase(ctx, base.ID, testWallet); err != nil {
		t.Fatalf("DeleteBase: %v", err)
	}
	if len(fs.removed) != 1 || fs.removed[0] != base.ID {
		t.Errorf("removed = %v", fs.removed)
	}
	other := seedBase(t, svc, "crm", "http://crm.example.com/mcp")
	fs.failDrop = true
	if err := svc.DeleteBase(ctx, other.ID, testWallet); err != nil {
		t.Errorf("DeleteBase with failing removal: %v", err)
	}
}

func TestCreateBaseSyncFailureDoesNotFailRegistration(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{}, "test-key")
	fs := &fakeSync{db: db, key: "test-key", fail: errors.New("embassy unreachable")}
	svc.SetToolSetSync(fs)

	base, err := svc.CreateBase(context.Background(), testWallet, BaseInput{Name: "erp", McpURL: "http://erp.example.com/mcp", AuthToken: "keep-me"})
	if err != nil {
		t.Fatalf("CreateBase must succeed despite a failed sync: %v", err)
	}
	if base.ToolSetSynced {
		t.Error("toolset_synced should be false after a failed sync")
	}
	// The token is not lost: it waits in the legacy column for the retry.
	var row models.McpBase
	db.First(&row, base.ID)
	if dec, _ := appcrypto.Decrypt(row.AuthTokenEnc, "test-key"); dec != "keep-me" {
		t.Errorf("fallback token = %q", dec)
	}
	if tok, _ := svc.nodeToken(context.Background(), &row); tok != "keep-me" {
		t.Errorf("nodeToken fallback = %q", tok)
	}

	// Retry (embassy back): the legacy ciphertext moves into the toolset.
	fs.fail = nil
	if !svc.syncToolSet(context.Background(), &row, "", false) {
		t.Fatal("retry failed")
	}
	ts, _ := svc.linkedToolSet(context.Background(), base.ID)
	if ts == nil || ts.CredentialEnc != row.AuthTokenEnc {
		t.Errorf("retry did not move the token: %+v", ts)
	}
}

// GetBase keeps its JSON shape: profile.endpoints is rebuilt from ToolDefs when
// the cached MCP profile no longer carries the tool list; new fields are
// additive.
func TestGetBaseBackwardCompatibleShape(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{}, "test-key")
	fs := &fakeSync{db: db, key: "test-key", tools: []string{"describe_project", "list_orders", "list_users"}}
	svc.SetToolSetSync(fs)
	base := seedBase(t, svc, "erp", "http://erp.example.com/mcp")

	cached, _ := json.Marshal(ProjectProfile{Name: "ERP", BaseURL: base.McpURL, Features: []string{"Orders"}})
	db.Model(&models.McpBase{}).Where("id = ?", base.ID).Update("profile_json", string(cached))

	detail, err := svc.GetBase(context.Background(), base.ID, testWallet)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(detail)
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	for _, key := range []string{"id", "owner_wallet", "name", "mcp_url", "auth_header", "base_url",
		"last_status", "created_at", "updated_at", "profile", "toolset_slug", "toolset_synced"} {
		if _, ok := got[key]; !ok {
			t.Errorf("response lacks %q: %s", key, raw)
		}
	}
	for _, secret := range []string{"auth_token_enc", "AuthTokenEnc", "profile_json"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("response leaks %q", secret)
		}
	}
	eps := detail.Profile.Endpoints
	if len(eps) != 2 || eps[0].Method != "MCP" || eps[0].Path != "list_orders" || eps[1].Path != "list_users" {
		t.Errorf("endpoints = %+v (want rebuilt from ToolDefs, describe_project excluded)", eps)
	}
	if len(detail.Profile.Features) != 1 {
		t.Errorf("features from the cached project profile lost: %+v", detail.Profile)
	}
}

// CheckBase persists the project profile without the MCP tool list once the
// toolset holds it.
func TestCheckBaseDropsCachedToolListWhenSynced(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	svc.SetToolSetSync(&fakeSync{db: db, key: "test-key", tools: []string{"ping"}})
	srv := fakeMCPServer(t, "live", []map[string]any{
		{"name": "ping", "description": "Ping", "inputSchema": map[string]any{"type": "object"}},
	}, nil)
	defer srv.Close()
	base := seedBase(t, svc, "live", srv.URL)

	detail, err := svc.CheckBase(context.Background(), base.ID, testWallet)
	if err != nil || detail.LastStatus != "online" || len(detail.Profile.Endpoints) != 1 || !detail.ToolSetSynced {
		t.Fatalf("CheckBase = %+v, %v", detail, err)
	}
	var row models.McpBase
	db.First(&row, base.ID)
	var stored ProjectProfile
	_ = json.Unmarshal([]byte(row.ProfileJSON), &stored)
	if len(stored.Endpoints) != 0 || len(stored.Features) == 0 {
		t.Errorf("stored profile = %+v (tool list must live only in ToolDefs)", stored)
	}
}

// The data migration over legacy rows: every base gets its toolset, the token
// moves, a failing row does not stop the others, orphans are removed, and a
// rerun changes nothing.
func TestBackfillToolSetsOverLegacyRows(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{}, "test-key")
	enc, _ := appcrypto.Encrypt("legacy", "test-key")
	legacy := []models.McpBase{
		{OwnerWallet: testWallet, Name: "a", McpURL: "http://a/mcp", AuthTokenEnc: enc},
		{OwnerWallet: testWallet, Name: "b", McpURL: "http://b/mcp"},
		{OwnerWallet: testWallet, Name: "c", McpURL: "http://c/mcp", AuthTokenEnc: enc},
	}
	for i := range legacy {
		db.Create(&legacy[i])
	}
	ghost := uint(9999)
	db.Create(&models.ToolSet{Slug: "ghost", Name: "ghost", OwnerWallet: testWallet, BaseURL: "x", Kind: "embassy", McpBaseID: &ghost})

	fs := &fakeSync{db: db, key: "test-key"}
	failing := &selectiveSync{fakeSync: fs, failName: "b"}
	svc.SetToolSetSync(failing)

	synced, failed := svc.BackfillToolSets(context.Background())
	if synced != 2 || failed != 1 {
		t.Fatalf("backfill = %d synced, %d failed; want 2/1", synced, failed)
	}
	for _, c := range fs.calls {
		if c != "" {
			t.Errorf("backfill passed a plaintext token %q (must move ciphertext only)", c)
		}
	}
	for _, b := range []models.McpBase{legacy[0], legacy[2]} {
		ts, _ := svc.linkedToolSet(context.Background(), b.ID)
		if ts == nil || ts.CredentialEnc != enc {
			t.Errorf("base %s: token not moved: %+v", b.Name, ts)
		}
	}
	if ts, _ := svc.linkedToolSet(context.Background(), ghost); ts != nil {
		t.Error("orphan toolset survived the backfill")
	}

	var before []models.ToolSet
	db.Order("id").Find(&before)
	svc.BackfillToolSets(context.Background())
	var after []models.ToolSet
	db.Order("id").Find(&after)
	if len(before) != len(after) {
		t.Fatalf("rerun changed the toolset count %d→%d", len(before), len(after))
	}
	for i := range before {
		if before[i].CredentialEnc != after[i].CredentialEnc || before[i].RevisionID != after[i].RevisionID {
			t.Errorf("rerun changed toolset %d", before[i].ID)
		}
	}
}

type selectiveSync struct {
	*fakeSync
	failName string
}

func (s *selectiveSync) SyncBase(ctx context.Context, base *models.McpBase, token string, introspect bool) error {
	if base.Name == s.failName {
		return errors.New("row failure")
	}
	return s.fakeSync.SyncBase(ctx, base, token, introspect)
}

func TestHTTPToolSetSync(t *testing.T) {
	prev := httputil.InternalToken
	httputil.InternalToken = "svc-token"
	t.Cleanup(func() { httputil.InternalToken = prev })

	var gotPath, gotMethod, gotToken string
	var gotBody embassySyncRequest
	fail := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		gotToken = r.Header.Get("X-Internal-Service-Token")
		if r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
		}
		if fail {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":"node down","synced":false}`))
			return
		}
		_, _ = w.Write([]byte(`{"synced":true}`))
	}))
	defer srv.Close()

	a := NewHTTPToolSetSync(srv.URL)
	base := &models.McpBase{ID: 4, OwnerWallet: testWallet, Name: "n", McpURL: "http://n/mcp", AuthHeader: "X-Key", AuthTokenEnc: "cipher"}
	if err := a.SyncBase(context.Background(), base, "tok", true); err != nil {
		t.Fatalf("SyncBase: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/internal/embassy-sync" || gotToken != "svc-token" {
		t.Errorf("request = %s %s token=%q", gotMethod, gotPath, gotToken)
	}
	if gotBody.BaseID != 4 || gotBody.Token != "tok" || gotBody.LegacyTokenEnc != "cipher" ||
		gotBody.AuthHeader != "X-Key" || !gotBody.Introspect {
		t.Errorf("payload = %+v", gotBody)
	}

	if err := a.RemoveBase(context.Background(), 4); err != nil || gotMethod != http.MethodDelete || gotPath != "/internal/embassy-sync/4" {
		t.Errorf("RemoveBase: %v (%s %s)", err, gotMethod, gotPath)
	}

	fail = true
	if err := a.SyncBase(context.Background(), base, "", false); err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("502 must surface as an error, got %v", err)
	}
}
