package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/canon"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// setOfficer binds officer to the node with the owner's EIP-712 signature,
// sent by the node's vault wallet.
func setOfficer(t *testing.T, n *nodeAPI, owner *ecdsa.PrivateKey, officer common.Address) {
	t.Helper()
	ctx := context.Background()
	cs, err := chainSetupFromEnv()
	if err != nil || cs == nil {
		t.Fatalf("chain env: %v", err)
	}
	v := n.wizard.Vault()
	a, _ := v.Address()
	reg, err := chainpkg.NewEmbassyRegistryClientWithSigner(cs.rpcURL, cs.registry, common.HexToAddress(a), v.SignTransaction, cs.chainID)
	if err != nil {
		t.Fatal(err)
	}
	far := new(big.Int).Lsh(big.NewInt(1), 62)
	d, err := reg.SetOfficerDigest(ctx, officer, true, far)
	if err != nil {
		t.Fatal(err)
	}
	sig, _ := crypto.Sign(d[:], owner)
	sig[64] += 27
	if _, err := reg.SetOfficer(ctx, officer, true, chainpkg.OwnerAuth{Deadline: far, Signature: sig}); err != nil {
		t.Fatalf("setOfficer: %v", err)
	}
}

func officerSign(t *testing.T, key *ecdsa.PrivateKey, digestHex string) string {
	t.Helper()
	d := common.FromHex(digestHex)
	sig, err := crypto.Sign(d, key)
	if err != nil {
		t.Fatal(err)
	}
	sig[64] += 27
	return "0x" + common.Bytes2Hex(sig)
}

func waitFor(t *testing.T, what string, timeout time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(testTimeout(timeout))
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// F-FED-01..10 on a real chain (Hardhat): two vault-wallet nodes register,
// pair over the signed peer API, the requester Officer proposes on
// EmbassyAgreements, the provider receives the terms, the finalized
// listener projects the proposal, the provider Officer accepts on chain and
// both nodes reconcile to active.
func TestHardhat_FederationAgreementLifecycle(t *testing.T) {
	if os.Getenv("EMBASSY_AGREEMENTS_ADDRESS") == "" {
		t.Skip("EMBASSY_AGREEMENTS_ADDRESS not set")
	}
	t.Setenv("EMBASSY_RECONCILE_EVERY", "1s")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type side struct {
		n       *nodeAPI
		officer *ecdsa.PrivateKey
		srv     *httptest.Server
	}
	mk := func() side {
		n, owner := hardhatRegisteredNodeOwner(t)
		if err := n.useAuditDB(ctx, sqliteDB(t)); err != nil {
			t.Fatal(err)
		}
		off, _ := crypto.GenerateKey()
		setOfficer(t, n, owner, crypto.PubkeyToAddress(off.PublicKey))
		s := side{n: n, officer: off}
		s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n.peerHandler().ServeHTTP(w, r) }))
		t.Cleanup(s.srv.Close)
		t.Setenv("EMBASSY_PEER_PUBLIC_URL", s.srv.URL)
		if err := n.startFederation(ctx); err != nil || n.fed == nil {
			t.Fatalf("federation: %v (fed=%v)", err, n.fed != nil)
		}
		return s
	}
	a, b := mk(), mk()
	bAddr := b.n.wizard.Status().OperatorAddr
	aAddr := a.n.wizard.Status().OperatorAddr

	// F-FED-03 over the real signed API.
	if _, err := a.n.fed.Pair(ctx, "op-a", bAddr, b.srv.URL); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "B to see the pairing request", 20*time.Second, func() bool {
		p, _ := b.n.fed.Peer(ctx, aAddr)
		return p != nil && p.TrustState == embassyfed.TrustPending
	})
	if _, err := b.n.fed.ConfirmPeer(ctx, "op-b", aAddr, true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "A to trust B", 20*time.Second, func() bool {
		p, _ := a.n.fed.Peer(ctx, bAddr)
		return p != nil && p.TrustState == embassyfed.TrustTrusted
	})

	def, example := embassyfedWMS()
	tpl, err := a.n.fed.CreateTemplate(ctx, "off-a", def, example)
	if err != nil {
		t.Fatal(err)
	}
	// F-FED-05: the requester Officer signs the draft's EIP-712 digest.
	req := embassyfed.DraftRequest{Provider: bAddr, TemplateHash: tpl.TemplateHash, ValidUntil: time.Now().Add(48 * time.Hour).Unix(),
		MaxRuns: 3, Schedule: "0 6 * * *", Conditions: embassyfed.Conditions{NoPII: true, LocalLLMOnly: true, HumanApproval: true, MaxBytes: 4096}}
	d, err := a.n.fed.DraftAgreement(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.AgreementID, req.Deadline = d.AgreementID, d.Deadline
	if _, err := a.n.fed.Propose(ctx, "off-a", req, officerSign(t, a.officer, d.Digest)); err != nil {
		t.Fatalf("propose on chain: %v", err)
	}
	// F-FED-06/10: B sees it only after the finalized proposal matches.
	waitFor(t, "B to verify the terms against the finalized proposal", 40*time.Second, func() bool {
		v, err := b.n.fed.Agreement(ctx, d.AgreementID)
		return err == nil && v.ChainStatus == "proposed"
	})
	// F-FED-07: the provider Officer accepts on chain.
	digest, deadline, err := b.n.fed.DecisionDigest(ctx, d.AgreementID, "accept", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.n.fed.Decide(ctx, "off-b", d.AgreementID, embassyfed.DecisionRequest{Decision: "accept", Deadline: deadline,
		OfficerSig: officerSign(t, b.officer, digest)}); err != nil {
		t.Fatalf("accept on chain: %v", err)
	}
	for name, s := range map[string]side{"A": a, "B": b} {
		waitFor(t, name+" to reconcile to active", 40*time.Second, func() bool {
			v, err := s.n.fed.Agreement(ctx, d.AgreementID)
			return err == nil && v.Status == "active" && v.ChainStatus == "active"
		})
		if err := s.n.fed.CheckRunAllowed(ctx, d.AgreementID, time.Now()); err != nil {
			t.Fatalf("%s run allowed: %v", name, err)
		}
	}
	// F-EXE-02/04: the provider binds an agent, passes the dry run and runs
	// under the live agreement gate; the requester cannot bind.
	r, store, rep := bindAndRun(t, b.n, d.AgreementID, a.n)

	// EPIC 7 on chain: the provider Officer signs the approval digest the
	// node built, the report is anchored, released only after the finalized
	// anchor, sent as a signed envelope, verified by the requester and its
	// receipt confirmed on chain.
	sr, err := r.DecisionRequest(ctx, b.n.reportFed(), rep.UID, embassy.DecisionApprove, "")
	if err != nil {
		t.Fatalf("decision request: %v", err)
	}
	if _, err := r.Decide(ctx, b.n.reportFed(), rep.UID, embassy.Decision{Decision: embassy.DecisionApprove, Deadline: sr.Deadline,
		Signature: officerSign(t, b.officer, sr.Digest)}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	waitFor(t, "the anchor to finalize on the provider", 40*time.Second, func() bool {
		_ = r.ReconcileAnchors(ctx, b.n.reportFed())
		got, _, _ := store.LoadReport(rep.UID)
		return got.State == embassy.StateReportApproved
	})
	waitFor(t, "the anchor to finalize on the requester", 40*time.Second, func() bool {
		st, _, _ := a.n.fed.AnchorState(ctx, d.AgreementID, rep.UID)
		return st != ""
	})
	deliverer := embassy.NewDeliverer(store, embassy.RoutingSubmitter{Peer: b.n.reportDeliverer}, time.Second)
	b.n.wireDelivery(ctx, deliverer, r)
	waitFor(t, "delivery", 30*time.Second, func() bool {
		_ = deliverer.PumpOnce(ctx)
		got, _, _ := store.LoadReport(rep.UID)
		return got.State == embassy.StateReportDelivered
	})
	// The receipt is a chain task (F-CHN-05); the reconcile loop records its tx.
	var in embassyfed.InboundReport
	waitFor(t, "the receipt tx", 30*time.Second, func() bool {
		in, _ = a.n.fed.Inbound(ctx, rep.UID)
		return in.ReceiptTx != ""
	})
	if in.Status != embassyfed.InboundVerified || in.RecomputedHash != rep.ContentHash {
		t.Fatalf("requester inbound: %+v", in)
	}
	waitFor(t, "the receipt to finalize", 40*time.Second, func() bool {
		st, _, _ := b.n.fed.AnchorState(ctx, d.AgreementID, rep.UID)
		return st == "confirmed"
	})
	t.Logf("report %s: anchored, delivered, verified, receipt %s", rep.UID, in.ReceiptTx)
	requester := crypto.PubkeyToAddress(a.officer.PublicKey).Hex()
	if data, _, err := a.n.fed.DownloadInbound(ctx, requester, rep.UID); err != nil || len(data) == 0 {
		t.Fatalf("download verified report: %d bytes, %v", len(data), err)
	}

	// A provider can anchor a hash-valid report that violates the requester's schema.
	bad := []byte(`{"sku":"SKU-1001","qty":"invalid"}`)
	badID := rep.UID + "-schema-violation"
	badHash, err := canon.ReportContentHash("json", bad)
	if err != nil {
		t.Fatal(err)
	}
	badDigest, expiry, err := b.n.fed.ApprovalDigest(ctx, d.AgreementID, badID, badHash, 0)
	if err != nil {
		t.Fatal(err)
	}
	provider := crypto.PubkeyToAddress(b.officer.PublicKey).Hex()
	if _, err := b.n.fed.AnchorReport(ctx, provider, d.AgreementID, badID, badHash, expiry,
		officerSign(t, b.officer, badDigest)); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "schema-invalid report anchor", 40*time.Second, func() bool {
		state, _, _ := a.n.fed.AnchorState(ctx, d.AgreementID, badID)
		return state == "anchored"
	})
	if ack, err := b.n.fed.DeliverReport(ctx, embassyfed.DeliverRequest{
		AgreementID: d.AgreementID, UID: badID, ContentHash: badHash, Format: "json", Body: bad,
	}); err != nil || !ack.Accepted {
		t.Fatalf("deliver schema-invalid report: %+v, %v", ack, err)
	}
	waitFor(t, "schema-invalid report receipt", 40*time.Second, func() bool {
		state, _, _ := a.n.fed.AnchorState(ctx, d.AgreementID, badID)
		return state == "confirmed"
	})
	if data, _, err := a.n.fed.DownloadInbound(ctx, requester, badID); !errors.Is(err, embassyports.ErrInvalidState) || len(data) != 0 {
		t.Fatalf("download schema-invalid report: %d bytes, %v", len(data), err)
	}
	const reason = "quantity violates schema"
	challenge, err := a.n.fed.ManualDispute(ctx, requester, badID, reason, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	disputeDeadline := challenge["deadline"].(int64)
	disputeSig := officerSign(t, a.officer, challenge["digest"].(string))
	waitFor(t, "both receipts reflected in the agreement count", 40*time.Second, func() bool {
		view, err := a.n.fed.Agreement(ctx, d.AgreementID)
		return err == nil && view.RunsConfirmed == 2
	})
	if pending, err := a.n.fed.ManualDispute(ctx, requester, badID, reason, disputeDeadline, disputeSig); err != nil || pending["status"] != "pending" {
		t.Fatalf("queue manual dispute: %+v, %v", pending, err)
	}
	waitFor(t, "manual dispute finality", 40*time.Second, func() bool {
		got, err := a.n.fed.ManualDispute(ctx, requester, badID, reason, disputeDeadline, disputeSig)
		return err == nil && got["status"] == "confirmed" && got["txHash"] != ""
	})
	after, err := a.n.fed.Agreement(ctx, d.AgreementID)
	if err != nil || after.RunsConfirmed != 2 {
		t.Fatalf("manual dispute changed the receipt count: after %+v, err %v", after, err)
	}
	for name, side := range map[string]side{"requester": a, "provider": b} {
		check, configured, err := (nodeIntegrity{n: side.n}).EventCrossCheck(ctx)
		if err != nil || !configured || check.MatchedCount < 2 || !check.Match {
			t.Fatalf("%s event evidence: %+v %v", name, check, err)
		}
	}
	// The whole story is in both hash-chained audit logs.
	for name, s := range map[string]side{"A": a, "B": b} {
		evs := s.n.audit.Events()
		var types []string
		for _, e := range evs {
			types = append(types, e.EventType)
		}
		joined := strings.Join(types, ",")
		for _, want := range []string{embassyfed.EvPeerPaired, embassyfed.EvAgreementActivated} {
			if !strings.Contains(joined, want) {
				t.Fatalf("%s audit lacks %s: %s", name, want, joined)
			}
		}
	}
	if testChainID() == 31337 && strings.HasPrefix(os.Getenv("EMBASSY_HARDHAT_RPC"), "http://127.0.0.1:") {
		port := &dashboardNodePort{node: a.n}
		before, _, err := a.n.fed.DownloadInbound(ctx, requester, rep.UID)
		require.NoError(t, err)
		for i, emergency := range []bool{false, true} {
			_, err = port.RotateNodeKey(ctx, aAddr, map[string]any{"compromised": emergency})
			require.NoError(t, err)
			waitFor(t, "requester rotation", 25*time.Second, func() bool {
				rec, err := a.n.chain.reader.NodeFinalized(ctx, common.HexToAddress(aAddr))
				return err == nil && rec.KeyVersion == uint32(i+2)
			})
			got, _, err := a.n.fed.DownloadInbound(ctx, requester, rep.UID)
			require.NoError(t, err)
			require.Equal(t, before, got)
		}
	}
	t.Logf("agreement %s active on both nodes (A=%s B=%s)", d.AgreementID, aAddr, bAddr)
}

func embassyfedWMS() (embassyfed.TemplateDef, []byte) {
	return embassyfed.TemplateDef{TemplateID: "wms-stock", Name: "Daily stock", Format: "json", MaxBytes: 4096,
			Schema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`)},
		[]byte(`{"sku":"SKU-1001","qty":42}`)
}

func TestHardhat_NodeJobsAndRotation(t *testing.T) {
	if os.Getenv("EMBASSY_JOBS_ADDRESS") == "" || testChainID() != 31337 || !strings.HasPrefix(os.Getenv("EMBASSY_HARDHAT_RPC"), "http://127.0.0.1:") {
		t.Skip("local Hardhat only")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	t.Setenv("EMBASSY_JOB_STEP_EVERY", "250ms")
	t.Setenv("EMBASSY_BLOB_ALLOW_CIDRS", "127.0.0.1/32")
	t.Setenv("EMBASSY_KEY_ENCRYPTION_KEY", "local-test-only-embassy-jobs-key")
	type side struct {
		node    *nodeAPI
		address string
		officer *ecdsa.PrivateKey
		port    *fedPorts
	}
	spec, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "dev", "embassy", "wms-sim", "openapi.json"))
	require.NoError(t, err)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("sku") != "S1" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte("{\"qty\":7}"))
	}))
	t.Cleanup(upstream.Close)
	start := func() side {
		node, owner := hardhatRegisteredNodeOwner(t)
		gate, err := newToolGate(ctx, upstream.URL, t.TempDir(), spec, toolGuard(upstream.URL), node.audit, nil)
		require.NoError(t, err)
		node.gate = gate
		require.NoError(t, node.useAuditDB(ctx, sqliteDB(t)))
		key, err := crypto.GenerateKey()
		require.NoError(t, err)
		setOfficer(t, node, owner, crypto.PubkeyToAddress(key.PublicKey))
		srv := httptest.NewTLSServer(node.blobHandler())
		t.Cleanup(srv.Close)
		ca := filepath.Join(t.TempDir(), "local.pem")
		require.NoError(t, os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600))
		t.Setenv("EMBASSY_PEER_CA_FILE", ca)
		port := &dashboardNodePort{node: node}
		client, err := port.registryClient()
		require.NoError(t, err)
		_, err = client.UpdateEndpoint(ctx, srv.URL)
		require.NoError(t, err)
		require.NoError(t, node.startFederation(ctx))
		require.NotNil(t, node.jobs)
		return side{node, node.wizard.Status().OperatorAddr, key, newFedPorts(node.fed, &node.jobs)}
	}
	a, b := start(), start()
	entry, ok := b.node.gate.Catalog.Get("get_stock")
	require.True(t, ok)
	tool := entry.Service + "/get_stock"
	scope := embassyjobs.LinkRequest{Tools: []string{tool}}
	_, err = a.node.jobs.links.Do(ctx, a.address, chaintq.LinkOpPropose, b.address, scope)
	require.NoError(t, err)
	waitFor(t, "pending link", 30*time.Second, func() bool {
		rows, _ := b.node.jobs.links.List(ctx)
		return len(rows) > 0 && rows[0].PendingScopeHash != ""
	})
	_, err = b.node.jobs.links.Do(ctx, b.address, chaintq.LinkOpAccept, a.address, scope)
	require.NoError(t, err)
	waitFor(t, "active link", 30*time.Second, func() bool { rows, _ := a.node.jobs.links.List(ctx); return len(rows) > 0 && rows[0].State == "active" })
	send := func() uint {
		row, err := a.node.jobs.jobs.Submit(ctx, a.address, b.address, tool, map[string]any{"sku": "S1"})
		require.NoError(t, err)
		return row.ID
	}
	id := send()
	var incoming models.EmbassyJob
	waitFor(t, "inbound Officer review", 30*time.Second, func() bool {
		return b.node.db.Where("direction=? AND state=?", "in", models.EmbassyJobWaitingApproval).Take(&incoming).Error == nil
	})
	actor := crypto.PubkeyToAddress(b.officer.PublicKey).Hex()
	req := map[string]any{"approve": true}
	challenge, err := b.port.DecideJob(ctx, actor, fmt.Sprint(incoming.ID), req)
	require.NoError(t, err)
	req["deadline"] = challenge["deadline"]
	req["signature"] = officerSign(t, b.officer, challenge["digest"].(string))
	_, err = b.port.DecideJob(ctx, actor, fmt.Sprint(incoming.ID), req)
	require.NoError(t, err)
	waitFor(t, "signed result", 40*time.Second, func() bool {
		job, err := a.node.jobs.jobs.Get(ctx, a.address, id, false)
		if err != nil || job.Result == nil {
			return false
		}
		require.True(t, job.Result.OK, job.Result.Error)
		require.JSONEq(t, "{\"qty\":7}", string(job.Result.Output))
		return true
	})
	_, err = a.port.Job(ctx, b.address, id)
	require.Error(t, err)
	view, err := a.port.Job(ctx, a.address, id)
	require.NoError(t, err)
	require.NotNil(t, view["job"].(*embassyjobs.JobView).Result)
	for i, emergency := range []bool{false, true} {
		port := &dashboardNodePort{node: b.node}
		_, err = port.RotateNodeKey(ctx, b.address, map[string]any{"compromised": emergency})
		require.NoError(t, err)
		waitFor(t, "rotation", 25*time.Second, func() bool {
			rec, err := b.node.chain.reader.NodeFinalized(ctx, common.HexToAddress(b.address))
			return err == nil && rec.KeyVersion == uint32(i+2)
		})
	}
	id = send()
	waitFor(t, "open job", 30*time.Second, func() bool {
		job, err := a.node.jobs.jobs.Get(ctx, a.address, id, false)
		return err == nil && job.State == models.EmbassyJobOpen
	})
	_, err = a.port.CancelJob(ctx, a.address, id)
	require.NoError(t, err)
	waitFor(t, "cancellation", 30*time.Second, func() bool {
		job, err := a.node.jobs.jobs.Get(ctx, a.address, id, false)
		return err == nil && job.State == models.EmbassyJobCancelled
	})
	// A delayed create event with the compromised version must fail before fetching the blob.
	acts := b.node.jobs.engine.A
	require.NoError(t, acts.Keys.Usable(1))
	require.Error(t, acts.Keys.Usable(2))
	stale, err := acts.RegisterInboundJob(ctx, embassyjobs.RegisterInput{LinkOK: true, Event: chaintq.JobEvent{
		From: a.node.jobs.engine.A.Self.Hex(), To: acts.Self.Hex(), JobID: "999999999", PayloadBlobID: strings.Repeat("ab", 32),
		LinkVersion: incoming.LinkVersion, ToKeyVersion: 2,
	}})
	require.NoError(t, err)
	require.Equal(t, uint8(chainpkg.ReasonKeyRevoked), stale.Reject)
}
