package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// fakeChain stands in for EmbassyAgreements + the finalized projector: every
// write updates the agreement and mirrors it into embassy_chain_agreements of
// both nodes, as the listener would after finality.
type fakeChain struct {
	mu    sync.Mutex
	dbs   []*gorm.DB
	calls []string
	fail  error
	// holdAnchor: anchors are sent but not mirrored (not finalized yet).
	holdAnchor bool
}

func (f *fakeChain) Domain() eip712.Domain {
	return eip712.AgreementsDomain(big.NewInt(31337), common.HexToAddress("0x00000000000000000000000000000000000a9ee5"))
}

func (f *fakeChain) mirror(sql string, args ...any) {
	for _, db := range f.dbs {
		if err := db.Exec(sql, args...).Error; err != nil {
			panic(err)
		}
	}
}

func (f *fakeChain) Propose(_ context.Context, p eip712.Proposal, auth chain.OfficerAuth) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return "", f.fail
	}
	f.calls = append(f.calls, "propose")
	f.mirror(`INSERT INTO embassy_chain_agreements (agreement_id, requester_addr, provider_addr, template_hash, terms_hash,
		valid_until, max_runs, status, block_number, log_index, propose_tx) VALUES (?, ?, ?, ?, ?, ?, ?, 'proposed', 1, 0, '0xp')`,
		hexNo0x(p.AgreementID), addr(p.Requester.Hex()), addr(p.Provider.Hex()), hexNo0x(p.TemplateHash), hexNo0x(p.TermsHash),
		int64(p.ValidUntil), int(p.MaxRuns))
	return "0xp", nil
}

func (f *fakeChain) set(id [32]byte, status, col, tx string) {
	f.mirror(`UPDATE embassy_chain_agreements SET status = ?, `+col+` = ? WHERE agreement_id = ?`, status, tx, hexNo0x(id))
}

func (f *fakeChain) Accept(_ context.Context, id [32]byte, _ chain.OfficerAuth) (string, error) {
	f.calls = append(f.calls, "accept")
	f.set(id, "active", "decision_tx", "0xa")
	return "0xa", nil
}

func (f *fakeChain) Reject(_ context.Context, id, _ [32]byte, _ chain.OfficerAuth) (string, error) {
	f.calls = append(f.calls, "reject")
	f.set(id, "rejected", "decision_tx", "0xr")
	return "0xr", nil
}

func (f *fakeChain) Cancel(_ context.Context, id [32]byte, _ chain.OfficerAuth) (string, error) {
	f.calls = append(f.calls, "cancel")
	f.set(id, "cancelled", "cancel_tx", "0xc")
	return "0xc", nil
}

func (f *fakeChain) RequestCancellation(_ context.Context, id [32]byte, _ chain.OfficerAuth) (string, error) {
	f.calls = append(f.calls, "request_cancellation")
	return "0xrc", nil // one side only: still active (the other must ask within 14 days)
}

type node struct {
	key   keyNode
	db    *gorm.DB
	svc   *Service
	srv   *httptest.Server
	relay *outbox.Relay
	audit []string
	mu    sync.Mutex
}

func (n *node) events() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return strings.Join(n.audit, ",")
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func newPair(t *testing.T) (*node, *node, *fakeChain, *clock) {
	ka, kb := newKey(t), newKey(t)
	reg := newRegistry(ka.addr, kb.addr)
	fc := &fakeChain{}
	clk := &clock{t: time.Now().UTC()}
	mk := func(k keyNode) *node {
		n := &node{key: k, db: testDB(t)}
		fc.dbs = append(fc.dbs, n.db)
		n.svc = New(Config{DB: n.db, Self: k.addr, Registry: reg, Now: clk.now,
			Chain: func() (ChainAgreements, error) { return fc, nil },
			Audit: func(_ context.Context, ev, _ string, _ map[string]string) {
				n.mu.Lock()
				n.audit = append(n.audit, ev)
				n.mu.Unlock()
			}})
		n.srv = httptest.NewServer(NewServer(ServerConfig{DB: n.db, Registry: reg, API: n.svc, Self: k.addr}))
		t.Cleanup(n.srv.Close)
		n.svc.cfg.PublicEndpoint = n.srv.URL
		opts := OutboxOptions
		opts.BaseBackoff, opts.MaxBackoff = time.Millisecond, time.Millisecond
		n.relay = outbox.NewRelay(n.db, map[string]outbox.Handler{TopicPeerSend: OutboxHandler(&Client{Self: k.addr, Sign: k.sign}, nil)}, opts)
		return n
	}
	return mk(ka), mk(kb), fc, clk
}

func pump(t *testing.T, nodes ...*node) {
	t.Helper()
	for i := 0; i < 3; i++ {
		for _, n := range nodes {
			if _, err := n.relay.Sweep(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func wmsTemplate() (TemplateDef, []byte) {
	return TemplateDef{TemplateID: "wms-stock", Name: "Daily stock", Format: "json", MaxBytes: 4096,
			Schema: json.RawMessage(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`)},
		[]byte(`{"sku":"SKU-1001","qty":42}`)
}

func pairNodes(t *testing.T, a, b *node) {
	ctx := context.Background()
	if _, err := a.svc.Pair(ctx, "op-a", b.key.addr.Hex(), b.srv.URL); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	pb, _ := b.svc.Peer(ctx, a.key.addr.Hex())
	if pb.TrustState != TrustPending || pb.PairDirection != dirInbound || pb.Endpoint != a.srv.URL || pb.X25519Pub == "" {
		t.Fatalf("B after request: %+v", pb)
	}
	if _, err := b.svc.ConfirmPeer(ctx, "op-b", a.key.addr.Hex(), true); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	pa, _ := a.svc.Peer(ctx, b.key.addr.Hex())
	if pa.TrustState != TrustTrusted {
		t.Fatalf("A after accept: %+v", pa)
	}
}

func sig() string { return "0x" + strings.Repeat("ab", 65) }

// F-FED-03/04/05/06/07/09/10 end to end on two in-process nodes.
func TestFederation_PairProposeVerifyAcceptRun(t *testing.T) {
	ctx := context.Background()
	a, b, fc, clk := newPair(t)

	// Before pairing, only pair.* messages pass.
	ack, _ := b.svc.HandlePeerMessage(ctx, embassyports.PeerMessage{FromNode: addr(a.key.addr.Hex()), MessageID: "x", Kind: kindAgreementTerms})
	if ack.Accepted {
		t.Fatal("untrusted peer's agreement message accepted")
	}
	pairNodes(t, a, b)
	if !strings.Contains(a.events(), EvPeerPaired) || !strings.Contains(b.events(), EvPeerPaired) {
		t.Fatalf("pairing not audited: %s / %s", a.events(), b.events())
	}

	// F-FED-04: template with example check and a stable hash.
	def, example := wmsTemplate()
	if _, err := a.svc.CreateTemplate(ctx, "off-a", def, []byte(`{"sku":1}`)); !errors.Is(err, ErrTemplateInvalid) {
		t.Fatalf("bad example accepted: %v", err)
	}
	tpl, err := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if err != nil || tpl.Version != 1 {
		t.Fatalf("template: %+v %v", tpl, err)
	}
	if h, _ := HashTemplate(tpl.TemplateDef); h != tpl.TemplateHash {
		t.Fatal("hash not reproducible")
	}
	tpl2, _ := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if tpl2.Version != 2 || tpl2.TemplateHash == tpl.TemplateHash {
		t.Fatalf("new version must get a new hash: %+v", tpl2)
	}

	// F-FED-05: draft → Officer signs → propose.
	req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash, ValidUntil: clk.now().Add(30 * 24 * time.Hour).Unix(),
		MaxRuns: 2, Schedule: "0 6 * * *", Conditions: Conditions{NoPII: true, LocalLLMOnly: true, HumanApproval: true, MaxBytes: 4096}}
	d, err := a.svc.DraftAgreement(ctx, req)
	if err != nil || !strings.HasPrefix(d.Digest, "0x") {
		t.Fatalf("draft: %+v %v", d, err)
	}
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	av, err := a.svc.Propose(ctx, "off-a", req, sig())
	if err != nil || av.Status != "proposed" || av.ProposeTx != "0xp" {
		t.Fatalf("propose: %+v %v", av, err)
	}
	pump(t, a, b)
	if err := b.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	bv, err := b.svc.Agreement(ctx, d.AgreementID)
	if err != nil || bv.LocalRole != roleProvider || bv.ChainStatus != "proposed" || "0x"+bv.TermsHash != d.TermsHash {
		t.Fatalf("provider view: %+v %v", bv, err)
	}
	if _, err := b.svc.TemplateByHash(ctx, tpl.TemplateHash); err != nil {
		t.Fatal("provider did not keep the template")
	}

	// F-FED-09: proposed is not runnable.
	if err := a.svc.CheckRunAllowed(ctx, d.AgreementID, clk.now()); !errors.Is(err, embassyports.ErrAgreementNotActive) ||
		!strings.Contains(err.Error(), "chain confirmation") {
		t.Fatalf("run on proposed: %v", err)
	}
	// The same answer through IAgreementState (SDD Table 20) is a Decision.
	if dec, err := a.svc.StatePort().CheckRunAllowed(ctx, d.AgreementID, clk.now()); err != nil || dec.Allowed ||
		!strings.Contains(dec.Reason, "chain confirmation") {
		t.Fatalf("port run on proposed: %+v %v", dec, err)
	}
	// Only the provider decides; accept → finalized active on both sides.
	if _, err := a.svc.Decide(ctx, "off-a", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: d.Deadline, OfficerSig: sig()}); !errors.Is(err, ErrBadState) {
		t.Fatalf("requester accepted: %v", err)
	}
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: d.Deadline, OfficerSig: sig()}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*node{a, b} {
		if err := n.svc.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		v, _ := n.svc.Agreement(ctx, d.AgreementID)
		if v.Status != "active" || v.ChainStatus != "active" {
			t.Fatalf("after accept: %+v", v)
		}
		if err := n.svc.CheckRunAllowed(ctx, d.AgreementID, clk.now()); err != nil {
			t.Fatalf("run on active: %v", err)
		}
		if err := n.svc.CheckDeliveryAllowed(ctx, d.AgreementID, clk.now()); err != nil {
			t.Fatalf("delivery on active: %v", err)
		}
	}
	port := b.svc.StatePort()
	if dec, err := port.CheckRunAllowed(ctx, d.AgreementID, clk.now()); err != nil || !dec.Allowed {
		t.Fatalf("port run on active: %+v %v", dec, err)
	}
	if dec, err := port.CheckDeliveryAllowed(ctx, d.AgreementID, tpl.TemplateHash, 10); err != nil || !dec.Allowed {
		t.Fatalf("port delivery on active: %+v %v", dec, err)
	}
	if dec, _ := port.CheckDeliveryAllowed(ctx, d.AgreementID, "0x"+strings.Repeat("ab", 32), 10); dec.Allowed ||
		!strings.Contains(dec.Reason, "template") {
		t.Fatalf("port delivery, other template: %+v", dec)
	}
	b.db.Exec("UPDATE embassy_report_agreements SET cond_max_bytes = 100 WHERE agreement_id = ?", strings.TrimPrefix(d.AgreementID, "0x"))
	if dec, _ := port.CheckDeliveryAllowed(ctx, d.AgreementID, tpl.TemplateHash, 101); dec.Allowed || !strings.Contains(dec.Reason, "101 bytes") {
		t.Fatalf("port delivery, too big: %+v", dec)
	}
	if _, err := port.GetAgreement(ctx, "0x"+strings.Repeat("00", 32)); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("port get unknown: %v", err)
	}
	// Run limit (K-05) and expiry (F-FED-08).
	b.db.Exec("UPDATE embassy_report_agreements SET runs_approved = 2 WHERE agreement_id = ?", strings.TrimPrefix(d.AgreementID, "0x"))
	if err := b.svc.CheckRunAllowed(ctx, d.AgreementID, clk.now()); !errors.Is(err, embassyports.ErrRunLimitReached) {
		t.Fatalf("run limit: %v", err)
	}
	clk.add(31 * 24 * time.Hour)
	if err := a.svc.CheckRunAllowed(ctx, d.AgreementID, clk.now()); !errors.Is(err, embassyports.ErrAgreementNotActive) {
		t.Fatalf("expired run: %v", err)
	}
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d.AgreementID); v.Status != "expired" || !strings.Contains(a.events(), EvAgreementExpired) {
		t.Fatalf("expiry: %+v %s", v.Status, a.events())
	}

	// F-FED-10 replay: wipe the derived status and rebuild from the projection.
	a.db.Exec("UPDATE embassy_report_agreements SET status = 'proposed', chain_status = ''")
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d.AgreementID); v.Status != "expired" || v.ChainStatus != "active" {
		t.Fatalf("replay: %+v", v)
	}
	if strings.Join(fc.calls, ",") != "propose,accept" {
		t.Fatalf("chain calls %v", fc.calls)
	}
}

// F-FED-06: terms whose hash differs from the finalized proposal never
// become an agreement.
func TestFederation_TermsMismatch(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	def, example := wmsTemplate()
	tpl, _ := a.svc.CreateTemplate(ctx, "off-a", def, example)
	req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash, ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: 1}
	d, _ := a.svc.DraftAgreement(ctx, req)
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	if _, err := a.svc.Propose(ctx, "off-a", req, sig()); err != nil {
		t.Fatal(err)
	}
	// A different body arrives first (forged maxRuns) — same agreement id.
	forged := d.Terms
	forged.MaxRuns = 999
	body, _ := json.Marshal(termsBody{Terms: forged, Template: tpl.TemplateDef})
	ack, err := b.svc.HandlePeerMessage(ctx, embassyports.PeerMessage{FromNode: addr(a.key.addr.Hex()), MessageID: "forged", Kind: kindAgreementTerms, Body: body})
	if err != nil || !ack.Accepted {
		t.Fatalf("pending store: %+v %v", ack, err)
	}
	if _, err := b.svc.Agreement(ctx, d.AgreementID); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("mismatched terms became visible: %v", err)
	}
	if !strings.Contains(b.events(), EvAgreementMismatch) {
		t.Fatalf("mismatch not audited: %s", b.events())
	}
}

// F-FED-07 change request, F-FED-08 withdraw / cancellation, F-FED-03 revoke.
func TestFederation_ChangeWithdrawCancelRevoke(t *testing.T) {
	ctx := context.Background()
	a, b, fc, clk := newPair(t)
	pairNodes(t, a, b)
	def, example := wmsTemplate()
	tpl, _ := a.svc.CreateTemplate(ctx, "off-a", def, example)
	propose := func(maxRuns int) Draft {
		req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash, ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: maxRuns}
		d, _ := a.svc.DraftAgreement(ctx, req)
		req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
		if _, err := a.svc.Propose(ctx, "off-a", req, sig()); err != nil {
			t.Fatal(err)
		}
		pump(t, a, b)
		_ = b.svc.Reconcile(ctx)
		_ = a.svc.Reconcile(ctx)
		return d
	}
	// Change request: rejected on chain + the ask reaches the requester.
	d1 := propose(5)
	if _, err := b.svc.Decide(ctx, "off-b", d1.AgreementID, DecisionRequest{Decision: "change_request", Deadline: d1.Deadline, OfficerSig: sig(),
		Reason: "too many runs", Change: &ChangeAsk{MaxRuns: 2}}); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d1.AgreementID); v.Status != "rejected" || !strings.Contains(a.events(), EvAgreementChangeReq) {
		t.Fatalf("change request: %s / %s", v.Status, a.events())
	}
	// Withdraw (requester, before acceptance).
	d2 := propose(1)
	if _, err := b.svc.Decide(ctx, "off-b", d2.AgreementID, DecisionRequest{Decision: "withdraw", Deadline: d2.Deadline, OfficerSig: sig()}); !errors.Is(err, ErrBadState) {
		t.Fatalf("provider withdrew: %v", err)
	}
	if _, err := a.svc.Decide(ctx, "off-a", d2.AgreementID, DecisionRequest{Decision: "withdraw", Deadline: d2.Deadline, OfficerSig: sig()}); err != nil {
		t.Fatal(err)
	}
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d2.AgreementID); v.Status != "cancelled" {
		t.Fatalf("withdraw: %+v", v)
	}
	// Cancellation of an active agreement needs both sides (14-day window).
	d3 := propose(1)
	_, _ = b.svc.Decide(ctx, "off-b", d3.AgreementID, DecisionRequest{Decision: "accept", Deadline: d3.Deadline, OfficerSig: sig()})
	_ = a.svc.Reconcile(ctx)
	if _, err := a.svc.Decide(ctx, "off-a", d3.AgreementID, DecisionRequest{Decision: "request_cancellation", Deadline: d3.Deadline, OfficerSig: sig()}); err != nil {
		t.Fatal(err)
	}
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d3.AgreementID); v.Status != "active" {
		t.Fatalf("one-sided cancellation ended the agreement: %+v", v)
	}
	// Revoke: one-sided and immediate; active agreements suspended on both sides.
	if err := a.svc.RevokePeer(ctx, "op-a", b.key.addr.Hex()); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	for _, n := range []*node{a, b} {
		v, _ := n.svc.Agreement(ctx, d3.AgreementID)
		if !v.Suspended {
			t.Fatalf("not suspended after revoke: %+v", v)
		}
		if err := n.svc.CheckRunAllowed(ctx, d3.AgreementID, clk.now()); err == nil || !strings.Contains(err.Error(), "suspended") {
			t.Fatalf("run after revoke: %v", err)
		}
	}
	if p, _ := b.svc.Peer(ctx, a.key.addr.Hex()); p.TrustState != TrustRevoked {
		t.Fatalf("B not told: %+v", p)
	}
	_ = fc
	_ = llm.CSVSpec{}
	_ = canon.Terms{}
}

// F-FED-04: a CSV template validates its example against the column spec.
func TestTemplates_CSV(t *testing.T) {
	a, _, _, _ := newPair(t)
	def := TemplateDef{TemplateID: "stock-csv", Name: "Stock CSV", Format: "csv", MaxBytes: 1024,
		CSV: &llm.CSVSpec{Columns: []llm.CSVColumn{{Name: "sku", Required: true}, {Name: "qty", Type: llm.CSVInt, Required: true}}}}
	if _, err := a.svc.CreateTemplate(context.Background(), "x", def, []byte("sku,qty\nA,1\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.CreateTemplate(context.Background(), "x", def, []byte("sku,qty\nA,notint\n")); !errors.Is(err, ErrTemplateInvalid) {
		t.Fatalf("bad csv example: %v", err)
	}
	list, _ := a.svc.Templates(context.Background())
	if len(list) != 1 || list[0].CSV == nil {
		t.Fatalf("list: %+v", list)
	}
}

// F-FED-04 hash vector: SHA256 of the JCS form of the WMS template v1,
// cross-checked with an independent canonical-JSON implementation (Python
// json.dumps(sort_keys, compact separators)).
func TestTemplateHashVector(t *testing.T) {
	def, _ := wmsTemplate()
	def.Version = 1
	h, err := HashTemplate(def)
	if err != nil || h != "0ed24c14d743eaa76d150d8511974f4e1633bd05cdf7cf566c32800c9f63d223" {
		t.Fatalf("template hash = %s (%v)", h, err)
	}
}
