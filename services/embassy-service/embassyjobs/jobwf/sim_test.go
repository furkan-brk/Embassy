package jobwf

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"github.com/agenttale/embassy-service/embassyjobs"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
	commonpb "go.temporal.io/api/common/v1"
	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/api/temporalproto"
	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"gorm.io/gorm"
)

// Two-node simulation: node A sends, node B executes, both against ONE real
// Temporal dev server (testsuite.StartDevServer — the cached Temporal CLI the
// repo's dumphistories tool already uses), each node with its own DB, blob
// store, keyring, TLS blob endpoint, jobs worker, chain worker and the REAL
// chaintq.Dispatcher fed by fakeChain's finalized logs.
//
// Skipped (with the reason) when the dev server cannot start.

var (
	devOnce sync.Once
	devSrv  *testsuite.DevServer
	devErr  error
)

func TestMain(m *testing.M) {
	// Fast cadence for the simulation (production values are minutes).
	embassyjobs.FetchBackoff = 150 * time.Millisecond
	embassyjobs.FinalizeRecheck = 700 * time.Millisecond
	embassyjobs.CreateResolvePoll = 300 * time.Millisecond
	code := m.Run()
	if devSrv != nil {
		_ = devSrv.Stop()
	}
	os.Exit(code)
}

func quietLogger() tlog.Logger {
	return tlog.NewStructuredLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func devClient(t *testing.T) client.Client {
	t.Helper()
	if os.Getenv("EMBASSY_SKIP_DEVSERVER") != "" {
		t.Skip("EMBASSY_SKIP_DEVSERVER set")
	}
	devOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		devSrv, devErr = testsuite.StartDevServer(ctx, testsuite.DevServerOptions{
			CachedDownload: testsuite.CachedDownload{Version: "default"},
			LogLevel:       "error",
			ClientOptions:  &client.Options{Logger: quietLogger()},
		})
	})
	if devErr != nil {
		t.Skipf("temporal dev server unavailable: %v", devErr)
	}
	return devSrv.Client()
}

type fakeRunner struct {
	mu    sync.Mutex
	calls int
	block chan struct{} // optional: hold the run until closed
}

func (r *fakeRunner) RunTool(_ context.Context, slug, tool string, args map[string]any) ([]byte, bool, error) {
	r.mu.Lock()
	r.calls++
	b := r.block
	r.mu.Unlock()
	if b != nil {
		<-b
	}
	out, _ := json.Marshal(map[string]any{"echo": "RESULT-SECRET-" + fmt.Sprint(args["msg"]), "tool": slug + "/" + tool})
	return out, true, nil
}

func (r *fakeRunner) count() int { r.mu.Lock(); defer r.mu.Unlock(); return r.calls }

// dropTemporal lets a test lose signals (a listener crash between "indexed"
// and "signalled").
type dropTemporal struct {
	client.Client
	mu   sync.Mutex
	drop func(workflowID string, e chaintq.JobEvent) bool
}

func (d *dropTemporal) SignalWorkflow(ctx context.Context, id, run, name string, arg interface{}) error {
	d.mu.Lock()
	f := d.drop
	d.mu.Unlock()
	if e, ok := arg.(chaintq.JobEvent); ok && f != nil && f(id, e) {
		return nil
	}
	return d.Client.SignalWorkflow(ctx, id, run, name, arg)
}

func (d *dropTemporal) setDrop(f func(string, chaintq.JobEvent) bool) {
	d.mu.Lock()
	d.drop = f
	d.mu.Unlock()
}

type simNode struct {
	t       *testing.T
	name    string
	key     *ecdsa.PrivateKey
	addr    common.Address
	db      *gorm.DB
	kek     string
	keys    *embassyjobs.KeyringStore
	kr      *embassycrypto.Keyring
	blobs   *embassyblob.Store
	srv     *httptest.Server
	hits    atomic.Int64
	serve   atomic.Value // http.Handler override
	acts    *embassyjobs.Activities
	jobsQ   string
	chainQ  string
	workers []worker.Worker
	tc      client.Client
	disp    *chaintq.Dispatcher
	dt      *dropTemporal
	feed    chan types.Log
	hold    atomic.Bool
	runner  *fakeRunner
	svc     *embassyjobs.JobsService
	links   *embassyjobs.LinksService
	pol     *embassyjobs.PolicyService
	relay   *outbox.Relay
	chain   *fakeChain
	cancel  context.CancelFunc
}

type sim struct {
	t     *testing.T
	tc    client.Client
	chain *fakeChain
	a, b  *simNode
}

type simOpts struct {
	settings  func(*embassyjobs.Settings)
	bMax      int64
	bPolicy   embassyjobs.InboundPolicy
	scope     []string
	noLink    bool                                      // no pre-activated A→B link (the test negotiates one)
	bLimit    func(*gorm.DB) embassyjobs.InboundLimiter // default embassyjobs.AllowAll
	bDBPolicy bool                                      // B uses embassyjobs.DBPolicy over its own DB
}

func newSim(t *testing.T, o simOpts) *sim {
	t.Helper()
	tc := devClient(t)
	contractKey, _ := crypto.GenerateKey()
	fc := newFakeChain(crypto.PubkeyToAddress(contractKey.PublicKey)) // fresh contract ⇒ fresh job ids
	s := &sim{t: t, tc: tc, chain: fc}
	s.a = s.newNode("A", o)
	s.b = s.newNode("B", o)
	scope := o.scope
	if scope == nil {
		scope = []string{"tools/echo"}
	}
	if !o.noLink {
		fc.activateLink(s.a.addr, s.b.addr, 1, scope...)
		require.NoError(t, embassyjobs.SaveLinkScope(s.b.db, s.a.addr, s.b.addr, 1, models.EmbassyScopeAgreed, scope))
	}
	if o.bLimit != nil {
		s.b.acts.Limiter = o.bLimit(s.b.db)
	}
	if o.bDBPolicy {
		s.b.acts.Policy = &embassyjobs.DBPolicy{DB: s.b.db}
	}
	if o.bMax > 0 {
		s.b.acts.MaxBlobBytes = o.bMax
	}
	if o.bPolicy != nil {
		s.b.acts.Policy = o.bPolicy
	}
	s.a.start()
	s.b.start()
	return s
}

func (s *sim) newNode(name string, o simOpts) *simNode {
	t := s.t
	key, _ := crypto.GenerateKey()
	n := &simNode{t: t, name: name, key: key, addr: crypto.PubkeyToAddress(key.PublicKey), db: testutil.NewTestDB(t),
		kek: "kek-" + name + "-" + t.Name(), tc: s.tc, chain: s.chain, runner: &fakeRunner{}}
	suffix := fmt.Sprintf("%s-%s-%d", name, strings.ReplaceAll(t.Name(), "/", "_"), time.Now().UnixNano())
	n.jobsQ, n.chainQ = "jobs-"+suffix, "chain-"+suffix
	n.keys = &embassyjobs.KeyringStore{DB: n.db, KEK: n.kek}
	kr, err := n.keys.Load(context.Background(), time.Hour, time.Hour)
	require.NoError(t, err)
	pub, err := n.keys.Rotate(context.Background(), kr, 1, false, time.Now())
	require.NoError(t, err)
	n.kr = kr
	blobs, err := embassyblob.New(embassyblob.NewMemObjectStore(), &embassyjobs.DBCatalog{DB: n.db}, embassyblob.Options{})
	require.NoError(t, err)
	n.blobs = blobs

	bh, err := embassyblob.NewHandler(embassyblob.HandlerConfig{Store: blobs, Jobs: &embassyjobs.DBJobLookup{DB: n.db, Self: n.addr},
		Domain: embassyblob.Domain{ChainID: s.chain.chainID, Jobs: s.chain.contract}, Self: n.addr})
	require.NoError(t, err)
	n.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.hits.Add(1)
		if h, ok := n.serve.Load().(http.Handler); ok && h != nil {
			h.ServeHTTP(w, r)
			return
		}
		bh.ServeHTTP(w, r)
	}))
	t.Cleanup(n.srv.Close)
	s.chain.setNode(n.addr, chain.EmbassyNode{EncPubKey: pub, KeyVersion: 1, Active: true, BlobEndpoint: n.srv.URL, DisplayName: name})

	settings := embassyjobs.Settings{Self: n.addr.Hex(), ChainQueue: n.chainQ, OpenTimeout: time.Minute, JobTimeout: 2 * time.Minute,
		ApprovalTimeout: time.Minute}
	if o.settings != nil {
		o.settings(&settings)
	}
	n.acts = &embassyjobs.Activities{DB: n.db, Blobs: blobs, Keyring: kr, KEK: n.kek, Self: n.addr, ChainID: s.chain.chainID,
		JobsContract: s.chain.contract, Guard: netguard.New([]string{"127.0.0.0/8", "::1/128"}), HTTPClient: n.srv.Client(),
		InboundTTL: time.Hour, Scopes: &embassyjobs.DBScopeProvider{DB: n.db}, Policy: embassyjobs.RequireApprovalPolicy{}, Limiter: embassyjobs.AllowAll{},
		Runner: n.runner, Settings: settings}
	n.dt = &dropTemporal{Client: s.tc}
	n.disp = &chaintq.Dispatcher{Temporal: n.dt, Self: n.addr, InboundWorkflow: chaintq.InboundJobWorkflowName,
		Queue: n.jobsQ, Record: chaintq.RecordJobEvents(n.db), OnLink: chaintq.RecordLinkEvents(n.db, n.addr)}
	n.feed = make(chan types.Log, 1000)
	s.chain.subscribe(func(l types.Log) { n.feed <- l })
	n.relay = outbox.NewRelay(n.db, map[string]outbox.Handler{embassyjobs.TopicJobSubmit: SubmitHandler(s.tc, n.jobsQ)},
		outbox.Options{Interval: 100 * time.Millisecond})
	n.svc = &embassyjobs.JobsService{DB: n.db, KEK: n.kek, Self: n.addr, Temporal: s.tc, Notify: n.relay.Notify, PollEvery: 100 * time.Millisecond}
	n.links = &embassyjobs.LinksService{DB: n.db, Self: n.addr, Chain: chaintq.NewClient(s.tc, n.jobsQ, n.chainQ)}
	n.pol = &embassyjobs.PolicyService{DB: n.db}
	return n
}

func (n *simNode) start() {
	ctx, cancel := context.WithCancel(context.Background())
	n.cancel = cancel
	n.t.Cleanup(func() { cancel(); n.stopWorkers() })
	go n.relay.Run(ctx)
	go func() { // the "listener": finalized logs → Dispatcher, retried on error
		for {
			select {
			case <-ctx.Done():
				return
			case l := <-n.feed:
				for n.hold.Load() && ctx.Err() == nil {
					time.Sleep(20 * time.Millisecond)
				}
				for ctx.Err() == nil {
					if err := n.disp.Handle(ctx, l); err == nil {
						break
					}
					time.Sleep(50 * time.Millisecond)
				}
			}
		}
	}()
	n.startWorkers()
}

func (n *simNode) startWorkers() {
	jw := worker.New(n.tc, n.jobsQ, worker.Options{})
	Register(jw, n.acts)
	cw := worker.New(n.tc, n.chainQ, worker.Options{MaxConcurrentActivityExecutionSize: 1, MaxConcurrentActivityTaskPollers: 1})
	cw.RegisterActivity(&chaintq.Activities{
		EmbassyJobs: &nodeWriter{c: n.chain, self: n.addr}, EmbassyRegistry: &fakeRegistry{c: n.chain},
		EmbassyLinks: &nodeWriter{c: n.chain, self: n.addr},
		BlobSigner:   embassyblob.NewKeySigner(n.key), BlobDomain: embassyblob.Domain{ChainID: n.chain.chainID, Jobs: n.chain.contract},
	})
	require.NoError(n.t, jw.Start())
	require.NoError(n.t, cw.Start())
	n.workers = []worker.Worker{jw, cw}
}

func (n *simNode) stopWorkers() {
	for _, w := range n.workers {
		w.Stop()
	}
	n.workers = nil
}

// restartWorkers simulates a jobs-worker process restart: new embassyjobs.Activities
// whose keyring is re-loaded from the DB (KEK-sealed rows).
func (n *simNode) restartWorkers() {
	n.stopWorkers()
	kr, err := n.keys.Load(context.Background(), time.Hour, time.Hour)
	require.NoError(n.t, err)
	acts := *n.acts
	acts.Keyring = kr
	n.acts = &acts
	n.startWorkers()
}

// waitRow polls until a row matching where satisfies done.
func waitRow(t *testing.T, db *gorm.DB, timeout time.Duration, done func(models.EmbassyJob) bool, where string, args ...any) models.EmbassyJob {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var row models.EmbassyJob
	for time.Now().Before(deadline) {
		row = models.EmbassyJob{}
		if err := db.Where(where, args...).Order("id").Take(&row).Error; err == nil && done(row) {
			return row
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for row (%s): last state=%q err=%q reason=%d", where, row.State, row.Error, row.ReasonCode)
	return row
}

func stateIs(states ...string) func(models.EmbassyJob) bool {
	return func(r models.EmbassyJob) bool {
		for _, s := range states {
			if r.State == s {
				return true
			}
		}
		return false
	}
}

const argSecret = "ARG-SECRET-7f3a9c"

func (s *sim) submit() *models.EmbassyJob {
	s.t.Helper()
	row, err := s.a.svc.Submit(context.Background(), "0xabc0000000000000000000000000000000000001", s.b.addr.Hex(), "tools/echo",
		map[string]any{"msg": argSecret})
	require.NoError(s.t, err)
	return row
}

func (s *sim) inboundRow(states ...string) models.EmbassyJob {
	return waitRow(s.t, s.b.db, 20*time.Second, stateIs(states...), "direction = ?", models.EmbassyJobIn)
}

func (s *sim) outRow(id uint, states ...string) models.EmbassyJob {
	return waitRow(s.t, s.a.db, 30*time.Second, stateIs(states...), "id = ?", id)
}

func (s *sim) approve(row models.EmbassyJob, ok bool, reason uint8) {
	s.t.Helper()
	_, err := s.b.svc.Decide(context.Background(), "0xop00000000000000000000000000000000000001", row.ID, ok, reason)
	require.NoError(s.t, err)
}

// ── history inspection ────────────────────────────────────────────────────

func fetchHistory(t *testing.T, tc client.Client, wfID string) *historypb.History {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	it := tc.GetWorkflowHistory(ctx, wfID, "", false, enumspb.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	h := &historypb.History{}
	for it.HasNext() {
		ev, err := it.Next()
		require.NoError(t, err)
		h.Events = append(h.Events, ev)
	}
	require.NotEmpty(t, h.Events, "no history for %s", wfID)
	return h
}

// allPayloadBytes concatenates every Payload's data in a history, decoded —
// i.e. exactly what the workflow inputs/outputs, activity I/O, signals and
// failures carried.
func allPayloadBytes(h *historypb.History) []byte {
	var out []byte
	var walk func(m protoreflect.Message)
	walk = func(m protoreflect.Message) {
		if p, ok := m.Interface().(*commonpb.Payload); ok {
			out = append(out, p.GetData()...)
			out = append(out, '\n')
			return
		}
		m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			switch {
			case fd.IsList() && fd.Kind() == protoreflect.MessageKind:
				for i := 0; i < v.List().Len(); i++ {
					walk(v.List().Get(i).Message())
				}
			case fd.IsMap() && fd.MapValue().Kind() == protoreflect.MessageKind:
				v.Map().Range(func(_ protoreflect.MapKey, mv protoreflect.Value) bool { walk(mv.Message()); return true })
			case !fd.IsList() && !fd.IsMap() && fd.Kind() == protoreflect.MessageKind:
				walk(v.Message())
			}
			return true
		})
	}
	for _, ev := range h.Events {
		walk(ev.ProtoReflect())
	}
	return out
}

// assertNoContent fails if any decrypted job content reached a history.
func assertNoContent(t *testing.T, h *historypb.History, markers ...string) {
	t.Helper()
	text, err := protojson.Marshal(h)
	require.NoError(t, err)
	payloads := allPayloadBytes(h)
	for _, m := range markers {
		require.NotContains(t, string(payloads), m, "decrypted content in workflow payloads")
		require.NotContains(t, string(text), m, "decrypted content in workflow history")
	}
}

func replayer() worker.WorkflowReplayer {
	r := worker.NewWorkflowReplayer()
	r.RegisterWorkflow(OutboundJobWorkflow)
	r.RegisterWorkflow(OutboundWatchWorkflow)
	r.RegisterWorkflowWithOptions(InboundJobWorkflow, workflowOpts(chaintq.InboundJobWorkflowName))
	return r
}

// checkHistories replays each workflow's history with the current code (a
// worker restart mid-flight replays exactly this) and asserts no decrypted
// content in it. EMBASSY_DUMP_HISTORIES=1 also writes them to testdata for
// TestReplay_RecordedHistories.
func checkHistories(t *testing.T, tc client.Client, tag string, ids ...string) {
	t.Helper()
	for i, id := range ids {
		h := fetchHistory(t, tc, id)
		assertNoContent(t, h, argSecret, "RESULT-SECRET-")
		require.NoError(t, replayer().ReplayWorkflowHistory(quietLogger(), h), "replay %s", id)
		if os.Getenv("EMBASSY_DUMP_HISTORIES") != "" {
			b, err := temporalproto.CustomJSONMarshalOptions{Indent: "  "}.Marshal(h)
			require.NoError(t, err)
			dir := filepath.Join("testdata", "histories")
			require.NoError(t, os.MkdirAll(dir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s_%d.v1.json", tag, i)), b, 0o644))
		}
	}
}
