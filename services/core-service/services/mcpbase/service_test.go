package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/backend/internal/testutil"
	"github.com/agenttale/backend/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

const testWallet = "0x1111111111111111111111111111111111111111"

// fakeAI returns a canned completion.
type fakeAI struct {
	out string
	err error
}

func (f *fakeAI) Complete(_ context.Context, _ string) (string, error) { return f.out, f.err }

func seedUser(t *testing.T, db *gorm.DB, credits int64) {
	t.Helper()
	if err := db.Create(&models.User{WalletAddress: testWallet, Credits: credits}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
}

func seedBase(t *testing.T, svc *Service, name, mcpURL string) *models.McpBase {
	t.Helper()
	base, err := svc.CreateBase(context.Background(), testWallet, BaseInput{Name: name, McpURL: mcpURL})
	if err != nil {
		t.Fatalf("seed base %s: %v", name, err)
	}
	return base
}

// waitRun polls until the async executor finishes or the timeout hits.
func waitRun(t *testing.T, svc *Service, id uint) *models.CaseRun {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		run, err := svc.GetCaseRun(context.Background(), id, testWallet)
		if err != nil {
			t.Fatalf("GetCaseRun: %v", err)
		}
		if run.Status == "success" || run.Status == "failed" {
			return run
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("run did not finish in time")
	return nil
}

func TestBaseCRUDAndOwnership(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")

	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	bases, err := svc.ListBases(context.Background(), testWallet)
	if err != nil || len(bases) != 1 {
		t.Fatalf("ListBases = %v, %v", bases, err)
	}

	// Foreign wallet sees not-found, not forbidden (no existence leak).
	if _, err := svc.GetBase(context.Background(), base.ID, "0xother"); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign GetBase err = %v, want ErrBaseNotFound", err)
	}

	// Auth token is encrypted at rest and never serialized.
	withTok, err := svc.CreateBase(context.Background(), testWallet, BaseInput{
		Name: "CRM", McpURL: "http://crm.example.com/mcp", AuthHeader: "Authorization", AuthToken: "secret-tok",
	})
	if err != nil {
		t.Fatalf("CreateBase with token: %v", err)
	}
	if withTok.AuthTokenEnc == "" || withTok.AuthTokenEnc == "secret-tok" {
		t.Errorf("token not encrypted at rest: %q", withTok.AuthTokenEnc)
	}
	raw, _ := json.Marshal(withTok)
	if strings.Contains(string(raw), "secret-tok") || strings.Contains(string(raw), withTok.AuthTokenEnc) {
		t.Errorf("token material leaked into JSON: %s", raw)
	}

	if err := svc.DeleteBase(context.Background(), base.ID, testWallet); err != nil {
		t.Fatalf("DeleteBase: %v", err)
	}
	if _, err := svc.GetBase(context.Background(), base.ID, testWallet); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("deleted base still readable: %v", err)
	}
}

func TestRunCaseValidations(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	seedUser(t, db, 100)

	a := seedBase(t, svc, "A", "http://a.example.com/mcp")
	b := seedBase(t, svc, "B", "http://b.example.com/mcp")

	ctx := context.Background()

	if _, err := svc.RunCase(ctx, testWallet, 9, []uint{a.ID, b.ID}, "{}"); !errors.Is(err, ErrUnknownCase) {
		t.Errorf("unknown case err = %v", err)
	}
	if _, err := svc.RunCase(ctx, testWallet, 1, []uint{a.ID}, "{}"); !errors.Is(err, ErrBaseCount) {
		t.Errorf("single base err = %v", err)
	}
	if _, err := svc.RunCase(ctx, testWallet, 1, []uint{a.ID, a.ID}, "{}"); !errors.Is(err, ErrBaseCount) {
		t.Errorf("duplicate base err = %v", err)
	}
	if _, err := svc.RunCase(ctx, testWallet, 1, []uint{1, 2, 3, 4, 5, 6}, "{}"); !errors.Is(err, ErrBaseCount) {
		t.Errorf("too many bases err = %v", err)
	}
	if _, err := svc.RunCase(ctx, testWallet, 1, []uint{a.ID, 9999}, "{}"); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("missing base err = %v", err)
	}
}

func TestRunCase1SuccessAndCredits(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: `{"Case":1,"result":{"common":[]}}`}, "test-key")
	seedUser(t, db, 10)

	a := seedBase(t, svc, "A", "http://a.example.com/mcp")
	b := seedBase(t, svc, "B", "http://b.example.com/mcp")

	// Explicit input — no introspection needed.
	input := `{"projects":[{"name":"A","features":["x"]},{"name":"B","features":["y"]}]}`
	run, err := svc.RunCase(context.Background(), testWallet, 1, []uint{a.ID, b.ID}, input)
	if err != nil {
		t.Fatalf("RunCase: %v", err)
	}
	if run.CreditsSpent != 3 {
		t.Errorf("credits spent = %d, want 3", run.CreditsSpent)
	}

	done := waitRun(t, svc, run.ID)
	if done.Status != "success" {
		t.Fatalf("status = %s, output = %s", done.Status, done.OutputJSON)
	}

	var user models.User
	if err := db.Where("wallet_address = ?", testWallet).First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if user.Credits != 7 {
		t.Errorf("credits = %d, want 7", user.Credits)
	}

	var ids []uint
	if err := json.Unmarshal([]byte(done.BaseIDs), &ids); err != nil || len(ids) != 2 {
		t.Errorf("BaseIDs = %s", done.BaseIDs)
	}
}

func TestRunCaseInsufficientCredits(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	seedUser(t, db, 2) // case 1 costs 3

	a := seedBase(t, svc, "A", "http://a.example.com/mcp")
	b := seedBase(t, svc, "B", "http://b.example.com/mcp")

	_, err := svc.RunCase(context.Background(), testWallet, 1, []uint{a.ID, b.ID}, "{}")
	if !errors.Is(err, ErrInsufficientCredits) {
		t.Errorf("err = %v, want ErrInsufficientCredits", err)
	}
}

func TestRunCaseAutoInputFailureBurnsNoCredits(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	seedUser(t, db, 10)

	// Unreachable MCP endpoints, no BaseURL fallback.
	a := seedBase(t, svc, "A", "http://127.0.0.1:1/mcp")
	b := seedBase(t, svc, "B", "http://127.0.0.1:1/mcp")

	_, err := svc.RunCase(context.Background(), testWallet, 1, []uint{a.ID, b.ID}, "")
	if !errors.Is(err, ErrInputUnavailable) {
		t.Fatalf("err = %v, want ErrInputUnavailable", err)
	}

	var user models.User
	if err := db.Where("wallet_address = ?", testWallet).First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if user.Credits != 10 {
		t.Errorf("credits = %d, want 10 (failed introspection must not charge)", user.Credits)
	}
}

func TestRunCase2AutoInputFromFakeMCPServers(t *testing.T) {
	db := testutil.NewTestDB(t)
	opps := `{"opportunities":[{"name":"Orders","description":"order ops","covers":["MCP list_orders"],"est_tools":1}]}`
	svc := NewService(db, &fakeAI{out: opps}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	seedUser(t, db, 10)

	srvA := fakeMCPServer(t, "proj-a", []map[string]any{
		{"name": "list_orders", "description": "List orders", "inputSchema": map[string]any{"type": "object"}},
	}, nil)
	defer srvA.Close()
	srvB := fakeMCPServer(t, "proj-b", []map[string]any{
		{"name": "list_orders", "description": "List orders", "inputSchema": map[string]any{"type": "object"}},
		{"name": "list_users", "description": "List users", "inputSchema": map[string]any{"type": "object"}},
	}, nil)
	defer srvB.Close()

	a := seedBase(t, svc, "A", srvA.URL)
	b := seedBase(t, svc, "B", srvB.URL)

	run, err := svc.RunCase(context.Background(), testWallet, 2, []uint{a.ID, b.ID}, "")
	if err != nil {
		t.Fatalf("RunCase: %v", err)
	}
	done := waitRun(t, svc, run.ID)
	if done.Status != "success" {
		t.Fatalf("status = %s, output = %s", done.Status, done.OutputJSON)
	}

	var out case2Output
	if err := json.Unmarshal([]byte(done.OutputJSON), &out); err != nil {
		t.Fatalf("output parse: %v", err)
	}
	if len(out.MergedEndpoints) != 2 {
		t.Errorf("merged = %+v, want 2", out.MergedEndpoints)
	}
	for _, m := range out.MergedEndpoints {
		if m.Path == "list_orders" && len(m.Sources) != 2 {
			t.Errorf("list_orders sources = %v, want both projects", m.Sources)
		}
	}
	if len(out.MCPOpportunities) != 1 {
		t.Errorf("opportunities = %+v", out.MCPOpportunities)
	}
}

func TestCheckBaseRecordsStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	seedUser(t, db, 10)

	srv := fakeMCPServer(t, "live-proj", []map[string]any{
		{"name": "ping", "description": "Ping", "inputSchema": map[string]any{"type": "object"}},
	}, nil)
	defer srv.Close()

	online := seedBase(t, svc, "Live", srv.URL)
	detail, err := svc.CheckBase(context.Background(), online.ID, testWallet)
	if err != nil {
		t.Fatalf("CheckBase: %v", err)
	}
	if detail.LastStatus != "online" || detail.Profile == nil {
		t.Errorf("live check = %s, profile=%v", detail.LastStatus, detail.Profile)
	}

	dead := seedBase(t, svc, "Dead", "http://127.0.0.1:1/mcp")
	detail, err = svc.CheckBase(context.Background(), dead.ID, testWallet)
	if err != nil {
		t.Fatalf("CheckBase dead: %v", err)
	}
	if detail.LastStatus != "offline" {
		t.Errorf("dead check = %s, want offline", detail.LastStatus)
	}
}

func TestAttestRun(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: `{"Case":1,"result":{}}`}, "test-key")
	seedUser(t, db, 10)

	a := seedBase(t, svc, "A", "http://a.example.com/mcp")
	b := seedBase(t, svc, "B", "http://b.example.com/mcp")

	run, err := svc.RunCase(context.Background(), testWallet, 1, []uint{a.ID, b.ID},
		`{"projects":[{"name":"A","features":[]},{"name":"B","features":[]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	done := waitRun(t, svc, run.ID)

	// Chain disabled → 501-mapped sentinel.
	if _, err := svc.AttestRun(context.Background(), done.ID, testWallet); !errors.Is(err, ErrChainDisabled) {
		t.Errorf("attest without chain err = %v", err)
	}

	svc.SetOnchain(&fakeAttester{tx: "0xabc"})
	attested, err := svc.AttestRun(context.Background(), done.ID, testWallet)
	if err != nil {
		t.Fatalf("AttestRun: %v", err)
	}
	if attested.AttestTx != "0xabc" || attested.AttestHash == "" || attested.AttestedAt == nil {
		t.Errorf("attest fields = %+v", attested)
	}
}

type fakeAttester struct{ tx string }

func (f *fakeAttester) RegisterAgreement(_ context.Context, _ uint, _ [32]byte, _, _ common.Address) (string, error) {
	return f.tx, nil
}
