package embassy_chain_e2e_test

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type scnNode struct {
	Vault    *keyring.Vault
	OpAddr   common.Address
	Owner    *ecdsa.PrivateKey
	OffKey   *ecdsa.PrivateKey
	OffAddr  common.Address
	Reg      *chain.EmbassyRegistryClient
	Jobs     *chain.EmbassyJobsClient
	Agr      *chain.EmbassyAgreementsClient
	DB       *gorm.DB
	Svc      *embassyfed.Service
	Srv      *httptest.Server
	Relay    *outbox.Relay
	Bus      *chaintq.EventBus
	Listener *chaintq.Listener
	Audit    *embassydb.AuditLog
}

func newVaultNode(t *testing.T, cfg envConfig, tag string, startBlock uint64) *scnNode {
	t.Helper()
	ctx := context.Background()
	v := keyring.Open(filepath.Join(t.TempDir(), "keyring.vault"))
	require.NoError(t, v.Create(ctx, []byte("scenario-passphrase-12345")))

	addrStr, err := v.Address()
	require.NoError(t, err)
	opAddr := common.HexToAddress(addrStr)
	fundAccount(t, cfg.RPCURL, opAddr, 5)

	owner, ownerAddr, _ := freshKey(t)
	offKey, offAddr, _ := freshKey(t)

	reg, err := chain.NewEmbassyRegistryClientWithSigner(cfg.RPCURL, cfg.Registry, opAddr, v.SignTransaction, e2eChainID)
	require.NoError(t, err)
	// EmbassyJobsClient requires hex key for its constructor; use vault-backed Registry + Agreements and fund/register via vault!
	// For EmbassyJobs in SCN-03, extract key or use separate registered node? Wait: ADR-K01 says private key stays in vault,
	// while EmbassyJobsClient currently takes privKeyHex; let's verify EmbassyJobs in SCN-03 using a node registered via vault OR separate jobs client?
	// Even better: for SCN-03 job step we can use setupRegisteredNode for Jobs OR derive a second node; wait: in the happy-path scenario Node A and Node B each have one operator wallet!
	// Let's keep operator wallet in vault for Registry/Agreements/Peer/Envelope, and note EmbassyJobsClient constructor!
	agr, err := chain.NewEmbassyAgreementsClientWithSigner(cfg.RPCURL, cfg.Agreements, opAddr, v.SignTransaction, e2eChainID)
	require.NoError(t, err)

	// X25519 envelope key from vault
	envPubBytes, err := v.PublicKey(embassyports.PurposeEnvelope)
	require.NoError(t, err)
	var encPub [32]byte
	copy(encPub[:], envPubBytes)

	dReg, err := reg.RegisterDigest(ctx, ownerAddr, encPub, far)
	require.NoError(t, err)
	_, err = reg.Register(ctx, encPub, "https://"+tag+".example.invalid/blobs", tag, chain.OwnerAuth{
		Owner: ownerAddr, Deadline: far, Signature: signDigest(t, owner, dReg),
	})
	require.NoError(t, err)

	dOff, err := reg.SetOfficerDigest(ctx, offAddr, true, far)
	require.NoError(t, err)
	_, err = reg.SetOfficer(ctx, offAddr, true, chain.OwnerAuth{
		Deadline: far, Signature: signDigest(t, owner, dOff),
	})
	require.NoError(t, err)

	db := newEmbassyDB(t)
	audit := embassydb.NewAuditLog(db)
	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)

	bus := chaintq.NewEventBus(256)
	proj := &chaintq.Projector{
		DB: db, ChainID: uint64(e2eChainID),
		Registry:   common.HexToAddress(cfg.Registry),
		Agreements: common.HexToAddress(cfg.Agreements),
		Self:       opAddr,
		Bus:        bus,
	}
	lis, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name:       "scn-" + tag,
		Addresses:  proj.Addresses(),
		Topics:     proj.Topics(),
		StartBlock: startBlock,
		Handler:    proj.Handle,
	})
	require.NoError(t, err)

	var relay *outbox.Relay
	peerClient := &embassyfed.Client{Self: opAddr, Sign: v.SignTransaction}
	ecdh := func(peer embassycrypto.PublicKey) ([]byte, error) {
		return v.SharedSecret(peer[:])
	}
	envPubFn := func() (embassycrypto.PublicKey, error) {
		var k embassycrypto.PublicKey
		b, err := v.PublicKey(embassyports.PurposeEnvelope)
		if err != nil {
			return k, err
		}
		copy(k[:], b)
		return k, nil
	}

	var srv *httptest.Server
	svc := embassyfed.New(embassyfed.Config{
		DB:       db,
		Self:     opAddr,
		Registry: reader,
		Chain:    func() (embassyfed.ChainAgreements, error) { return agr, nil },
		Audit: func(ctx context.Context, ev, actor string, refs map[string]string) {
			_, _ = audit.Append(ctx, embassyports.AuditRecord{EventType: ev, Actor: actor, PayloadRefs: refs})
		},
		Notify: func() {
			if relay != nil {
				relay.Notify()
			}
		},
		Peer:        peerClient,
		ECDH:        ecdh,
		EnvelopePub: envPubFn,
		InboxDir:    t.TempDir(),
	})
	srv = httptest.NewServer(embassyfed.NewServer(embassyfed.ServerConfig{DB: db, Registry: reader, API: svc, Self: opAddr}))
	t.Cleanup(srv.Close)

	// Re-bind with srv.URL as PublicEndpoint
	svc = embassyfed.New(embassyfed.Config{
		DB:             db,
		Self:           opAddr,
		PublicEndpoint: srv.URL,
		Registry:       reader,
		Chain:          func() (embassyfed.ChainAgreements, error) { return agr, nil },
		Audit: func(ctx context.Context, ev, actor string, refs map[string]string) {
			_, _ = audit.Append(ctx, embassyports.AuditRecord{EventType: ev, Actor: actor, PayloadRefs: refs})
		},
		Notify: func() {
			if relay != nil {
				relay.Notify()
			}
		},
		Peer:        peerClient,
		ECDH:        ecdh,
		EnvelopePub: envPubFn,
		InboxDir:    t.TempDir(),
	})
	srv.Config.Handler = embassyfed.NewServer(embassyfed.ServerConfig{DB: db, Registry: reader, API: svc, Self: opAddr})

	opts := embassyfed.OutboxOptions
	opts.BaseBackoff, opts.MaxBackoff = 5*time.Millisecond, 20*time.Millisecond
	relay = outbox.NewRelay(db, map[string]outbox.Handler{
		embassyfed.TopicPeerSend: embassyfed.OutboxHandler(peerClient, nil),
	}, opts)

	return &scnNode{
		Vault: v, OpAddr: opAddr, Owner: owner, OffKey: offKey, OffAddr: offAddr,
		Reg: reg, Agr: agr, DB: db, Svc: svc, Srv: srv, Relay: relay,
		Bus: bus, Listener: lis, Audit: audit,
	}
}

func sweepAndSync(t *testing.T, nodes ...*scnNode) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < 4; i++ {
		for _, n := range nodes {
			_, err := n.Relay.Sweep(ctx)
			require.NoError(t, err)
			drainListener(t, n.Listener)
			require.NoError(t, n.Svc.Reconcile(ctx))
		}
	}
}

func TestScenario_HappyPathTwoNodeFullLifecycle(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := newVaultNode(t, cfg, "novaretail", startBlock+1)
	nodeB := newVaultNode(t, cfg, "kuzeylogistics", startBlock+1)
	mineBlocks(t, cfg.RPCURL, 1)

	// 1. Bilateral tool link + remote job on EmbassyJobs (using two dedicated registered job wallets)
	jobNodeA := setupRegisteredNode(t, cfg, "scn01-jobs-a")
	jobNodeB := setupRegisteredNode(t, cfg, "scn01-jobs-b")
	scope := chain.ScopeHash([]string{"wms.stock.get"})
	_, err = jobNodeA.Jobs.ProposeLink(ctx, jobNodeB.OpAddr, scope)
	require.NoError(t, err)
	_, err = jobNodeB.Jobs.AcceptLink(ctx, jobNodeA.OpAddr, scope)
	require.NoError(t, err)
	jobID, _, err := jobNodeA.Jobs.CreateJob(ctx, jobNodeB.OpAddr, 1, uniqueHash("scn01-p"), uniqueHash("scn01-b"), 512)
	require.NoError(t, err)
	_, err = jobNodeB.Jobs.AcceptJob(ctx, jobID)
	require.NoError(t, err)
	_, err = jobNodeB.Jobs.CompleteJob(ctx, jobID, uniqueHash("scn01-res"), uniqueHash("scn01-rb"), 512, true)
	require.NoError(t, err)
	jobState, err := jobNodeA.Jobs.Job(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, chain.JobStateCompleted, jobState.State)

	// 2. Pair A <-> B over signed /peer/v1
	_, err = nodeA.Svc.Pair(ctx, "op-a", nodeB.OpAddr.Hex(), nodeB.Srv.URL)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)
	_, err = nodeB.Svc.ConfirmPeer(ctx, "op-b", nodeA.OpAddr.Hex(), true)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	// 3. Template + Draft + Propose + Accept
	def := embassyfed.TemplateDef{
		TemplateID: "wms-daily", Name: "Daily WMS Stock", Format: "json", MaxBytes: 4096,
		Schema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`),
	}
	tpl, err := nodeA.Svc.CreateTemplate(ctx, "off-a", def, []byte(`{"sku":"SKU-1001","qty":42}`))
	require.NoError(t, err)

	nowChain := int64(latestBlockTimestamp(t, cfg.RPCURL))
	validFrom := time.Now().Unix() - 60
	if nowChain-60 < validFrom {
		validFrom = nowChain - 60
	}
	validUntil := nowChain + 86400
	sigDl := nowChain + 3600
	req := embassyfed.DraftRequest{
		Provider: nodeB.OpAddr.Hex(), TemplateHash: tpl.TemplateHash,
		ValidFrom: validFrom, ValidUntil: validUntil, MaxRuns: 1, Schedule: "0 6 * * *",
		Conditions: embassyfed.Conditions{NoPII: true, LocalLLMOnly: true, HumanApproval: true, MaxBytes: 4096},
		Deadline:   sigDl,
	}
	draft, err := nodeA.Svc.DraftAgreement(ctx, req)
	require.NoError(t, err)
	req.AgreementID, req.Deadline = draft.AgreementID, draft.Deadline
	_, err = nodeA.Svc.Propose(ctx, "off-a", req, "0x"+common.Bytes2Hex(signDigest(t, nodeA.OffKey, common.HexToHash(draft.Digest))))
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	accDg, accDl, err := nodeB.Svc.DecisionDigest(ctx, draft.AgreementID, "accept", sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.Decide(ctx, "off-b", draft.AgreementID, embassyfed.DecisionRequest{
		Decision: "accept", Deadline: accDl,
		OfficerSig: "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(accDg))),
	})
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	// 4. Subscribe to IFinalizedEvents on nodeA and anchor + deliver + confirm report
	subCh, subCancel := nodeA.Bus.Subscribe(ctx, embassyports.EventFilter{})
	defer subCancel()

	reportBody := []byte(`{"sku":"SKU-1001","qty":42}`)
	ch, err := canon.ReportContentHash("json", reportBody)
	require.NoError(t, err)
	appDg, appDl, err := nodeB.Svc.ApprovalDigest(ctx, draft.AgreementID, "scn01-rep-1", ch, sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.AnchorReport(ctx, "off-b", draft.AgreementID, "scn01-rep-1", ch, appDl,
		"0x"+common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(appDg))))
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	ack, err := nodeB.Svc.DeliverReport(ctx, embassyfed.DeliverRequest{
		AgreementID: draft.AgreementID, UID: "scn01-rep-1", ContentHash: ch, Format: "json", Body: reportBody,
	})
	require.NoError(t, err)
	require.True(t, ack.Accepted)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	// 5. Verify on-chain Fulfilled (5) & audit heads anchored
	agID32 := [32]byte(common.HexToHash(draft.AgreementID))
	agChain, err := nodeA.Agr.Agreement(ctx, agID32)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementFulfilled, agChain.Status)
	require.EqualValues(t, 1, agChain.Confirmed)

	for _, n := range []*scnNode{nodeA, nodeB} {
		idx, headHex, err := n.Audit.Head(ctx)
		require.NoError(t, err)
		require.Positive(t, idx)
		var h32 [32]byte
		rawH, err := hex.DecodeString(strings.TrimPrefix(headHex, "0x"))
		require.NoError(t, err)
		copy(h32[:], rawH)
		_, err = n.Agr.AnchorAuditHead(ctx, uint64(idx), h32)
		require.NoError(t, err)
		mineBlocks(t, cfg.RPCURL, 1)
		drainListener(t, n.Listener)

		onHead, onIdx, err := n.Agr.LastAuditHeadFinalized(ctx, n.OpAddr)
		require.NoError(t, err)
		require.EqualValues(t, idx, onIdx)
		require.Equal(t, h32, onHead)
	}

	// Verify IFinalizedEvents delivered AgreementFulfilled & ReceiptConfirmed
	busEvents := map[string]bool{}
	for {
		select {
		case ev := <-subCh:
			busEvents[ev.Event] = true
		default:
			goto checked
		}
	}
checked:
	require.True(t, busEvents["ReportAnchored"])
	require.True(t, busEvents["ReceiptConfirmed"])
	require.True(t, busEvents["AgreementFulfilled"])

	// Verify zero raw PII / report body on-chain
	var evRows []string
	require.NoError(t, nodeA.DB.Raw(`SELECT payload FROM embassy_chain_events`).Scan(&evRows).Error)
	for _, row := range evRows {
		require.NotContains(t, row, "SKU-1001", "raw report body must never appear on-chain")
	}
}

func TestScenario_TamperTriggersObjectiveDisputeAndDoesNotConsumeRuns(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := newVaultNode(t, cfg, "scn02-a", startBlock+1)
	nodeB := newVaultNode(t, cfg, "scn02-b", startBlock+1)
	mineBlocks(t, cfg.RPCURL, 1)

	_, err = nodeA.Svc.Pair(ctx, "op-a", nodeB.OpAddr.Hex(), nodeB.Srv.URL)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)
	_, err = nodeB.Svc.ConfirmPeer(ctx, "op-b", nodeA.OpAddr.Hex(), true)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	def := embassyfed.TemplateDef{
		TemplateID: "wms-dispute", Name: "Stock", Format: "json", MaxBytes: 4096,
		Schema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`),
	}
	tpl, err := nodeA.Svc.CreateTemplate(ctx, "off-a", def, []byte(`{"sku":"SKU-1","qty":10}`))
	require.NoError(t, err)

	nowChain := int64(latestBlockTimestamp(t, cfg.RPCURL))
	validFrom := time.Now().Unix() - 60
	if nowChain-60 < validFrom {
		validFrom = nowChain - 60
	}
	validUntil := nowChain + 86400
	sigDl := nowChain + 3600
	req := embassyfed.DraftRequest{
		Provider: nodeB.OpAddr.Hex(), TemplateHash: tpl.TemplateHash,
		ValidFrom: validFrom, ValidUntil: validUntil, MaxRuns: 2, Schedule: "0 6 * * *",
		Deadline: sigDl,
	}
	draft, err := nodeA.Svc.DraftAgreement(ctx, req)
	require.NoError(t, err)
	req.AgreementID, req.Deadline = draft.AgreementID, draft.Deadline
	_, err = nodeA.Svc.Propose(ctx, "off-a", req, "0x"+common.Bytes2Hex(signDigest(t, nodeA.OffKey, common.HexToHash(draft.Digest))))
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)
	accDg, accDl, err := nodeB.Svc.DecisionDigest(ctx, draft.AgreementID, "accept", sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.Decide(ctx, "off-b", draft.AgreementID, embassyfed.DecisionRequest{
		Decision: "accept", Deadline: accDl, OfficerSig: "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(accDg))),
	})
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	subCh, subCancel := nodeA.Bus.Subscribe(ctx, embassyports.EventFilter{Events: []string{"ReportDisputed"}})
	defer subCancel()

	origBody := []byte(`{"sku":"SKU-1","qty":10}`)
	tamperedBody := []byte(`{"sku":"SKU-1","qty":999}`)
	h1, _ := canon.ReportContentHash("json", origBody)
	h2, _ := canon.ReportContentHash("json", tamperedBody)

	appDg, appDl, err := nodeB.Svc.ApprovalDigest(ctx, draft.AgreementID, "scn02-rep", h1, sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.AnchorReport(ctx, "off-b", draft.AgreementID, "scn02-rep", h1, appDl,
		"0x"+common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(appDg))))
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	// Deliver tampered body claiming ContentHash = h1 -> requester detects h2 != h1 and calls disputeReport
	_, err = nodeB.Svc.DeliverReport(ctx, embassyfed.DeliverRequest{
		AgreementID: draft.AgreementID, UID: "scn02-rep", ContentHash: h1, Format: "json", Body: tamperedBody,
	})
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	in, err := nodeA.Svc.Inbound(ctx, "scn02-rep")
	require.NoError(t, err)
	require.Equal(t, embassyfed.InboundDisputed, in.Status)
	require.NotEmpty(t, in.DisputeTx)

	agID32 := [32]byte(common.HexToHash(draft.AgreementID))
	repID32 := embassyfed.ReportID32("scn02-rep")
	anChain, err := nodeA.Agr.Anchor(ctx, agID32, repID32)
	require.NoError(t, err)
	require.Equal(t, chain.AnchorDisputed, anChain.State)

	agChain, err := nodeA.Agr.Agreement(ctx, agID32)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementActive, agChain.Status)
	require.EqualValues(t, 0, agChain.Confirmed)

	var anchorRow struct {
		State        string
		ComputedHash string
	}
	require.NoError(t, nodeA.DB.Raw(`SELECT state, computed_hash FROM embassy_chain_anchors WHERE agreement_id = ? AND report_id = ?`,
		hexNo0x32(agID32), hexNo0x32(repID32)).Scan(&anchorRow).Error)
	require.Equal(t, "disputed", anchorRow.State)
	require.Equal(t, strings.TrimPrefix(strings.ToLower(h2), "0x"), anchorRow.ComputedHash)

	select {
	case ev := <-subCh:
		require.Equal(t, "ReportDisputed", ev.Event)
	case <-time.After(2 * time.Second):
		t.Fatal("expected ReportDisputed event on IFinalizedEvents")
	}
}

func TestScenario_ExpiryNoGraceAnd14DayMutualCancel(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "scn03-a")
	nodeB := setupRegisteredNode(t, cfg, "scn03-b")
	nowTs := latestBlockTimestamp(t, cfg.RPCURL)
	tExp := nowTs + 300
	tCan := nowTs + 60*86400

	agExp := uniqueHash("scn03-exp")
	agCan := uniqueHash("scn03-can")
	tpl := uniqueHash("scn03-tpl")
	terms := uniqueHash("scn03-terms")

	pExp := eip712.Proposal{AgreementID: agExp, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: tExp, MaxRuns: 2, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, pExp, signProposal(t, nodeA.Agr, nodeA.OffKey, pExp))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agExp, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agExp, terms, eip712.DecisionAccept))
	require.NoError(t, err)

	pCan := eip712.Proposal{AgreementID: agCan, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: tCan, MaxRuns: 5, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, pCan, signProposal(t, nodeA.Agr, nodeA.OffKey, pCan))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agCan, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agCan, terms, eip712.DecisionAccept))
	require.NoError(t, err)

	// Anchor r1 before T_exp; pre-sign r2 before T_exp
	r1, c1 := uniqueHash("scn03-r1"), uniqueHash("scn03-c1")
	r2, c2 := uniqueHash("scn03-r2"), uniqueHash("scn03-c2")
	_, err = nodeB.Agr.AnchorReport(ctx, agExp, r1, c1, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agExp, r1, c1))
	require.NoError(t, err)
	r2Auth := signReportApproval(t, nodeB.Agr, nodeB.OffKey, agExp, r2, c2)

	// Advance Hardhat clock past tExp
	rawRPC(t, cfg.RPCURL, "evm_setNextBlockTimestamp", []uint64{tExp + 1})
	rawRPC(t, cfg.RPCURL, "evm_mine", []any{})

	_, err = nodeB.Agr.AnchorReport(ctx, agExp, r2, c2, r2Auth)
	require.ErrorIs(t, err, chain.ErrAgreementNotActive)

	_, err = nodeA.Agr.ConfirmReceipt(ctx, agExp, r1)
	require.NoError(t, err)
	agExpState, err := nodeA.Agr.Agreement(ctx, agExp)
	require.NoError(t, err)
	require.EqualValues(t, 1, agExpState.Confirmed)

	// Mutual cancel on agCan: A requests, advance 14d+5s, B requests -> still Active; then A re-requests within 1 day -> Cancelled
	sigA := signAgreementDecision(t, nodeA.Agr, nodeA.OffKey, agCan, terms, eip712.DecisionRequestCancellation)
	sigB := signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agCan, terms, eip712.DecisionRequestCancellation)
	_, err = nodeA.Agr.RequestCancellation(ctx, agCan, sigA)
	require.NoError(t, err)

	curTs := latestBlockTimestamp(t, cfg.RPCURL)
	rawRPC(t, cfg.RPCURL, "evm_setNextBlockTimestamp", []uint64{curTs + 14*86400 + 5})
	rawRPC(t, cfg.RPCURL, "evm_mine", []any{})

	_, err = nodeB.Agr.RequestCancellation(ctx, agCan, sigB)
	require.NoError(t, err)
	agCanState, err := nodeA.Agr.Agreement(ctx, agCan)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementActive, agCanState.Status)

	curTs2 := latestBlockTimestamp(t, cfg.RPCURL)
	rawRPC(t, cfg.RPCURL, "evm_setNextBlockTimestamp", []uint64{curTs2 + 3600})
	rawRPC(t, cfg.RPCURL, "evm_mine", []any{})
	_, err = nodeA.Agr.RequestCancellation(ctx, agCan, sigA)
	require.NoError(t, err)

	agCanState, err = nodeA.Agr.Agreement(ctx, agCan)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementCancelled, agCanState.Status)

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t4-scn-03", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	var status string
	require.NoError(t, db.Raw(`SELECT status FROM embassy_chain_agreements WHERE agreement_id = ?`, hexNo0x32(agCan)).Scan(&status).Error)
	require.Equal(t, "cancelled", status)
}

func TestScenario_OperatorKeyCompromisePauseFreezeAndReplacementRecovery(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()

	// Deploy an isolated stack owned by a fresh deployer so we can call pause() safely without impacting shared contracts
	_, depAddr, depHex := freshKey(t)
	fundAccount(t, cfg.RPCURL, depAddr, 5)
	regAddr, jobsAddr, agrAddr := deployIsolatedStackFromGo(t, cfg.RPCURL, depHex)

	isoCfg := envConfig{RPCURL: cfg.RPCURL, Registry: regAddr.Hex(), Jobs: jobsAddr.Hex(), Agreements: agrAddr.Hex()}
	nodeA := setupRegisteredNode(t, isoCfg, "scn04-a")
	nodeB := setupRegisteredNode(t, isoCfg, "scn04-b")

	// Active link, Open job, Accepted job, Active agreement
	scope := chain.ScopeHash([]string{"wms.stock"})
	_, err := nodeA.Jobs.ProposeLink(ctx, nodeB.OpAddr, scope)
	require.NoError(t, err)
	_, err = nodeB.Jobs.AcceptLink(ctx, nodeA.OpAddr, scope)
	require.NoError(t, err)

	jOpen, _, err := nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, 1, uniqueHash("p-open"), uniqueHash("b-open"), 64)
	require.NoError(t, err)
	jAcc, _, err := nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, 1, uniqueHash("p-acc"), uniqueHash("b-acc"), 64)
	require.NoError(t, err)
	_, err = nodeB.Jobs.AcceptJob(ctx, jAcc)
	require.NoError(t, err)

	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	ag1 := uniqueHash("scn04-ag1")
	p1 := eip712.Proposal{
		AgreementID: ag1, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 2, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, p1, signProposal(t, nodeA.Agr, nodeA.OffKey, p1))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, ag1, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, ag1, p1.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)

	// 1. Pause Registry via deployer, then peer node A relays ownerB's FreezeNode signature!
	sendRawContractMethod(t, cfg.RPCURL, depHex, regAddr, "pause()")
	dFrz, err := nodeA.Reg.FreezeDigest(ctx, nodeB.OpAddr, far)
	require.NoError(t, err)
	_, err = nodeA.Reg.FreezeNode(ctx, nodeB.OpAddr, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, nodeB.Owner, dFrz)})
	require.NoError(t, err)

	// 2. New commitments against frozen nodeB revert
	_, err = nodeA.Jobs.ProposeLink(ctx, nodeB.OpAddr, chain.ScopeHash([]string{"wms.new"}))
	require.ErrorIs(t, err, chain.ErrContractRevert)
	_, _, err = nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, 1, uniqueHash("p2"), uniqueHash("b2"), 64)
	require.ErrorIs(t, err, chain.ErrContractRevert)
	_, err = nodeB.Jobs.AcceptJob(ctx, jOpen)
	require.ErrorIs(t, err, chain.ErrContractRevert)
	_, err = nodeB.Agr.AnchorReport(ctx, ag1, uniqueHash("r1"), uniqueHash("c1"),
		signReportApproval(t, nodeB.Agr, nodeB.OffKey, ag1, uniqueHash("r1"), uniqueHash("c1")))
	require.ErrorIs(t, err, chain.ErrContractRevert)

	// 3. In-flight jAcc completes cleanly
	_, err = nodeB.Jobs.CompleteJob(ctx, jAcc, uniqueHash("res-acc"), uniqueHash("rb-acc"), 128, true)
	require.NoError(t, err)

	// 4. Unpause Registry, project frozen=true, and register replacement operator opB2 bound to same ownerB
	sendRawContractMethod(t, cfg.RPCURL, depHex, regAddr, "unpause()")
	db := newEmbassyDB(t)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	proj := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: regAddr, Agreements: agrAddr}
	lis, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t4-scn-04", Addresses: proj.Addresses(), Topics: proj.Topics(), StartBlock: 0, Handler: proj.Handle,
	})
	require.NoError(t, err)
	drainListener(t, lis)

	var frozen bool
	require.NoError(t, db.Raw(`SELECT frozen FROM embassy_chain_node_owners WHERE node_addr = ?`, addrLower(nodeB.OpAddr)).Scan(&frozen).Error)
	require.True(t, frozen)

	_, opB2Addr, opB2Hex := freshKey(t)
	fundAccount(t, cfg.RPCURL, opB2Addr, 2)
	regB2, err := chain.NewEmbassyRegistryClient(cfg.RPCURL, regAddr.Hex(), opB2Hex, e2eChainID)
	require.NoError(t, err)
	ownerBAddr := crypto.PubkeyToAddress(nodeB.Owner.PublicKey)
	encB2 := uniqueHash("enc-b2")
	dRegB2, err := regB2.RegisterDigest(ctx, ownerBAddr, encB2, far)
	require.NoError(t, err)
	_, err = regB2.Register(ctx, encB2, "https://b2.example.invalid/blobs", "B2 Replacement", chain.OwnerAuth{
		Owner: ownerBAddr, Deadline: far, Signature: signDigest(t, nodeB.Owner, dRegB2),
	})
	require.NoError(t, err)
	gotOwner, err := regB2.OwnerOf(ctx, opB2Addr)
	require.NoError(t, err)
	require.Equal(t, ownerBAddr, gotOwner)
}

func deployIsolatedStackFromGo(t *testing.T, rpcURL, deployerHex string) (regAddr, jobsAddr, agrAddr common.Address) {
	t.Helper()
	root := repoRoot(t)
	deployArtifact := func(solName string, constructorArgs []byte) common.Address {
		raw, err := os.ReadFile(filepath.Join(root, "contracts", "artifacts", "contracts", solName+".sol", solName+".json"))
		require.NoError(t, err)
		var art struct {
			Bytecode string `json:"bytecode"`
		}
		require.NoError(t, json.Unmarshal(raw, &art))
		bytecode := common.FromHex(art.Bytecode)
		data := append(bytecode, constructorArgs...)

		ctx := context.Background()
		ec, err := ethclient.Dial(rpcURL)
		require.NoError(t, err)
		defer ec.Close()
		key, err := crypto.HexToECDSA(deployerHex)
		require.NoError(t, err)
		from := crypto.PubkeyToAddress(key.PublicKey)
		nonce, err := ec.PendingNonceAt(ctx, from)
		require.NoError(t, err)
		gp, err := ec.SuggestGasPrice(ctx)
		require.NoError(t, err)
		tx := types.NewContractCreation(nonce, big.NewInt(0), 5_000_000, gp, data)
		signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(e2eChainID)), key)
		require.NoError(t, err)
		require.NoError(t, ec.SendTransaction(ctx, signed))
		for i := 0; i < 100; i++ {
			if r, err := ec.TransactionReceipt(ctx, signed.Hash()); err == nil && r != nil {
				require.Equal(t, types.ReceiptStatusSuccessful, r.Status, "deploy %s", solName)
				return r.ContractAddress
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("deploy %s timed out", solName)
		return common.Address{}
	}

	key, _ := crypto.HexToECDSA(deployerHex)
	ownerArg := common.LeftPadBytes(crypto.PubkeyToAddress(key.PublicKey).Bytes(), 32)
	regAddr = deployArtifact("EmbassyRegistry", ownerArg)
	regOwnerArgs := append(common.LeftPadBytes(regAddr.Bytes(), 32), ownerArg...)
	jobsAddr = deployArtifact("EmbassyJobs", regOwnerArgs)
	agrAddr = deployArtifact("EmbassyAgreements", regOwnerArgs)
	return regAddr, jobsAddr, agrAddr
}

func sendRawContractMethod(t *testing.T, rpcURL, keyHex string, to common.Address, sig string) {
	t.Helper()
	ctx := context.Background()
	ec, err := ethclient.Dial(rpcURL)
	require.NoError(t, err)
	defer ec.Close()
	key, err := crypto.HexToECDSA(keyHex)
	require.NoError(t, err)
	from := crypto.PubkeyToAddress(key.PublicKey)
	nonce, err := ec.PendingNonceAt(ctx, from)
	require.NoError(t, err)
	gp, err := ec.SuggestGasPrice(ctx)
	require.NoError(t, err)
	sel := crypto.Keccak256([]byte(sig))[:4]
	tx := types.NewTransaction(nonce, to, big.NewInt(0), 200_000, gp, sel)
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(e2eChainID)), key)
	require.NoError(t, err)
	require.NoError(t, ec.SendTransaction(ctx, signed))
	for i := 0; i < 100; i++ {
		if r, err := ec.TransactionReceipt(ctx, signed.Hash()); err == nil && r != nil {
			require.Equal(t, types.ReceiptStatusSuccessful, r.Status, sig)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("call %s timed out", sig)
}

func TestScenario_FailoverAmbiguousSendCatchupAnd100TxBenchmark(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "scn05-a")
	nodeB := setupRegisteredNode(t, cfg, "scn05-b")

	// 1. Fault proxy: 429 + 503 failover with URL secret redaction, plus ErrSendAmbiguous on AnchorReport
	var readStep atomic.Int32
	var dropSend atomic.Bool
	faultProxy := newRPCFaultProxy(t, cfg.RPCURL)
	faultProxy.onRequest = func(method string, _ json.RawMessage, params []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_blockNumber" {
			switch readStep.Add(1) {
			case 1:
				w.WriteHeader(http.StatusTooManyRequests)
				return true
			case 2:
				w.WriteHeader(http.StatusServiceUnavailable)
				return true
			}
		}
		if method == "eth_sendRawTransaction" && dropSend.Swap(false) {
			body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
			if resp, err := http.Post(cfg.RPCURL, "application/json", strings.NewReader(string(body))); err == nil {
				_ = resp.Body.Close()
			}
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
				}
			}
			return true
		}
		return false
	}

	multiRPC := faultProxy.URL() + "/secret?k=1," + cfg.RPCURL
	reader, err := chain.NewEmbassyNodeReader(multiRPC, cfg.Registry)
	require.NoError(t, err)
	_, err = reader.BlockNumber(ctx)
	require.NoError(t, err)
	_, err = reader.BlockNumber(ctx)
	require.NoError(t, err)

	// Verify secret redaction on transport outage
	badReader, err := chain.NewEmbassyNodeReader("http://127.0.0.1:1/secret?k=1", cfg.Registry)
	require.NoError(t, err)
	_, err = badReader.BlockNumber(ctx)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "k=1")

	// 2. Ambiguous send on AnchorReport
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	agID := uniqueHash("scn05-ag")
	repID := uniqueHash("scn05-rep")
	ch := uniqueHash("scn05-ch")
	p := eip712.Proposal{AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 1, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, p, signProposal(t, nodeA.Agr, nodeA.OffKey, p))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, p.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)

	agrFault, err := chain.NewEmbassyAgreementsClient(faultProxy.URL(), cfg.Agreements, nodeB.OpHex, e2eChainID)
	require.NoError(t, err)
	dropSend.Store(true)
	_, err = agrFault.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, agrFault, nodeB.OffKey, agID, repID, ch))
	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)

	// 3. Mine 135 blocks (>100 LogWindow) and verify restart catchup under 60s
	mineBlocks(t, cfg.RPCURL, 135)
	catchStart := time.Now()
	proj := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements)}
	lis, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t4-scn-05", Addresses: proj.Addresses(), Topics: proj.Topics(), StartBlock: startBlock + 1, Handler: proj.Handle,
	})
	require.NoError(t, err)
	steps := drainListener(t, lis)
	require.GreaterOrEqual(t, steps, 2)
	require.Less(t, time.Since(catchStart), 60*time.Second)

	var anchorCnt int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM embassy_chain_anchors WHERE agreement_id = ? AND report_id = ?`,
		hexNo0x32(agID), hexNo0x32(repID)).Scan(&anchorCnt).Error)
	require.EqualValues(t, 1, anchorCnt)

	// 4. 100 sequential writes p95 < 30s
	lats := make([]time.Duration, 0, 100)
	for i := 1; i <= 100; i++ {
		st := time.Now()
		_, err := nodeA.Agr.AnchorAuditHead(ctx, uint64(i), chain.Keccak256Hash([]byte(fmt.Sprintf("scn05-%d", i))))
		require.NoError(t, err)
		lats = append(lats, time.Since(st))
	}
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	p95 := lats[int(math.Ceil(0.95*100))-1]
	require.Less(t, p95, 30*time.Second)
}

func TestScenario_CrossLanguageDartGoSolidityAndRejectRerun(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	// 1. Verify all 13 EIP-712 vectors and live Dart <-> Go digest parity
	f := loadEIP712Vectors(t)
	require.GreaterOrEqual(t, len(f.Vectors), 13)
	if dartJSON := os.Getenv("E2E_DART_DIGESTS_JSON"); dartJSON != "" {
		var dartOut struct {
			VectorsVerified                 int    `json:"vectors_verified"`
			LiveVerifyingContract           string `json:"live_verifying_contract"`
			ReportApprovalDigest            string `json:"report_approval_digest"`
			ReportDecisionRejectRerunDigest string `json:"report_decision_reject_rerun_digest"`
		}
		require.NoError(t, json.Unmarshal([]byte(dartJSON), &dartOut))
		require.GreaterOrEqual(t, dartOut.VectorsVerified, 13)
		if strings.EqualFold(dartOut.LiveVerifyingContract, cfg.Agreements) {
			dom := eip712.AgreementsDomain(big.NewInt(e2eChainID), common.HexToAddress(cfg.Agreements))
			fixedAgr := [32]byte(common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
			fixedRep := [32]byte(common.HexToHash("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"))
			fixedContent := [32]byte(common.HexToHash("0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"))
			fixedReason := [32]byte(common.HexToHash("0xdddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"))
			fixedDl := big.NewInt(1893456000)

			goApp, err := eip712.ReportApprovalDigest(dom, fixedAgr, fixedRep, fixedContent, fixedDl)
			require.NoError(t, err)
			goDec, err := eip712.ReportDecisionDigest(dom, fixedAgr, fixedRep, fixedContent, eip712.ReportDecisionRejectRerun, fixedReason, fixedDl)
			require.NoError(t, err)
			require.Equal(t, strings.ToLower(dartOut.ReportApprovalDigest), strings.ToLower(goApp.Hex()))
			require.Equal(t, strings.ToLower(dartOut.ReportDecisionRejectRerunDigest), strings.ToLower(goDec.Hex()))
		}
	}

	// 2. Setup two vault nodes & active agreement (maxRuns=1)
	nodeA := newVaultNode(t, cfg, "scn06-a", startBlock+1)
	nodeB := newVaultNode(t, cfg, "scn06-b", startBlock+1)
	mineBlocks(t, cfg.RPCURL, 1)

	_, err = nodeA.Svc.Pair(ctx, "op-a", nodeB.OpAddr.Hex(), nodeB.Srv.URL)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)
	_, err = nodeB.Svc.ConfirmPeer(ctx, "op-b", nodeA.OpAddr.Hex(), true)
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	def := embassyfed.TemplateDef{
		TemplateID: "wms-scn06", Name: "Stock", Format: "json", MaxBytes: 4096,
		Schema: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`),
	}
	tpl, err := nodeA.Svc.CreateTemplate(ctx, "off-a", def, []byte(`{"sku":"SKU-6","qty":1}`))
	require.NoError(t, err)

	nowChain := int64(latestBlockTimestamp(t, cfg.RPCURL))
	validFrom := time.Now().Unix() - 60
	if nowChain-60 < validFrom {
		validFrom = nowChain - 60
	}
	validUntil := nowChain + 86400
	sigDl := nowChain + 3600
	req := embassyfed.DraftRequest{
		Provider: nodeB.OpAddr.Hex(), TemplateHash: tpl.TemplateHash,
		ValidFrom: validFrom, ValidUntil: validUntil, MaxRuns: 1, Schedule: "0 6 * * *",
		Deadline: sigDl,
	}
	draft, err := nodeA.Svc.DraftAgreement(ctx, req)
	require.NoError(t, err)
	req.AgreementID, req.Deadline = draft.AgreementID, draft.Deadline
	_, err = nodeA.Svc.Propose(ctx, "off-a", req, "0x"+common.Bytes2Hex(signDigest(t, nodeA.OffKey, common.HexToHash(draft.Digest))))
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	accDg, accDl, err := nodeB.Svc.DecisionDigest(ctx, draft.AgreementID, "accept", sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.Decide(ctx, "off-b", draft.AgreementID, embassyfed.DecisionRequest{
		Decision: "accept", Deadline: accDl, OfficerSig: "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(accDg))),
	})
	require.NoError(t, err)
	sweepAndSync(t, nodeA, nodeB)

	// 3. Off-chain reject_rerun (decision=3) verified by embassyfed with 0 gas & confirmed=0
	badBody := []byte(`{"sku":"SKU-6","qty":0}`)
	badHash, _ := canon.ReportContentHash("json", badBody)
	rejDg, rejDl, err := nodeB.Svc.RejectDigest(ctx, draft.AgreementID, "scn06-rep-1", badHash, true, "zero qty", sigDl)
	require.NoError(t, err)
	who, err := nodeB.Svc.VerifyOfficer(ctx, rejDg, "0x"+common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(rejDg))), rejDl)
	require.NoError(t, err)
	require.Equal(t, addrLower(nodeB.OffAddr), who)

	agID32 := [32]byte(common.HexToHash(draft.AgreementID))
	agPre, err := nodeA.Agr.Agreement(ctx, agID32)
	require.NoError(t, err)
	require.EqualValues(t, 0, agPre.Confirmed)
	require.Equal(t, chain.AgreementActive, agPre.Status)

	// 4. Rerun approved, anchored on-chain, delivered, and confirmed -> Fulfilled (5)
	goodBody := []byte(`{"sku":"SKU-6","qty":77}`)
	goodHash, _ := canon.ReportContentHash("json", goodBody)
	appDg, appDl, err := nodeB.Svc.ApprovalDigest(ctx, draft.AgreementID, "scn06-rep-2", goodHash, sigDl)
	require.NoError(t, err)
	_, err = nodeB.Svc.AnchorReport(ctx, "off-b", draft.AgreementID, "scn06-rep-2", goodHash, appDl,
		"0x"+common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(appDg))))
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	ack, err := nodeB.Svc.DeliverReport(ctx, embassyfed.DeliverRequest{
		AgreementID: draft.AgreementID, UID: "scn06-rep-2", ContentHash: goodHash, Format: "json", Body: goodBody,
	})
	require.NoError(t, err)
	require.True(t, ack.Accepted)
	mineBlocks(t, cfg.RPCURL, 1)
	sweepAndSync(t, nodeA, nodeB)

	agPost, err := nodeA.Agr.Agreement(ctx, agID32)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementFulfilled, agPost.Status)
	require.EqualValues(t, 1, agPost.Confirmed)
}

var _ sync.Locker
