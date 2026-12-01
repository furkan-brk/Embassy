package embassyfed

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Report writes of the fake chain: mirrored into every node's projection
// as the finalized listener would.
func (f *fakeChain) AnchorReport(_ context.Context, aid, rid, ch [32]byte, _ chain.OfficerAuth) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return "", f.fail
	}
	f.calls = append(f.calls, "anchor")
	if !f.holdAnchor {
		f.mirror(`INSERT INTO embassy_chain_anchors (agreement_id, report_id, content_hash, officer_addr, state, anchor_tx, block_number, log_index)
			VALUES (?, ?, ?, '', 'anchored', '0xan', 2, 0)`, hexNo0x(aid), hexNo0x(rid), hexNo0x(ch))
	}
	return "0xan", nil
}

func (f *fakeChain) ConfirmReceipt(_ context.Context, aid, rid [32]byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "confirm")
	f.mirror(`UPDATE embassy_chain_anchors SET state = 'confirmed' WHERE agreement_id = ? AND report_id = ?`, hexNo0x(aid), hexNo0x(rid))
	return "0xcr", nil
}

func (f *fakeChain) DisputeReport(_ context.Context, aid, rid, h [32]byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "dispute")
	f.mirror(`UPDATE embassy_chain_anchors SET state = 'disputed', computed_hash = ? WHERE agreement_id = ? AND report_id = ?`,
		hexNo0x(h), hexNo0x(aid), hexNo0x(rid))
	return "0xdp", nil
}

// activeAgreement pairs a (requester) and b (provider), gives both real
// envelope keys and returns an active agreement id and b's officer key.
func activeAgreement(t *testing.T, maxRuns int) (*node, *node, *fakeChain, *clock, string, *keyOfficer) {
	t.Helper()
	ctx := context.Background()
	a, b, fc, clk := newPair(t)
	reg := a.svc.cfg.Registry.(*fakeRegistry)
	for _, n := range []*node{a, b} {
		priv, err := embassycrypto.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		pub, _ := priv.Public()
		reg.mu.Lock()
		nd := reg.nodes[n.key.addr]
		nd.EncPubKey, nd.KeyVersion = pub, 4
		reg.nodes[n.key.addr] = nd
		reg.mu.Unlock()
		k := n.key
		n.svc.cfg.Peer = &Client{Self: k.addr, Sign: k.sign}
		n.svc.cfg.ECDH = embassycrypto.PrivateECDH(priv)
		n.svc.cfg.EnvelopePub = func() (embassycrypto.PublicKey, error) { return pub, nil }
		n.svc.cfg.InboxDir = t.TempDir()
	}
	pairNodes(t, a, b)
	def, example := wmsTemplate()
	tpl, err := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if err != nil {
		t.Fatal(err)
	}
	req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash, ValidUntil: clk.now().Add(30 * 24 * time.Hour).Unix(), MaxRuns: maxRuns}
	d, _ := a.svc.DraftAgreement(ctx, req)
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest)); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	_ = b.svc.Reconcile(ctx)
	decDig, decDl, err := b.svc.DecisionDigest(ctx, d.AgreementID, "accept", d.Deadline)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: decDl, OfficerSig: b.signDigestHex(t, decDig)}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*node{a, b} {
		_ = n.svc.Reconcile(ctx)
	}
	off := newOfficer(t)
	b.db.Exec(`INSERT INTO embassy_chain_officers (node_addr, officer_addr, active, block_number, log_index) VALUES (?, ?, TRUE, 1, 0)`,
		addr(b.key.addr.Hex()), addr(off.addr.Hex()))
	return a, b, fc, clk, d.AgreementID, off
}

type keyOfficer struct{ keyNode }

func newOfficer(t *testing.T) *keyOfficer { return &keyOfficer{newKey(t)} }

func (o *keyOfficer) signHex(t *testing.T, digestHex string) string {
	t.Helper()
	s, err := crypto.Sign(common.HexToHash(digestHex).Bytes(), o.key)
	if err != nil {
		t.Fatal(err)
	}
	s[64] += 27
	return "0x" + common.Bytes2Hex(s)
}

// F-DLV-02/03/04/06/07: approve → officer check → anchor (run counted) →
// signed envelope → requester validation → receipt; plus the dispute,
// violations, retry and negative paths.
func TestReports_ApproveAnchorDeliverVerify(t *testing.T) {
	ctx := context.Background()
	a, b, fc, _, agr, off := activeAgreement(t, 3)
	body := []byte(`{"sku":"SKU-1001","qty":42}`)
	ch, _ := canon.ReportContentHash("json", body)

	// F-DLV-02: digest built here; a non-officer signature is refused.
	dg, deadline, err := b.svc.ApprovalDigest(ctx, agr, "rep-1", ch, 0)
	if err != nil {
		t.Fatal(err)
	}
	stranger := newOfficer(t)
	if _, err := b.svc.VerifyOfficer(ctx, dg, stranger.signHex(t, dg), deadline); !errors.Is(err, ErrNotOfficer) {
		t.Fatalf("stranger: %v", err)
	}
	if _, err := b.svc.VerifyOfficer(ctx, dg, off.signHex(t, dg), time.Now().Add(-time.Minute).Unix()); !errors.Is(err, ErrSignatureExpired) {
		t.Fatalf("expired: %v", err)
	}
	who, err := b.svc.VerifyOfficer(ctx, dg, off.signHex(t, dg), deadline)
	if err != nil || who != addr(off.addr.Hex()) {
		t.Fatalf("officer: %s %v", who, err)
	}
	if _, _, err := a.svc.ApprovalDigest(ctx, agr, "rep-1", ch, 0); !errors.Is(err, ErrBadState) {
		t.Fatalf("requester approval: %v", err)
	}

	// F-DLV-03: anchor counts the run.
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-1", ch, deadline, off.signHex(t, dg)); err != nil {
		t.Fatal(err)
	}
	v, _ := b.svc.Agreement(ctx, agr)
	if v.RunsApproved != 1 {
		t.Fatalf("runs approved = %d", v.RunsApproved)
	}
	if st, h, _ := b.svc.AnchorState(ctx, agr, "rep-1"); st != "anchored" || h != ch {
		t.Fatalf("anchor state %s %s", st, h)
	}

	// F-DLV-04/06/07: delivered over the signed peer API, verified, confirmed.
	ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-1", ContentHash: ch, Format: "json", Body: body})
	if err != nil || !ack.Accepted {
		t.Fatalf("deliver: %+v %v", ack, err)
	}
	in, err := a.svc.Inbound(ctx, "rep-1")
	if err != nil || in.Status != InboundVerified || in.RecomputedHash != ch || in.ReceiptTx != "0xcr" {
		t.Fatalf("inbound: %+v %v", in, err)
	}
	if !strings.Contains(a.events(), EvReportReceived) || !strings.Contains(a.events(), EvReceiptConfirmed) {
		t.Fatalf("requester audit: %s", a.events())
	}
	// Duplicate: the earlier outcome stands, nothing new on chain.
	calls := len(fc.calls)
	if ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-1", ContentHash: ch, Format: "json", Body: body}); err != nil || !ack.Accepted {
		t.Fatalf("duplicate: %+v %v", ack, err)
	}
	if len(fc.calls) != calls {
		t.Fatalf("duplicate hit the chain: %v", fc.calls)
	}

	// Disputed: the provider anchors one hash and sends other content.
	other := []byte(`{"sku":"SKU-1001","qty":7}`)
	ch2, _ := canon.ReportContentHash("json", other)
	dg2, dl2, _ := b.svc.ApprovalDigest(ctx, agr, "rep-2", ch, 0)
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-2", ch, dl2, off.signHex(t, dg2)); err != nil {
		t.Fatal(err)
	}
	_, err = b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-2", ContentHash: ch, Format: "json", Body: other})
	if err != nil {
		t.Fatal(err)
	}
	in2, _ := a.svc.Inbound(ctx, "rep-2")
	if in2.Status != InboundDisputed || in2.RecomputedHash != ch2 || in2.DisputeTx != "0xdp" {
		t.Fatalf("dispute: %+v", in2)
	}

	// Violations: content matches its anchor but breaks the template.
	bad := []byte(`{"sku":"SKU-1001","qty":"many"}`)
	ch3, _ := canon.ReportContentHash("json", bad)
	dg3, dl3, _ := b.svc.ApprovalDigest(ctx, agr, "rep-3", ch3, 0)
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-3", ch3, dl3, off.signHex(t, dg3)); err != nil {
		t.Fatal(err)
	}
	_, _ = b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-3", ContentHash: ch3, Format: "json", Body: bad})
	in3, _ := a.svc.Inbound(ctx, "rep-3")
	var ackBody InboundAck
	_ = json.Unmarshal([]byte(in3.AckJSON), &ackBody)
	if in3.Status != InboundVerifiedViolations || len(ackBody.Violations) == 0 || ackBody.Violations[0].Path != "$.qty" {
		t.Fatalf("violations: %+v %+v", in3, ackBody)
	}
	if strings.Contains(in3.AckJSON, "many") {
		t.Fatal("stored violation carries a value")
	}

	// K-05: the fourth approval exceeds maxRuns=3.
	dg4, dl4, _ := b.svc.ApprovalDigest(ctx, agr, "rep-4", ch, 0)
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-4", ch, dl4, off.signHex(t, dg4)); !errors.Is(err, embassyports.ErrRunLimitReached) {
		t.Fatalf("run limit: %v", err)
	}
}

// F-DLV-07: retry until the anchor is finalized, and the refusals.
func TestReports_InboundRetryAndRefusals(t *testing.T) {
	ctx := context.Background()
	a, b, fc, _, agr, off := activeAgreement(t, 2)
	body := []byte(`{"sku":"SKU-1","qty":1}`)
	ch, _ := canon.ReportContentHash("json", body)
	dg, dl, _ := b.svc.ApprovalDigest(ctx, agr, "r1", ch, 0)
	fc.holdAnchor = true // anchor sent, not finalized yet
	if _, err := b.svc.AnchorReport(ctx, "o", agr, "r1", ch, dl, off.signHex(t, dg)); err != nil {
		t.Fatal(err)
	}
	// The provider itself must wait for its own finalized anchor too, but
	// here the requester is asked directly: it answers retry.
	b.db.Exec(`INSERT INTO embassy_chain_anchors (agreement_id, report_id, content_hash, officer_addr, state, anchor_tx, block_number, log_index)
		VALUES (?, ?, ?, '', 'anchored', '0xan', 2, 0)`, strings.TrimPrefix(agr, "0x"), hexNo0x(ReportID32("r1")), strings.TrimPrefix(ch, "0x"))
	ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "r1", ContentHash: ch, Format: "json", Body: body})
	if err != nil || ack.Accepted || !strings.HasPrefix(ack.Reason, RetryPrefix) {
		t.Fatalf("before finality: %+v %v", ack, err)
	}
	if _, err := a.svc.Inbound(ctx, "r1"); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatal("a retry must not store the report")
	}
	a.db.Exec(`INSERT INTO embassy_chain_anchors (agreement_id, report_id, content_hash, officer_addr, state, anchor_tx, block_number, log_index)
		VALUES (?, ?, ?, '', 'anchored', '0xan', 2, 0)`, strings.TrimPrefix(agr, "0x"), hexNo0x(ReportID32("r1")), strings.TrimPrefix(ch, "0x"))
	// The pump's next attempt goes through (not the cached refusal).
	if ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "r1", ContentHash: ch, Format: "json", Body: body}); err != nil || !ack.Accepted {
		t.Fatalf("after finality: %+v %v", ack, err)
	}
	if in, err := a.svc.Inbound(ctx, "r1"); err != nil || in.Status != InboundVerified {
		t.Fatalf("after retry: %+v %v", in, err)
	}

	// A forged sender (an envelope signed by someone else) is refused.
	forger := newKey(t)
	m2 := lastReportMessage(t, b, agr, "r2", ch, body)
	var bd reportDeliverBody
	_ = json.Unmarshal(m2.Body, &bd)
	reg := a.svc.cfg.Registry.(*fakeRegistry)
	self, _ := reg.Node(ctx, a.key.addr)
	aad, _ := a.svc.reportAAD(agr, "r2", ch, self.KeyVersion)
	env, _ := embassycrypto.SealSigned(nil, embassycrypto.PublicKey(self.EncPubKey), aad, body, forger.sign)
	bd.Envelope = encodeB64(env)
	m2.Body, _ = json.Marshal(bd)
	if ack, _ := a.svc.HandlePeerMessage(ctx, m2); ack.Accepted || !strings.Contains(ack.Reason, "envelope rejected") {
		t.Fatalf("forged envelope: %+v", ack)
	}
	// Delivery after the agreement is suspended (peer revoked) is refused.
	if err := a.svc.RevokePeer(ctx, "op-a", b.key.addr.Hex()); err != nil {
		t.Fatal(err)
	}
	m3 := lastReportMessage(t, b, agr, "r3", ch, body)
	if ack, _ := a.svc.HandlePeerMessage(ctx, m3); ack.Accepted {
		t.Fatalf("revoked peer delivered: %+v", ack)
	}
}

// lastReportMessage builds the message DeliverReport would send.
func lastReportMessage(t *testing.T, b *node, agr, uid, ch string, body []byte) embassyports.PeerMessage {
	t.Helper()
	ctx := context.Background()
	r, _ := b.svc.getRow(ctx, b.db, agr)
	reg := b.svc.cfg.Registry.(*fakeRegistry)
	node, _ := reg.Node(ctx, common.HexToAddress(r.CounterpartyWallet))
	aad, err := b.svc.reportAAD(agr, uid, ch, node.KeyVersion)
	if err != nil {
		t.Fatal(err)
	}
	env, err := embassycrypto.SealSigned(nil, embassycrypto.PublicKey(node.EncPubKey), aad, body, b.key.sign)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(reportDeliverBody{AgreementID: agr, ReportUID: uid, ContentHash: ch, Format: "json", Envelope: encodeB64(env)})
	return embassyports.PeerMessage{FromNode: addr(b.key.addr.Hex()), MessageID: "report:" + uid, Kind: kindReportDeliver, Body: raw}
}

func encodeB64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
