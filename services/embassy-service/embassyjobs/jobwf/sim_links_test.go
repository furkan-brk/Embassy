package jobwf

import (
	"context"
	"errors"
	"github.com/agenttale/embassy-service/embassyjobs"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const operator = "0xop00000000000000000000000000000000000001"

func waitLink(t *testing.T, db *gorm.DB, from, to common.Address, done func(models.EmbassyLink) bool) models.EmbassyLink {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var l models.EmbassyLink
	for time.Now().Before(deadline) {
		l = models.EmbassyLink{}
		if db.Where("from_node = ? AND to_node = ?", from.Hex(), to.Hex()).Take(&l).Error == nil && done(l) {
			return l
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for link mirror %s→%s: %+v", from.Hex(), to.Hex(), l)
	return l
}

// Full #18 path: A proposes through its API → chain-tq → B's mirror shows the
// offer → a mistyped list is refused locally → the right list is accepted →
// both mirrors activate v1 and B's scope row is written for v1 → a wildcard
// auto policy lets the job run with no operator.
func TestSim_LinkNegotiationThenAutoPolicyJob(t *testing.T) {
	s := newSim(t, simOpts{noLink: true, bDBPolicy: true})
	ctx := context.Background()
	tools := []string{"tools/echo", "tools/other"}

	res, err := s.a.links.Do(ctx, operator, chaintq.LinkOpPropose, s.b.addr.Hex(), embassyjobs.LinkRequest{Tools: tools})
	require.NoError(t, err)
	require.NotEmpty(t, res.TxHash)
	waitLink(t, s.b.db, s.a.addr, s.b.addr, func(l models.EmbassyLink) bool { return l.Pending == "proposed" })

	_, err = s.b.links.Do(ctx, operator, chaintq.LinkOpAccept, s.a.addr.Hex(), embassyjobs.LinkRequest{Tools: []string{"tools/echo"}})
	var le *embassyjobs.LinkOpError
	require.True(t, errors.As(err, &le) && le.Code == "scope_mismatch", "err=%v", err)

	_, err = s.b.links.Do(ctx, operator, chaintq.LinkOpAccept, s.a.addr.Hex(), embassyjobs.LinkRequest{Tools: tools})
	require.NoError(t, err)
	lb := waitLink(t, s.b.db, s.a.addr, s.b.addr, func(l models.EmbassyLink) bool { return l.State == "active" })
	waitLink(t, s.a.db, s.a.addr, s.b.addr, func(l models.EmbassyLink) bool { return l.State == "active" })
	require.EqualValues(t, 1, lb.Version)
	eff, err := (&embassyjobs.DBScopeProvider{DB: s.b.db}).EffectiveScope(ctx, s.a.addr, s.b.addr, 1)
	require.NoError(t, err)
	require.ElementsMatch(t, tools, eff, "accept wrote embassy_link_scopes for linkVersion 1")

	views, err := s.b.links.List(ctx)
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, embassyjobs.LinkIn, views[0].Direction)
	require.ElementsMatch(t, tools, views[0].AgreedTools)

	_, err = s.b.pol.Put(ctx, operator, embassyjobs.PolicyInputRule{Peer: "*", Tool: "*", Mode: "auto"})
	require.NoError(t, err)
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.True(t, r.ResultOK)
	require.Equal(t, 1, s.b.runner.count())
	in := s.inboundRow(models.EmbassyJobCompleted)
	require.Empty(t, in.DecidedBy, "no operator involved")

	var audits int64
	s.b.db.Model(&models.EmbassyAudit{}).Where("action = ? AND result = ?", embassyjobs.AuditJobPolicy, "auto").Count(&audits)
	require.EqualValues(t, 1, audits)
}

// A deny rule rejects with 1 before anyone is asked; the tool never runs.
func TestSim_DenyPolicyRejectsWithoutOperator(t *testing.T) {
	s := newSim(t, simOpts{bDBPolicy: true})
	_, err := s.b.pol.Put(context.Background(), operator, embassyjobs.PolicyInputRule{Peer: s.a.addr.Hex(), Tool: "tools/echo", Mode: "deny"})
	require.NoError(t, err)
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonPolicyScope, r.ReasonCode)
	require.Equal(t, 0, s.b.runner.count())
	in := s.inboundRow(models.EmbassyJobRejected)
	require.NotEqual(t, models.EmbassyJobWaitingApproval, in.State)
}

// Over the per-link rate: reject(2) and B never fetches the blob.
func TestSim_RateLimitedSenderRejectedBeforeFetch(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove(), bLimit: func(db *gorm.DB) embassyjobs.InboundLimiter { return &embassyjobs.DBLimiter{DB: db, RPM: 1} }})
	first := s.submit()
	s.outRow(first.ID, models.EmbassyJobCompleted)
	hits := s.a.hits.Load()
	second := s.submit()
	r := s.outRow(second.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonQuota, r.ReasonCode)
	require.Equal(t, hits, s.a.hits.Load(), "no fetch for the rate-limited job")
	require.Equal(t, 1, s.b.runner.count())
}

// Abuse/load: 100 JobCreated from a sender with no link and 100 from a
// linked sender over its rate limit hit B at once. Nothing is decrypted or
// run for them, the unlinked sender's endpoint is never contacted, at most
// RPM of the limited sender's jobs reach a fetch, every hostile job ends
// rejected, and a legitimate sender is still served.
func TestSim_HostileFloodBoundedAndLegitServed(t *testing.T) {
	const perSender, rpm = 100, 3
	s := newSim(t, simOpts{bDBPolicy: true, bLimit: func(db *gorm.DB) embassyjobs.InboundLimiter {
		return &embassyjobs.DBLimiter{DB: db, RPM: rpm, MaxOpenPerPeer: rpm, MaxOpenTotal: 16}
	}})
	ctx := context.Background()
	_, err := s.b.pol.Put(ctx, operator, embassyjobs.PolicyInputRule{Peer: s.a.addr.Hex(), Tool: "*", Mode: "auto"})
	require.NoError(t, err)

	type hostile struct {
		addr common.Address
		mu   sync.Mutex
		jobs map[string]bool
		hits int
	}
	mk := func(linked bool) *hostile {
		k, _ := crypto.GenerateKey()
		h := &hostile{addr: crypto.PubkeyToAddress(k.PublicKey), jobs: map[string]bool{}}
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.mu.Lock()
			h.hits++
			h.jobs[r.URL.Query().Get("job")] = true
			h.mu.Unlock()
			http.NotFound(w, r)
		}))
		t.Cleanup(srv.Close)
		s.chain.setNode(h.addr, chain.EmbassyNode{EncPubKey: s.chain.node(s.a.addr).EncPubKey, KeyVersion: 1, Active: true, BlobEndpoint: srv.URL})
		if linked {
			s.chain.activateLink(h.addr, s.b.addr, 1, "tools/echo")
			require.NoError(t, embassyjobs.SaveLinkScope(s.b.db, h.addr, s.b.addr, 1, models.EmbassyScopeAgreed, []string{"tools/echo"}))
		}
		return h
	}
	unlinked, limited := mk(false), mk(true)
	waitLink(t, s.b.db, limited.addr, s.b.addr, func(l models.EmbassyLink) bool { return l.State == "active" })

	start := time.Now()
	for i := 0; i < perSender; i++ {
		s.chain.injectJob(unlinked.addr, s.b.addr, 1, 1, 100, [32]byte{0xA1, byte(i)})
		s.chain.injectJob(limited.addr, s.b.addr, 1, 1, 100, [32]byte{0xB2, byte(i)})
	}
	legit := s.submit()
	r := s.outRow(legit.ID, models.EmbassyJobCompleted)
	require.True(t, r.ResultOK, "legit sender served during the flood")

	count := func(peer common.Address, where string, args ...any) int64 {
		var n int64
		q := s.b.db.Model(&models.EmbassyJob{}).Where("direction = ? AND peer = ?", models.EmbassyJobIn, peer.Hex())
		if where != "" {
			q = q.Where(where, args...)
		}
		require.NoError(t, q.Count(&n).Error)
		return n
	}
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		if count(unlinked.addr, "state = ?", models.EmbassyJobRejected) == perSender &&
			count(limited.addr, "state = ?", models.EmbassyJobRejected) == perSender {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Logf("flood of %d settled in %s", 2*perSender, time.Since(start).Round(time.Millisecond))
	require.EqualValues(t, perSender, count(unlinked.addr, "state = ? AND reason_code = ?", models.EmbassyJobRejected, chain.ReasonLink))
	require.EqualValues(t, 0, count(unlinked.addr, "admitted_at IS NOT NULL OR content_enc <> ''"))
	require.Zero(t, unlinked.hits, "unlinked sender: zero fetches")

	require.EqualValues(t, perSender, count(limited.addr, "state = ?", models.EmbassyJobRejected))
	admitted := count(limited.addr, "admitted_at IS NOT NULL")
	require.LessOrEqual(t, admitted, int64(rpm))
	require.EqualValues(t, int64(perSender)-admitted, count(limited.addr, "reason_code = ?", chain.ReasonQuota))
	limited.mu.Lock()
	require.LessOrEqual(t, len(limited.jobs), rpm, "only admitted jobs ever reach a fetch")
	limited.mu.Unlock()
	require.EqualValues(t, 0, count(limited.addr, "content_enc <> ''"), "nothing decrypted for hostile jobs")
	require.Equal(t, 1, s.b.runner.count(), "only the legit job ran")
}
