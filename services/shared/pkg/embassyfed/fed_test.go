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
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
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
	key     keyNode
	officer keyNode
	db      *gorm.DB
	svc     *Service
	srv     *httptest.Server
	relay   *outbox.Relay
	audit   []string
	mu      sync.Mutex
}

func (n *node) signDigestHex(t *testing.T, digestHex string) string {
	t.Helper()
	s, err := crypto.Sign(common.HexToHash(digestHex).Bytes(), n.officer.key)
	if err != nil {
		t.Fatal(err)
	}
	s[64] += 27
	return "0x" + common.Bytes2Hex(s)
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
		off := newKey(t)
		n := &node{key: k, officer: off, db: testDB(t)}
		if err := n.db.Exec(`INSERT INTO embassy_chain_officers (node_addr, officer_addr, active, block_number, log_index) VALUES (?, ?, TRUE, 1, 0)`,
			addr(k.addr.Hex()), addr(off.addr.Hex())).Error; err != nil {
			t.Fatal(err)
		}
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
		n.relay = outbox.NewRelay(n.db, map[string]outbox.Handler{TopicPeerSend: OutboxHandler(&Client{Self: k.addr, Sign: k.sign}, n.svc.OnAck)}, opts)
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
	// The wallet-signable form names the same message (F-UI-03).
	if d.TypedData["digest"] != d.Digest || d.TypedData["primaryType"] != "ProposeAgreement" {
		t.Fatalf("draft typed data: %v", d.TypedData)
	}
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	av, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest))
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
	// Both sides name the agreed version (v1), though a newer one exists.
	list, err := a.svc.AgreementList(ctx, "", "", 0)
	if err != nil || len(list) != 1 || list[0].TemplateName != def.Name || list[0].TemplateVersion != 1 || bv.TemplateName != def.Name {
		t.Fatalf("template name missing: %+v / %+v (%v)", list, bv, err)
	}
	// One agreement carries the definition of the agreed version; lists do not.
	if av, err = a.svc.Agreement(ctx, d.AgreementID); err != nil {
		t.Fatal(err)
	}
	for side, v := range map[string]AgreementView{"requester": av, "provider": bv} {
		if v.Template == nil || v.Template.Version != 1 || len(v.Template.Schema) == 0 && v.Template.CSV == nil {
			t.Fatalf("%s: agreed template missing: %+v", side, v.Template)
		}
	}
	if list[0].Template != nil {
		t.Fatal("the list must not carry template definitions")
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
	if _, err := a.svc.Decide(ctx, "off-a", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: d.Deadline, OfficerSig: a.signDigestHex(t, d.Digest)}); !errors.Is(err, ErrBadState) {
		t.Fatalf("requester accepted: %v", err)
	}
	bDig, bDl, err := b.svc.DecisionDigest(ctx, d.AgreementID, "accept", d.Deadline)
	if td, _, tdErr := b.svc.DecisionTypedData(ctx, d.AgreementID, "accept", d.Deadline); tdErr != nil ||
		td["digest"] != bDig || td["primaryType"] != "AgreementDecision" {
		t.Fatalf("decision typed data: %v %v", td, tdErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: bDl, OfficerSig: b.signDigestHex(t, bDig)}); err != nil {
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
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest)); err != nil {
		t.Fatal(err)
	}
	// A different body arrives first (forged maxRuns) — same agreement id.
	forged := d.Terms
	forged.MaxRuns = 999
	body, _ := json.Marshal(termsBody{Terms: forged, Template: tpl.TemplateDef})
	ack, err := b.svc.HandlePeerMessage(ctx, embassyports.PeerMessage{FromNode: addr(a.key.addr.Hex()), MessageID: "forged", Kind: kindAgreementTerms, Body: body})
	// The proposal is already finalized here, so the provider answers at
	// once: refused with TERMS_MISMATCH (the server turns it into a 409).
	if err != nil || ack.Accepted || ack.Code != CodeTermsMismatch {
		t.Fatalf("forged terms: %+v %v", ack, err)
	}
	if _, err := b.svc.Agreement(ctx, d.AgreementID); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("mismatched terms became visible: %v", err)
	}
	if !strings.Contains(b.events(), EvAgreementMismatch) {
		t.Fatalf("mismatch not audited: %s", b.events())
	}
}

// Two institutions may pick the same template id. The partner's version must
// not block the agreement, replace the local template or lose its hash.
func TestFederation_SameTemplateIDOnBothNodes(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	def, example := wmsTemplate()
	theirs, err := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if err != nil {
		t.Fatal(err)
	}
	def.Name = "Provider's own report"
	own, err := b.svc.CreateTemplate(ctx, "off-b", def, example)
	if err != nil {
		t.Fatal(err)
	}
	send := func(from, to *node, hash string) Draft {
		req := DraftRequest{Provider: to.key.addr.Hex(), TemplateHash: hash, ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: 1}
		d, err := from.svc.DraftAgreement(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
		if _, err := from.svc.Propose(ctx, "off", req, from.signDigestHex(t, d.Digest)); err != nil {
			t.Fatal(err)
		}
		pump(t, a, b)
		if err := to.svc.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := send(a, b, theirs.TemplateHash)
	if v, err := b.svc.Agreement(ctx, d.AgreementID); err != nil || v.TemplateHash != theirs.TemplateHash {
		t.Fatalf("agreement on the provider: %+v %v", v, err)
	} else if h, err := HashTemplate(v.Template.TemplateDef); err != nil || h != theirs.TemplateHash {
		// Shown under the partner's own id, so a client can check the hash.
		t.Fatalf("template of a clashing id does not hash back: %+v %v", v.Template, err)
	}
	if vs, err := b.svc.TemplateVersions(ctx, own.TemplateID); err != nil || len(vs) != 1 || vs[0].TemplateHash != own.TemplateHash {
		t.Fatalf("local template changed: %+v %v", vs, err)
	}
	// Proposed back, the partner's template still has the hash it came with.
	back := send(b, a, theirs.TemplateHash)
	if v, err := a.svc.Agreement(ctx, back.AgreementID); err != nil || v.TemplateHash != theirs.TemplateHash {
		t.Fatalf("agreement proposed back: %+v %v", v, err)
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
		if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest)); err != nil {
			t.Fatal(err)
		}
		pump(t, a, b)
		_ = b.svc.Reconcile(ctx)
		_ = a.svc.Reconcile(ctx)
		return d
	}
	// Change request: rejected on chain + the ask reaches the requester.
	d1 := propose(5)
	dg1, dl1, _ := b.svc.DecisionDigest(ctx, d1.AgreementID, "change_request", d1.Deadline)
	if _, err := b.svc.Decide(ctx, "off-b", d1.AgreementID, DecisionRequest{Decision: "change_request", Deadline: dl1, OfficerSig: b.signDigestHex(t, dg1),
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
	dg2, dl2, _ := a.svc.DecisionDigest(ctx, d2.AgreementID, "withdraw", d2.Deadline)
	if _, err := a.svc.Decide(ctx, "off-a", d2.AgreementID, DecisionRequest{Decision: "withdraw", Deadline: dl2, OfficerSig: a.signDigestHex(t, dg2)}); err != nil {
		t.Fatal(err)
	}
	_ = a.svc.Reconcile(ctx)
	if v, _ := a.svc.Agreement(ctx, d2.AgreementID); v.Status != "cancelled" {
		t.Fatalf("withdraw: %+v", v)
	}
	// Cancellation of an active agreement needs both sides (14-day window).
	d3 := propose(1)
	dg3a, dl3a, _ := b.svc.DecisionDigest(ctx, d3.AgreementID, "accept", d3.Deadline)
	_, _ = b.svc.Decide(ctx, "off-b", d3.AgreementID, DecisionRequest{Decision: "accept", Deadline: dl3a, OfficerSig: b.signDigestHex(t, dg3a)})
	_ = a.svc.Reconcile(ctx)
	dg3b, dl3b, _ := a.svc.DecisionDigest(ctx, d3.AgreementID, "request_cancellation", d3.Deadline)
	if _, err := a.svc.Decide(ctx, "off-a", d3.AgreementID, DecisionRequest{Decision: "request_cancellation", Deadline: dl3b, OfficerSig: a.signDigestHex(t, dg3b)}); err != nil {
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
	_ = b.svc.Reconcile(ctx) // B sees its acceptance on chain
	// Pairing again resumes the agreement that is still active on chain.
	clk.add(time.Minute)
	pairNodes(t, a, b)
	for _, n := range []*node{a, b} {
		if v, _ := n.svc.Agreement(ctx, d3.AgreementID); v.Suspended {
			t.Fatalf("still suspended after pairing again: %+v", v)
		}
		if err := n.svc.CheckRunAllowed(ctx, d3.AgreementID, clk.now()); err != nil {
			t.Fatalf("run after pairing again: %v", err)
		}
		if !strings.Contains(n.events(), EvAgreementResumed) {
			t.Fatalf("resume not audited: %s", n.events())
		}
	}
	_ = fc
	_ = llm.CSVSpec{}
	_ = canon.Terms{}
}

// A revoke that never reached the peer must not end a later pairing, whether
// the sender drops it or an old copy still arrives.
func TestFederation_LateRevokeKeepsNewPairing(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	if err := a.svc.RevokePeer(ctx, "op-a", b.key.addr.Hex()); err != nil {
		t.Fatal(err)
	}
	var old models.OutboxEvent
	if err := a.db.Where("topic = ? AND state <> ?", TopicPeerSend, models.OutboxStateDelivered).First(&old).Error; err != nil {
		t.Fatal(err)
	}
	a.db.Model(&old).Update("state", models.OutboxStateDead)

	clk.add(time.Hour)
	if err := b.svc.RevokePeer(ctx, "op-b", a.key.addr.Hex()); err != nil {
		t.Fatal(err)
	}
	pump(t, b)
	pairNodes(t, a, b)
	if err := a.svc.RetryPeerDelivery(ctx, old.ID); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("the old revoke can still be sent: %v", err)
	}
	var p sendPayload
	if err := json.Unmarshal([]byte(old.Payload), &p); err != nil {
		t.Fatal(err)
	}
	m := embassyports.PeerMessage{FromNode: a.key.addr.Hex(), MessageID: "late", Kind: p.Envelope.Kind, Body: p.Envelope.Body}
	if _, err := b.svc.HandlePeerMessage(ctx, m); err != nil {
		t.Fatal(err)
	}
	if l, _ := b.svc.Peer(ctx, a.key.addr.Hex()); l.TrustState != TrustTrusted {
		t.Fatalf("a late revoke ended the new pairing: %+v", l)
	}
	// A revoke made now still works.
	if err := a.svc.RevokePeer(ctx, "op-a", b.key.addr.Hex()); err != nil {
		t.Fatal(err)
	}
	pump(t, a)
	if l, _ := b.svc.Peer(ctx, a.key.addr.Hex()); l.TrustState != TrustRevoked {
		t.Fatalf("a current revoke was ignored: %+v", l)
	}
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

type officerFallbackRegistry struct {
	*fakeRegistry
	officers map[common.Address]map[common.Address]bool
}

func (r *officerFallbackRegistry) IsOfficerFinalized(_ context.Context, node, account common.Address) (bool, error) {
	return r.officers[node][account], nil
}

// F-CHN-09: Propose and Decide pre-verify officer EIP-712 signatures locally
// before touching the chain, and VerifyOfficer falls back to IsOfficerFinalized
// when embassy_chain_officers has no row yet.
func TestFederation_OfficerPreVerificationNegativeAndFallback(t *testing.T) {
	ctx := context.Background()
	a, b, fc, clk := newPair(t)
	pairNodes(t, a, b)
	def, example := wmsTemplate()
	tpl, err := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if err != nil {
		t.Fatal(err)
	}

	stranger := &node{key: a.key, officer: newKey(t)}
	req := DraftRequest{
		Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash,
		ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: 2,
	}
	d, err := a.svc.DraftAgreement(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline

	// Propose: non-officer signer -> ErrNotOfficer, chain not called.
	if _, err := a.svc.Propose(ctx, "off-a", req, stranger.signDigestHex(t, d.Digest)); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("propose non-officer: %v", err)
	}
	// Propose: expired deadline -> ErrSignatureExpired, chain not called.
	expReq := req
	expReq.Deadline = clk.now().Add(-time.Minute).Unix()
	if _, err := a.svc.Propose(ctx, "off-a", expReq, a.signDigestHex(t, d.Digest)); !errors.Is(err, ErrSignatureExpired) {
		t.Fatalf("propose expired: %v", err)
	}
	// Propose: malformed/high-s signature -> ErrBadInput, chain not called.
	if _, err := a.svc.Propose(ctx, "off-a", req, sig()); !errors.Is(err, ErrBadInput) {
		t.Fatalf("propose bad sig: %v", err)
	}
	// Propose: wrong digest -> recovers unrelated address -> ErrNotOfficer, chain not called.
	wrongDigest := "0x" + strings.Repeat("55", 32)
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, wrongDigest)); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("propose wrong digest: %v", err)
	}
	if len(fc.calls) != 0 {
		t.Fatalf("chain must not be called on failed Propose pre-verification, got %v", fc.calls)
	}

	// Valid Propose reaches chain and provider.
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest)); err != nil {
		t.Fatalf("valid propose: %v", err)
	}
	pump(t, a, b)
	_ = b.svc.Reconcile(ctx)
	callsBeforeDecide := len(fc.calls)

	decDig, decDl, err := b.svc.DecisionDigest(ctx, d.AgreementID, "accept", d.Deadline)
	if err != nil {
		t.Fatal(err)
	}
	// Decide: non-officer -> ErrNotOfficer, chain not called.
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{
		Decision: "accept", Deadline: decDl, OfficerSig: stranger.signDigestHex(t, decDig),
	}); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("decide non-officer: %v", err)
	}
	// Decide: expired deadline -> ErrSignatureExpired, chain not called.
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{
		Decision: "accept", Deadline: clk.now().Add(-time.Minute).Unix(), OfficerSig: b.signDigestHex(t, decDig),
	}); !errors.Is(err, ErrSignatureExpired) {
		t.Fatalf("decide expired: %v", err)
	}
	// Decide: bad sig -> ErrBadInput, chain not called.
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{
		Decision: "accept", Deadline: decDl, OfficerSig: sig(),
	}); !errors.Is(err, ErrBadInput) {
		t.Fatalf("decide bad sig: %v", err)
	}
	// Decide: wrong digest -> ErrNotOfficer, chain not called.
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{
		Decision: "accept", Deadline: decDl, OfficerSig: b.signDigestHex(t, wrongDigest),
	}); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("decide wrong digest: %v", err)
	}
	if len(fc.calls) != callsBeforeDecide {
		t.Fatalf("chain must not be called on failed Decide pre-verification, got %v", fc.calls)
	}

	// VerifyOfficer falls back to officerFinalizedReader when embassy_chain_officers has no row yet.
	freshOff := &node{key: b.key, officer: newKey(t)}
	b.svc.cfg.Registry = &officerFallbackRegistry{
		fakeRegistry: b.svc.cfg.Registry.(*fakeRegistry),
		officers: map[common.Address]map[common.Address]bool{
			b.key.addr: {freshOff.officer.addr: true},
		},
	}
	who, err := b.svc.VerifyOfficer(ctx, decDig, freshOff.signDigestHex(t, decDig), decDl)
	if err != nil || who != addr(freshOff.officer.addr.Hex()) {
		t.Fatalf("fallback officer verification failed: who=%s err=%v", who, err)
	}
	// Explicit revoked row (active = false) in DB rejects even if registry says true.
	if err := b.db.Exec(`INSERT INTO embassy_chain_officers (node_addr, officer_addr, active, block_number, log_index) VALUES (?, ?, FALSE, 2, 0)`,
		addr(b.key.addr.Hex()), addr(freshOff.officer.addr.Hex())).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.VerifyOfficer(ctx, decDig, freshOff.signDigestHex(t, decDig), decDl); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("revoked DB row should override fallback: %v", err)
	}
}
