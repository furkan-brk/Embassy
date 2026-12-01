package embassy_chain_e2e_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestHardhat_Clients_RegistryV2ClientLifecycleAndViews(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	_, opAddr, opHex := freshKey(t)
	fundAccount(t, cfg.RPCURL, opAddr, 2)
	owner, ownerAddr, _ := freshKey(t)
	_, offAddr, _ := freshKey(t)

	reg, err := chain.NewEmbassyRegistryClient(cfg.RPCURL, cfg.Registry, opHex, e2eChainID)
	require.NoError(t, err)

	enc := uniqueHash("chn03-01-enc")
	dReg, err := reg.RegisterDigest(ctx, ownerAddr, enc, far)
	require.NoError(t, err)
	_, err = reg.Register(ctx, enc, "https://chn03.invalid/blobs", "CHN03", chain.OwnerAuth{
		Owner: ownerAddr, Deadline: far, Signature: signDigest(t, owner, dReg),
	})
	require.NoError(t, err)

	dOff, err := reg.SetOfficerDigest(ctx, offAddr, true, far)
	require.NoError(t, err)
	_, err = reg.SetOfficer(ctx, offAddr, true, chain.OwnerAuth{
		Deadline: far, Signature: signDigest(t, owner, dOff),
	})
	require.NoError(t, err)

	gotOwner, err := reg.OwnerOf(ctx, opAddr)
	require.NoError(t, err)
	require.Equal(t, ownerAddr, gotOwner)

	isOff, err := reg.IsOfficer(ctx, opAddr, offAddr)
	require.NoError(t, err)
	require.True(t, isOff)

	nonce, err := reg.OwnerNonce(ctx, opAddr)
	require.NoError(t, err)
	require.EqualValues(t, 2, nonce.Int64())

	frozen, err := reg.Frozen(ctx, opAddr)
	require.NoError(t, err)
	require.False(t, frozen)

	rec, err := reg.Node(ctx, opAddr)
	require.NoError(t, err)
	require.Equal(t, enc, rec.EncPubKey)
	require.True(t, rec.Active)
	require.EqualValues(t, 1, rec.KeyVersion)
}

func TestHardhat_Clients_KeylessNodeReaderFinalizedQueries(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn03-02")
	mineBlocks(t, cfg.RPCURL, 1)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)

	blk, err := reader.BlockNumber(ctx)
	require.NoError(t, err)
	require.Positive(t, blk)

	gp, err := reader.GasPrice(ctx)
	require.NoError(t, err)
	require.True(t, gp.Sign() > 0)

	bal, err := reader.Balance(ctx, node.OpAddr)
	require.NoError(t, err)
	require.True(t, bal.Sign() > 0)

	rec, err := reader.Node(ctx, node.OpAddr)
	require.NoError(t, err)
	require.True(t, rec.Active)

	ownerFin, err := reader.OwnerOfFinalized(ctx, node.OpAddr)
	require.NoError(t, err)
	require.Equal(t, crypto.PubkeyToAddress(node.Owner.PublicKey), ownerFin)

	offFin, err := reader.IsOfficerFinalized(ctx, node.OpAddr, node.OffAddr)
	require.NoError(t, err)
	require.True(t, offFin)

	frozenFin, err := reader.FrozenFinalized(ctx, node.OpAddr)
	require.NoError(t, err)
	require.False(t, frozenFin)
}

func TestHardhat_Clients_AgreementsClientLifecycleAndFinalizedAuditHead(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "chn03-03-a")
	nodeB := setupRegisteredNode(t, cfg, "chn03-03-b")

	agID := uniqueHash("chn03-03-ag")
	tpl := uniqueHash("chn03-03-tpl")
	terms := uniqueHash("chn03-03-terms")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400

	p := eip712.Proposal{
		AgreementID:  agID,
		Requester:    nodeA.OpAddr,
		Provider:     nodeB.OpAddr,
		TemplateHash: tpl,
		TermsHash:    terms,
		ValidUntil:   validUntil,
		MaxRuns:      1,
		Deadline:     far,
	}
	_, err := nodeA.Agr.Propose(ctx, p, signProposal(t, nodeA.Agr, nodeA.OffKey, p))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, terms, eip712.DecisionAccept))
	require.NoError(t, err)

	repID := uniqueHash("chn03-03-rep")
	ch := uniqueHash("chn03-03-ch")
	_, err = nodeB.Agr.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agID, repID, ch))
	require.NoError(t, err)
	_, err = nodeA.Agr.ConfirmReceipt(ctx, agID, repID)
	require.NoError(t, err)

	head := uniqueHash("chn03-03-head")
	_, err = nodeB.Agr.AnchorAuditHead(ctx, 1, head)
	require.NoError(t, err)

	ag, err := nodeA.Agr.Agreement(ctx, agID)
	require.NoError(t, err)
	require.Equal(t, chain.AgreementFulfilled, ag.Status)

	an, err := nodeA.Agr.Anchor(ctx, agID, repID)
	require.NoError(t, err)
	require.Equal(t, chain.AnchorConfirmed, an.State)

	active, err := nodeA.Agr.IsActive(ctx, agID)
	require.NoError(t, err)
	require.False(t, active)

	idx, err := nodeB.Agr.LastAuditIndex(ctx, nodeB.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, 1, idx)

	finHead, finIdx, err := nodeB.Agr.LastAuditHeadFinalized(ctx, nodeB.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, 1, finIdx)
	require.Equal(t, head, finHead)
}

func TestHardhat_Clients_JobsClientLinksJobsAndComputeJobID(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "chn03-04-a")
	nodeB := setupRegisteredNode(t, cfg, "chn03-04-b")

	scope := chain.ScopeHash([]string{"wms.stock.get"})
	grant := chain.ScopeHash([]string{"wms.audit.read"})

	_, err := nodeA.Jobs.ProposeLink(ctx, nodeB.OpAddr, scope)
	require.NoError(t, err)
	_, err = nodeB.Jobs.AcceptLink(ctx, nodeA.OpAddr, scope)
	require.NoError(t, err)
	_, err = nodeB.Jobs.SetGrant(ctx, nodeA.OpAddr, grant)
	require.NoError(t, err)

	lnk, err := nodeA.Jobs.Link(ctx, nodeA.OpAddr, nodeB.OpAddr)
	require.NoError(t, err)
	require.Equal(t, chain.LinkStateActive, lnk.State)
	require.EqualValues(t, 2, lnk.Version)

	expectedJobID := chain.ComputeJobID(big.NewInt(e2eChainID), common.HexToAddress(cfg.Jobs), nodeA.OpAddr, 0)
	jobID, _, err := nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, 1, uniqueHash("payload"), uniqueHash("blob"), 1024)
	require.NoError(t, err)
	require.Equal(t, expectedJobID, jobID)

	sn, err := nodeA.Jobs.SenderNonce(ctx, nodeA.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, 1, sn)

	_, err = nodeB.Jobs.AcceptJob(ctx, jobID)
	require.NoError(t, err)
	_, err = nodeB.Jobs.CompleteJob(ctx, jobID, uniqueHash("res"), uniqueHash("resblob"), 512, true)
	require.NoError(t, err)

	job, err := nodeA.Jobs.Job(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, chain.JobStateCompleted, job.State)
}

func TestHardhat_Clients_ParseRegistryAndAgreementsLogsAllEventTypes(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "chn03-05-a")
	nodeB := setupRegisteredNode(t, cfg, "chn03-05-b")

	// Emit remaining Registry v2 events: NodeUpdated, NodeKeyRotated, NodeDeregistered, NodeFrozen
	_, err := nodeA.Reg.UpdateEndpoint(ctx, "https://updated.invalid/blobs")
	require.NoError(t, err)
	_, err = nodeA.Reg.RotateKey(ctx, uniqueHash("rot"), true)
	require.NoError(t, err)

	// Emit remaining Agreements events across 3 agreements: Proposed, Accepted, Rejected, Cancelled, CancellationRequested, ReportAnchored, ReceiptConfirmed, Fulfilled, ReportDisputed, AuditHeadAnchored
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	tpl, terms := uniqueHash("tpl"), uniqueHash("terms")

	// Agreement 1: Propose -> Accept -> Anchor -> Confirm (Fulfilled) + Anchor -> Dispute
	ag1 := uniqueHash("ev-ag1")
	p1 := eip712.Proposal{AgreementID: ag1, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: validUntil, MaxRuns: 2, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, p1, signProposal(t, nodeA.Agr, nodeA.OffKey, p1))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, ag1, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, ag1, terms, eip712.DecisionAccept))
	require.NoError(t, err)
	r1, c1 := uniqueHash("ev-r1"), uniqueHash("ev-c1")
	_, err = nodeB.Agr.AnchorReport(ctx, ag1, r1, c1, signReportApproval(t, nodeB.Agr, nodeB.OffKey, ag1, r1, c1))
	require.NoError(t, err)
	_, err = nodeA.Agr.ConfirmReceipt(ctx, ag1, r1)
	require.NoError(t, err)
	r1b, c1b := uniqueHash("ev-r1b"), uniqueHash("ev-c1b")
	_, err = nodeB.Agr.AnchorReport(ctx, ag1, r1b, c1b, signReportApproval(t, nodeB.Agr, nodeB.OffKey, ag1, r1b, c1b))
	require.NoError(t, err)
	_, err = nodeA.Agr.DisputeReport(ctx, ag1, r1b, uniqueHash("tampered"))
	require.NoError(t, err)
	r1c, c1c := uniqueHash("ev-r1c"), uniqueHash("ev-c1c")
	_, err = nodeB.Agr.AnchorReport(ctx, ag1, r1c, c1c, signReportApproval(t, nodeB.Agr, nodeB.OffKey, ag1, r1c, c1c))
	require.NoError(t, err)
	_, err = nodeA.Agr.ConfirmReceipt(ctx, ag1, r1c) // triggers Fulfilled
	require.NoError(t, err)

	// Agreement 2: Propose -> Reject
	ag2 := uniqueHash("ev-ag2")
	p2 := eip712.Proposal{AgreementID: ag2, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: validUntil, MaxRuns: 1, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, p2, signProposal(t, nodeA.Agr, nodeA.OffKey, p2))
	require.NoError(t, err)
	_, err = nodeB.Agr.Reject(ctx, ag2, uniqueHash("reason"), signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, ag2, terms, eip712.DecisionReject))
	require.NoError(t, err)

	// Agreement 3: Propose -> Cancel + RequestCancellation on ag4
	ag3 := uniqueHash("ev-ag3")
	p3 := eip712.Proposal{AgreementID: ag3, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: validUntil, MaxRuns: 1, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, p3, signProposal(t, nodeA.Agr, nodeA.OffKey, p3))
	require.NoError(t, err)
	_, err = nodeA.Agr.Cancel(ctx, ag3, signAgreementDecision(t, nodeA.Agr, nodeA.OffKey, ag3, terms, eip712.DecisionCancel))
	require.NoError(t, err)

	ag4 := uniqueHash("ev-ag4")
	p4 := eip712.Proposal{AgreementID: ag4, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr, TemplateHash: tpl, TermsHash: terms, ValidUntil: validUntil, MaxRuns: 1, Deadline: far}
	_, err = nodeA.Agr.Propose(ctx, p4, signProposal(t, nodeA.Agr, nodeA.OffKey, p4))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, ag4, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, ag4, terms, eip712.DecisionAccept))
	require.NoError(t, err)
	_, err = nodeA.Agr.RequestCancellation(ctx, ag4, signAgreementDecision(t, nodeA.Agr, nodeA.OffKey, ag4, terms, eip712.DecisionRequestCancellation))
	require.NoError(t, err)

	_, err = nodeA.Agr.AnchorAuditHead(ctx, 1, uniqueHash("ev-head"))
	require.NoError(t, err)

	// Deregister nodeA, then freeze nodeB
	_, err = nodeA.Reg.Deregister(ctx)
	require.NoError(t, err)
	dFrz, err := nodeA.Reg.FreezeDigest(ctx, nodeB.OpAddr, far)
	require.NoError(t, err)
	_, err = nodeA.Reg.FreezeNode(ctx, nodeB.OpAddr, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, nodeB.Owner, dFrz)})
	require.NoError(t, err)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	fin, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)
	logs, err := src.FilterLogs(ctx, 0, fin, []common.Address{common.HexToAddress(cfg.Registry), common.HexToAddress(cfg.Agreements)},
		append(chain.RegistryTopics(), chain.AgreementTopics()...))
	require.NoError(t, err)

	regSeen := map[string]bool{}
	agrSeen := map[string]bool{}
	for _, l := range logs {
		switch l.Address {
		case common.HexToAddress(cfg.Registry):
			ev, err := chain.ParseRegistryLog(l)
			require.NoError(t, err)
			regSeen[fmt.Sprintf("%T", ev)] = true
		case common.HexToAddress(cfg.Agreements):
			ev, err := chain.ParseAgreementsLog(l)
			require.NoError(t, err)
			if dec, ok := ev.(*chain.AgreementDecisionEvent); ok {
				agrSeen[dec.Name] = true
			} else {
				agrSeen[fmt.Sprintf("%T", ev)] = true
			}
		}
	}
	for _, want := range []string{
		"*chain.NodeRegisteredEvent", "*chain.NodeKeyRotatedEvent", "*chain.NodeUpdatedEvent",
		"*chain.NodeDeregisteredEvent", "*chain.NodeOwnerBoundEvent", "*chain.OfficerSetEvent", "*chain.NodeFrozenEvent",
	} {
		require.True(t, regSeen[want], "missing registry event %s (got %v)", want, regSeen)
	}
	for _, want := range []string{
		"*chain.AgreementProposedEvent", "AgreementAccepted", "AgreementRejected", "AgreementCancelled",
		"CancellationRequested", "*chain.AgreementFulfilledEvent", "*chain.ReportAnchoredEvent",
		"*chain.ReceiptConfirmedEvent", "*chain.ReportDisputedEvent", "*chain.AuditHeadAnchoredEvent",
	} {
		require.True(t, agrSeen[want], "missing agreement event %s (got %v)", want, agrSeen)
	}
}

func TestHardhat_Clients_AgreementsClientWithExternalSignHashFunc(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	opKey, opAddr, _ := freshKey(t)
	fundAccount(t, cfg.RPCURL, opAddr, 2)
	owner, ownerAddr, _ := freshKey(t)

	var signedCount atomic.Int32
	signFn := func(digest [32]byte) ([]byte, error) {
		signedCount.Add(1)
		return crypto.Sign(digest[:], opKey)
	}
	regVault, err := chain.NewEmbassyRegistryClientWithSigner(cfg.RPCURL, cfg.Registry, opAddr, signFn, e2eChainID)
	require.NoError(t, err)
	enc := uniqueHash("vault-cb-enc")
	dReg, err := regVault.RegisterDigest(ctx, ownerAddr, enc, far)
	require.NoError(t, err)
	_, err = regVault.Register(ctx, enc, "https://vcb.invalid/blobs", "VCB", chain.OwnerAuth{
		Owner: ownerAddr, Deadline: far, Signature: signDigest(t, owner, dReg),
	})
	require.NoError(t, err)

	agrVault, err := chain.NewEmbassyAgreementsClientWithSigner(cfg.RPCURL, cfg.Agreements, opAddr, signFn, e2eChainID)
	require.NoError(t, err)

	txh, err := agrVault.AnchorAuditHead(ctx, 1, uniqueHash("vault-head"))
	require.NoError(t, err)
	require.NotEmpty(t, txh)
	require.EqualValues(t, 2, signedCount.Load(), "Register + AnchorAuditHead must both invoke external SignHashFunc")

	raw := rawRPC(t, cfg.RPCURL, "eth_getTransactionByHash", []string{txh})
	var txObj struct {
		From common.Address `json:"from"`
	}
	require.NoError(t, json.Unmarshal(raw, &txObj))
	require.Equal(t, opAddr, txObj.From)
}

func TestHardhat_Clients_DecodeRevertHardhatAndGethFormatsAllSentinelsAndTypedErrors(t *testing.T) {
	// Test direct DecodeRevert for every sentinel & typed error
	sentinelNames := []string{
		"NodeAlreadyActive", "NodeNotActive", "ZeroEncKey", "InvalidEndpoint", "InvalidDisplayName",
		"ZeroOwner", "OwnerIsOperator", "OwnerMismatch", "SignatureExpired", "InvalidSignature",
		"NodeIsFrozen", "InvalidOfficer", "UnknownNode",
		"ZeroAgreementId", "AgreementExists", "SelfAgreement", "ZeroHash", "InvalidValidity",
		"ZeroMaxRuns", "WrongParty", "InvalidState", "AgreementNotActive", "ReportExists",
		"ReportNotAnchored", "HashMatches", "CancellationPending", "InvalidAuditIndex",
		"ZeroAddress", "SelfLink", "ZeroScopeHash", "NotProposed", "NotCountered", "NotAuthorized",
		"NoPendingProposal", "NothingToRevoke", "LinkNotActive", "SelfJob", "ZeroPayloadHash",
		"ZeroPayloadSize", "ZeroResultHash", "NotJobSender", "NotJobRecipient", "JobNotOpen",
		"JobNotAccepted", "EnforcedPause", "ExpectedPause", "RenounceDisabled",
	}
	for _, name := range sentinelNames {
		sel := crypto.Keccak256([]byte(name + "()"))[:4]
		err := chain.DecodeRevert(sel)
		require.ErrorIs(t, err, chain.ErrContractRevert, name)
	}

	// Typed errors with args
	signerAddr := common.HexToAddress("0x00000000000000000000000000000000000000cc")
	notOffData := append(crypto.Keccak256([]byte("NotOfficer(address)"))[:4], common.LeftPadBytes(signerAddr.Bytes(), 32)...)
	var notOff *chain.ErrNotOfficer
	require.ErrorAs(t, chain.DecodeRevert(notOffData), &notOff)
	require.Equal(t, signerAddr, notOff.Signer)

	expHash := uniqueHash("exp")
	actHash := uniqueHash("act")
	smData := append(crypto.Keccak256([]byte("ScopeMismatch(bytes32,bytes32)"))[:4], append(expHash[:], actHash[:]...)...)
	var sm *chain.ErrScopeMismatch
	require.ErrorAs(t, chain.DecodeRevert(smData), &sm)
	require.Equal(t, expHash, sm.Expected)
	require.Equal(t, actHash, sm.Actual)

	skvData := append(crypto.Keccak256([]byte("StaleKeyVersion(uint32,uint32)"))[:4],
		append(common.LeftPadBytes([]byte{1}, 32), common.LeftPadBytes([]byte{2}, 32)...)...)
	var skv *chain.ErrStaleKeyVersion
	require.ErrorAs(t, chain.DecodeRevert(skvData), &skv)
	require.EqualValues(t, 1, skv.Provided)
	require.EqualValues(t, 2, skv.Current)

	niData := append(crypto.Keccak256([]byte("NodeInactive(address)"))[:4], common.LeftPadBytes(signerAddr.Bytes(), 32)...)
	var ni *chain.ErrNodeInactive
	require.ErrorAs(t, chain.DecodeRevert(niData), &ni)
	require.Equal(t, signerAddr, ni.Node)

	// Verify both Hardhat object {"message":..., "data":"0x..."} and Geth hex string error.data via RPC client
	cfg := loadEnvConfig(t)
	node := setupRegisteredNode(t, cfg, "chn03-b01")
	for _, format := range []string{"hardhat", "geth"} {
		proxy := newRPCFaultProxy(t, cfg.RPCURL)
		proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
			if method == "eth_call" {
				w.Header().Set("Content-Type", "application/json")
				if format == "hardhat" {
					_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":3,"message":"reverted","data":{"message":"reverted","data":%q}}}`, id, hexutil.Encode(notOffData))
				} else {
					_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":3,"message":"reverted","data":%q}}`, id, hexutil.Encode(notOffData))
				}
				return true
			}
			return false
		}
		agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
		require.NoError(t, err)
		_, err = agrP.AnchorAuditHead(context.Background(), 1, uniqueHash("h"))
		var dec *chain.ErrNotOfficer
		require.ErrorAs(t, err, &dec, format)
		require.Equal(t, signerAddr, dec.Signer)
	}
}

func TestHardhat_Clients_PreFlightClientRejectionsZeroGas(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	_, opAddr, opHex := freshKey(t)
	_, ownerAddr, _ := freshKey(t)

	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	reg, err := chain.NewEmbassyRegistryClient(proxy.URL(), cfg.Registry, opHex, e2eChainID)
	require.NoError(t, err)

	enc := uniqueHash("preflight")
	sig65 := make([]byte, 65)
	sig64 := make([]byte, 64)

	_, err = reg.Register(ctx, enc, "https://"+strings.Repeat("a", 250), "Name", chain.OwnerAuth{Owner: ownerAddr, Deadline: far, Signature: sig65})
	require.ErrorIs(t, err, chain.ErrInvalidEndpoint)

	_, err = reg.Register(ctx, enc, "https://ok.invalid/blobs", strings.Repeat("n", 65), chain.OwnerAuth{Owner: ownerAddr, Deadline: far, Signature: sig65})
	require.ErrorIs(t, err, chain.ErrInvalidDisplayName)

	_, err = reg.SetOfficer(ctx, common.Address{}, true, chain.OwnerAuth{Deadline: far, Signature: sig65})
	require.ErrorIs(t, err, chain.ErrInvalidOfficer)

	_, err = reg.SetOfficer(ctx, opAddr, true, chain.OwnerAuth{Deadline: far, Signature: sig65})
	require.ErrorIs(t, err, chain.ErrInvalidOfficer)

	off := common.HexToAddress("0x00000000000000000000000000000000000000ee")
	_, err = reg.SetOfficer(ctx, off, true, chain.OwnerAuth{Deadline: far, Signature: sig64})
	require.ErrorIs(t, err, chain.ErrInvalidSignature)

	_, err = reg.SetOfficer(ctx, off, true, chain.OwnerAuth{Deadline: nil, Signature: sig65})
	require.ErrorIs(t, err, chain.ErrSignatureExpired)

	require.Empty(t, proxy.Calls(), "pre-flight checks must not make any RPC round-trip")
}

func TestHardhat_Clients_NodeReaderEmptyRegistryVsEmptyURL(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()

	_, err := chain.NewEmbassyNodeReader("", cfg.Registry)
	require.Error(t, err)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, "")
	require.NoError(t, err)

	_, err = reader.Node(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"))
	require.ErrorIs(t, err, chain.ErrRegistryNotConfigured)
	_, err = reader.OwnerOfFinalized(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"))
	require.ErrorIs(t, err, chain.ErrRegistryNotConfigured)
	_, err = reader.IsOfficerFinalized(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"), common.HexToAddress("0x2222222222222222222222222222222222222222"))
	require.ErrorIs(t, err, chain.ErrRegistryNotConfigured)
	_, err = reader.FrozenFinalized(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"))
	require.ErrorIs(t, err, chain.ErrRegistryNotConfigured)

	// Balance, BlockNumber, GasPrice still succeed without registry configured
	_, err = reader.BlockNumber(ctx)
	require.NoError(t, err)
	_, err = reader.GasPrice(ctx)
	require.NoError(t, err)
	_, err = reader.Balance(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"))
	require.NoError(t, err)
}

func TestHardhat_Clients_UnknownRevertSelectorAndEmptyRevert(t *testing.T) {
	errDeadbeef := chain.DecodeRevert([]byte{0xde, 0xad, 0xbe, 0xef, 0x01})
	var unk *chain.ErrUnknownRevert
	require.ErrorAs(t, errDeadbeef, &unk)
	require.ErrorIs(t, errDeadbeef, chain.ErrContractRevert)
	require.Equal(t, [4]byte{0xde, 0xad, 0xbe, 0xef}, unk.Selector)

	errEmpty := chain.DecodeRevert(nil)
	var unkEmpty *chain.ErrUnknownRevert
	require.ErrorAs(t, errEmpty, &unkEmpty)
	require.ErrorIs(t, errEmpty, chain.ErrContractRevert)
	require.Empty(t, unkEmpty.Data)
}

func TestHardhat_Clients_ParseLogUnknownTopicAndTruncatedData(t *testing.T) {
	unknownTopicLog := types.Log{Topics: []common.Hash{chain.Keccak256Hash([]byte("UnknownEvent()"))}}
	_, err := chain.ParseRegistryLog(unknownTopicLog)
	require.ErrorIs(t, err, chain.ErrUnexpectedLog)
	_, err = chain.ParseAgreementsLog(unknownTopicLog)
	require.ErrorIs(t, err, chain.ErrUnexpectedLog)

	truncReg := types.Log{
		Topics: []common.Hash{chain.TopicOfficerSet, common.BytesToHash([]byte{1}), common.BytesToHash([]byte{2})},
		Data:   []byte{0x01}, // truncated
	}
	_, err = chain.ParseRegistryLog(truncReg)
	require.Error(t, err)

	truncAgr := types.Log{
		Topics: []common.Hash{chain.TopicReportAnchored, uniqueHash("a"), uniqueHash("b"), common.BytesToHash([]byte{1})},
		Data:   []byte{0x01}, // truncated
	}
	_, err = chain.ParseAgreementsLog(truncAgr)
	require.Error(t, err)
}

func TestHardhat_Clients_MinedRevertErrTxRevertedAndErrOutOfGas(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn03-b06")

	// Mode A: eth_call simulation succeeds via proxy, but mined receipt has status 0 (OOG: gasUsed == gasLimit)
	var modeOOG atomic.Bool
	modeOOG.Store(true)
	var capturedGas hexutil.Uint64
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, params []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		switch method {
		case "eth_call":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":"0x"}`, id)
			return true
		case "eth_estimateGas":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":"0x5208"}`, id) // 21000 -> +20% = 25200
			return true
		case "eth_sendRawTransaction":
			var raw string
			_ = json.Unmarshal(params[0], &raw)
			if b, err := hexutil.Decode(raw); err == nil {
				var tx types.Transaction
				if tx.UnmarshalBinary(b) == nil {
					capturedGas = hexutil.Uint64(tx.Gas())
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":"0x00000000000000000000000000000000000000000000000000000000000000aa"}`, id)
			return true
		case "eth_getTransactionReceipt":
			gasUsed := "0x5208"
			if modeOOG.Load() && capturedGas > 0 {
				gasUsed = capturedGas.String()
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"status":"0x0","transactionHash":"0x00000000000000000000000000000000000000000000000000000000000000aa","blockNumber":"0x1","blockHash":"0x00000000000000000000000000000000000000000000000000000000000000bb","transactionIndex":"0x0","cumulativeGasUsed":%q,"gasUsed":%q,"logs":[],"logsBloom":"0x%s","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}}`,
				id, gasUsed, gasUsed, strings.Repeat("00", 256))
			return true
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)
	_, err = agrP.AnchorAuditHead(ctx, 1, uniqueHash("oog"))
	require.ErrorIs(t, err, chain.ErrTxReverted)
	require.ErrorIs(t, err, chain.ErrOutOfGas)

	// Mode B: non-OOG mined revert (gasUsed < gasLimit) -> ErrTxReverted without ErrOutOfGas
	modeOOG.Store(false)
	_, err = agrP.AnchorAuditHead(ctx, 2, uniqueHash("mined-revert"))
	require.ErrorIs(t, err, chain.ErrTxReverted)
	require.False(t, errors.Is(err, chain.ErrOutOfGas))
}

func TestHardhat_Clients_SingleSignerTxSignerWithAgreementsClient(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "pair04-a")
	nodeB := setupRegisteredNode(t, cfg, "pair04-b")

	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	agrA, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, nodeA.OpHex, e2eChainID)
	require.NoError(t, err)

	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	agID := uniqueHash("pair04-ag")
	p := eip712.Proposal{
		AgreementID:  agID,
		Requester:    nodeA.OpAddr,
		Provider:     nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"),
		TermsHash:    uniqueHash("terms"),
		ValidUntil:   validUntil,
		MaxRuns:      1,
		Deadline:     far,
	}
	txh, err := agrA.Propose(ctx, p, signProposal(t, agrA, nodeA.OffKey, p))
	require.NoError(t, err)
	require.NotEmpty(t, txh)
	require.Len(t, proxy.SentTxs(), 1)

	// Expired officer deadline -> simulation rejects with ErrSignatureExpired, 0 txs sent
	pExp := p
	pExp.AgreementID = uniqueHash("pair04-exp")
	pExp.Deadline = big.NewInt(1)
	_, err = agrA.Propose(ctx, pExp, signProposal(t, agrA, nodeA.OffKey, pExp))
	require.ErrorIs(t, err, chain.ErrSignatureExpired)
	require.Len(t, proxy.SentTxs(), 1, "expired signature must fail in eth_call without sending tx")

	// Malformed sig -> ErrInvalidSignature, 0 txs sent
	pBad := p
	pBad.AgreementID = uniqueHash("pair04-bad")
	_, err = agrA.Propose(ctx, pBad, chain.OfficerAuth{Deadline: far, Signature: make([]byte, 64)})
	require.ErrorIs(t, err, chain.ErrInvalidSignature)
	require.Len(t, proxy.SentTxs(), 1)
}

func TestHardhat_Clients_RotateKeyCausesStaleKeyVersionAndRetrySucceeds(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "pair10-a")
	nodeB := setupRegisteredNode(t, cfg, "pair10-b")

	scope := chain.ScopeHash([]string{"wms.stock"})
	_, err := nodeA.Jobs.ProposeLink(ctx, nodeB.OpAddr, scope)
	require.NoError(t, err)
	_, err = nodeB.Jobs.AcceptLink(ctx, nodeA.OpAddr, scope)
	require.NoError(t, err)

	_, err = nodeB.Reg.RotateKey(ctx, uniqueHash("rot-10"), true)
	require.NoError(t, err)

	_, _, err = nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, 1, uniqueHash("p10"), uniqueHash("b10"), 128)
	var skv *chain.ErrStaleKeyVersion
	require.ErrorAs(t, err, &skv)
	require.EqualValues(t, 1, skv.Provided)
	require.EqualValues(t, 2, skv.Current)

	rec, err := nodeA.Reg.Node(ctx, nodeB.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, 2, rec.KeyVersion)

	jobID, _, err := nodeA.Jobs.CreateJob(ctx, nodeB.OpAddr, rec.KeyVersion, uniqueHash("p10"), uniqueHash("b10"), 128)
	require.NoError(t, err)
	require.NotNil(t, jobID)
}
