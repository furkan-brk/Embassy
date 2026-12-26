package notify

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type resolveRecPublisher struct {
	recPublisher
	resolved []ResolvedEvent
}

func (p *resolveRecPublisher) PublishedResolved(_ context.Context, ev ResolvedEvent) {
	p.mu.Lock()
	p.resolved = append(p.resolved, ev)
	p.mu.Unlock()
}

func sendApproval(t *testing.T, db *gorm.DB, wallet, ref, key string) models.NotificationEvent {
	t.Helper()
	sent, err := Send(context.Background(), db, Event{
		Wallet: wallet, Category: CategoryApprovals, Kind: "legend.approval_required",
		Title: "Waiting", SourceRef: ref, Dedup: DedupKey(key),
		Actions: []Action{{ID: "approve", Label: "Approve", Style: "primary"}},
	})
	require.NoError(t, err)
	require.True(t, sent)
	rows := inbox(t, db, wallet)
	return rows[len(rows)-1]
}

func TestResolve_ResolvesMatchingRowsMarksReadAndPublishes(t *testing.T) {
	db := testutil.NewTestDB(t)
	pub := &resolveRecPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })

	a := sendApproval(t, db, "0xowner", "legend_execution:7", "a")
	b := sendApproval(t, db, "0xowner", "legend_execution:7", "b")
	other := sendApproval(t, db, "0xowner", "legend_execution:8", "c")
	foreign := sendApproval(t, db, "0xother", "legend_execution:7", "d")
	// Same record, different kind: untouched when kind is given.
	_, err := Send(context.Background(), db, Event{Wallet: "0xowner", Category: CategoryRuns,
		Kind: "legend.run_completed", Title: "Done", SourceRef: "legend_execution:7", Dedup: DedupNone()})
	require.NoError(t, err)

	ids, err := Resolve(context.Background(), db, " 0xOWNER ", "legend_execution:7", "legend.approval_required", ResolutionApproved)
	require.NoError(t, err)
	assert.ElementsMatch(t, []uint{a.ID, b.ID}, ids)

	for _, r := range inbox(t, db, "0xowner") {
		switch r.ID {
		case a.ID, b.ID:
			require.NotNil(t, r.ResolvedAt)
			assert.Equal(t, ResolutionApproved, r.Resolution)
			assert.NotNil(t, r.ReadAt, "resolving marks the row read")
		case other.ID:
			assert.Nil(t, r.ResolvedAt)
		default: // the run_completed row
			assert.Nil(t, r.ResolvedAt)
			assert.Nil(t, r.ReadAt)
		}
	}
	f := inbox(t, db, "0xother")[0]
	assert.Equal(t, foreign.ID, f.ID)
	assert.Nil(t, f.ResolvedAt, "other wallets are never touched")

	require.Len(t, pub.resolved, 1)
	assert.Equal(t, "0xowner", pub.resolved[0].Wallet)
	assert.Equal(t, ResolutionApproved, pub.resolved[0].Resolution)
	assert.ElementsMatch(t, []uint{a.ID, b.ID}, pub.resolved[0].IDs)
	raw, err := json.Marshal(ResolvedEvent{Wallet: "0xowner", IDs: []uint{3}, Resolution: "approved"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"ids":[3],"resolution":"approved"}`, string(raw), "wallet is routing, not payload")
}

func TestResolve_FirstResolutionWinsAndSecondCallIsNoop(t *testing.T) {
	db := testutil.NewTestDB(t)
	pub := &resolveRecPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })
	sendApproval(t, db, "0xowner", "legend_execution:1", "a")

	_, err := Resolve(context.Background(), db, "0xowner", "legend_execution:1", "", ResolutionRejected)
	require.NoError(t, err)
	ids, err := Resolve(context.Background(), db, "0xowner", "legend_execution:1", "", ResolutionApproved)
	require.NoError(t, err)
	assert.Nil(t, ids)
	assert.Equal(t, ResolutionRejected, inbox(t, db, "0xowner")[0].Resolution)
	assert.Len(t, pub.resolved, 1, "nothing changed, nothing announced")
}

func TestResolve_KeepsEarlierReadAt(t *testing.T) {
	db := testutil.NewTestDB(t)
	row := sendApproval(t, db, "0xowner", "legend_execution:1", "a")
	require.NoError(t, db.Exec("UPDATE notification_events SET read_at = '2020-01-01 00:00:00' WHERE id = ?", row.ID).Error)
	_, err := Resolve(context.Background(), db, "0xowner", "legend_execution:1", "", ResolutionApproved)
	require.NoError(t, err)
	got := inbox(t, db, "0xowner")[0]
	require.NotNil(t, got.ReadAt)
	assert.Equal(t, 2020, got.ReadAt.Year())
}

func TestResolve_Validation(t *testing.T) {
	db := testutil.NewTestDB(t)
	_, err := Resolve(context.Background(), nil, "0xa", "r", "", "approved")
	assert.ErrorIs(t, err, ErrNilDB)
	_, err = Resolve(context.Background(), db, " ", "r", "", "approved")
	assert.ErrorIs(t, err, ErrWalletRequired)
	_, err = Resolve(context.Background(), db, "0xa", " ", "", "approved")
	assert.ErrorIs(t, err, ErrSourceRefRequired)
	_, err = Resolve(context.Background(), db, "0xa", "r", "", " ")
	assert.ErrorIs(t, err, ErrResolutionRequired)
	ids, err := Resolve(context.Background(), db, "0xa", "r", "", "approved")
	require.NoError(t, err)
	assert.Nil(t, ids)
}

type panicResolvePublisher struct{ panicPublisher }

func (panicResolvePublisher) PublishedResolved(context.Context, ResolvedEvent) { panic("boom") }

func TestPublishResolved_SkipsNonResolvePublishersAndContainsPanics(t *testing.T) {
	SetPublisher(&recPublisher{})
	assert.NotPanics(t, func() {
		PublishResolved(context.Background(), ResolvedEvent{Wallet: "0xa", IDs: []uint{1}, Resolution: "approved"})
	})
	SetPublisher(panicResolvePublisher{})
	t.Cleanup(func() { SetPublisher(nil) })
	assert.NotPanics(t, func() {
		PublishResolved(context.Background(), ResolvedEvent{Wallet: "0xa", IDs: []uint{1}, Resolution: "approved"})
	})
}

func TestPanelActionsEnabled_DefaultOnAndPerWallet(t *testing.T) {
	db := testutil.NewTestDB(t)
	assert.True(t, PanelActionsEnabled(db, "0xa", CategoryApprovals))
	disablePref(t, db, "0xa", ChannelPanelActions, CategoryApprovals)
	assert.False(t, PanelActionsEnabled(db, "0xA", CategoryApprovals))
	assert.True(t, PanelActionsEnabled(db, "0xb", CategoryApprovals))
	// The panel switch is not the delivery switch: approvals still arrive.
	assert.True(t, PrefEnabled(db, "0xa", ChannelWeb, CategoryApprovals))
	assert.NotContains(t, Channels(), ChannelPanelActions)
}
