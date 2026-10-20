package embassy

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// embassyFixture syncs a node and returns its Kind=="embassy" toolset with its
// ToolDefs plus the node-maintenance tools a real embassy also advertises.
func embassyFixture(t *testing.T) (*Service, *gorm.DB, *fakeMCPServer, *models.ToolSet, []models.ToolDef) {
	t.Helper()
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	base := seedMcpBase(t, db, "Grant Node", srv.URL, "")
	require.NoError(t, svc.SyncBase(context.Background(), base, "node-tok", true))
	ts, err := svc.EmbassyToolSet(base.ID)
	require.NoError(t, err)
	for _, name := range []string{"pathfinder_discover", "discover_services", "describe_project"} {
		require.NoError(t, db.Create(&models.ToolDef{
			ToolSetID: ts.ID, Name: name, Status: "active", InputSchema: `{"type":"object","properties":{}}`,
		}).Error)
	}
	require.NoError(t, db.Create(&models.User{WalletAddress: "0xcaller", Credits: 100}).Error)
	return svc, db, fake, ts, embassyDefs(t, db, ts.ID)
}

func toolNames(t *testing.T, s *toolsetSession) []string {
	t.Helper()
	tools, err := s.ListTools(context.Background())
	require.NoError(t, err)
	out := make([]string, 0, len(tools))
	for _, tool := range tools {
		out = append(out, tool.Name)
	}
	return out
}

// pathfinder_discover scans the node's network: the platform may call it, an
// agent (or any MCP client) must not — by default it is neither listed nor callable.
func TestEmbassyNodeMaintenanceToolsAreNotExposedByDefault(t *testing.T) {
	svc, _, fake, ts, defs := embassyFixture(t)
	exec := NewExecutor(svc, LocalSpendGate{})
	sess := &toolsetSession{ts: ts, defs: defs, exec: exec, wallet: "0xowner"}

	names := toolNames(t, sess)
	require.Contains(t, names, "board_list")
	require.Contains(t, names, "describe_project", "the harmless one stays")
	require.NotContains(t, names, "pathfinder_discover")
	require.NotContains(t, names, "discover_services")

	for _, name := range []string{"pathfinder_discover", "discover_services"} {
		res, err := exec.Call(context.Background(), ts, defs, "0xowner", "mcp", name, nil, 0)
		require.NoError(t, err)
		require.True(t, res.IsError, name)
		require.Contains(t, res.Content[0].Text, ErrToolNotEnabled.Error())
	}
	require.Zero(t, atomic.LoadInt32(&fake.calls), "the node must never see the refused calls")
}

// The owner can opt in explicitly; nothing else (a different embassy tool,
// another kind) changes.
func TestEmbassyNodeMaintenanceToolRequiresExplicitAllowList(t *testing.T) {
	svc, db, fake, ts, defs := embassyFixture(t)
	exec := NewExecutor(svc, LocalSpendGate{})

	ts.EnabledTools = `["board_list","pathfinder_discover"]`
	require.NoError(t, db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("enabled_tools", ts.EnabledTools).Error)

	res, err := exec.Call(context.Background(), ts, defs, "0xowner", "mcp", "pathfinder_discover", nil, 0)
	require.NoError(t, err)
	require.False(t, res.IsError, "explicitly allow-listed: %+v", res)
	require.EqualValues(t, 1, atomic.LoadInt32(&fake.calls))

	sess := &toolsetSession{ts: ts, defs: defs, exec: exec, wallet: "0xowner"}
	require.ElementsMatch(t, []string{"board_list", "pathfinder_discover"}, toolNames(t, sess))

	// A corrupt allow-list fails closed, as for every other kind.
	ts.EnabledTools = `not json`
	require.False(t, toolEnabled(ts, "pathfinder_discover"))
	require.False(t, toolEnabled(ts, "board_list"))
}

// The ban is specific to Kind=="embassy": an ordinary toolset that happens to
// have a tool with that name is untouched.
func TestNodeMaintenanceBanIsEmbassyKindOnly(t *testing.T) {
	require.True(t, toolEnabled(&models.ToolSet{Kind: "native_mcp"}, "pathfinder_discover"))
	require.True(t, toolEnabled(&models.ToolSet{Kind: ""}, "pathfinder_discover"))
	require.False(t, toolEnabled(&models.ToolSet{Kind: KindEmbassy}, "pathfinder_discover"))
}

// E9 #14: grants, quota and spend apply to embassy toolsets exactly as to any
// other — an agent with no grant is refused before the quota and spend gate.
func TestEmbassyToolsetGrantQuotaAndSpend(t *testing.T) {
	svc, db, fake, ts, defs := embassyFixture(t)
	ctx := context.Background()
	exec := NewExecutor(svc, LocalSpendGate{})

	// 1. No grant: refused, nothing charged, node untouched.
	res, err := exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_list", nil, 42)
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].Text, "not authorized")
	require.Zero(t, atomic.LoadInt32(&fake.calls))

	// 2. Grant narrowed to board_list: the other tool is refused, this one runs and is charged.
	_, err = svc.CreateAgentGrant(ctx, "0xowner", 42, ts.Slug, []string{"board_list"})
	require.NoError(t, err)
	res, err = exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_create", map[string]any{"title": "x"}, 42)
	require.NoError(t, err)
	require.True(t, res.IsError, "outside the grant's list")
	// Visibility (private → owner only) is enforced by the MCP handler before the
	// executor; publish so a stranger's call can reach the grant/quota layers.
	require.NoError(t, db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("visibility", "published").Error)
	ts.Visibility = "published"
	res, err = exec.Call(ctx, ts, defs, "0xcaller", "mcp", "board_list", nil, 42)
	require.NoError(t, err)
	require.False(t, res.IsError, "%+v", res)
	var user models.User
	require.NoError(t, db.First(&user, "wallet_address = ?", "0xcaller").Error)
	require.EqualValues(t, 99, user.Credits, "one charged call")

	// 3. Quota: once the daily budget is spent the next call is refused before the node.
	require.NoError(t, db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("daily_credit_quota", 1).Error)
	ts.DailyCreditQuota = 1
	before := atomic.LoadInt32(&fake.calls)
	res, err = exec.Call(ctx, ts, defs, "0xcaller", "mcp", "board_list", nil, 42)
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.True(t, strings.Contains(res.Content[0].Text, "quota"), res.Content[0].Text)
	require.Equal(t, before, atomic.LoadInt32(&fake.calls))
}

// A revoked grant closes access again, for embassy toolsets too.
func TestEmbassyToolsetRevokedGrantRefuses(t *testing.T) {
	svc, _, _, ts, defs := embassyFixture(t)
	ctx := context.Background()
	exec := NewExecutor(svc, LocalSpendGate{})

	_, err := svc.CreateAgentGrant(ctx, "0xowner", 7, ts.Slug, nil)
	require.NoError(t, err)
	res, err := exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_list", nil, 7)
	require.NoError(t, err)
	require.False(t, res.IsError, "%+v", res)

	require.NoError(t, svc.DeleteAgentGrant(ctx, "0xowner", 7, ts.Slug))
	res, err = exec.Call(ctx, ts, defs, "0xowner", "mcp", "board_list", nil, 7)
	require.NoError(t, err)
	require.True(t, res.IsError)
}
