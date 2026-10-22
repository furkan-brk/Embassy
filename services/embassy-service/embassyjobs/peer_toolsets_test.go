package embassyjobs

import (
	"context"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// seedActiveOutLink mirrors "selfA proposed, peerB accepted" with the given
// agreed tool list, the same way the chain listener would.
func seedActiveOutLink(t *testing.T, db *gorm.DB, ls *LinksService, tools []string) {
	t.Helper()
	ctx := context.Background()
	rec := chaintq.RecordLinkEvents(db, selfA)
	h := chain.ScopeHash(tools)
	require.NoError(t, ls.saveList(ctx, selfA, peerB, h, tools))
	d, _ := hashArgs.Pack(h)
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkProposed, selfA, peerB, 1, d)))
	d, _ = activatedArgs.Pack(h, uint32(1))
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkActivated, selfA, peerB, 2, d)))
}

func peerToolSet(t *testing.T, db *gorm.DB) (models.ToolSet, []models.ToolDef) {
	t.Helper()
	var ts models.ToolSet
	require.NoError(t, db.Where("slug = ?", peerToolSetSlug(peerB.Hex())).Take(&ts).Error)
	var defs []models.ToolDef
	require.NoError(t, db.Where("tool_set_id = ?", ts.ID).Order("name").Find(&defs).Error)
	return ts, defs
}

func TestSyncPeerToolSets_MirrorsAnActiveOutboundLinkAndIsFree(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ls := &LinksService{DB: db, Self: selfA}
	seedActiveOutLink(t, db, ls, []string{"crm/list", "crm/get"})

	require.NoError(t, ls.SyncPeerToolSets(ctx))
	ts, defs := peerToolSet(t, db)

	require.Equal(t, models.ToolSetKindEmbassyPeer, ts.Kind)
	require.Equal(t, "published", ts.Visibility, "every wallet of the node may see it; agents still need a grant")
	require.Equal(t, peerBaseScheme+peerB.Hex(), ts.BaseURL)
	require.Equal(t, selfA.Hex(), ts.OwnerWallet)
	require.Equal(t, "active", ts.Status)
	require.Zero(t, ts.SpendCost, "federation between institutions is free; GORM's default:1 must not leak in")
	require.True(t, strings.HasPrefix(ts.Slug, "peer-"))
	require.Len(t, ts.Slug, len("peer-")+40, "the FULL address, so a vanity prefix cannot claim another node's slug")

	require.Len(t, defs, 2)
	require.Equal(t, toolCallRemote, defs[0].Name)
	require.Equal(t, toolGetJob, defs[1].Name)
	require.Contains(t, defs[0].Description, "crm/get, crm/list", "the allowed tools, sorted")
	for _, d := range defs {
		require.Equal(t, "active", d.Status)
		require.JSONEq(t, map[string]string{toolCallRemote: callRemoteSchema, toolGetJob: getJobSchema}[d.Name], d.InputSchema)
	}
}

func TestSyncPeerToolSets_IsIdempotentAndFollowsTheScope(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ls := &LinksService{DB: db, Self: selfA}
	seedActiveOutLink(t, db, ls, []string{"crm/get"})

	require.NoError(t, ls.SyncPeerToolSets(ctx))
	require.NoError(t, ls.SyncPeerToolSets(ctx))
	var n int64
	db.Model(&models.ToolSet{}).Where("kind = ?", models.ToolSetKindEmbassyPeer).Count(&n)
	require.EqualValues(t, 1, n)
	db.Model(&models.ToolDef{}).Count(&n)
	require.EqualValues(t, 2, n, "no duplicate tool rows")

	// A manual price change (or a stale row from before the fix) is repaired.
	ts, _ := peerToolSet(t, db)
	require.NoError(t, db.Model(&ts).Update("spend_cost", 5).Error)
	require.NoError(t, ls.SyncPeerToolSets(ctx))
	ts, _ = peerToolSet(t, db)
	require.Zero(t, ts.SpendCost)
}

func TestSyncPeerToolSets_RevokedLinkDeactivatesTheTools(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ls := &LinksService{DB: db, Self: selfA}
	seedActiveOutLink(t, db, ls, []string{"crm/get"})
	require.NoError(t, ls.SyncPeerToolSets(ctx))

	require.NoError(t, db.Model(&models.EmbassyLink{}).
		Where("from_node = ? AND to_node = ?", selfA.Hex(), peerB.Hex()).Update("state", "revoked").Error)
	require.NoError(t, ls.SyncPeerToolSets(ctx))

	ts, defs := peerToolSet(t, db)
	require.Equal(t, "inactive", ts.Status)
	for _, d := range defs {
		require.Equal(t, "inactive", d.Status, "the tool vanishes with the link (the executor needs an active def)")
	}

	// Re-linking brings them back.
	require.NoError(t, db.Model(&models.EmbassyLink{}).
		Where("from_node = ? AND to_node = ?", selfA.Hex(), peerB.Hex()).Update("state", "active").Error)
	require.NoError(t, ls.SyncPeerToolSets(ctx))
	ts, defs = peerToolSet(t, db)
	require.Equal(t, "active", ts.Status)
	require.Equal(t, "active", defs[0].Status)
}

func TestSyncPeerToolSets_IgnoresInboundLinksAndNeverTouchesOtherKinds(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ls := &LinksService{DB: db, Self: selfA}

	// An inbound link (peerB → selfA) must not become a callable peer toolset.
	require.NoError(t, db.Create(&models.EmbassyLink{FromNode: peerB.Hex(), ToNode: selfA.Hex(), State: "active", Version: 1}).Error)
	require.NoError(t, ls.SyncPeerToolSets(ctx))
	var n int64
	db.Model(&models.ToolSet{}).Count(&n)
	require.Zero(t, n)

	// Someone else already owns the slug with a different kind: left alone.
	require.NoError(t, db.Create(&models.EmbassyLink{FromNode: selfA.Hex(), ToNode: peerB.Hex(), State: "active", Version: 1}).Error)
	squat := models.ToolSet{Slug: peerToolSetSlug(peerB.Hex()), Name: "mine", OwnerWallet: "0xother",
		BaseURL: "https://example.test", Kind: "openapi", Status: "active", Visibility: "private", RevisionID: 1}
	require.NoError(t, db.Create(&squat).Error)
	require.NoError(t, ls.SyncPeerToolSets(ctx))

	var after models.ToolSet
	require.NoError(t, db.First(&after, squat.ID).Error)
	require.Equal(t, "openapi", after.Kind)
	require.Equal(t, "mine", after.Name)
	require.Equal(t, "https://example.test", after.BaseURL)
	db.Model(&models.ToolDef{}).Where("tool_set_id = ?", squat.ID).Count(&n)
	require.Zero(t, n, "no tools were attached to a toolset that is not ours")
}

func TestDescribeCallRemote_BoundsAHugeScope(t *testing.T) {
	var many []string
	for i := 0; i < peerDescribeMax+10; i++ {
		many = append(many, "t/tool"+strings.Repeat("x", i%3)+string(rune('a'+i%26)))
	}
	d := describeCallRemote(many)
	require.Contains(t, d, "(and 10 more)")
	require.Contains(t, describeCallRemote(nil), "not known on this node")
}
