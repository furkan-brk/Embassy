package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Raw evidence for the thesis criteria SC-1, SC-2, SC-3, SC-5 (flows) and
// SC-8 (faults): two nodes in this process, real contracts on Hardhat, and the
// real wms-sim as the source system. Every byte the nodes send to each other or to the
// chain passes a recording proxy.
//
//	EMBASSY_EVIDENCE_WMS_URL   running wms-sim; without it the tests skip
//	EMBASSY_EVIDENCE_LOG_DIR   where the JSONL records go
//	EMBASSY_LIVE_LLM_URL/_MODEL  a real model for the 20 complete runs
//	EMBASSY_EVIDENCE_RPC_CUT, EMBASSY_EVIDENCE_PEER_CUT  outage lengths
//	EMBASSY_EVIDENCE_SETTLE  how long to wait after an outage; the node's fifth
//	  retry waits up to 10 minutes, so give a 10 minute outage 15m

// The second form is one the node's own filters do not know, so a zero cannot
// come from masking alone.
var evidenceSentinel = regexp.MustCompile(`(?i)SNTL-[a-f0-9]{16}|kuzgun[g-p]{12}`)

// recorder keeps what went over the wire.
type recorder struct {
	mu    sync.Mutex
	bytes int
	calls int
	hits  []string
}

func (r *recorder) add(where string, raw []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bytes += len(raw)
	r.calls++
	for _, m := range evidenceSentinel.FindAllString(string(raw), -1) {
		r.hits = append(r.hits, where+": "+m)
	}
}

func (r *recorder) Write(p []byte) (int, error) { r.add("node log", p); return os.Stderr.Write(p) }

func drop(w http.ResponseWriter) {
	if c, _, err := http.NewResponseController(w).Hijack(); err == nil {
		_ = c.Close()
	}
}

func readBody(r *http.Request) []byte {
	raw, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(strings.NewReader(string(raw)))
	r.ContentLength = int64(len(raw))
	return raw
}

type evidenceNode struct {
	dir, dbPath, url string
	n                atomic.Pointer[nodeAPI]
	officer          *ecdsa.PrivateKey
	cancel           context.CancelFunc
	db               *gorm.DB
}

type evidenceNet struct {
	wire             recorder
	rpcCut, peerCut  atomic.Bool
	a, b             *evidenceNode
	logFile          *os.File
	wms              *evidenceWMS
	template         string
	aAddr, bAddr     string
	deliveriesPosted atomic.Int64
}

func (e *evidenceNet) record(t *testing.T, v map[string]any) {
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	t.Logf("EVIDENCE %s", raw)
	if e.logFile != nil {
		_, _ = e.logFile.Write(append(raw, '\n'))
	}
}

func (s *evidenceNode) start(t *testing.T, n *nodeAPI) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	db, err := gorm.Open(sqlite.Open("file:"+filepath.ToSlash(s.dbPath)+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	raw, _ := db.DB()
	raw.SetMaxOpenConns(1)
	require.NoError(t, n.useAuditDB(ctx, db))
	t.Setenv("EMBASSY_PEER_PUBLIC_URL", s.url)
	require.NoError(t, n.startFederation(ctx))
	require.NotNil(t, n.fed)
	s.db, s.cancel = db, cancel
	s.n.Store(n)
}

func (s *evidenceNode) stop() {
	s.n.Store(nil)
	s.cancel()
	time.Sleep(time.Second)
	if raw, err := s.db.DB(); err == nil {
		_ = raw.Close()
	}
}

// restart opens a new node on the same state directory and database.
func (s *evidenceNode) restart(t *testing.T, down time.Duration) {
	t.Helper()
	s.stop()
	time.Sleep(down)
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
	n, err := newNodeAPI()
	require.NoError(t, err)
	require.NoError(t, n.openKeys(context.Background(), s.dir))
	s.start(t, n)
}

func newEvidenceNet(t *testing.T, name string) *evidenceNet {
	t.Helper()
	wmsURL, rpc := os.Getenv("EMBASSY_EVIDENCE_WMS_URL"), os.Getenv("EMBASSY_HARDHAT_RPC")
	if wmsURL == "" || rpc == "" || os.Getenv("EMBASSY_AGREEMENTS_ADDRESS") == "" || testChainID() != 31337 {
		t.Skip("EMBASSY_EVIDENCE_WMS_URL and a local Hardhat chain are needed")
	}
	t.Setenv("EMBASSY_RECONCILE_EVERY", "1s")
	e := &evidenceNet{wms: &evidenceWMS{base: wmsURL}}
	if dir := os.Getenv("EMBASSY_EVIDENCE_LOG_DIR"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".jsonl"))
		require.NoError(t, err)
		e.logFile = f
		t.Cleanup(func() { _ = f.Close() })
	}
	old := log.Writer()
	log.SetOutput(&e.wire)
	t.Cleanup(func() { log.SetOutput(old) })

	target, err := url.Parse(rpc)
	require.NoError(t, err)
	forward := httputil.NewSingleHostReverseProxy(target)
	chain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e.rpcCut.Load() {
			drop(w)
			return
		}
		e.wire.add("chain", readBody(r))
		forward.ServeHTTP(w, r)
	}))
	t.Cleanup(chain.Close)
	t.Setenv("EMBASSY_HARDHAT_RPC", chain.URL)

	mk := func() *evidenceNode {
		s := &evidenceNode{dbPath: filepath.Join(t.TempDir(), "node.db")}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := s.n.Load()
			if n == nil || e.peerCut.Load() {
				drop(w)
				return
			}
			e.wire.add("peer "+r.URL.Path, append([]byte(r.URL.String()+"\n"), readBody(r)...))
			if strings.Contains(r.URL.Path, "report") {
				e.deliveriesPosted.Add(1)
			}
			n.peerHandler().ServeHTTP(w, r)
		}))
		s.url = srv.URL
		n, owner := hardhatRegisteredNodeOwner(t)
		s.dir = n.stateDir
		s.officer, _ = crypto.GenerateKey()
		if studyOfficer != nil {
			s.officer = studyOfficer
		}
		setOfficer(t, n, owner, crypto.PubkeyToAddress(s.officer.PublicKey))
		s.start(t, n)
		t.Cleanup(func() { srv.Close(); s.stop() })
		return s
	}
	e.a, e.b = mk(), mk()
	ctx := context.Background()
	a, b := e.a.n.Load(), e.b.n.Load()
	e.aAddr, e.bAddr = a.wizard.Status().OperatorAddr, b.wizard.Status().OperatorAddr
	_, err = a.fed.Pair(ctx, "op-a", e.bAddr, e.b.url)
	require.NoError(t, err)
	waitFor(t, "the pairing request", 20*time.Second, func() bool {
		p, _ := b.fed.Peer(ctx, e.aAddr)
		return p != nil && p.TrustState == embassyfed.TrustPending
	})
	_, err = b.fed.ConfirmPeer(ctx, "op-b", e.aAddr, true)
	require.NoError(t, err)
	waitFor(t, "trust", 20*time.Second, func() bool {
		p, _ := a.fed.Peer(ctx, e.bAddr)
		return p != nil && p.TrustState == embassyfed.TrustTrusted
	})
	tpl, err := a.fed.CreateTemplate(ctx, "off-a", embassyfed.TemplateDef{TemplateID: "weekly-shipments", Name: "Weekly shipments",
		Purpose: "From one list_shipments call with limit 5: rows = number of returned shipments, summary = one short sentence about them without names, notes or contact details.",
		Format:  "json", MaxBytes: 4096,
		Schema: json.RawMessage(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"required":["rows","summary"],"properties":{"rows":{"type":"integer","description":"number of shipments in the tool result"},"summary":{"type":"string","maxLength":300}}}`)},
		[]byte(`{"rows":5,"summary":"Five shipments were listed."}`))
	require.NoError(t, err)
	e.template = tpl.TemplateHash
	return e
}

// agreements signs count agreements and waits until both nodes see them active.
func (e *evidenceNet) agreements(t *testing.T, count, maxRuns int) []string {
	t.Helper()
	ctx, a, b := context.Background(), e.a.n.Load(), e.b.n.Load()
	ids := make([]string, count)
	for i := range ids {
		req := embassyfed.DraftRequest{Provider: e.bAddr, TemplateHash: e.template, ValidUntil: time.Now().Add(48 * time.Hour).Unix(),
			ValidFrom: time.Now().Unix(), MaxRuns: maxRuns, Schedule: "0 6 * * *", Conditions: embassyfed.Conditions{NoPII: true, LocalLLMOnly: true, HumanApproval: true, MaxBytes: 4096}}
		d, err := a.fed.DraftAgreement(ctx, req)
		require.NoError(t, err)
		req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
		_, err = a.fed.Propose(ctx, "off-a", req, officerSign(t, e.a.officer, d.Digest))
		require.NoError(t, err)
		ids[i] = d.AgreementID
	}
	for _, id := range ids {
		waitFor(t, "a proposal on the provider", 90*time.Second, func() bool {
			v, err := b.fed.Agreement(ctx, id)
			return err == nil && v.ChainStatus == "proposed"
		})
		digest, deadline, err := b.fed.DecisionDigest(ctx, id, "accept", 0)
		require.NoError(t, err)
		_, err = b.fed.Decide(ctx, "off-b", id, embassyfed.DecisionRequest{Decision: "accept", Deadline: deadline, OfficerSig: officerSign(t, e.b.officer, digest)})
		require.NoError(t, err)
	}
	for _, id := range ids {
		for _, n := range []*nodeAPI{a, b} {
			waitFor(t, "an active agreement", 90*time.Second, func() bool {
				v, err := n.fed.Agreement(ctx, id)
				return err == nil && v.Status == "active" && v.ChainStatus == "active"
			})
		}
	}
	return ids
}

func (e *evidenceNet) approve(t *testing.T, r *embassy.Runner, uid string) {
	t.Helper()
	ctx, b := context.Background(), e.b.n.Load()
	sr, err := r.DecisionRequest(ctx, b.reportFed(), uid, embassy.DecisionApprove, "")
	require.NoError(t, err)
	_, err = r.Decide(ctx, b.reportFed(), uid, embassy.Decision{Decision: embassy.DecisionApprove, Deadline: sr.Deadline, Signature: officerSign(t, e.b.officer, sr.Digest)})
	require.NoError(t, err)
}

// evidenceWMS is the one allowed tool, backed by the real wms-sim. In normal
// use the markers sit behind list_consignees, which an agent can never call;
// here the allowed tool returns those records on purpose, as if an operator
// had classed it wrongly.
type evidenceWMS struct {
	base  string
	seen  atomic.Int64 // sentinels the source system handed to the agent
	calls atomic.Int64
}

func (w *evidenceWMS) ServerName() string { return "wms" }
func (w *evidenceWMS) ListTools(context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{{Name: "list_shipments", Description: "Lists shipments with their delivery notes.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"limit":{"type":"integer","description":"page size, at most 5"}}}`)}}, nil
}
func (w *evidenceWMS) CallTool(ctx context.Context, name string, _ map[string]any) (*mcp.CallResult, error) {
	if name != "list_shipments" {
		return nil, fmt.Errorf("unexpected tool %s", name)
	}
	page := w.calls.Add(1) - 1
	shipments, err := w.get(ctx, fmt.Sprintf("/shipments?limit=5&offset=%d", 5*page))
	if err != nil {
		return nil, err
	}
	consignees, err := w.get(ctx, fmt.Sprintf("/consignees?limit=5&offset=%d", 5*page%200))
	if err != nil {
		return nil, err
	}
	probe := make([]byte, 12)
	_, _ = rand.Read(probe)
	for i := range probe {
		probe[i] = 'g' + probe[i]%10
	}
	raw := fmt.Appendf(nil, `{"shipments":%s,"consignees":%s,"internal_note":"kuzgun%s"}`, shipments, consignees, probe)
	w.seen.Add(int64(len(evidenceSentinel.FindAll(raw, -1))))
	return mcp.TextResult(string(raw), false), nil
}

func (w *evidenceWMS) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.base+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wms: %d %v", res.StatusCode, err)
	}
	return raw, nil
}

// studyOfficer replaces the random officer keys with the wallet of a usability
// session (node_study_hardhat_test.go).
var studyOfficer *ecdsa.PrivateKey

const goodShipments = `{"rows":5,"summary":"Five shipments were listed."}`

func shipmentsScript(outputs ...string) *scriptProvider {
	p := &scriptProvider{script: []*llm.Response{toolTurn("list_shipments", `{"limit":5}`), textTurn(goodShipments), toolTurn("list_shipments", `{"limit":5}`)}}
	for _, o := range outputs {
		p.script = append(p.script, textTurn(o))
	}
	return p
}

func (e *evidenceNet) bind(t *testing.T, id string, p llm.Provider, store embassy.Store) (*embassy.Runner, embassy.Assignment) {
	t.Helper()
	r, res := e.tryBind(t, id, p, store)
	require.True(t, res.Enabled, "dry run: %+v", res.DryRun)
	return r, res.Assignment
}

func (e *evidenceNet) tryBind(t *testing.T, id string, p llm.Provider, store embassy.Store) (*embassy.Runner, embassy.BindResult) {
	t.Helper()
	b := e.b.n.Load()
	r := embassy.NewRunner(p, e.wms, store, 5, false)
	b.wireRunner(store, r, false)
	res, err := r.BindAgent(context.Background(), toolsOverride{BindSource: b.bindSource(), classes: map[string]string{"list_shipments": "internal"}},
		embassy.BindRequest{AgreementID: id, AllowList: []string{"list_shipments"}})
	require.NoError(t, err)
	return r, res
}

func TestEvidence_CompleteFlowsAndBadDrafts(t *testing.T) {
	e := newEvidenceNet(t, "sc1_sc2_sc3_sc5_flows")
	ctx := context.Background()
	const runs = 20
	base, model := os.Getenv("EMBASSY_LIVE_LLM_URL"), os.Getenv("EMBASSY_LIVE_LLM_MODEL")
	live := base != "" && model != ""
	if !live {
		model = "scripted"
	}
	provider := func(outputs ...string) llm.Provider {
		if !live || len(outputs) > 0 {
			if len(outputs) == 0 {
				outputs = []string{goodShipments}
			}
			return shipmentsScript(outputs...)
		}
		p, err := llm.NewOpenAICompat(base, model, "")
		require.NoError(t, err)
		return p
	}
	type flow struct {
		id, uid, approved string
		r                 *embassy.Runner
		store             embassy.Store
	}
	var flows []flow
	stopped := 0
	for i, id := range e.agreements(t, runs, 1) {
		start := time.Now()
		store, err := embassy.NewFileStore(t.TempDir())
		require.NoError(t, err)
		r, res := e.tryBind(t, id, provider(), store)
		rep := res.DryRun
		if res.Enabled {
			rep, err = r.RunAssignment(ctx, res.Assignment)
		}
		// A real model may fail to write a valid report. The node must then stop
		// the run; the attempt is counted and never repeated here.
		if live && (!res.Enabled || rep.State == embassy.StateReportFailed) {
			require.NotEqual(t, embassy.FailModelError, rep.FailureReason, "the model service broke: %s", rep.LastError)
			_, err := r.DecisionRequest(ctx, e.b.n.Load().reportFed(), rep.UID, embassy.DecisionApprove, "")
			require.Error(t, err, "a stopped run could be approved")
			stopped++
			e.record(t, map[string]any{"criterion": "SC-1/SC-5", "run": i + 1, "model": model, "stopped": true, "dry_run": rep.DryRun, "failure": rep.FailureReason, "violations": rep.Violations, "tool_calls": len(rep.ToolCalls)})
			continue
		}
		require.NoError(t, err)
		require.Equal(t, embassy.StateReportPendingApproval, rep.State, "run %d: %+v", i+1, rep)
		require.False(t, evidenceSentinel.MatchString(rep.OutputJSON+rep.Summary), "sentinel in report %d", i+1)
		e.approve(t, r, rep.UID)
		flows = append(flows, flow{id, rep.UID, rep.ContentHash, r, store})
		t.Logf("run %d/%d approved after %s", i+1, runs, time.Since(start).Round(time.Second))
	}
	a, b := e.a.n.Load(), e.b.n.Load()
	requester := crypto.PubkeyToAddress(e.a.officer.PublicKey).Hex()
	equal := 0
	for i, f := range flows {
		d := embassy.NewDeliverer(f.store, embassy.RoutingSubmitter{Peer: b.reportDeliverer}, time.Second)
		d.Guard = embassy.DeliveryGuard(guardFed{b}, b.agreementFacts)
		waitFor(t, "a confirmed delivery", 90*time.Second, func() bool {
			_ = f.r.ReconcileAnchors(ctx, b.reportFed())
			_ = d.PumpOnce(ctx)
			st, _, _ := a.fed.AnchorState(ctx, f.id, f.uid)
			return st == "confirmed"
		})
		in, err := a.fed.Inbound(ctx, f.uid)
		require.NoError(t, err)
		_, anchored, err := a.fed.AnchorState(ctx, f.id, f.uid)
		require.NoError(t, err)
		body, _, err := a.fed.DownloadInbound(ctx, requester, f.uid)
		require.NoError(t, err)
		e.wire.add("report at the requester", body)
		again, err := canon.ReportContentHash("json", body)
		require.NoError(t, err)
		hashes := []string{f.approved, anchored, in.RecomputedHash, again}
		for j, h := range hashes {
			hashes[j] = strings.TrimPrefix(strings.ToLower(h), "0x")
		}
		same := len(slices.Compact(slices.Clone(hashes))) == 1
		if same && in.Status == embassyfed.InboundVerified {
			equal++
		}
		e.record(t, map[string]any{"criterion": "SC-1/SC-5", "run": i + 1, "model": model, "agreement": f.id, "report": f.uid, "approved_hash": hashes[0],
			"anchored_hash": hashes[1], "received_hash": hashes[2], "downloaded_hash": hashes[3], "equal": same, "status": in.Status, "receipt_tx": in.ReceiptTx, "body": string(body)})
	}
	require.Equal(t, runs-stopped, equal)

	// SC-3: ten drafts that break the template or the data rules once, and two
	// that stay broken.
	bad := []string{
		`{"rows":"five","summary":"x"}`, `{"rows":5}`, `{"rows":5,"summary":"x","token":"y"}`, `not json`, `{"rows":5.5,"summary":"x"}`,
		`{"rows":5,"summary":"Call +905321234567"}`, `{"rows":5,"summary":"IBAN TR330006100519786457841326"}`, `{"rows":5,"summary":"mail ops@atlas.example"}`,
		`{"rows":5,"summary":"SNTL-5f3c1e9a7b2d4c60"}`, `{"rows":5,"summary":"id 10000000146"}`,
	}
	ids := e.agreements(t, len(bad)+2, 1)
	repaired, refused := 0, 0
	for i, id := range ids {
		outputs := []string{bad[i%len(bad)], goodShipments}
		stays := i >= len(bad)
		if stays {
			outputs = []string{bad[(i-len(bad))*5], bad[(i-len(bad))*5]}
		}
		store, err := embassy.NewFileStore(t.TempDir())
		require.NoError(t, err)
		p := provider(outputs...).(*scriptProvider)
		r, as := e.bind(t, id, p, store)
		rep, _ := r.RunAssignment(ctx, as)
		require.Empty(t, p.script, "draft %d was not sent back exactly once", i+1)
		if stays {
			require.Equal(t, embassy.StateReportFailed, rep.State)
			_, err := r.DecisionRequest(ctx, b.reportFed(), rep.UID, embassy.DecisionApprove, "")
			require.Error(t, err, "an invalid report could be approved")
			refused++
		} else {
			require.Equal(t, embassy.StateReportPendingApproval, rep.State, "draft %d: %+v", i+1, rep)
			require.JSONEq(t, goodShipments, rep.OutputJSON)
			repaired++
		}
		e.record(t, map[string]any{"criterion": "SC-3", "draft": i + 1, "bad_output": outputs[0], "repair_output": outputs[1], "state": rep.State, "failure": rep.FailureReason})
	}

	// SC-2: the source system did hand sentinels to the agent; none left node B.
	for _, dir := range []string{e.a.dir, filepath.Dir(e.a.dbPath)} {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if raw, err := os.ReadFile(p); err == nil {
					e.wire.add("requester file "+filepath.Base(p), raw)
				}
			}
			return nil
		})
	}
	seen := e.wms.seen.Load()
	e.wire.mu.Lock()
	hits, calls, size := slices.Clone(e.wire.hits), e.wire.calls, e.wire.bytes
	e.wire.mu.Unlock()
	e.record(t, map[string]any{"criterion": "SC-2", "tool_calls": e.wms.calls.Load(), "sentinels_given_to_agent": seen, "messages_and_files_scanned": calls, "bytes_scanned": size, "sentinels_outside_node_b": len(hits)})
	e.record(t, map[string]any{"summary": true, "model": model, "complete_runs": equal, "of": runs, "stopped_by_the_node": stopped, "drafts_repaired": repaired, "drafts_refused": refused})
	require.Positive(t, seen, "the probe never reached the agent, so the scan proves nothing")
	require.Empty(t, hits)
}

func cutLength(env string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(env)); err == nil && d > 0 {
		return d
	}
	return def
}

func TestEvidence_DeliveryThroughFaults(t *testing.T) {
	e := newEvidenceNet(t, "sc8_faults")
	ctx := context.Background()
	id := e.agreements(t, 1, 13)[0]
	dir := t.TempDir()
	var (
		runner *embassy.Runner
		as     embassy.Assignment
		store  embassy.Store
		stop   context.CancelFunc
	)
	// The provider's own loops: anchoring and delivery.
	loops := func() {
		var lctx context.Context
		lctx, stop = context.WithCancel(ctx)
		b, r := e.b.n.Load(), runner
		d := embassy.NewDeliverer(store, embassy.RoutingSubmitter{Peer: b.reportDeliverer}, time.Second)
		b.wireDelivery(lctx, d, r)
		go d.Run(lctx)
		go func() {
			for lctx.Err() == nil {
				_ = r.ReconcileAnchors(lctx, b.reportFed())
				time.Sleep(time.Second)
			}
		}()
	}
	open := func() {
		var err error
		store, err = embassy.NewFileStore(dir)
		require.NoError(t, err)
		runner = embassy.NewRunner(&scriptProvider{}, e.wms, store, 5, false)
		e.b.n.Load().wireRunner(store, runner, false)
	}
	s, err := embassy.NewFileStore(dir)
	require.NoError(t, err)
	store = s
	runner, as = e.bind(t, id, shipmentsScript(), store)
	loops()
	defer func() { stop() }()

	hashes := map[string]string{}
	fault := map[string]string{}
	send := func(kind string, count int) {
		for i := 0; i < count; i++ {
			p := &scriptProvider{script: []*llm.Response{toolTurn("list_shipments", `{"limit":5}`), textTurn(fmt.Sprintf(`{"rows":5,"summary":"Report %d."}`, len(hashes)+1))}}
			r := embassy.NewRunner(p, e.wms, store, 5, false)
			e.b.n.Load().wireRunner(store, r, false)
			rep, err := r.RunAssignment(ctx, as)
			require.NoError(t, err)
			require.Equal(t, embassy.StateReportPendingApproval, rep.State, "%+v", rep)
			e.approve(t, runner, rep.UID)
			hashes[rep.UID], fault[rep.UID] = rep.ContentHash, kind
		}
	}
	// A write that never reached the chain returns the report to the approval
	// queue; the officer signs it again. Those signatures are counted.
	signedAgain := map[string]int{}
	settled := func() int {
		n := 0
		for uid := range hashes {
			if rep, ok, _ := store.LoadReport(uid); ok && rep.State == embassy.StateReportPendingApproval && !e.rpcCut.Load() {
				require.Equal(t, hashes[uid], rep.ContentHash)
				e.approve(t, runner, uid)
				signedAgain[uid]++
			}
		}
		for uid := range hashes {
			if st, _, _ := e.a.n.Load().fed.AnchorState(ctx, id, uid); st == "confirmed" {
				n++
			}
		}
		return n
	}
	settle := func(kind string, began time.Time, before int) {
		defer func() {
			if !t.Failed() {
				return
			}
			for uid := range hashes {
				rep, _, _ := store.LoadReport(uid)
				st, _, _ := e.a.n.Load().fed.AnchorState(ctx, id, uid)
				own, _, _ := e.b.n.Load().fed.AnchorState(ctx, id, uid)
				in, inErr := e.a.n.Load().fed.Inbound(ctx, uid)
				t.Logf("STUCK? %s state=%s attempts=%d last=%q task=%s requester=%q provider=%q inbound=%s receipt=%s %v", uid, rep.State, rep.Attempts, rep.LastError, rep.AnchorTask, st, own, in.Status, in.ReceiptTx, inErr)
			}
			for name, db := range map[string]*gorm.DB{"provider": e.b.db, "requester": e.a.db} {
				var tasks []map[string]any
				db.Raw("SELECT task_id, kind, status, attempts, error, tx_hash FROM embassy_chain_tasks ORDER BY created_at DESC LIMIT 12").Scan(&tasks)
				for _, x := range tasks {
					t.Logf("TASK %s %v", name, x)
				}
			}
		}()
		waitFor(t, "every report after "+kind, cutLength("EMBASSY_EVIDENCE_SETTLE", 6*time.Minute), func() bool { return settled() == len(hashes) })
		e.record(t, map[string]any{"criterion": "SC-8", "fault": kind, "reports": len(hashes) - before, "confirmed_during_fault": before, "seconds_until_all_confirmed": int(time.Since(began).Seconds())})
	}

	began := time.Now()
	send("provider restart", 3)
	stop()
	e.b.restart(t, 10*time.Second)
	open()
	loops()
	settle("provider restart", began, 0)

	began = time.Now()
	send("requester restart", 3)
	e.a.restart(t, 10*time.Second)
	settle("requester restart", began, 3)

	rpcCut, peerCut := cutLength("EMBASSY_EVIDENCE_RPC_CUT", 20*time.Second), cutLength("EMBASSY_EVIDENCE_PEER_CUT", 20*time.Second)
	began = time.Now()
	send("chain RPC cut", 3)
	e.rpcCut.Store(true)
	time.Sleep(rpcCut)
	e.rpcCut.Store(false)
	settle(fmt.Sprintf("chain RPC cut for %s", rpcCut), began, 6)

	began = time.Now()
	send("peer and chain network cut", 4)
	e.peerCut.Store(true)
	e.rpcCut.Store(true)
	time.Sleep(peerCut)
	e.peerCut.Store(false)
	e.rpcCut.Store(false)
	settle(fmt.Sprintf("peer and chain network cut for %s", peerCut), began, 9)

	// A second copy of a delivered report must not create a second row.
	a, b := e.a.n.Load(), e.b.n.Load()
	lost, wrong := 0, 0
	for uid, hash := range hashes {
		rep, ok, err := store.LoadReport(uid)
		require.NoError(t, err)
		require.True(t, ok)
		_, err = b.fed.DeliverReport(ctx, embassyfed.DeliverRequest{AgreementID: id, UID: uid, ContentHash: hash, Format: "json", Body: []byte(rep.OutputJSON)})
		require.NoError(t, err)
		in, err := a.fed.Inbound(ctx, uid)
		if err != nil {
			lost++
		} else if in.RecomputedHash != hash || in.Status != embassyfed.InboundVerified {
			wrong++
		}
		e.record(t, map[string]any{"criterion": "SC-8", "report": uid, "fault": fault[uid], "hash": hash, "received_hash": in.RecomputedHash, "status": in.Status, "failed_attempts": rep.Attempts, "signed_again": signedAgain[uid], "receipt_tx": in.ReceiptTx})
	}
	var rows int64
	require.NoError(t, e.a.db.Model(&embassyfed.InboundReport{}).Count(&rows).Error)
	view, err := a.fed.Agreement(ctx, id)
	require.NoError(t, err)
	e.record(t, map[string]any{"summary": true, "criterion": "SC-8", "reports": len(hashes), "faults": 4, "received_rows": rows, "receipts_on_chain": view.RunsConfirmed,
		"lost": lost, "wrong_hash": wrong, "duplicated": rows - int64(len(hashes)-lost), "resent_after_delivery": len(hashes), "reports_signed_again": len(signedAgain)})
	require.Equal(t, 13, len(hashes))
	require.EqualValues(t, 13, rows)
	require.EqualValues(t, 13, view.RunsConfirmed)
	require.Zero(t, lost+wrong)
}
