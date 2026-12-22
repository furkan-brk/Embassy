package embassyjobs

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// ── Policy precedence ────────────────────────────────────────────────────

func TestDecide_PolicyPrecedence(t *testing.T) {
	peer, other := peerB.Hex(), selfA.Hex()
	r := func(p, tool, mode string) models.EmbassyToolPolicy {
		return models.EmbassyToolPolicy{Peer: p, Tool: tool, Mode: mode}
	}
	cases := []struct {
		name  string
		rules []models.EmbassyToolPolicy
		want  string
	}{
		{"no rule → operator", nil, DecisionRequireApproval},
		{"wildcard auto", []models.EmbassyToolPolicy{r("*", "*", "auto")}, DecisionApprove},
		{"peer beats wildcard", []models.EmbassyToolPolicy{r("*", "crm/get", "auto"), r(peer, "*", "approve")}, DecisionRequireApproval},
		{"peer+tool beats peer+*", []models.EmbassyToolPolicy{r(peer, "*", "approve"), r(peer, "crm/get", "auto")}, DecisionApprove},
		{"*+tool beats *+*", []models.EmbassyToolPolicy{r("*", "*", "approve"), r("*", "crm/get", "auto")}, DecisionApprove},
		{"deny wins over specific auto", []models.EmbassyToolPolicy{r(peer, "crm/get", "auto"), r("*", "*", "deny")}, DecisionReject},
		{"peer deny", []models.EmbassyToolPolicy{r("*", "*", "auto"), r(peer, "crm/get", "deny")}, DecisionReject},
		{"other peer's rule ignored", []models.EmbassyToolPolicy{r(other, "crm/get", "deny")}, DecisionRequireApproval},
		{"other tool's rule ignored", []models.EmbassyToolPolicy{r(peer, "crm/put", "auto")}, DecisionRequireApproval},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := decide(c.rules, peer, "crm/get")
			require.Equal(t, c.want, d.Action)
			if c.want == DecisionReject {
				require.Equal(t, chain.ReasonPolicyScope, d.Reason)
			}
		})
	}

	// Same through the DB, with CRUD validation and audit rows.
	db := testutil.NewTestDB(t)
	ps := &PolicyService{DB: db}
	ctx := context.Background()
	_, err := ps.Put(ctx, "0xop", PolicyInputRule{Peer: "nope", Tool: "*", Mode: "auto"})
	require.ErrorIs(t, err, ErrBadRequest)
	_, err = ps.Put(ctx, "0xop", PolicyInputRule{Peer: "*", Tool: "bad", Mode: "auto"})
	require.ErrorIs(t, err, ErrBadRequest)
	_, err = ps.Put(ctx, "0xop", PolicyInputRule{Peer: "*", Tool: "*", Mode: "maybe"})
	require.ErrorIs(t, err, ErrBadRequest)
	_, err = ps.Put(ctx, "0xop", PolicyInputRule{Peer: strings.ToLower(peer), Tool: "crm/get", Mode: "AUTO"})
	require.NoError(t, err)
	p := &DBPolicy{DB: db}
	d, err := p.Decide(ctx, PolicyInput{From: peerB, Tool: "crm/get"})
	require.NoError(t, err)
	require.Equal(t, DecisionApprove, d.Action)
	row, err := ps.Put(ctx, "0xop", PolicyInputRule{Peer: peer, Tool: "crm/get", Mode: "deny"}) // replace, not duplicate
	require.NoError(t, err)
	rows, _ := ps.List(ctx)
	require.Len(t, rows, 1)
	d, _ = p.Decide(ctx, PolicyInput{From: peerB, Tool: "crm/get"})
	require.Equal(t, DecisionReject, d.Action)
	require.NoError(t, ps.Delete(ctx, "0xop", row.ID))
	require.ErrorIs(t, ps.Delete(ctx, "0xop", row.ID), ErrNotFound)
	var n int64
	db.Model(&models.EmbassyAudit{}).Where("action IN ?", []string{AuditPolicySet, AuditPolicyDelete}).Count(&n)
	require.EqualValues(t, 3, n)
}

// ── Link mirror ──────────────────────────────────────────────────────────

func linkLog(topic common.Hash, from, to common.Address, block uint64, data []byte) types.Log {
	return types.Log{Topics: []common.Hash{topic, common.BytesToHash(from.Bytes()), common.BytesToHash(to.Bytes())},
		Data: data, BlockNumber: block, TxHash: common.BigToHash(big.NewInt(int64(block)))}
}

func TestRecordLinkEvents_MirrorAndVersionedScopes(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	var events []string
	rec := chaintq.RecordLinkEventsWithNotify(db, selfA, func(_ context.Context, kind, hash string) {
		require.NotEmpty(t, hash)
		events = append(events, kind)
	}) // we are B: peerB → selfA
	agreed := []string{"crm/get", "crm/list"}
	grant := []string{"crm/put"}
	ha, hg := chain.ScopeHash(agreed), chain.ScopeHash(grant)
	ls := &LinksService{DB: db, Self: selfA}
	require.NoError(t, ls.saveList(ctx, peerB, selfA, ha, agreed))

	mirror := func() models.EmbassyLink {
		var l models.EmbassyLink
		require.NoError(t, db.Where("from_node = ? AND to_node = ?", peerB.Hex(), selfA.Hex()).Take(&l).Error)
		return l
	}
	scope := func(v uint32) []string {
		s, err := (&DBScopeProvider{DB: db}).EffectiveScope(ctx, peerB, selfA, v)
		require.NoError(t, err)
		return s
	}
	d, _ := hashArgs.Pack(ha)
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkProposed, peerB, selfA, 1, d)))
	l := mirror()
	require.Equal(t, "proposed", l.Pending)
	require.Equal(t, chaintq.HashHex(ha), l.PendingScopeHash)

	d, _ = activatedArgs.Pack(ha, uint32(1))
	act := linkLog(chain.TopicLinkActivated, peerB, selfA, 2, d)
	require.NoError(t, rec(ctx, act))
	l = mirror()
	require.Equal(t, "active", l.State)
	require.EqualValues(t, 1, l.Version)
	require.Equal(t, "none", l.Pending)
	require.ElementsMatch(t, agreed, scope(1), "accepted version gets its scope row")

	// Grant whose list this node never saw: version bumps, agreed carried, grant absent.
	d, _ = activatedArgs.Pack(hg, uint32(2))
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkGrantSet, peerB, selfA, 3, d)))
	require.ElementsMatch(t, agreed, scope(2))
	// Operator attaches the grant list: verified against the mirror's hash.
	_, err := ls.AttachScope(ctx, "0xop", peerB.Hex(), LinkRequest{Kind: "grant", Tools: []string{"crm/other"}})
	var le *LinkOpError
	require.ErrorAs(t, err, &le)
	require.Equal(t, "scope_mismatch", le.Code)
	_, err = ls.AttachScope(ctx, "0xop", peerB.Hex(), LinkRequest{Kind: "grant", Tools: grant})
	require.NoError(t, err)
	require.ElementsMatch(t, append(append([]string{}, agreed...), grant...), scope(2), "effective = agreed ∪ grant")
	require.ElementsMatch(t, agreed, scope(1), "old version unchanged")

	// Replay of an older log is a no-op; revoke records revokedAtVersion.
	require.NoError(t, rec(ctx, act))
	require.EqualValues(t, 2, mirror().Version)
	require.Equal(t, []string{"proposed", "activated", "grant"}, events)
	d, _ = revokedArgs.Pack(peerB, uint32(3))
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkRevoked, peerB, selfA, 4, d)))
	l = mirror()
	require.Equal(t, "revoked", l.State)
	require.EqualValues(t, 3, l.RevokedAtVersion)
	require.Empty(t, l.GrantScopeHash)

	// Links not involving self are ignored.
	other := common.HexToAddress("0x00000000000000000000000000000000000000c3")
	d, _ = hashArgs.Pack(ha)
	require.NoError(t, rec(ctx, linkLog(chain.TopicLinkProposed, other, peerB, 5, d)))
	var cnt int64
	db.Model(&models.EmbassyLink{}).Count(&cnt)
	require.EqualValues(t, 1, cnt)
}

// ── Link service: scope ↔ hash verification ──────────────────────────────

type recChain struct {
	calls []chaintq.LinkOpInput
	err   error
}

func (r *recChain) LinkWrite(_ context.Context, in chaintq.LinkOpInput) (chaintq.TxResult, error) {
	r.calls = append(r.calls, in)
	return chaintq.TxResult{TxHash: "0xtx"}, r.err
}

func TestLinks_AcceptVerifiesListAgainstPendingHash(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	rc := &recChain{}
	ls := &LinksService{DB: db, Self: selfA, Chain: rc}
	offered := []string{"crm/list", "crm/get"}
	h := chain.ScopeHash(offered)
	require.NoError(t, db.Create(&models.EmbassyLink{FromNode: peerB.Hex(), ToNode: selfA.Hex(), State: "none",
		Pending: "proposed", PendingScopeHash: chaintq.HashHex(h)}).Error)

	_, err := ls.Do(ctx, "0xop", chaintq.LinkOpAccept, peerB.Hex(), LinkRequest{Tools: []string{"crm/get"}})
	var le *LinkOpError
	require.ErrorAs(t, err, &le)
	require.Equal(t, "scope_mismatch", le.Code)
	require.Equal(t, 409, le.Status)
	require.Empty(t, rc.calls, "a mismatching list is refused before anything is sent")

	res, err := ls.Do(ctx, "0xop", chaintq.LinkOpAccept, peerB.Hex(), LinkRequest{Tools: []string{"crm/get", "crm/list", "crm/get"}})
	require.NoError(t, err)
	require.Len(t, rc.calls, 1)
	require.Equal(t, chaintq.HashHex(h), rc.calls[0].ScopeHash, "the reviewed hash is the expectedScopeHash")
	require.Equal(t, peerB.Hex(), rc.calls[0].Peer)
	require.Equal(t, "0xtx", res.TxHash)
	require.ElementsMatch(t, offered, ls.list(ctx, peerB.Hex(), selfA.Hex(), chaintq.HashHex(h)), "the reviewed list is kept under its hash")
}

func TestLinks_OpsAndChainErrorMapping(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	rc := &recChain{}
	ls := &LinksService{DB: db, Self: selfA, Chain: rc}

	// propose: list stored under its hash BEFORE the write; no mirror needed.
	res, err := ls.Do(ctx, "0xop", chaintq.LinkOpPropose, peerB.Hex(), LinkRequest{Tools: []string{"b/x", "a/y"}})
	require.NoError(t, err)
	require.Equal(t, []string{"a/y", "b/x"}, ls.list(ctx, selfA.Hex(), peerB.Hex(), res.ScopeHash))
	// grant needs an Active mirror; empty list = clear (zero hash).
	_, err = ls.Do(ctx, "0xop", chaintq.LinkOpGrant, peerB.Hex(), LinkRequest{})
	var le *LinkOpError
	require.ErrorAs(t, err, &le)
	require.Equal(t, "link_not_active", le.Code)
	activeMirror(t, db, peerB, selfA, 1)
	_, err = ls.Do(ctx, "0xop", chaintq.LinkOpGrant, peerB.Hex(), LinkRequest{})
	require.NoError(t, err)
	require.Empty(t, rc.calls[len(rc.calls)-1].ScopeHash)
	// revoke infers the only usable direction.
	_, err = ls.Do(ctx, "0xop", chaintq.LinkOpRevoke, peerB.Hex(), LinkRequest{})
	require.NoError(t, err)
	last := rc.calls[len(rc.calls)-1]
	require.Equal(t, peerB.Hex(), last.From)
	require.Equal(t, selfA.Hex(), last.To)
	// bad input
	_, err = ls.Do(ctx, "0xop", chaintq.LinkOpPropose, selfA.Hex(), LinkRequest{Tools: []string{"a/b"}})
	require.ErrorAs(t, err, &le)
	_, err = ls.Do(ctx, "0xop", chaintq.LinkOpPropose, peerB.Hex(), LinkRequest{Tools: []string{"nope"}})
	require.ErrorAs(t, err, &le)
	require.Equal(t, "bad_scope", le.Code)

	// typed chain errors
	for typ, code := range map[string]string{chaintq.ErrTypeEmbassyScopeMismatch: "scope_mismatch",
		chaintq.ErrTypeEmbassyLinkState: "link_state", chaintq.ErrTypeEmbassyPaused: "paused"} {
		rc.err = &chaintq.LinkError{Type: typ, Msg: "x"}
		_, err = ls.Do(ctx, "0xop", chaintq.LinkOpPropose, peerB.Hex(), LinkRequest{Tools: []string{"a/b"}})
		require.ErrorAs(t, err, &le)
		require.Equal(t, code, le.Code)
	}
	rc.err = &chaintq.LinkError{Type: chaintq.ErrLinkWaitTimeout}
	res, err = ls.Do(ctx, "0xop", chaintq.LinkOpPropose, peerB.Hex(), LinkRequest{Tools: []string{"a/b"}})
	require.NoError(t, err)
	require.True(t, res.Pending)

	var audits []models.EmbassyAudit
	require.NoError(t, db.Where("action LIKE ?", "link.%").Find(&audits).Error)
	require.GreaterOrEqual(t, len(audits), 8)
}

// ── HTTP: operator gate, wallet isolation, call on demand, audit ─────────

func TestHTTP_LinksPoliciesAuditAndApprovalCall(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db, sig := newSvc(t)
	r := gin.New()
	h := &Handler{Svc: svc, IsAdmin: func(w string) bool { return w == "0xadmin" },
		Links: &LinksService{DB: db, Self: selfA, Chain: &recChain{}}, Policies: &PolicyService{DB: db}}
	officerKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	officer := crypto.PubkeyToAddress(officerKey.PublicKey)
	registry := &testDecisionRegistry{officer: officer, allowed: true}
	h.OfficerDecisions = testOfficerDecisions(registry)
	RegisterRoutes(r.Group("/api/v1"), h, middleware.InternalAuth())

	// Inbound job waiting for approval, with a sealed call.
	const secret = "ARG-SECRET-HTTP"
	content, key, err := sealContent(svc.KEK, []byte(`{"v":1,"tool":"crm/get","args":{"q":"`+secret+`"},"request_nonce":"n"}`))
	require.NoError(t, err)
	jid := "77"
	in := models.EmbassyJob{Direction: models.EmbassyJobIn, JobID: &jid, Peer: peerB.Hex(), State: models.EmbassyJobWaitingApproval,
		Tool: "crm/get", WorkflowID: "embassy-job-in-77", ContentEnc: content, ContentKeyEnc: key}
	require.NoError(t, db.Create(&in).Error)

	// Operator sees the decrypted call; a plain wallet sees no inbound jobs at all.
	w := do(r, "GET", "/api/v1/embassy/jobs?direction=in&state=waiting_approval", "0xadmin", "")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Jobs []JobView `json:"jobs"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Jobs, 1)
	require.NotNil(t, body.Jobs[0].Call)
	require.Equal(t, secret, body.Jobs[0].Call.Args["q"])
	require.NotContains(t, w.Body.String(), "content_enc")
	w = do(r, "GET", "/api/v1/embassy/jobs?direction=in&state=waiting_approval", alice, "")
	require.NotContains(t, w.Body.String(), secret)
	require.NotContains(t, do(r, "GET", "/api/v1/embassy/jobs/"+itoa(in.ID), alice, "").Body.String(), secret)
	require.Contains(t, do(r, "GET", "/api/v1/embassy/jobs/"+itoa(in.ID), "0xadmin", "").Body.String(), secret)
	require.Equal(t, 0, strings.Count(do(r, "GET", "/api/v1/embassy/jobs?direction=in&state=completed", "0xadmin", "").Body.String(), secret))

	// A challenge cannot signal the workflow. The signed decision binds the audit note.
	path := "/api/v1/embassy/jobs/" + itoa(in.ID) + "/reject"
	const rejected = `{"reason_code":1,"note":"not in contract"}`
	// Role × decision matrix: a plain wallet is not an Officer, an admin can
	// never decide (approve or reject), only the Officer gets a challenge.
	approvePath := "/api/v1/embassy/jobs/" + itoa(in.ID) + "/approve"
	for _, p := range []string{path, approvePath} {
		w = do(r, "POST", p, alice, rejected)
		require.Equal(t, http.StatusForbidden, w.Code, p)
		require.Contains(t, w.Body.String(), `"code":"NOT_OFFICER"`, p)
		w = do(r, "POST", p, "0xadmin", rejected)
		require.Equal(t, http.StatusForbidden, w.Code, p)
		require.Contains(t, w.Body.String(), `"code":"ADMIN_CANNOT_APPROVE"`, p)
	}
	require.Empty(t, sig.calls)
	w = do(r, "POST", approvePath, officer.Hex(), "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, sig.calls)
	w = do(r, "POST", path, officer.Hex(), rejected)
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, sig.calls)
	var challenge OfficerChallenge
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &challenge))
	signature, err := crypto.Sign(common.HexToHash(challenge.Digest).Bytes(), officerKey)
	require.NoError(t, err)
	req := OfficerDecisionRequest{ReasonCode: 1, Note: "changed", Deadline: challenge.Deadline, Signature: common.Bytes2Hex(signature)}
	signed, err := json.Marshal(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, do(r, "POST", path, officer.Hex(), string(signed)).Code)
	req.Note = "not in contract"
	signed, err = json.Marshal(req)
	require.NoError(t, err)
	registry.allowed = false
	require.Equal(t, http.StatusForbidden, do(r, "POST", path, officer.Hex(), string(signed)).Code)
	registry.allowed = true
	require.Equal(t, http.StatusAccepted, do(r, "POST", path, officer.Hex(), string(signed)).Code)
	require.Contains(t, sig.calls, "embassy-job-in-77|"+OfficerDecisionUpdate)

	// Links: read open, writes operator-only.
	require.Equal(t, http.StatusUnauthorized, do(r, "GET", "/api/v1/embassy/links", "", "").Code)
	require.Equal(t, http.StatusOK, do(r, "GET", "/api/v1/embassy/links", alice, "").Code)
	require.Equal(t, http.StatusForbidden, do(r, "POST", "/api/v1/embassy/links", alice, `{"to":"`+peerB.Hex()+`","tools":["a/b"]}`).Code)
	require.Equal(t, http.StatusOK, do(r, "POST", "/api/v1/embassy/links", "0xadmin", `{"to":"`+peerB.Hex()+`","tools":["a/b"]}`).Code)
	require.Equal(t, http.StatusForbidden, do(r, "POST", "/api/v1/embassy/links/"+peerB.Hex()+"/accept", alice, `{"tools":["a/b"]}`).Code)
	w = do(r, "POST", "/api/v1/embassy/links/"+peerB.Hex()+"/accept", "0xadmin", `{"tools":["a/b"]}`)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Contains(t, w.Body.String(), `"code":"link_state"`)

	// Policies + audit: operator only.
	require.Equal(t, http.StatusForbidden, do(r, "GET", "/api/v1/embassy/policies", alice, "").Code)
	require.Equal(t, http.StatusForbidden, do(r, "POST", "/api/v1/embassy/policies", alice, `{"peer":"*","tool":"*","mode":"auto"}`).Code)
	require.Equal(t, http.StatusOK, do(r, "POST", "/api/v1/embassy/policies", "0xadmin", `{"peer":"*","tool":"*","mode":"auto"}`).Code)
	require.Equal(t, http.StatusBadRequest, do(r, "POST", "/api/v1/embassy/policies", "0xadmin", `{"peer":"*","tool":"*","mode":"x"}`).Code)
	require.Equal(t, http.StatusForbidden, do(r, "GET", "/api/v1/embassy/audit", alice, "").Code)
	w = do(r, "GET", "/api/v1/embassy/audit?limit=2", "0xadmin", "")
	require.Equal(t, http.StatusOK, w.Code)
	var page AuditPage
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &page))
	require.Len(t, page.Entries, 2)
	require.NotZero(t, page.NextBefore)
	all, err := ListAudit(context.Background(), db, 0, 200, "", "")
	require.NoError(t, err)
	raw, _ := json.Marshal(all)
	require.NotContains(t, string(raw), secret, "audit is content-free")
	require.Contains(t, string(raw), "note=not in contract")
	require.Contains(t, string(raw), "sent reject(1)")
}

// ── Limiter ──────────────────────────────────────────────────────────────

func TestDBLimiter_RateOpenAndBytes(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	add := func(peer common.Address, state string, admitted bool, size uint32, created time.Time) uint {
		row := models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: peer.Hex(), State: state, PayloadSize: size, CreatedAt: created}
		if admitted {
			row.AdmittedAt = &created
		}
		require.NoError(t, db.Create(&row).Error)
		return row.ID
	}
	l := &DBLimiter{DB: db, RPM: 2, Now: func() time.Time { return now }}
	id1 := add(peerB, models.EmbassyJobReceived, false, 10, now)
	ok, _ := l.Allow(ctx, LimitInput{From: peerB, RowID: id1})
	require.True(t, ok)
	add(peerB, models.EmbassyJobRejected, false, 10, now.Add(-2*time.Minute)) // outside the window
	id2 := add(peerB, models.EmbassyJobReceived, false, 10, now)
	ok, _ = l.Allow(ctx, LimitInput{From: peerB, RowID: id2})
	require.True(t, ok)
	id3 := add(peerB, models.EmbassyJobReceived, false, 10, now)
	ok, _ = l.Allow(ctx, LimitInput{From: peerB, RowID: id3})
	require.False(t, ok, "third JobCreated in a minute")
	ok, _ = l.Allow(ctx, LimitInput{From: selfA, RowID: 999})
	require.True(t, ok, "limits are per peer")

	db2 := testutil.NewTestDB(t)
	l2 := &DBLimiter{DB: db2, MaxOpenPerPeer: 1, MaxOpenTotal: 2, BytesPerHour: 100, Now: func() time.Time { return now }}
	db = db2
	add(peerB, models.EmbassyJobWaitingApproval, true, 60, now)
	add(peerB, models.EmbassyJobReceived, false, 60, now) // not admitted: does not count
	ok, _ = l2.Allow(ctx, LimitInput{From: peerB, RowID: 999, PayloadSize: 1})
	require.False(t, ok, "peer already has one admitted open job")
	other := common.HexToAddress("0x00000000000000000000000000000000000000c3")
	ok, _ = l2.Allow(ctx, LimitInput{From: other, RowID: 999, PayloadSize: 1})
	require.True(t, ok)
	add(other, models.EmbassyJobRunning, true, 1, now)
	third := common.HexToAddress("0x00000000000000000000000000000000000000d4")
	ok, _ = l2.Allow(ctx, LimitInput{From: third, RowID: 999, PayloadSize: 1})
	require.False(t, ok, "node-wide open cap")

	db3 := testutil.NewTestDB(t)
	db = db3
	l3 := &DBLimiter{DB: db3, BytesPerHour: 100, Now: func() time.Time { return now }}
	add(peerB, models.EmbassyJobCompleted, true, 60, now.Add(-30*time.Minute))
	ok, _ = l3.Allow(ctx, LimitInput{From: peerB, RowID: 999, PayloadSize: 41})
	require.False(t, ok, "60+41 > 100 bytes in the hour")
	ok, _ = l3.Allow(ctx, LimitInput{From: peerB, RowID: 999, PayloadSize: 40})
	require.True(t, ok)
}

// ── Shared blob guards ───────────────────────────────────────────────────

func TestBlobGuards_DBAndRedisFailurePolicy(t *testing.T) {
	db := testutil.NewTestDB(t)
	now := time.Now()
	rg, rl, err := BlobGuards("db", db, "", 2)
	require.NoError(t, err)
	sig := [32]byte{7}
	require.True(t, rg.Use(sig, now.Add(time.Minute), now))
	require.False(t, rg.Use(sig, now.Add(time.Minute), now), "second use refused")
	require.True(t, (&DBReplayGuard{DB: db}).Use(sig, now.Add(3*time.Minute), now.Add(2*time.Minute)), "expired rows are pruned")
	// A second "replica" with the same DB shares the state.
	rg2, rl2, _ := BlobGuards("db", db, "", 2)
	require.False(t, rg2.Use(sig, now.Add(3*time.Minute), now.Add(2*time.Minute)))
	require.True(t, rl.Allow(peerB, now))
	require.True(t, rl2.Allow(peerB, now))
	require.False(t, rl.Allow(peerB, now), "limit shared across replicas")
	require.True(t, rl.Allow(selfA, now))

	_, _, err = BlobGuards("redis", db, "", 2)
	require.Error(t, err, "redis mode needs REDIS_URL")
	_, _, err = BlobGuards("bogus", db, "", 2)
	require.Error(t, err)
	mg, _, err := BlobGuards("", db, "", 0)
	require.NoError(t, err)
	require.IsType(t, &embassyblob.MemReplayGuard{}, mg)

	// Unreachable Redis: replay fails closed, rate limit falls back in-process.
	c := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 50 * time.Millisecond, MaxRetries: -1})
	defer c.Close()
	require.False(t, (&RedisReplayGuard{Client: c}).Use(sig, now.Add(time.Minute), now))
	lim := NewRedisRateLimiter(c, 1, time.Minute)
	require.True(t, lim.Allow(peerB, now))
	require.False(t, lim.Allow(peerB, now))
}
