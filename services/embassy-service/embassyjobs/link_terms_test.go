package embassyjobs

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/require"
)

func TestLinkTermsCanonical(t *testing.T) {
	terms := LinkTerms{2, []string{"erp/tax", "erp/find", "erp/tax"}, 60, 2000000000}
	raw, h, err := terms.Canonical()
	require.NoError(t, err)
	require.Equal(t, `{"callsPerHour":60,"tools":["erp/find","erp/tax"],"v":2,"validUntil":2000000000}`, raw)
	require.NotEqual(t, chain.ScopeHash(terms.Tools), h)
	_, valid, err := DecodeScope(raw, chaintq.HashHex(h))
	require.NoError(t, err)
	require.Equal(t, terms.ValidUntil, valid.ValidUntil)
	for _, bad := range []string{strings.Replace(raw, "60", "61", 1), strings.Replace(raw, "2000", "2001", 1), strings.Replace(raw, "tax", "fee", 1)} {
		_, _, err := DecodeScope(bad, chaintq.HashHex(h))
		require.Error(t, err)
	}
}

func TestRollingAcceptance(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 8, 59, 59, 0, time.UTC)
	clock := func() time.Time { return now }
	expiry := now.Add(2 * time.Hour)
	raw, h, err := (LinkTerms{2, []string{"erp/find"}, 1, expiry.Unix()}).Canonical()
	require.NoError(t, err)
	for _, version := range []uint32{1, 2} {
		require.NoError(t, db.Create(&models.EmbassyLinkScope{FromNode: peerB.Hex(), ToNode: selfA.Hex(), Kind: models.EmbassyScopeAgreed, LinkVersion: version, ScopeHash: chaintq.HashHex(h), ToolsJSON: raw}).Error)
	}
	a := Activities{DB: db, Self: selfA, Scopes: &DBScopeProvider{DB: db}}
	job := func(id string, version uint32) *models.EmbassyJob {
		r := &models.EmbassyJob{JobID: &id, Peer: peerB.Hex(), Direction: models.EmbassyJobIn, State: models.EmbassyJobWaitingApproval, LinkVersion: version}
		require.NoError(t, db.Create(r).Error)
		return r
	}
	check := func(r *models.EmbassyJob, want chain.ReasonCode) {
		code, err := a.reserve(ctx, r, clock)
		require.NoError(t, err)
		require.Equal(t, uint8(want), code)
	}
	first, second := job("1", 1), job("2", 2)
	check(first, 0)
	check(first, 0)
	now = now.Add(time.Second)
	check(second, chain.ReasonQuota)
	require.NoError(t, db.Model(first).Update("state", models.EmbassyJobCancelled).Error)
	check(second, 0)
	require.NoError(t, db.Model(second).Update("state", models.EmbassyJobFailed).Error)
	third := job("3", 2)
	now = now.Add(time.Hour - time.Second)
	check(third, chain.ReasonQuota)
	now = now.Add(time.Second)
	check(third, 0)
	require.NoError(t, db.Model(third).Update("state", models.EmbassyJobRejected).Error)
	check(job("4", 2), 0)
	now = expiry
	check(job("5", 2), chain.ReasonLink)
}

func TestTwoNodesNegotiateTerms(t *testing.T) {
	ctx := context.Background()
	a, b := &LinksService{DB: testutil.NewTestDB(t), Self: selfA, Chain: &recChain{}}, &LinksService{DB: testutil.NewTestDB(t), Self: peerB, Chain: &recChain{}}
	req := LinkRequest{Tools: []string{"erp/read"}, Terms: &LinkTerms{V: 2, CallsPerHour: 60, ValidUntil: time.Now().Add(time.Hour).Unix()}}
	proposed, err := a.Do(ctx, "operator", chaintq.LinkOpPropose, peerB.Hex(), req)
	require.NoError(t, err)
	req.Terms.Tools = req.Tools
	_, h, err := req.Terms.Canonical()
	require.NoError(t, err)
	require.Equal(t, chaintq.HashHex(h), proposed.ScopeHash)
	data, _ := hashArgs.Pack(h)
	for _, node := range []*LinksService{a, b} {
		require.NoError(t, chaintq.RecordLinkEvents(node.DB, node.Self)(ctx, linkLog(chain.TopicLinkProposed, selfA, peerB, 1, data)))
	}
	_, err = b.Do(ctx, "operator", chaintq.LinkOpAccept, selfA.Hex(), LinkRequest{Tools: req.Tools})
	require.Error(t, err, "v1 acceptance cannot drop the agreed conditions")
	req.Terms.CallsPerHour = 12
	_, err = b.Do(ctx, "operator", chaintq.LinkOpAccept, selfA.Hex(), req)
	require.Error(t, err)
	_, err = b.Do(ctx, "operator", chaintq.LinkOpCounter, selfA.Hex(), req)
	require.NoError(t, err)
	_, h, err = req.Terms.Canonical()
	require.NoError(t, err)
	data, _ = hashArgs.Pack(h)
	for _, node := range []*LinksService{a, b} {
		require.NoError(t, chaintq.RecordLinkEvents(node.DB, node.Self)(ctx, linkLog(chain.TopicLinkCountered, selfA, peerB, 2, data)))
	}
	_, err = a.Do(ctx, "operator", chaintq.LinkOpAcceptCounter, peerB.Hex(), req)
	require.NoError(t, err)
	data, _ = activatedArgs.Pack(h, uint32(1))
	for _, node := range []*LinksService{a, b} {
		require.NoError(t, chaintq.RecordLinkEvents(node.DB, node.Self)(ctx, linkLog(chain.TopicLinkActivated, selfA, peerB, 3, data)))
		views, err := node.List(ctx)
		require.NoError(t, err)
		require.Len(t, views, 1)
		require.Equal(t, req.Terms, views[0].AgreedTerms)
		require.Equal(t, req.Tools, views[0].EffectiveTools)
	}
}

func TestRollingAcceptanceLastSlot(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	raw, h, err := (LinkTerms{2, []string{"erp/read"}, 1, now.Add(time.Hour).Unix()}).Canonical()
	require.NoError(t, err)
	require.NoError(t, db.Create(&models.EmbassyLinkScope{FromNode: peerB.Hex(), ToNode: selfA.Hex(), Kind: models.EmbassyScopeAgreed, LinkVersion: 1, ScopeHash: chaintq.HashHex(h), ToolsJSON: raw}).Error)
	a := Activities{DB: db, Self: selfA, Scopes: &DBScopeProvider{DB: db}}
	type result struct {
		reason uint8
		err    error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for _, id := range []string{"first", "second"} {
		job := &models.EmbassyJob{JobID: &id, Peer: peerB.Hex(), Direction: models.EmbassyJobIn, State: models.EmbassyJobWaitingApproval, LinkVersion: 1}
		require.NoError(t, db.Create(job).Error)
		go func() {
			<-start
			reason, err := a.reserve(ctx, job, func() time.Time { return now })
			results <- result{reason, err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.ElementsMatch(t, []uint8{0, uint8(chain.ReasonQuota)}, []uint8{first.reason, second.reason})
	var stamps []time.Time
	require.NoError(t, usage(db, peerB.Hex(), now).Order("quota_at").Pluck("quota_at", &stamps).Error)
	require.Len(t, stamps, 1)
	require.True(t, stamps[0].Equal(now))
}
