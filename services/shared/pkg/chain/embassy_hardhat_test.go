package chain

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// Integration test against a real Hardhat node (F-CHN-03). Skipped unless
// EMBASSY_HARDHAT_RPC is set; run it with:
//
//	cd contracts && npx hardhat node &
//	npm run deploy:embassy:local   # prints the three addresses
//	EMBASSY_HARDHAT_RPC=http://127.0.0.1:8545 EMBASSY_REGISTRY_ADDRESS=… \
//	EMBASSY_AGREEMENTS_ADDRESS=… go test ./pkg/chain -run Hardhat -v
//
// Node keys are Hardhat's public default accounts #1 and #2 (never funded on a
// real network). Owners and officers are fresh keys: they only sign.
const (
	hardhatKey1 = "59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d"
	hardhatKey2 = "5de4111afa1a4b94908f83103eb1f1706367c2e68ca870fc3fb9a804cdab365a"
)

func signDigest(t *testing.T, key *ecdsa.PrivateKey, d common.Hash) []byte {
	t.Helper()
	sig, err := crypto.Sign(d[:], key)
	require.NoError(t, err)
	sig[64] += 27
	return sig
}

func TestHardhat_RegistryV2AndAgreements(t *testing.T) {
	rpcURL := os.Getenv("EMBASSY_HARDHAT_RPC")
	regAddr, agrAddr := os.Getenv("EMBASSY_REGISTRY_ADDRESS"), os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")
	if rpcURL == "" || regAddr == "" || agrAddr == "" {
		t.Skip("EMBASSY_HARDHAT_RPC / EMBASSY_REGISTRY_ADDRESS / EMBASSY_AGREEMENTS_ADDRESS not set")
	}
	old := embassyPollInterval
	embassyPollInterval = 100 * time.Millisecond
	t.Cleanup(func() { embassyPollInterval = old })
	ctx := t.Context()

	regA, err := NewEmbassyRegistryClient(rpcURL, regAddr, hardhatKey1, 31337)
	require.NoError(t, err)
	regB, err := NewEmbassyRegistryClient(rpcURL, regAddr, hardhatKey2, 31337)
	require.NoError(t, err)
	agrA, err := NewEmbassyAgreementsClient(rpcURL, agrAddr, hardhatKey1, 31337)
	require.NoError(t, err)
	agrB, err := NewEmbassyAgreementsClient(rpcURL, agrAddr, hardhatKey2, 31337)
	require.NoError(t, err)
	A, B := regA.From(), regB.From()

	ownerA, _ := crypto.GenerateKey()
	ownerB, _ := crypto.GenerateKey()
	offA, _ := crypto.GenerateKey()
	offB, _ := crypto.GenerateKey()
	far := new(big.Int).Lsh(big.NewInt(1), 62)

	register := func(reg *EmbassyRegistryClient, owner *ecdsa.PrivateKey, tag string) {
		key := Keccak256Hash([]byte("hardhat-key-" + tag + time.Now().String()))
		ownerAddr := crypto.PubkeyToAddress(owner.PublicKey)
		if active, err := reg.IsActive(ctx, reg.From()); err == nil && active {
			t.Skipf("node %s already registered on this chain — redeploy the contracts for a clean run", tag)
		}
		d, err := reg.RegisterDigest(ctx, ownerAddr, key, far)
		require.NoError(t, err)
		_, err = reg.Register(ctx, key, "https://"+tag+".invalid/blobs", "Hardhat "+tag,
			OwnerAuth{Owner: ownerAddr, Deadline: far, Signature: signDigest(t, owner, d)})
		require.NoError(t, err, "register %s", tag)
		got, err := reg.OwnerOf(ctx, reg.From())
		require.NoError(t, err)
		require.Equal(t, ownerAddr, got)
	}
	register(regA, ownerA, "a")
	register(regB, ownerB, "b")

	setOfficer := func(reg *EmbassyRegistryClient, owner, officer *ecdsa.PrivateKey) {
		offAddr := crypto.PubkeyToAddress(officer.PublicKey)
		d, err := reg.SetOfficerDigest(ctx, offAddr, true, far)
		require.NoError(t, err)
		_, err = reg.SetOfficer(ctx, offAddr, true, OwnerAuth{Deadline: far, Signature: signDigest(t, owner, d)})
		require.NoError(t, err)
		ok, err := reg.IsOfficer(ctx, reg.From(), offAddr)
		require.NoError(t, err)
		require.True(t, ok)
	}
	setOfficer(regA, ownerA, offA)
	setOfficer(regB, ownerB, offB)

	// The key-less reader sees the same roles at the finalized block (gateway ChainRoleReader).
	reader, err := NewEmbassyNodeReader(rpcURL, regAddr)
	require.NoError(t, err)
	gotOwner, err := reader.OwnerOfFinalized(ctx, A)
	require.NoError(t, err)
	require.Equal(t, crypto.PubkeyToAddress(ownerA.PublicKey), gotOwner)
	isOff, err := reader.IsOfficerFinalized(ctx, A, crypto.PubkeyToAddress(offA.PublicKey))
	require.NoError(t, err)
	require.True(t, isOff)
	nonce, err := reader.OwnerNonce(ctx, A)
	require.NoError(t, err)
	require.Equal(t, int64(2), nonce.Int64(), "register + setOfficer consumed two owner nonces")

	// F-FND-02: the same reads through embassyports.IChainRegistry.
	port := RegistryPort{R: reader}
	po, err := port.OwnerOf(ctx, A.Hex())
	require.NoError(t, err)
	require.Equal(t, strings.ToLower(crypto.PubkeyToAddress(ownerA.PublicKey).Hex()), po)
	pOff, err := port.IsOfficer(ctx, A.Hex(), crypto.PubkeyToAddress(offA.PublicKey).Hex())
	require.NoError(t, err)
	require.True(t, pOff)
	rec, err := port.GetNode(ctx, A.Hex())
	require.NoError(t, err)
	require.Equal(t, po, rec.Owner)
	require.Equal(t, "Hardhat a", rec.DisplayName)
	require.False(t, rec.Frozen)
	stranger, _ := crypto.GenerateKey()
	_, err = port.GetNode(ctx, crypto.PubkeyToAddress(stranger.PublicKey).Hex())
	require.ErrorIs(t, err, embassyports.ErrNotFound)
	_, err = port.OwnerOf(ctx, "not-an-address")
	require.Error(t, err)

	// The operator cannot sign for its own owner: typed revert, nothing sent.
	d, err := regA.SetOfficerDigest(ctx, B, true, far)
	require.NoError(t, err)
	opKey, _ := crypto.HexToECDSA(hardhatKey1)
	_, err = regA.SetOfficer(ctx, B, true, OwnerAuth{Deadline: far, Signature: signDigest(t, opKey, d)})
	require.ErrorIs(t, err, ErrInvalidSignature)

	// Agreement lifecycle with officer signatures computed in Go.
	id := Keccak256Hash([]byte("hardhat-agreement-" + time.Now().String()))
	header, err := agrA.ec.HeaderByNumber(ctx, nil)
	require.NoError(t, err)
	p := eip712.Proposal{AgreementID: id, Requester: A, Provider: B, TemplateHash: Keccak256Hash([]byte("tpl")),
		TermsHash: Keccak256Hash([]byte("terms")), ValidUntil: header.Time + 86_400, MaxRuns: 1, Deadline: far}
	pd, err := eip712.ProposeAgreementDigest(agrA.Domain(), p)
	require.NoError(t, err)

	// Wrong officer (B's) → *ErrNotOfficer with the recovered signer.
	_, err = agrA.Propose(ctx, p, OfficerAuth{Deadline: far, Signature: signDigest(t, offB, pd)})
	var notOff *ErrNotOfficer
	require.ErrorAs(t, err, &notOff)
	require.Equal(t, crypto.PubkeyToAddress(offB.PublicKey), notOff.Signer)

	_, err = agrA.Propose(ctx, p, OfficerAuth{Deadline: far, Signature: signDigest(t, offA, pd)})
	require.NoError(t, err)
	ad, err := eip712.AgreementDecisionDigest(agrB.Domain(), id, p.TermsHash, eip712.DecisionAccept, far)
	require.NoError(t, err)
	_, err = agrB.Accept(ctx, id, OfficerAuth{Deadline: far, Signature: signDigest(t, offB, ad)})
	require.NoError(t, err)
	_, err = agrB.Accept(ctx, id, OfficerAuth{Deadline: far, Signature: signDigest(t, offB, ad)})
	require.ErrorIs(t, err, ErrInvalidState)
	active, err := agrA.IsActive(ctx, id)
	require.NoError(t, err)
	require.True(t, active)

	rid, ch := Keccak256Hash([]byte("report-1")), Keccak256Hash([]byte("content-1"))
	rd, err := eip712.ReportApprovalDigest(agrB.Domain(), id, rid, ch, far)
	require.NoError(t, err)
	_, err = agrB.AnchorReport(ctx, id, rid, ch, OfficerAuth{Deadline: far, Signature: signDigest(t, offB, rd)})
	require.NoError(t, err)
	an, err := agrA.Anchor(ctx, id, rid)
	require.NoError(t, err)
	require.Equal(t, AnchorAnchored, an.State)
	require.Equal(t, crypto.PubkeyToAddress(offB.PublicKey), an.Officer)
	_, err = agrA.ConfirmReceipt(ctx, id, rid)
	require.NoError(t, err)
	ag, err := agrA.Agreement(ctx, id)
	require.NoError(t, err)
	require.Equal(t, AgreementFulfilled, ag.Status)
	require.Equal(t, uint32(1), ag.Confirmed)
	_, err = agrA.AnchorAuditHead(ctx, uint64(time.Now().Unix()), Keccak256Hash([]byte("head")))
	require.NoError(t, err)

	// Every event comes back through eth_getLogs and decodes.
	src, err := NewRPCLogSource(rpcURL)
	require.NoError(t, err)
	fin, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)
	logs, err := src.FilterLogs(ctx, 0, fin, []common.Address{agrA.ContractAddress(), regA.ContractAddress()},
		append(AgreementTopics(), RegistryTopics()...))
	require.NoError(t, err)
	seen := map[string]bool{}
	for _, l := range logs {
		var ev interface{}
		if l.Address == agrA.ContractAddress() {
			ev, err = agrA.ParseLog(l)
		} else {
			ev, err = regA.ParseLog(l)
		}
		require.NoError(t, err)
		switch e := ev.(type) {
		case *AgreementDecisionEvent:
			seen[e.Name] = true
		default:
			seen[typeName(ev)] = true
		}
	}
	for _, want := range []string{"*chain.AgreementProposedEvent", "AgreementAccepted", "*chain.ReportAnchoredEvent",
		"*chain.ReceiptConfirmedEvent", "*chain.AgreementFulfilledEvent", "*chain.AuditHeadAnchoredEvent",
		"*chain.OfficerSetEvent", "*chain.NodeOwnerBoundEvent"} {
		require.True(t, seen[want], "missing %s in finalized logs (seen %v)", want, seen)
	}

	// Owner freezes A; B relays the signature (the owner has no gas).
	fd, err := regB.FreezeDigest(ctx, A, far)
	require.NoError(t, err)
	_, err = regB.FreezeNode(ctx, A, OwnerAuth{Deadline: far, Signature: signDigest(t, ownerA, fd)})
	require.NoError(t, err)
	frozen, err := regB.Frozen(ctx, A)
	require.NoError(t, err)
	require.True(t, frozen)
	frozenFin, err := reader.FrozenFinalized(ctx, A)
	require.NoError(t, err)
	require.True(t, frozenFin)
	_, err = agrA.AnchorAuditHead(ctx, uint64(time.Now().Unix())+1, Keccak256Hash([]byte("head-2")))
	var inactive *ErrNodeInactive
	require.ErrorAs(t, err, &inactive)
}

func typeName(v interface{}) string { return fmt.Sprintf("%T", v) }
