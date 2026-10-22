package embassyjobs

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"gorm.io/gorm"
)

var (
	selfA  = common.HexToAddress("0x00000000000000000000000000000000000000a1")
	peerB  = common.HexToAddress("0x00000000000000000000000000000000000000b2")
	alice  = "0x000000000000000000000000000000000000a11c"
	mallet = "0x000000000000000000000000000000000000bad0"
)

// ── KeyringStore ──────────────────────────────────────────────────────────

func TestKeyringStore_RoundTripRotationAndTombstone(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ks := &KeyringStore{DB: db, KEK: "kek-1"}
	kr, err := ks.Load(ctx, time.Hour, time.Hour)
	require.NoError(t, err)
	t0 := time.Now()
	pub1, err := ks.Rotate(ctx, kr, 1, false, t0)
	require.NoError(t, err)
	_, err = ks.Rotate(ctx, kr, 2, false, t0) // normal: v1 retired, kept
	require.NoError(t, err)
	pub3, err := ks.Rotate(ctx, kr, 3, true, t0) // emergency: v2 destroyed now
	require.NoError(t, err)

	// The sealed rows never hold the raw key.
	var rows []models.EmbassyNodeKey
	require.NoError(t, db.Order("version").Find(&rows).Error)
	require.Len(t, rows, 3)
	k1, _ := kr.Key(1, t0)
	require.NotContains(t, rows[0].SealedPriv, hex.EncodeToString(k1[:]))
	require.True(t, rows[1].Compromised)
	require.Empty(t, rows[1].SealedPriv)
	require.Equal(t, pub1.Hex(), rows[0].EncPubKey)

	// Restart: same view.
	kr2, err := ks.Load(ctx, time.Hour, time.Hour)
	require.NoError(t, err)
	v, pub, err := kr2.Current()
	require.NoError(t, err)
	require.EqualValues(t, 3, v)
	require.Equal(t, pub3, pub)
	_, err = kr2.Key(1, t0)
	require.NoError(t, err, "normally rotated key kept for grace+TTL")
	require.True(t, kr2.IsCompromised(2), "tombstone survives restart")
	_, err = kr2.Key(2, t0)
	require.ErrorIs(t, err, embassycrypto.ErrKeyUnavailable)

	// Wrong KEK cannot open anything.
	_, err = (&KeyringStore{DB: db, KEK: "other"}).Load(ctx, time.Hour, time.Hour)
	require.Error(t, err)

	// After retention the sweeper prunes v1 and deletes its row.
	sw := &Sweeper{DB: db, Keyring: kr2, KeyStore: ks}
	res, err := sw.Sweep(ctx, t0.Add(3*time.Hour))
	require.NoError(t, err)
	require.Equal(t, []uint32{1}, res.Keys)
	var left []models.EmbassyNodeKey
	require.NoError(t, db.Order("version").Find(&left).Error)
	require.Len(t, left, 2)
	require.EqualValues(t, 2, left[0].Version)
}

// ── Catalog / lookup ─────────────────────────────────────────────────────

func TestDBCatalog_ConformsToStoreContract(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	now := time.Now()
	clock := now
	st, err := embassyblob.New(embassyblob.NewMemObjectStore(), &DBCatalog{DB: db},
		embassyblob.Options{TTL: time.Hour, Now: func() time.Time { return clock }})
	require.NoError(t, err)
	priv, _ := embassycrypto.GenerateKey(nil)
	pub, _ := priv.Public()

	ref, err := st.SealPayload(ctx, embassyblob.PayloadParams{ChainID: big.NewInt(1), Jobs: selfA, From: selfA, To: peerB,
		RecipientPub: pub, ToKeyVersion: 1}, []byte("x"))
	require.NoError(t, err)
	orphan, err := st.SealPayload(ctx, embassyblob.PayloadParams{ChainID: big.NewInt(1), Jobs: selfA, From: selfA, To: peerB,
		RecipientPub: pub, ToKeyVersion: 1}, []byte("y"))
	require.NoError(t, err)

	cat := &DBCatalog{DB: db}
	rec, err := cat.Get(ctx, ref.BlobID)
	require.NoError(t, err)
	require.Equal(t, ref.Hash, rec.Hash)
	require.ErrorIs(t, cat.Insert(ctx, rec), embassyblob.ErrDuplicate)
	_, err = cat.Get(ctx, [32]byte{9})
	require.ErrorIs(t, err, embassyblob.ErrNotFound)

	require.NoError(t, st.BindJob(ctx, ref.BlobID, big.NewInt(5)))
	// Bound, still open → never swept even long after creation; orphan is.
	n, err := st.Sweep(ctx, now.Add(2*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, n)
	_, err = cat.Get(ctx, orphan.BlobID)
	require.ErrorIs(t, err, embassyblob.ErrNotFound)

	require.NoError(t, st.MarkTerminal(ctx, ref.BlobID, now.Add(2*time.Hour)))
	n, _ = st.Sweep(ctx, now.Add(2*time.Hour+30*time.Minute))
	require.Equal(t, 0, n, "TTL counts from the terminal state")
	n, _ = st.Sweep(ctx, now.Add(3*time.Hour+time.Second))
	require.Equal(t, 1, n)
}

func TestDBJobLookup_MapsDirectionAndState(t *testing.T) {
	db := testutil.NewTestDB(t)
	id := "77"
	blob := strings.Repeat("11", 32)
	res := strings.Repeat("22", 32)
	require.NoError(t, db.Create(&models.EmbassyJob{Direction: models.EmbassyJobIn, JobID: &id, Peer: peerB.Hex(),
		State: models.EmbassyJobCompleted, ChainState: "completed", PayloadBlobID: blob, ResultBlobID: res}).Error)
	l := &DBJobLookup{DB: db, Self: selfA}
	info, ok, err := l.LookupJob(context.Background(), big.NewInt(77))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, peerB, info.From)
	require.Equal(t, selfA, info.To)
	require.Equal(t, chain.JobStateCompleted, info.State)
	require.Equal(t, res, hex.EncodeToString(info.ResultBlobID[:]))
	_, ok, err = l.LookupJob(context.Background(), big.NewInt(78))
	require.NoError(t, err)
	require.False(t, ok)
}

// ── JobsService ──────────────────────────────────────────────────────────

type fakeSignaler struct {
	calls []string
	err   error
}

func (f *fakeSignaler) SignalWorkflow(_ context.Context, id, _ string, name string, _ interface{}) error {
	f.calls = append(f.calls, id+"|"+name)
	return f.err
}

func newSvc(t *testing.T) (*JobsService, *gorm.DB, *fakeSignaler) {
	db := testutil.NewTestDB(t)
	sig := &fakeSignaler{}
	return &JobsService{DB: db, KEK: "kek", Self: selfA, Temporal: sig}, db, sig
}

func TestSubmit_ValidatesAndSealsCallOutsideOutbox(t *testing.T) {
	svc, db, _ := newSvc(t)
	ctx := context.Background()
	for _, bad := range []struct{ wallet, peer, tool string }{
		{"", peerB.Hex(), "a/b"}, {alice, "nope", "a/b"}, {alice, selfA.Hex(), "a/b"}, {alice, peerB.Hex(), "notool"},
		{alice, peerB.Hex(), "/b"},
	} {
		_, err := svc.Submit(ctx, bad.wallet, bad.peer, bad.tool, nil)
		require.ErrorIs(t, err, ErrBadRequest, "%+v", bad)
	}
	row, err := svc.Submit(ctx, alice, peerB.Hex(), "crm/lookup", map[string]any{"tc": "SECRET-12345678901"})
	require.NoError(t, err)
	require.Equal(t, models.EmbassyJobSubmitted, row.State)
	require.True(t, strings.HasPrefix(row.WorkflowID, SubmitWorkflowPrefix))
	require.NotContains(t, row.ContentEnc, "SECRET")

	var ev models.OutboxEvent
	require.NoError(t, db.Where("topic = ?", TopicJobSubmit).Take(&ev).Error)
	require.NotContains(t, ev.Payload, "SECRET", "call content never goes into the outbox")
	var p SubmitPayload
	require.NoError(t, json.Unmarshal([]byte(ev.Payload), &p))
	require.Equal(t, row.ID, p.RowID)

	plain, err := openContent("kek", row.ContentEnc, row.ContentKeyEnc)
	require.NoError(t, err)
	require.Contains(t, string(plain), "SECRET-12345678901")
	_, err = openContent("wrong", row.ContentEnc, row.ContentKeyEnc)
	require.Error(t, err)
}

type fakeStarter struct {
	opts client.StartWorkflowOptions
	args []interface{}
	err  error
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, _ interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.opts, f.args = o, args
	return nil, f.err
}

func TestSubmitHandler_StartsOutboundWorkflowFromIDsOnly(t *testing.T) {
	st := &fakeStarter{}
	h := SubmitHandler(st, "embassy-jobs-tq")
	body, _ := json.Marshal(SubmitPayload{RowID: 4, Peer: peerB.Hex(), WorkflowID: "embassy-job-sub-4-abcd"})
	require.NoError(t, h(context.Background(), outbox.Event{ID: 1, Topic: TopicJobSubmit, Payload: body}))
	require.Equal(t, "embassy-job-sub-4-abcd", st.opts.ID)
	require.Equal(t, "embassy-jobs-tq", st.opts.TaskQueue)
	require.Equal(t, OutboundInput{RowID: 4, Peer: peerB.Hex()}, st.args[0])

	st.err = &serviceerror.WorkflowExecutionAlreadyStarted{}
	require.NoError(t, h(context.Background(), outbox.Event{ID: 1, Topic: TopicJobSubmit, Payload: body}), "redelivery is a dedupe")
	require.Error(t, h(context.Background(), outbox.Event{ID: 2, Topic: TopicJobSubmit, Payload: []byte(`{"row_id":0}`)}))
}

func seedJobs(t *testing.T, db *gorm.DB) (out, in uint) {
	o := models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerB.Hex(), State: models.EmbassyJobOpen, RequesterWallet: alice, WorkflowID: "wf-out"}
	i := models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: peerB.Hex(), State: models.EmbassyJobWaitingApproval, WorkflowID: "wf-in"}
	require.NoError(t, db.Create(&o).Error)
	require.NoError(t, db.Create(&i).Error)
	return o.ID, i.ID
}

func TestJobsService_Ownership(t *testing.T) {
	svc, db, sig := newSvc(t)
	ctx := context.Background()
	out, in := seedJobs(t, db)

	rows, err := svc.List(ctx, alice, "", false, 0)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	rows, _ = svc.List(ctx, mallet, "", false, 0)
	require.Empty(t, rows, "a wallet sees only its own outbound jobs")
	rows, _ = svc.List(ctx, mallet, models.EmbassyJobIn, false, 0)
	require.Empty(t, rows, "inbound jobs are operator-only")
	rows, _ = svc.List(ctx, mallet, "", true, 0)
	require.Len(t, rows, 1, "admin sees inbound jobs (and only its own outbound)")

	_, err = svc.Get(ctx, mallet, out, false)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = svc.Get(ctx, alice, in, false)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = svc.Cancel(ctx, mallet, out)
	require.ErrorIs(t, err, ErrNotFound)

	_, err = svc.Cancel(ctx, alice, out)
	require.NoError(t, err)
	require.Equal(t, []string{"wf-out|" + SignalCancel}, sig.calls)
	require.NoError(t, db.Model(&models.EmbassyJob{}).Where("id = ?", out).Update("state", models.EmbassyJobAccepted).Error)
	_, err = svc.Cancel(ctx, alice, out)
	require.ErrorIs(t, err, ErrConflict, "an accepted job cannot be cancelled")

	_, err = svc.Decide(ctx, alice, in, true, 0)
	require.NoError(t, err)
	require.Equal(t, "wf-in|"+SignalApprove, sig.calls[1])
	_, err = svc.Decide(ctx, alice, out, true, 0)
	require.ErrorIs(t, err, ErrConflict)

	sig.err = &serviceerror.NotFound{}
	_, err = svc.Decide(ctx, alice, in, false, 5)
	require.ErrorIs(t, err, ErrConflict, "finished workflow")
}

func TestJobsService_GetReturnsResultOnlyToRequester(t *testing.T) {
	svc, db, _ := newSvc(t)
	content, key, err := sealContent("kek", []byte(`{"v":1,"ok":true,"output":{"x":1}}`))
	require.NoError(t, err)
	row := models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerB.Hex(), State: models.EmbassyJobCompleted,
		RequesterWallet: alice, ContentEnc: content, ContentKeyEnc: key}
	require.NoError(t, db.Create(&row).Error)
	v, err := svc.Get(context.Background(), alice, row.ID, false)
	require.NoError(t, err)
	require.NotNil(t, v.Result)
	require.True(t, v.Result.OK)
	b, _ := json.Marshal(v)
	require.NotContains(t, string(b), "content_enc", "sealed columns never serialise")
}

// ── HTTP ─────────────────────────────────────────────────────────────────

func newAPI(t *testing.T) (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	svc, db, _ := newSvc(t)
	r := gin.New()
	RegisterRoutes(r.Group("/api/v1"), &Handler{Svc: svc, IsAdmin: func(w string) bool { return w == "0xadmin" }}, middleware.InternalAuth())
	return r, db
}

func do(r http.Handler, method, path, wallet, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if wallet != "" {
		req.Header.Set("X-Wallet-Address", wallet)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHTTP_AuthOwnershipAndOperatorGate(t *testing.T) {
	r, db := newAPI(t)
	out, in := seedJobs(t, db)

	require.Equal(t, http.StatusUnauthorized, do(r, "GET", "/api/v1/embassy/jobs", "", "").Code)
	require.Equal(t, http.StatusOK, do(r, "GET", "/api/v1/embassy/jobs", alice, "").Code)
	require.Equal(t, http.StatusNotFound, do(r, "GET", "/api/v1/embassy/jobs/"+itoa(out), mallet, "").Code)
	require.Equal(t, http.StatusOK, do(r, "GET", "/api/v1/embassy/jobs/"+itoa(out), alice, "").Code)
	require.Equal(t, http.StatusBadRequest, do(r, "GET", "/api/v1/embassy/jobs/zero", alice, "").Code)

	require.Equal(t, http.StatusForbidden, do(r, "POST", "/api/v1/embassy/jobs/"+itoa(in)+"/approve", alice, "").Code)
	require.Equal(t, http.StatusAccepted, do(r, "POST", "/api/v1/embassy/jobs/"+itoa(in)+"/reject", "0xadmin", `{"reason_code":5}`).Code)
	require.Equal(t, http.StatusAccepted, do(r, "POST", "/api/v1/embassy/jobs/"+itoa(out)+"/cancel", alice, "").Code)

	w := do(r, "POST", "/api/v1/embassy/jobs", alice, `{"peer":"`+peerB.Hex()+`","tool":"crm/lookup","args":{"q":1}}`)
	require.Equal(t, http.StatusAccepted, w.Code)
	require.Equal(t, http.StatusBadRequest, do(r, "POST", "/api/v1/embassy/jobs", alice, `{"peer":"x","tool":"crm/lookup"}`).Code)
	require.Equal(t, http.StatusBadRequest, do(r, "POST", "/api/v1/embassy/jobs", alice, `{}`).Code)
}

func itoa(n uint) string { return big.NewInt(int64(n)).String() }

// ── Activities: cheap checks and the finalized-accept gate ───────────────

func inboundActs(t *testing.T) (*Activities, *gorm.DB) {
	db := testutil.NewTestDB(t)
	ks := &KeyringStore{DB: db, KEK: "kek"}
	kr, err := ks.Load(context.Background(), time.Hour, time.Hour)
	require.NoError(t, err)
	_, err = ks.Rotate(context.Background(), kr, 1, false, time.Now())
	require.NoError(t, err)
	blobs, err := embassyblob.New(embassyblob.NewMemObjectStore(), &DBCatalog{DB: db}, embassyblob.Options{})
	require.NoError(t, err)
	return &Activities{DB: db, Blobs: blobs, Keyring: kr, KEK: "kek", Self: selfA, ChainID: big.NewInt(1), JobsContract: peerB,
		MaxBlobBytes: 4096, Limiter: AllowAll{}, Runner: &fakeRunner{}}, db
}

func created(id string, size uint32, keyV uint32, blob string) chaintq.JobEvent {
	return chaintq.JobEvent{Kind: chaintq.JobEventCreated, JobID: id, From: peerB.Hex(), To: selfA.Hex(), LinkVersion: 1,
		ToKeyVersion: keyV, PayloadHash: strings.Repeat("ab", 32), PayloadBlobID: blob, PayloadSize: size, TxHash: "0x" + id}
}

type denyLimiter struct{}

func (denyLimiter) Allow(context.Context, LimitInput) (bool, error) { return false, nil }

// activeMirror writes the listener's view of an Active link from → to.
func activeMirror(t *testing.T, db *gorm.DB, from, to common.Address, version uint32) {
	t.Helper()
	require.NoError(t, db.Create(&models.EmbassyLink{FromNode: from.Hex(), ToNode: to.Hex(), State: chain.LinkStateActive.String(),
		Pending: chain.PendingNone.String(), Version: version}).Error)
}

func TestHTTP_ListPagesByIDCursor(t *testing.T) {
	r, db := newAPI(t)
	for i := 0; i < 5; i++ {
		require.NoError(t, db.Create(&models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerB.Hex(),
			State: models.EmbassyJobOpen, RequesterWallet: alice}).Error)
	}
	// Someone else's job must never show up in alice's pages.
	require.NoError(t, db.Create(&models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerB.Hex(),
		State: models.EmbassyJobOpen, RequesterWallet: mallet}).Error)

	type page struct {
		Jobs       []struct{ ID uint } `json:"jobs"`
		NextBefore uint                `json:"next_before"`
	}
	get := func(q string) page {
		w := do(r, http.MethodGet, "/api/v1/embassy/jobs"+q, alice, "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var p page
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &p))
		return p
	}

	var seen []uint
	p := get("?limit=2")
	for round := 0; ; round++ {
		require.Less(t, round, 5, "cursor must terminate")
		for _, j := range p.Jobs {
			seen = append(seen, j.ID)
		}
		if p.NextBefore == 0 {
			break
		}
		require.Len(t, p.Jobs, 2, "a page with a next cursor is full")
		p = get("?limit=2&before=" + strconv.FormatUint(uint64(p.NextBefore), 10))
	}
	require.Len(t, seen, 5, "every own job exactly once, none of mallory's")
	for i := 1; i < len(seen); i++ {
		require.Less(t, seen[i], seen[i-1], "newest first, no repeats")
	}

	// A single page that fits everything carries no cursor.
	require.Zero(t, get("?limit=50").NextBefore)
}

func TestHTTP_MeReportsOperatorRole(t *testing.T) {
	r, _ := newAPI(t)
	cases := []struct {
		wallet string
		code   int
		op     bool
	}{{alice, http.StatusOK, false}, {"0xadmin", http.StatusOK, true}, {"", http.StatusUnauthorized, false}}
	for _, tc := range cases {
		w := do(r, http.MethodGet, "/api/v1/embassy/me", tc.wallet, "")
		require.Equal(t, tc.code, w.Code, "wallet %q", tc.wallet)
		if tc.code != http.StatusOK {
			continue
		}
		var body struct {
			Operator bool `json:"operator"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, tc.op, body.Operator, "wallet %q", tc.wallet)
	}
}

func TestRegisterInboundJob_CheapChecksInOrder(t *testing.T) {
	a, db := inboundActs(t)
	ctx := context.Background()
	blob := strings.Repeat("cd", 32)
	reg := func(ev chaintq.JobEvent, linkOK bool) RegisterOutcome {
		out, err := a.RegisterInboundJob(ctx, RegisterInput{Event: ev, LinkOK: linkOK})
		require.NoError(t, err)
		return out
	}
	require.EqualValues(t, chain.ReasonLink, reg(created("0", 1024, 1, strings.Repeat("00", 32)), true).Reject, "chain says Active, mirror has no link")
	activeMirror(t, db, peerB, selfA, 1)
	require.EqualValues(t, chain.ReasonLink, reg(created("1", 1024, 1, strings.Repeat("01", 32)), false).Reject)
	require.EqualValues(t, chain.ReasonSize, reg(created("2", 8192, 1, strings.Repeat("02", 32)), true).Reject)
	require.EqualValues(t, 0, reg(created("3", 1024, 1, blob), true).Reject)
	require.EqualValues(t, chain.ReasonDuplicateBlob, reg(created("4", 1024, 1, blob), true).Reject, "same (from, blobId)")
	require.EqualValues(t, chain.ReasonKeyRevoked, reg(created("5", 1024, 9, strings.Repeat("05", 32)), true).Reject, "no key held")
	_, err := (&KeyringStore{DB: db, KEK: "kek"}).Rotate(ctx, a.Keyring, 2, true, time.Now())
	require.NoError(t, err)
	require.EqualValues(t, chain.ReasonKeyRevoked, reg(created("6", 1024, 1, strings.Repeat("06", 32)), true).Reject, "compromised")
	a.Limiter = denyLimiter{}
	require.EqualValues(t, chain.ReasonQuota, reg(created("7", 1024, 2, strings.Repeat("07", 32)), true).Reject)

	// Idempotent on job id: a re-run reuses the row.
	again := reg(created("3", 1024, 2, blob), true)
	var n int64
	db.Model(&models.EmbassyJob{}).Where("job_id = ?", "3").Count(&n)
	require.EqualValues(t, 1, n)
	require.NotZero(t, again.RowID)
}

func TestRunInboundTool_RefusesWithoutFinalizedAccept(t *testing.T) {
	a, db := inboundActs(t)
	ctx := context.Background()
	activeMirror(t, db, peerB, selfA, 1)
	out, err := a.RegisterInboundJob(ctx, RegisterInput{Event: created("9", 1024, 1, strings.Repeat("09", 32)), LinkOK: true})
	require.NoError(t, err)
	content, key, _ := sealContent("kek", []byte(`{"v":1,"tool":"tools/echo","args":{},"request_nonce":"n"}`))
	require.NoError(t, db.Model(&models.EmbassyJob{}).Where("id = ?", out.RowID).
		Updates(map[string]any{"content_enc": content, "content_key_enc": key}).Error)
	priv, _ := embassycrypto.GenerateKey(nil)
	pub, _ := priv.Public()
	in := RunToolInput{RowID: out.RowID, PeerPub: pub.Hex(), PeerKeyVersion: 1}

	_, err = a.RunInboundTool(ctx, in)
	require.Error(t, err)
	require.Equal(t, 0, a.Runner.(*fakeRunner).count(), "no finalized JobAccepted ⇒ the tool does not run")

	require.NoError(t, chaintq.RecordJobEvents(db)(ctx, chaintq.JobEvent{Kind: chaintq.JobEventAccepted, JobID: "9",
		From: peerB.Hex(), To: selfA.Hex(), TxHash: "0xacc"}))
	ref, err := a.RunInboundTool(ctx, in)
	require.NoError(t, err)
	require.True(t, ref.OK)
	ref2, err := a.RunInboundTool(ctx, in)
	require.NoError(t, err)
	require.Equal(t, ref, ref2, "a second call returns the stored result")
	require.Equal(t, 1, a.Runner.(*fakeRunner).count(), "and does not run the tool again")
}

// ── TTL: crypto-shredding ────────────────────────────────────────────────

func TestSweeper_ShredsExpiredContent(t *testing.T) {
	db := testutil.NewTestDB(t)
	now := time.Now().UTC()
	past, future := now.Add(-time.Minute), now.Add(time.Hour)
	c1, k1, _ := sealContent("kek", []byte("old"))
	c2, k2, _ := sealContent("kek", []byte("fresh"))
	old := models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: peerB.Hex(), State: models.EmbassyJobCompleted,
		ContentEnc: c1, ContentKeyEnc: k1, ContentExpiresAt: &past}
	fresh := models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: peerB.Hex(), State: models.EmbassyJobCompleted,
		ContentEnc: c2, ContentKeyEnc: k2, ContentExpiresAt: &future}
	require.NoError(t, db.Create(&old).Error)
	require.NoError(t, db.Create(&fresh).Error)

	res, err := (&Sweeper{DB: db}).Sweep(context.Background(), now)
	require.NoError(t, err)
	require.EqualValues(t, 1, res.Shredded)
	var got models.EmbassyJob
	require.NoError(t, db.First(&got, old.ID).Error)
	require.Empty(t, got.ContentEnc)
	require.Empty(t, got.ContentKeyEnc, "the wrapped data key is gone: shredded")
	require.NotNil(t, got.ShreddedAt)
	_, err = openContent("kek", got.ContentEnc, got.ContentKeyEnc)
	require.ErrorIs(t, err, ErrShredded)
	got = models.EmbassyJob{}
	require.NoError(t, db.First(&got, fresh.ID).Error)
	require.NotEmpty(t, got.ContentKeyEnc)

	res, _ = (&Sweeper{DB: db}).Sweep(context.Background(), now)
	require.EqualValues(t, 0, res.Shredded, "idempotent")
}
