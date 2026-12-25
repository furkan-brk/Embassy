package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/ethereum/go-ethereum/common"
)

// proposeTo has A propose a one-run agreement to B and returns the draft.
// The fake chain finalizes the proposal at once on both nodes; mutate, when
// set, runs before the terms are delivered.
func proposeTo(t *testing.T, a, b *node, clk *clock, mutate func()) Draft {
	t.Helper()
	ctx := context.Background()
	def, example := wmsTemplate()
	tpl, err := a.svc.CreateTemplate(ctx, "off-a", def, example)
	if err != nil {
		t.Fatal(err)
	}
	req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tpl.TemplateHash, ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: 1}
	d, err := a.svc.DraftAgreement(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, d.Digest)); err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate()
	}
	pump(t, a, b)
	return d
}

func TestPeerServer_HealthNeedsNoSignature(t *testing.T) {
	db := testDB(t)
	self := newKey(t)
	srv := httptest.NewServer(NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr), API: &echoAPI{}, Self: self.addr}))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/peer/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %d %v", resp.StatusCode, err)
	}
	if out["apiVersion"] != "v1" || out["nodeId"] != addr(self.addr.Hex()) {
		t.Fatalf("health body: %v", out)
	}
	id, v, err := (&Client{}).Health(context.Background(), srv.URL)
	if err != nil || v != "v1" || id != addr(self.addr.Hex()) {
		t.Fatalf("client health: %q %q %v", id, v, err)
	}
}

func TestPeerServer_Accepts2MiBBodyAndRefusesMore(t *testing.T) {
	db := testDB(t)
	self, a := newKey(t), newKey(t)
	now := time.Now()
	srv := NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr, a.addr), API: &echoAPI{}, Self: self.addr,
		Now: func() time.Time { return now }})
	envelope := func(size int, msgID string) []byte {
		head := `{"message_id":"` + msgID + `","kind":"x","body":"`
		return []byte(head + strings.Repeat("a", size-len(head)-2) + `"}`)
	}
	call := func(body []byte, nonce string) int {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, signedReq(t, a, "POST", "/peer/v1/messages", body, now, nonce))
		return rec.Code
	}
	if c := call(envelope(2<<20, "big"), strings.Repeat("b", 32)); c != 200 {
		t.Fatalf("2 MiB body = %d, want 200", c)
	}
	if c := call(envelope(2<<20+1, "bigger"), strings.Repeat("c", 32)); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("2 MiB + 1 body = %d, want 413", c)
	}
}

// The proposal is already finalized when the terms arrive: the provider
// answers 409 TERMS_MISMATCH and the requester records it.
func TestAgreementTerms_MismatchReachesRequesterAtOnce(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	d := proposeTo(t, a, b, clk, func() {
		// B's finalized view disagrees with the terms A sends.
		b.db.Exec(`UPDATE embassy_chain_agreements SET terms_hash = ?`, strings.Repeat("0", 64))
	})
	v, err := a.svc.Agreement(ctx, d.AgreementID)
	if err != nil || v.TermsMismatch == "" {
		t.Fatalf("requester view: %+v %v", v, err)
	}
	for _, ev := range []string{EvAgreementMismatch, EvPeerMessageRefused} {
		if !strings.Contains(a.events(), ev) {
			t.Fatalf("requester did not audit %s: %s", ev, a.events())
		}
	}
	if _, err := b.svc.Agreement(ctx, d.AgreementID); err == nil {
		t.Fatal("provider shows mismatched terms")
	}
}

// The terms arrive before the proposal is finalized at the provider: the
// ACK is positive, and the later mismatch is sent as its own message.
func TestAgreementTerms_MismatchReachesRequesterLater(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	var saved chainAgreementRow
	d := proposeTo(t, a, b, clk, func() {
		b.db.Take(&saved)
		b.db.Exec(`DELETE FROM embassy_chain_agreements`)
	})
	if v, _ := a.svc.Agreement(ctx, d.AgreementID); v.TermsMismatch != "" {
		t.Fatalf("mismatch before verification: %+v", v)
	}
	// Now B sees a finalized proposal with other terms.
	if err := b.db.Exec(`INSERT INTO embassy_chain_agreements (agreement_id, requester_addr, provider_addr, template_hash, terms_hash,
		valid_until, max_runs, status, block_number, log_index) VALUES (?, ?, ?, ?, ?, ?, ?, 'proposed', 1, 0)`,
		saved.AgreementID, saved.RequesterAddr, saved.ProviderAddr, saved.TemplateHash, strings.Repeat("0", 64),
		saved.ValidUntil, saved.MaxRuns).Error; err != nil {
		t.Fatal(err)
	}
	if err := b.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	v, _ := a.svc.Agreement(ctx, d.AgreementID)
	if !strings.Contains(v.TermsMismatch, "terms hash") || !strings.Contains(a.events(), EvAgreementMismatch) {
		t.Fatalf("requester after late mismatch: %+v / %s", v, a.events())
	}
}

func TestChangeRequest_StoredForRequester(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	d := proposeTo(t, a, b, clk, nil)
	_ = b.svc.Reconcile(ctx)
	dg, dl, _ := b.svc.DecisionDigest(ctx, d.AgreementID, "change_request", d.Deadline)
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{Decision: "change_request", Deadline: dl,
		OfficerSig: b.signDigestHex(t, dg), Reason: "weekly instead", Change: &ChangeAsk{MaxRuns: 2}}); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	v, err := a.svc.Agreement(ctx, d.AgreementID)
	if err != nil || v.ChangeRequestedAt == 0 || !strings.Contains(string(v.ChangeRequest), "weekly instead") {
		t.Fatalf("requester view: %s %d %v", v.ChangeRequest, v.ChangeRequestedAt, err)
	}
}

// A revoked B but the notice was lost: B still trusts A. A's new request must
// be answered, not left pending.
func TestPairing_RepairAfterLostRevokeNotice(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := newPair(t)
	pairNodes(t, a, b)
	peerB := b.key.addr.Hex()
	if err := a.db.Model(&PeerLink{}).Where("peer_wallet = ?", addr(peerB)).Update("trust_state", TrustRevoked).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.Pair(ctx, "op-a", peerB, b.srv.URL); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	pump(t, a, b)
	if p, _ := a.svc.Peer(ctx, peerB); p.TrustState != TrustTrusted {
		t.Fatalf("A stays %s", p.TrustState)
	}
}

func TestPairing_OutboundRequestExpiresAfter24h(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	// B never answers: its endpoint is unreachable.
	if _, err := a.svc.Pair(ctx, "op-a", b.key.addr.Hex(), "http://127.0.0.1:1"); err != nil {
		t.Fatal(err)
	}
	clk.add(23 * time.Hour)
	_ = a.svc.Reconcile(ctx)
	if p, _ := a.svc.Peer(ctx, b.key.addr.Hex()); p.TrustState != TrustPending {
		t.Fatalf("expired too early: %s", p.TrustState)
	}
	clk.add(2 * time.Hour)
	if err := a.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if p, _ := a.svc.Peer(ctx, b.key.addr.Hex()); p.TrustState != TrustRejected || !strings.Contains(a.events(), EvPeerPairExpired) {
		t.Fatalf("after 25 h: %s / %s", p.TrustState, a.events())
	}
}

func TestExpiry_UsesFinalizedBlockTime(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	d := proposeTo(t, a, b, clk, nil)
	_ = b.svc.Reconcile(ctx)
	dg, dl, _ := b.svc.DecisionDigest(ctx, d.AgreementID, "accept", d.Deadline)
	if _, err := b.svc.Decide(ctx, "off-b", d.AgreementID, DecisionRequest{Decision: "accept", Deadline: dl, OfficerSig: b.signDigestHex(t, dg)}); err != nil {
		t.Fatal(err)
	}
	var seen []AgreementView
	b.svc.cfg.OnStatus = func(_ context.Context, v AgreementView) { seen = append(seen, v) }
	if err := b.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if v, _ := b.svc.Agreement(ctx, d.AgreementID); v.Status != "active" {
		t.Fatalf("not active: %s", v.Status)
	}
	if len(seen) != 1 || seen[0].Status != "active" {
		t.Fatalf("status events: %+v", seen)
	}
	// The node clock is still inside validity; the chain has passed it.
	past := clk.now().Add(2 * time.Hour).Unix()
	if err := b.db.Exec(`INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at, finalized_block_time)
		VALUES (31337, 10, 0, ?)`, past).Error; err != nil {
		t.Fatal(err)
	}
	if err := b.svc.CheckRunAllowed(ctx, d.AgreementID, clk.now()); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("run allowed after the chain's validUntil: %v", err)
	}
	if err := b.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if v, _ := b.svc.Agreement(ctx, d.AgreementID); v.Status != embassyports.AgreementExpired {
		t.Fatalf("status = %s, want expired", v.Status)
	}
	if len(seen) != 2 || seen[1].Status != "expired" {
		t.Fatalf("expiry not published: %+v", seen)
	}
}

func TestCancellationWindow_ShownFromFinalizedRequest(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	d := proposeTo(t, a, b, clk, nil)
	id := strings.TrimPrefix(d.AgreementID, "0x")
	reqAt := clk.now().Unix()
	if err := a.db.Exec(`INSERT INTO embassy_chain_cancel_requests (agreement_id, by_addr, requested_at, block_number, log_index)
		VALUES (?, ?, ?, 5, 0)`, id, addr(b.key.addr.Hex()), reqAt).Error; err != nil {
		t.Fatal(err)
	}
	if err := a.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	v, _ := a.svc.Agreement(ctx, d.AgreementID)
	if len(v.CancelRequestedBy) != 1 || v.CancelRequestedBy[0] != addr(b.key.addr.Hex()) ||
		v.CancelWindowEndsAt != reqAt*1000+CancelWindow.Milliseconds() {
		t.Fatalf("cancel window: %+v %d", v.CancelRequestedBy, v.CancelWindowEndsAt)
	}
}

func TestTemplate_CSVSpecBecomesRowSchema(t *testing.T) {
	ctx := context.Background()
	a, _, _, _ := newPair(t)
	def := TemplateDef{TemplateID: "stock-csv", Name: "Stock CSV", Format: "csv", MaxBytes: 4096,
		CSV: &llm.CSVSpec{Columns: []llm.CSVColumn{{Name: "sku", Required: true}, {Name: "qty", Type: llm.CSVInt, Required: true},
			{Name: "day", Type: llm.CSVDate}}}}
	tpl, err := a.svc.CreateTemplate(ctx, "off-a", def, []byte("sku,qty,day\nA-1,4,2026-12-01\n"))
	if err != nil {
		t.Fatal(err)
	}
	var rs struct {
		Schema     string                       `json:"$schema"`
		Required   []string                     `json:"required"`
		Properties map[string]map[string]string `json:"properties"`
		Additional bool                         `json:"additionalProperties"`
	}
	if err := json.Unmarshal(tpl.RowSchema, &rs); err != nil {
		t.Fatal(err)
	}
	if rs.Schema != SchemaDraft || len(rs.Required) != 2 || rs.Properties["qty"]["type"] != "integer" ||
		rs.Properties["day"]["format"] != "date" || rs.Additional {
		t.Fatalf("row schema: %s", tpl.RowSchema)
	}
	// A row that fits the columns fits the row schema too.
	if v, err := llm.ValidateStructuredJSON([]byte(`{"sku":"A-1","qty":4}`), tpl.RowSchema); err != nil || len(v) > 0 {
		t.Fatalf("row: %v %v", v, err)
	}
	// The hash covers the spec only: the derived schema does not change it.
	if h, _ := HashTemplate(tpl.TemplateDef); h != tpl.TemplateHash {
		t.Fatal("row schema changed the template hash")
	}
}

func TestTemplate_RejectsOtherSchemaDraft(t *testing.T) {
	def, example := wmsTemplate()
	def.Schema = json.RawMessage(`{"$schema":"http://json-schema.org/draft-07/schema#","type":"object"}`)
	if err := ValidateTemplate(def, example); !errors.Is(err, ErrTemplateInvalid) || !strings.Contains(err.Error(), "2020-12") {
		t.Fatalf("draft-07 accepted: %v", err)
	}
	def.Schema = json.RawMessage(`{"type":"object"}`) // no $schema: 2020-12 is assumed
	if err := ValidateTemplate(def, example); err != nil {
		t.Fatalf("schema without $schema: %v", err)
	}
}

func TestScopeEndpoint_ServesPartiesAndHidesTheRest(t *testing.T) {
	db := testDB(t)
	self, peer, stranger := newKey(t), newKey(t), newKey(t)
	hash := strings.Repeat("ab", 32)
	srv := httptest.NewServer(NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr, peer.addr, stranger.addr), API: &echoAPI{},
		Self: self.addr, ScopeList: func(_ context.Context, from, to, h string) ([]string, bool, error) {
			if from == self.addr.Hex() && to == peer.addr.Hex() && h == hash {
				return []string{"tools/echo"}, true, nil
			}
			return nil, false, nil
		}}))
	defer srv.Close()
	ctx := context.Background()
	c := &Client{Self: peer.addr, Sign: peer.sign}
	tools, err := c.FetchScope(ctx, srv.URL, self.addr, peer.addr, "0x"+hash)
	if err != nil || len(tools) != 1 || tools[0] != "tools/echo" {
		t.Fatalf("party: %v %v", tools, err)
	}
	if _, err := c.FetchScope(ctx, srv.URL, self.addr, peer.addr, strings.Repeat("cd", 32)); !errors.Is(err, ErrPeerRefused) {
		t.Fatalf("unknown hash: %v", err)
	}
	other := &Client{Self: stranger.addr, Sign: stranger.sign}
	if _, err := other.FetchScope(ctx, srv.URL, self.addr, peer.addr, hash); !errors.Is(err, ErrPeerRefused) {
		t.Fatalf("non-party got the list: %v", err)
	}
}

// The SDD-shaped IAgreement drives the same flow: template, proposal and
// acceptance with officer authorizations (signature ‖ deadline).
func TestAgreementPort_TemplateProposeAcceptList(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	pairNodes(t, a, b)
	pa, pb := a.svc.AgreementPort(), b.svc.AgreementPort()
	def, example := wmsTemplate()
	tr, err := pa.CreateTemplate(ctx, embassyports.TemplateInput{Name: "Daily stock", Format: "json", Schema: def.Schema,
		Example: example, MaxBytes: 4096})
	if err != nil || tr.Version != 1 || tr.TemplateHash == "" {
		t.Fatalf("template: %+v %v", tr, err)
	}
	if _, err := pa.CreateTemplate(ctx, embassyports.TemplateInput{Name: "x", Format: "json", Schema: def.Schema}); !errors.Is(err, embassyports.ErrInvalidSchema) {
		t.Fatalf("template without example: %v", err)
	}
	req := DraftRequest{Provider: b.key.addr.Hex(), TemplateHash: tr.TemplateHash, ValidUntil: clk.now().Add(time.Hour).Unix(), MaxRuns: 1}
	d, err := a.svc.DraftAgreement(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	terms, _ := json.Marshal(map[string]any{"agreement_id": d.AgreementID})
	sig := common.FromHex(a.signDigestHex(t, d.Digest))
	if _, err := pa.ProposeAgreement(ctx, embassyports.ProposeAgreement{CounterpartyWallet: b.key.addr.Hex(), TemplateHash: tr.TemplateHash,
		Terms: terms, ValidUntil: req.ValidUntil, MaxRuns: 1, OfficerSignature: sig}); err == nil {
		t.Fatal("a bare signature without deadline was accepted")
	}
	rec, err := pa.ProposeAgreement(ctx, embassyports.ProposeAgreement{CounterpartyWallet: b.key.addr.Hex(), TemplateHash: tr.TemplateHash,
		Terms: terms, ValidUntil: req.ValidUntil, MaxRuns: 1, OfficerSignature: PackOfficerAuth(sig, d.Deadline)})
	if err != nil || rec.Status != embassyports.AgreementProposed {
		t.Fatalf("propose: %+v %v", rec, err)
	}
	pump(t, a, b)
	_ = b.svc.Reconcile(ctx)
	dg, dl, _ := b.svc.DecisionDigest(ctx, d.AgreementID, "accept", d.Deadline)
	tk, err := pb.DecideAgreement(ctx, d.AgreementID, embassyports.DecisionAccept, PackOfficerAuth(common.FromHex(b.signDigestHex(t, dg)), dl))
	if err != nil || tk.TxHash == "" {
		t.Fatalf("decide: %+v %v", tk, err)
	}
	_ = a.svc.Reconcile(ctx)
	page, err := pa.ListAgreements(ctx, embassyports.AgreementFilter{Status: embassyports.AgreementActive})
	if err != nil || len(page.Items) != 1 || len(page.Items[0].TxHashes) < 2 {
		t.Fatalf("list: %+v %v", page, err)
	}
}
