package embassyfed

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/agenttale/shared/pkg/keyring"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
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
	if f.fail != nil {
		return "", f.fail
	}
	f.calls = append(f.calls, "confirm")
	f.mirror(`UPDATE embassy_chain_anchors SET state = 'confirmed', receipt_tx = '0xcr' WHERE agreement_id = ? AND report_id = ?`, hexNo0x(aid), hexNo0x(rid))
	return "0xcr", nil
}

func (f *fakeChain) DisputeReport(_ context.Context, aid, rid, h [32]byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return "", f.fail
	}
	f.calls = append(f.calls, "dispute")
	f.mirror(`UPDATE embassy_chain_anchors SET state = 'disputed', computed_hash = ?, dispute_tx = '0xdp' WHERE agreement_id = ? AND report_id = ?`,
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
	if _, err := a.svc.SetLore(ctx, "officer", agr, true); err != nil {
		t.Fatal(err)
	}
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
	got, format, err := a.svc.PreviewInbound(ctx, "officer", "0x"+in.ReportID)
	if err != nil || format != "json" || string(got) != string(body) || !strings.Contains(a.events(), EvReportPreviewed) || strings.Contains(a.events(), EvReportDownloaded) {
		t.Fatalf("preview: %v, audit=%s", err, a.events())
	}
	got, format, err = a.svc.DownloadInbound(ctx, "officer", "0x"+in.ReportID)
	if err != nil || format != "json" || string(got) != string(body) || !strings.Contains(a.events(), EvReportDownloaded) {
		t.Fatalf("download: %q %q, err=%v, audit=%s", got, format, err, a.events())
	}
	chunks, err := a.svc.SearchLore(ctx, "SKU-1001", 5)
	if err != nil || len(chunks) != 1 || chunks[0].ReportID != in.ReportID || chunks[0].ContentHash != ch {
		t.Fatalf("indexed report: %+v, %v", chunks, err)
	}
	if err := a.svc.RemoveReportFromLore(ctx, "rep-1"); err != nil {
		t.Fatal(err)
	}
	if chunks, err := a.svc.SearchLore(ctx, "SKU-1001", 5); err != nil || len(chunks) != 0 {
		t.Fatalf("removed report returned from Lore: %+v, %v", chunks, err)
	}
	// Upgrade a readable legacy envelope without resetting its receipt time.
	vault := keyring.Open(filepath.Join(t.TempDir(), "node.vault"))
	require.NoError(t, vault.Create(ctx, []byte("test-only passphrase")))
	require.NoError(t, vault.EnsureArchive())
	a.svc.cfg.Archive = vault.Archive
	a.svc.cfg.CheckOfficer = func(_ context.Context, user string) error {
		if user != "officer" {
			return embassyports.ErrNotOfficer
		}
		return nil
	}
	require.NoError(t, a.svc.ArchiveInbox(ctx))
	require.NoError(t, a.svc.ArchiveInbox(ctx))
	for _, reason := range []embassyports.RotationReason{embassyports.RotationScheduled, embassyports.RotationCompromised} {
		_, err = vault.RotateKeys(ctx, reason)
		require.NoError(t, err)
		got, _, err = a.svc.DownloadInbound(ctx, "officer", "rep-1")
		require.NoError(t, err)
		require.Equal(t, body, got)
		_, _, err = a.svc.DownloadInbound(ctx, "other", "rep-1")
		require.ErrorIs(t, err, embassyports.ErrNotOfficer)
	}
	sealed, err := os.ReadFile(in.BlobPath)
	require.True(t, strings.HasPrefix(string(sealed), string(archivePrefix)))
	if err != nil {
		t.Fatal(err)
	}
	sealed[len(sealed)-1] ^= 1
	if err := os.WriteFile(in.BlobPath, sealed, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _, err := a.svc.DownloadInbound(ctx, "officer", "rep-1"); !errors.Is(err, embassyports.ErrHashMismatch) || len(got) != 0 {
		t.Fatalf("tampered envelope download: %q, %v", got, err)
	}
	removed, err := a.svc.SweepInbox(ctx, time.UnixMilli(in.ReceivedAt).Add(DefaultInboundTTL+time.Second), DefaultInboundTTL)
	require.NoError(t, err)
	require.Equal(t, 1, removed)
	_, err = os.Stat(in.BlobPath)
	require.ErrorIs(t, err, os.ErrNotExist)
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
	if got, _, err := a.svc.DownloadInbound(ctx, "officer", "rep-2"); !errors.Is(err, embassyports.ErrInvalidState) || len(got) != 0 {
		t.Fatalf("disputed report download: %q, %v", got, err)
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
	if got, _, err := a.svc.DownloadInbound(ctx, "officer", "rep-3"); !errors.Is(err, embassyports.ErrInvalidState) || len(got) != 0 {
		t.Fatalf("schema-invalid report download returned %d bytes, %v", len(got), err)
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

type manualDisputeQueue struct {
	embassyports.IChainAnchorService
	reasonHash string
}

func (q *manualDisputeQueue) ManuallyDisputeReport(_ context.Context, _, _, reasonHash, _, _ string) (string, error) {
	q.reasonHash = reasonHash
	return "dispute-task", nil
}

func TestManualDisputeRequiresFinalReceiptAndRequesterOfficer(t *testing.T) {
	ctx := context.Background()
	a, b, chain, _, agr, providerOfficer := activeAgreement(t, 1)
	const id = "manual-dispute-report"
	const reason = "quantity breaks the schema"
	body := []byte(`{"sku":"SKU-1","qty":"invalid"}`)
	hash, err := canon.ReportContentHash("json", body)
	require.NoError(t, err)
	digest, deadline, err := b.svc.ApprovalDigest(ctx, agr, id, hash, 0)
	require.NoError(t, err)
	_, err = b.svc.AnchorReport(ctx, providerOfficer.addr.Hex(), agr, id, hash, deadline, providerOfficer.signHex(t, digest))
	require.NoError(t, err)
	_, err = b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: id, ContentHash: hash, Format: "json", Body: body})
	require.NoError(t, err)
	report, err := a.svc.Inbound(ctx, id)
	require.NoError(t, err)
	queue := &manualDisputeQueue{}
	a.svc.SetAnchor(queue)
	chain.mirror(`UPDATE embassy_chain_anchors SET state = 'anchored' WHERE report_id = ?`, report.ReportID)
	_, err = a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, reason, 0, "")
	require.ErrorIs(t, err, embassyports.ErrInvalidState)

	chain.mirror(`UPDATE embassy_chain_anchors SET state = 'confirmed' WHERE report_id = ?`, report.ReportID)
	challenge, err := a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, reason, 0, "")
	require.NoError(t, err)
	signature := a.signDigestHex(t, challenge["digest"].(string))
	expires := challenge["deadline"].(int64)
	_, err = a.svc.ManualDispute(ctx, b.officer.addr.Hex(), id, reason, expires, signature)
	require.ErrorIs(t, err, ErrNotOfficer)
	require.Empty(t, queue.reasonHash)
	pending, err := a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, reason, expires, signature)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"status": "pending", "taskId": "dispute-task"}, pending)
	require.Equal(t, "0x"+hexNo0x(ReasonHash(reason)), queue.reasonHash)

	chain.mirror(`INSERT INTO embassy_manual_disputes (agreement_id, report_id, requester, officer, reason_hash, tx_hash)
		VALUES (?, ?, ?, ?, ?, ?)`, report.AgreementID, report.ReportID, a.key.addr.Hex(), a.officer.addr.Hex(), queue.reasonHash, "0xdispute")
	finalized, err := a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, reason, expires, signature)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"status": "confirmed", "txHash": "0xdispute"}, finalized)
}

// F-DLV-09: an Officer can contest a clean (verified) report too, with a
// reason; a report that is already disputed is refused.
func TestManualDisputeAcceptsVerifiedAndRefusesDisputed(t *testing.T) {
	ctx := context.Background()
	a, b, chain, _, agr, providerOfficer := activeAgreement(t, 1)
	const id = "manual-dispute-clean"
	body := []byte(`{"sku":"SKU-1","qty":1}`)
	hash, err := canon.ReportContentHash("json", body)
	require.NoError(t, err)
	digest, deadline, err := b.svc.ApprovalDigest(ctx, agr, id, hash, 0)
	require.NoError(t, err)
	_, err = b.svc.AnchorReport(ctx, providerOfficer.addr.Hex(), agr, id, hash, deadline, providerOfficer.signHex(t, digest))
	require.NoError(t, err)
	_, err = b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: id, ContentHash: hash, Format: "json", Body: body})
	require.NoError(t, err)
	report, err := a.svc.Inbound(ctx, id)
	require.NoError(t, err)
	require.Equal(t, InboundVerified, report.Status)

	queue := &manualDisputeQueue{}
	a.svc.SetAnchor(queue)
	chain.mirror(`UPDATE embassy_chain_anchors SET state = 'confirmed' WHERE report_id = ?`, report.ReportID)
	_, err = a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, "   ", 0, "")
	require.ErrorIs(t, err, ErrBadInput)
	challenge, err := a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, "counts do not match the shelf", 0, "")
	require.NoError(t, err)
	signature := a.signDigestHex(t, challenge["digest"].(string))
	pending, err := a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, "counts do not match the shelf", challenge["deadline"].(int64), signature)
	require.NoError(t, err)
	require.Equal(t, "pending", pending["status"])

	chain.mirror(`UPDATE embassy_inbound_reports SET status = ? WHERE report_id = ?`, InboundDisputed, report.ReportID)
	_, err = a.svc.ManualDispute(ctx, a.officer.addr.Hex(), id, "again", 0, "")
	require.ErrorIs(t, err, embassyports.ErrInvalidState)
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

// F-UI-13 / F-DLV-02: ApprovalTypedData and RejectTypedData match the digest
// helpers byte-for-byte so browser wallets sign the exact EIP-712 struct.
func TestReports_TypedDataMatchesDigests(t *testing.T) {
	ctx := context.Background()
	_, b, _, _, agr, _ := activeAgreement(t, 2)
	body := []byte(`{"sku":"SKU-1","qty":5}`)
	ch, err := canon.ReportContentHash("json", body)
	require.NoError(t, err)

	adg, adl, err := b.svc.ApprovalDigest(ctx, agr, "rep-td-1", ch, 0)
	require.NoError(t, err)
	atd, err := b.svc.ApprovalTypedData(ctx, agr, "rep-td-1", ch, adl)
	require.NoError(t, err)
	require.Equal(t, "ReportApproval", atd["primaryType"])
	require.Equal(t, adg, atd["digest"])
	amsg := atd["message"].(map[string]any)
	require.Equal(t, "0x"+hexNo0x(ReportID32("rep-td-1")), amsg["reportId"])
	require.Equal(t, ch, amsg["contentHash"])

	rdg, rdl, err := b.svc.RejectDigest(ctx, agr, "rep-td-1", ch, true, "bad qty", 0)
	require.NoError(t, err)
	rtd, err := b.svc.RejectTypedData(ctx, agr, "rep-td-1", ch, true, "bad qty", rdl)
	require.NoError(t, err)
	require.Equal(t, "ReportDecision", rtd["primaryType"])
	require.Equal(t, rdg, rtd["digest"])
	rmsg := rtd["message"].(map[string]any)
	require.Equal(t, "3", rmsg["decision"])
	require.Equal(t, "0x"+hexNo0x(ReasonHash("bad qty")), rmsg["reasonHash"])
}

// FR-D6: receiver enforces agreement-bound template hash, format, and maxBytes
// on the real delivery path while preserving FR-D4 receipt/counter semantics.
func TestReports_FRD6AgreementBoundChecksPreserveFRD4(t *testing.T) {
	ctx := context.Background()
	a, b, _, _, agr, off := activeAgreement(t, 4)

	// Tighten agreement maxBytes to 48 bytes for size-limit enforcement test.
	require.NoError(t, a.db.Exec(`UPDATE embassy_report_agreements SET cond_max_bytes = 48 WHERE agreement_id = ?`, strings.TrimPrefix(agr, "0x")).Error)

	body := []byte(`{"sku":"SKU-1","qty":5}`)
	ch, err := canon.ReportContentHash("json", body)
	require.NoError(t, err)

	// 1. Mismatched templateHash is refused before acceptance/confirmation.
	dg1, dl1, err := b.svc.ApprovalDigest(ctx, agr, "frd6-tpl", ch, 0)
	require.NoError(t, err)
	_, err = b.svc.AnchorReport(ctx, off.addr.Hex(), agr, "frd6-tpl", ch, dl1, off.signHex(t, dg1))
	require.NoError(t, err)
	ack, err := b.svc.DeliverReport(ctx, DeliverRequest{
		AgreementID:  agr,
		UID:          "frd6-tpl",
		ContentHash:  ch,
		TemplateHash: "0x" + strings.Repeat("9", 64),
		Format:       "json",
		Body:         body,
	})
	require.NoError(t, err)
	require.False(t, ack.Accepted)
	require.Contains(t, ack.Reason, "template hash")
	_, err = a.svc.Inbound(ctx, "frd6-tpl")
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	// 2. Mismatched format ("csv" for a "json" agreement) is refused.
	ack, err = b.svc.DeliverReport(ctx, DeliverRequest{
		AgreementID: agr,
		UID:         "frd6-tpl",
		ContentHash: ch,
		Format:      "csv",
		Body:        body,
	})
	require.NoError(t, err)
	require.False(t, ack.Accepted)
	require.Contains(t, ack.Reason, "format")
	_, err = a.svc.Inbound(ctx, "frd6-tpl")
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	// 3. Payload exceeding agreement cond_max_bytes (48 B) is refused.
	oversized := []byte(`{"sku":"SKU-1234567890123456789012345678901234567890","qty":5}`)
	chBig, err := canon.ReportContentHash("json", oversized)
	require.NoError(t, err)
	dg2, dl2, err := b.svc.ApprovalDigest(ctx, agr, "frd6-big", chBig, 0)
	require.NoError(t, err)
	_, err = b.svc.AnchorReport(ctx, off.addr.Hex(), agr, "frd6-big", chBig, dl2, off.signHex(t, dg2))
	require.NoError(t, err)
	ack, err = b.svc.DeliverReport(ctx, DeliverRequest{
		AgreementID: agr,
		UID:         "frd6-big",
		ContentHash: chBig,
		Format:      "json",
		Body:        oversized,
	})
	require.NoError(t, err)
	require.False(t, ack.Accepted)
	require.Contains(t, ack.Reason, "exceeds limit 48")
	_, err = a.svc.Inbound(ctx, "frd6-big")
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	// 4. FR-D4 preserved: matching template/format/size + matching hash + schema violation
	// still yields InboundVerifiedViolations + confirmReceipt while download and Lore stay closed.
	_, err = a.svc.SetLore(ctx, "officer", agr, true)
	require.NoError(t, err)
	schemaBad := []byte(`{"sku":"SKU-1","qty":"bad"}`)
	chBad, err := canon.ReportContentHash("json", schemaBad)
	require.NoError(t, err)
	dg3, dl3, err := b.svc.ApprovalDigest(ctx, agr, "frd6-frd4", chBad, 0)
	require.NoError(t, err)
	_, err = b.svc.AnchorReport(ctx, off.addr.Hex(), agr, "frd6-frd4", chBad, dl3, off.signHex(t, dg3))
	require.NoError(t, err)
	ack, err = b.svc.DeliverReport(ctx, DeliverRequest{
		AgreementID: agr,
		UID:         "frd6-frd4",
		ContentHash: chBad,
		Format:      "json",
		Body:        schemaBad,
	})
	require.NoError(t, err)
	require.True(t, ack.Accepted)
	in, err := a.svc.Inbound(ctx, "frd6-frd4")
	require.NoError(t, err)
	require.Equal(t, InboundVerifiedViolations, in.Status)
	require.Equal(t, "0xcr", in.ReceiptTx)
	_, _, err = a.svc.DownloadInbound(ctx, "officer", "frd6-frd4")
	require.ErrorIs(t, err, embassyports.ErrInvalidState)
	chunks, err := a.svc.SearchLore(ctx, "SKU-1", 5)
	require.NoError(t, err)
	require.Empty(t, chunks)
}
