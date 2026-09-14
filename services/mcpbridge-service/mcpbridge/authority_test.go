package mcpbridge

// authority_test.go covers the v3.67 agent-authority layer: dry-run previews,
// upstream resync, allow-list edits, and the grant model's core promise — a
// grant only ever NARROWS, and an agent with no grant is refused before any
// credit is touched.

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
)

// TestIntrospectMCPDryRunWritesNothing: previewing an upstream must not create
// a ToolSet or any ToolDef — the whole point of dry_run is a look before the
// commit.
func TestIntrospectMCPDryRunWritesNothing(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})

	profile, err := svc.IntrospectMCP(context.Background(), srv.URL, "", "Bearer sekret")
	if err != nil {
		t.Fatalf("IntrospectMCP: %v", err)
	}
	if len(profile.Tools) != 2 {
		t.Errorf("tools = %d, want 2", len(profile.Tools))
	}
	if profile.Transport == "" {
		t.Error("preview must report the resolved transport")
	}

	var toolsets, defs int64
	db.Model(&models.ToolSet{}).Count(&toolsets)
	db.Model(&models.ToolDef{}).Count(&defs)
	if toolsets != 0 || defs != 0 {
		t.Errorf("dry run wrote to the DB: %d toolsets, %d tool defs", toolsets, defs)
	}
}

// TestImportPinsTransport: import records the transport auto-detection
// resolved so later calls skip the trial-and-error.
func TestImportPinsTransport(t *testing.T) {
	svc, _ := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := importNativeToolSet(t, svc, srv.URL, nil)
	if ts.McpTransport == "" {
		t.Fatal("McpTransport not persisted at import")
	}
}

// TestResyncMCPAddsAndDeactivates: a tool that appears upstream is added; one
// that disappears is marked inactive but NEVER deleted (call logs and grants
// reference it by name).
func TestResyncMCPAddsAndDeactivates(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, defs := importNativeToolSet(t, svc, srv.URL, nil)
	if len(defs) != 2 {
		t.Fatalf("imported %d defs, want 2", len(defs))
	}

	// Seed a stale tool that the upstream has never heard of.
	stale := models.ToolDef{ToolSetID: ts.ID, Name: "board_delete", InputSchema: emptyInputSchema, Status: "active"}
	if err := db.Create(&stale).Error; err != nil {
		t.Fatalf("seed stale def: %v", err)
	}

	// Non-owner is refused.
	if _, _, err := svc.ResyncMCP("0xother", ts.Slug); err != ErrForbidden {
		t.Errorf("non-owner resync err = %v, want ErrForbidden", err)
	}

	added, deactivated, err := svc.ResyncMCP("0xowner", ts.Slug)
	if err != nil {
		t.Fatalf("ResyncMCP: %v", err)
	}
	if added != 0 {
		t.Errorf("added = %d, want 0 (upstream unchanged)", added)
	}
	if deactivated != 1 {
		t.Errorf("deactivated = %d, want 1", deactivated)
	}

	var got models.ToolDef
	if err := db.First(&got, stale.ID).Error; err != nil {
		t.Fatalf("stale def was deleted, must only be deactivated: %v", err)
	}
	if got.Status != "inactive" {
		t.Errorf("stale def status = %q, want inactive", got.Status)
	}

	// Existing tools keep their upstream description (refreshed, not dropped).
	var live models.ToolDef
	if err := db.Where("tool_set_id = ? AND name = ?", ts.ID, "board_create").First(&live).Error; err != nil {
		t.Fatalf("board_create missing after resync: %v", err)
	}
	if live.Status != "active" || live.Description != "Create a board" {
		t.Errorf("board_create = %+v, want active with refreshed description", live)
	}
}

// TestUpdateEnabledTools: the allow-list can be narrowed and cleared, and only
// the owner may do it.
func TestUpdateEnabledTools(t *testing.T) {
	svc, _ := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := importNativeToolSet(t, svc, srv.URL, nil)

	if err := svc.UpdateEnabledTools("0xother", ts.Slug, []string{"board_list"}); err != ErrForbidden {
		t.Errorf("non-owner update err = %v, want ErrForbidden", err)
	}
	if err := svc.UpdateEnabledTools("0xowner", ts.Slug, []string{"board_list"}); err != nil {
		t.Fatalf("UpdateEnabledTools: %v", err)
	}
	got, _, err := svc.GetBySlug(ts.Slug)
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	if toolEnabled(got, "board_create") {
		t.Error("board_create should be excluded by the new allow-list")
	}
	if !toolEnabled(got, "board_list") {
		t.Error("board_list should stay enabled")
	}

	// Empty list clears the restriction.
	if err := svc.UpdateEnabledTools("0xowner", ts.Slug, nil); err != nil {
		t.Fatalf("clear allow-list: %v", err)
	}
	got, _, _ = svc.GetBySlug(ts.Slug)
	if !toolEnabled(got, "board_create") {
		t.Error("cleared allow-list must re-enable every tool")
	}
}

// TestAgentToolSetsZeroMatchesListToolSets: agentID 0 is "no agent context"
// and must be bit-for-bit the pre-grant listing.
func TestAgentToolSetsZeroMatchesListToolSets(t *testing.T) {
	svc, _ := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	importNativeToolSet(t, svc, srv.URL, nil)

	for _, wallet := range []string{"", "0xowner", "0xother"} {
		want, err := svc.ListToolSets(wallet)
		if err != nil {
			t.Fatalf("ListToolSets(%q): %v", wallet, err)
		}
		got, err := svc.AgentToolSets(wallet, 0)
		if err != nil {
			t.Fatalf("AgentToolSets(%q, 0): %v", wallet, err)
		}
		if len(got) != len(want) {
			t.Errorf("wallet %q: AgentToolSets = %d sets, ListToolSets = %d", wallet, len(got), len(want))
		}
	}
}

// TestEffectiveToolsNeverWidens: a grant listing a tool the ToolSet excludes
// does not make it callable.
func TestEffectiveToolsNeverWidens(t *testing.T) {
	ts := &models.ToolSet{EnabledTools: `["a","b"]`}
	grant := &models.AgentToolSetGrant{EnabledTools: `["b","c"]`}

	if !CanCallTool(ts, grant, "b") {
		t.Error("b is in both lists and must be callable")
	}
	if CanCallTool(ts, grant, "c") {
		t.Error("c is only in the grant — a grant must never widen the toolset")
	}
	if CanCallTool(ts, grant, "a") {
		t.Error("a is excluded by the grant's narrowing")
	}

	// Both empty means unrestricted.
	if !CanCallTool(&models.ToolSet{}, &models.AgentToolSetGrant{}, "anything") {
		t.Error("two empty allow-lists mean every tool is callable")
	}
	// A corrupt list fails closed.
	if CanCallTool(&models.ToolSet{EnabledTools: `{`}, nil, "a") {
		t.Error("corrupt allow-list must fail closed")
	}
}

// grantedToolSet imports a published toolset and returns it with its defs.
func publishedNativeToolSet(t *testing.T, svc *Service, url string) (*models.ToolSet, []models.ToolDef) {
	t.Helper()
	ts, _ := importNativeToolSet(t, svc, url, nil)
	if _, err := svc.Publish("0xowner", ts.Slug, false); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	return svc.mustGet(t, ts.Slug)
}

func (s *Service) mustGet(t *testing.T, slug string) (*models.ToolSet, []models.ToolDef) {
	t.Helper()
	ts, defs, err := s.GetBySlug(slug)
	if err != nil {
		t.Fatalf("GetBySlug(%s): %v", slug, err)
	}
	return ts, defs
}

// TestUngrantedAgentIsRefusedBeforeQuota: an agent without a grant must be
// refused before the quota and spend gate — no credit consumed, no charge, and
// no upstream call.
func TestUngrantedAgentIsRefusedBeforeQuota(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, defs := publishedNativeToolSet(t, svc, srv.URL)

	// Caller has credits, so a refusal here can only come from the grant check.
	if err := db.Create(&models.User{WalletAddress: "0xcaller", Credits: 100}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 42)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !res.IsError {
		t.Fatal("ungranted agent must be refused")
	}
	if fake.calls != 0 {
		t.Errorf("upstream was called %d time(s) despite refusal", fake.calls)
	}
	var user models.User
	db.Where("wallet_address = ?", "0xcaller").First(&user)
	if user.Credits != 100 {
		t.Errorf("credits = %d, want 100 — a refused call must never be charged", user.Credits)
	}
	var logs int64
	db.Model(&models.ToolCallLog{}).Count(&logs)
	if logs != 0 {
		t.Errorf("refusal wrote %d call log row(s); the early-exit path logs none", logs)
	}
}

// TestGrantLifecycle: granting opens access, the grant's own list narrows it,
// and revoking closes it again.
func TestGrantLifecycle(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, defs := publishedNativeToolSet(t, svc, srv.URL)
	if err := db.Create(&models.User{WalletAddress: "0xcaller", Credits: 100}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	exec := NewExecutor(svc, LocalSpendGate{})
	ctx := context.Background()

	// No agentOwner lookup is wired, so the fail-safe requires toolset
	// ownership: the owner may grant, a stranger may not.
	if _, err := svc.CreateAgentGrant(ctx, "0xcaller", 42, ts.Slug, nil); err != ErrForbidden {
		t.Errorf("non-owner grant (no lookup wired) err = %v, want ErrForbidden", err)
	}
	if _, err := svc.CreateAgentGrant(ctx, "0xowner", 42, ts.Slug, []string{"board_list"}); err != nil {
		t.Fatalf("CreateAgentGrant: %v", err)
	}

	// The grant narrows to board_list only.
	res, err := exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_create", map[string]any{"title": "x"}, 42)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !res.IsError {
		t.Error("board_create is outside the grant's list and must be refused")
	}
	if res, err = exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_list", nil, 42); err != nil || res.IsError {
		t.Fatalf("granted tool must run: res=%+v err=%v", res, err)
	}

	// The agent's listing shows exactly the granted toolset.
	sets, err := svc.AgentToolSets("0xowner", 42)
	if err != nil {
		t.Fatalf("AgentToolSets: %v", err)
	}
	if len(sets) != 1 || sets[0].ID != ts.ID {
		t.Fatalf("granted agent sees %+v, want just %q", sets, ts.Slug)
	}
	// A different agent has no grants at all.
	if other, _ := svc.AgentToolSets("0xowner", 43); len(other) != 0 {
		t.Errorf("ungranted agent sees %d toolsets, want 0", len(other))
	}

	// Revoking closes access again.
	if err := svc.DeleteAgentGrant(ctx, "0xowner", 42, ts.Slug); err != nil {
		t.Fatalf("DeleteAgentGrant: %v", err)
	}
	if svc.CanAccess(ts, "0xowner", 42) {
		t.Error("access must be gone after the grant is revoked")
	}
	res, err = exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_list", nil, 42)
	if err != nil {
		t.Fatalf("Call after revoke: %v", err)
	}
	if !res.IsError {
		t.Error("revoked agent must be refused")
	}
}

// TestCreateAgentGrantRefusesInvisibleToolSet: a grant can never reach a
// toolset the granting wallet cannot already see.
func TestCreateAgentGrantRefusesInvisibleToolSet(t *testing.T) {
	svc, _ := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := importNativeToolSet(t, svc, srv.URL, nil) // stays private

	_, err := svc.CreateAgentGrant(context.Background(), "0xstranger", 7, ts.Slug, nil)
	if err != ErrForbidden {
		t.Fatalf("grant on an invisible toolset err = %v, want ErrForbidden", err)
	}
	var count int64
	database.DB.Model(&models.AgentToolSetGrant{}).Count(&count)
	if count != 0 {
		t.Errorf("refused grant still wrote %d row(s)", count)
	}
}

// TestGrantSurvivesOnlyWhileVisible: revoking publication takes the agent's
// access with it even though the grant row is untouched.
func TestGrantSurvivesOnlyWhileVisible(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := publishedNativeToolSet(t, svc, srv.URL)

	if _, err := svc.CreateAgentGrant(context.Background(), "0xowner", 9, ts.Slug, nil); err != nil {
		t.Fatalf("CreateAgentGrant: %v", err)
	}
	// A non-owner wallet acting as the agent sees it while published...
	if !svc.CanAccess(ts, "0xreader", 9) {
		t.Fatal("published + granted must be accessible")
	}
	// ...and loses it the moment it goes private, grant row intact.
	if err := db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).
		Update("visibility", "private").Error; err != nil {
		t.Fatalf("unpublish: %v", err)
	}
	ts, _ = svc.mustGet(t, ts.Slug)
	if svc.CanAccess(ts, "0xreader", 9) {
		t.Error("un-published toolset must not stay reachable through an old grant")
	}
	var count int64
	db.Model(&models.AgentToolSetGrant{}).Count(&count)
	if count != 1 {
		t.Errorf("grant rows = %d, want 1 (visibility change must not delete grants)", count)
	}
}

// TestDefaultToolSetImplicitlyGranted: a platform-default toolset (v3.85) is
// usable by an agent with no grant row at all — no CreateAgentGrant call.
func TestDefaultToolSetImplicitlyGranted(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := publishedNativeToolSet(t, svc, srv.URL)
	if err := db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).
		Update("is_default", true).Error; err != nil {
		t.Fatalf("mark default: %v", err)
	}
	ts, _ = svc.mustGet(t, ts.Slug)

	if !svc.CanAccess(ts, "0xreader", 99) {
		t.Error("a default toolset must be usable by an agent with no grant row")
	}
	sets, err := svc.AgentToolSets("0xreader", 99)
	if err != nil {
		t.Fatalf("AgentToolSets: %v", err)
	}
	if len(sets) != 1 || sets[0].ID != ts.ID {
		t.Fatalf("AgentToolSets = %+v, want just the default toolset", sets)
	}
}

// TestDefaultToolSetExplicitOptOut: an explicit disabled grant lets a wallet
// opt an agent out of a default toolset it would otherwise inherit.
func TestDefaultToolSetExplicitOptOut(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := publishedNativeToolSet(t, svc, srv.URL)
	if err := db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).
		Update("is_default", true).Error; err != nil {
		t.Fatalf("mark default: %v", err)
	}
	ts, _ = svc.mustGet(t, ts.Slug)

	if _, err := svc.CreateAgentGrant(context.Background(), "0xowner", 99, ts.Slug, nil); err != nil {
		t.Fatalf("CreateAgentGrant: %v", err)
	}
	if err := svc.UpdateAgentGrant(context.Background(), "0xowner", 99, ts.Slug, nil, boolPtr(false)); err != nil {
		t.Fatalf("UpdateAgentGrant(disable): %v", err)
	}

	if svc.CanAccess(ts, "0xowner", 99) {
		t.Error("an explicit disabled grant must override a default toolset's implicit access")
	}
	if sets, err := svc.AgentToolSets("0xowner", 99); err != nil || len(sets) != 0 {
		t.Errorf("AgentToolSets after opt-out = %+v, err=%v, want empty", sets, err)
	}
}

// TestDefaultToolSetExplicitEnableIsRedundantButHarmless: an explicit enabled
// grant on a default toolset behaves the same as the implicit default.
func TestDefaultToolSetExplicitEnableIsRedundantButHarmless(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := publishedNativeToolSet(t, svc, srv.URL)
	if err := db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).
		Update("is_default", true).Error; err != nil {
		t.Fatalf("mark default: %v", err)
	}
	ts, _ = svc.mustGet(t, ts.Slug)

	if _, err := svc.CreateAgentGrant(context.Background(), "0xowner", 99, ts.Slug, nil); err != nil {
		t.Fatalf("CreateAgentGrant: %v", err)
	}
	if !svc.CanAccess(ts, "0xowner", 99) {
		t.Error("an explicit enabled grant on a default toolset must still allow access")
	}
}

func boolPtr(b bool) *bool { return &b }
