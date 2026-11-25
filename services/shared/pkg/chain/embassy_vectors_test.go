package chain

import (
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// The Hardhat suite writes these vectors (UPDATE_VECTORS=1); reading the file
// in place means any drift between Solidity/JS and Go fails here.
var embassyVectorsPath = filepath.Join("..", "..", "..", "..", "contracts", "test", "vectors", "embassy-vectors.json")

type embassyVectors struct {
	JobID []struct {
		ChainID  string `json:"chainId"`
		Contract string `json:"contract"`
		From     string `json:"from"`
		Nonce    uint64 `json:"nonce"`
		JobIDHex string `json:"jobIdHex"`
		JobIDDec string `json:"jobIdDec"`
	} `json:"jobId"`
	ScopeHash []struct {
		Tools     []string `json:"tools"`
		Canonical string   `json:"canonical"`
		Hash      string   `json:"hash"`
	} `json:"scopeHash"`
}

func loadEmbassyVectors(t *testing.T) embassyVectors {
	t.Helper()
	raw, err := os.ReadFile(embassyVectorsPath)
	require.NoError(t, err, "contracts/test/vectors/embassy-vectors.json must exist")
	var v embassyVectors
	require.NoError(t, json.Unmarshal(raw, &v))
	require.NotEmpty(t, v.JobID)
	require.NotEmpty(t, v.ScopeHash)
	return v
}

func TestComputeJobID_HardhatVectors(t *testing.T) {
	for _, tc := range loadEmbassyVectors(t).JobID {
		chainID, ok := new(big.Int).SetString(tc.ChainID, 10)
		require.True(t, ok)
		got := ComputeJobID(chainID, common.HexToAddress(tc.Contract), common.HexToAddress(tc.From), tc.Nonce)
		want, ok := new(big.Int).SetString(tc.JobIDDec, 10)
		require.True(t, ok)
		require.Zero(t, want.Cmp(got), "nonce %d", tc.Nonce)
		require.Equal(t, tc.JobIDHex, hexutil.Encode(common.LeftPadBytes(got.Bytes(), 32)))
	}
}

func TestScopeHash_HardhatVectors(t *testing.T) {
	v := loadEmbassyVectors(t)
	var sawDup, sawEmpty bool
	for _, tc := range v.ScopeHash {
		require.Equal(t, tc.Canonical, string(ScopeCanonicalJSON(tc.Tools)), "tools %q", tc.Tools)
		require.Equal(t, tc.Hash, HashToHex(ScopeHash(tc.Tools)), "tools %q", tc.Tools)
		if len(tc.Tools) == 0 {
			sawEmpty = true
		}
		seen := map[string]bool{}
		for _, tool := range tc.Tools {
			if seen[tool] {
				sawDup = true
			}
			seen[tool] = true
		}
	}
	require.True(t, sawDup, "vectors must cover an unsorted list with duplicates")
	require.True(t, sawEmpty, "vectors must cover the empty list")
	// nil and empty slice are the same scope.
	require.Equal(t, ScopeHash([]string{}), ScopeHash(nil))
}

func TestScopeCanonicalJSON_EscapingAndUTF16Order(t *testing.T) {
	// JSON.stringify escaping: quote, backslash, short escapes, other C0 as
	// lowercase \u00xx; '<', '&', U+2028 and non-ASCII stay literal.
	got := string(ScopeCanonicalJSON([]string{"a\"b\\c", "t\x01\b\f\n\r\t", "<&> ç"}))
	require.Equal(t, `{"tools":["<&>`+" "+`ç","a\"b\\c","t\u0001\b\f\n\r\t"],"v":1}`, got)

	// JS sorts by UTF-16 code units: U+1F600 (surrogate 0xD83D) sorts before
	// U+FFFD, the reverse of UTF-8 byte order.
	got = string(ScopeCanonicalJSON([]string{"�", "\U0001F600"}))
	require.Equal(t, `{"tools":["`+"\U0001F600"+`","`+"�"+`"],"v":1}`, got)
}

func TestEmbassyErrorSelectors_MatchCompiledContracts(t *testing.T) {
	// Selectors as printed from contracts/artifacts (ethers Interface).
	sentinels := map[string]error{
		"0x9288a2ec": ErrNodeAlreadyActive, "0x8741cbb8": ErrNodeNotActive, "0x563f3e08": ErrZeroEncKey,
		"0xf1cbb567": ErrInvalidEndpoint, "0x86e65234": ErrInvalidDisplayName, "0xd92e233d": ErrZeroAddress,
		"0xe4806f82": ErrSelfLink, "0xbc5b3b6c": ErrZeroScopeHash, "0xf2a87d5e": ErrNotProposed,
		"0x72328246": ErrNotCountered, "0xea8e4eb5": ErrNotAuthorized, "0xb1713b6a": ErrNoPendingProposal,
		"0x8031133c": ErrNothingToRevoke, "0x185214e4": ErrLinkNotActive, "0xf772ee7f": ErrSelfJob,
		"0xa23a525a": ErrZeroPayloadHash, "0xd4d0a1bc": ErrZeroPayloadSize, "0xebb0e53e": ErrZeroResultHash,
		"0xd8d682fc": ErrNotJobSender, "0xcfd531e3": ErrNotJobRecipient, "0xd76ebd0f": ErrJobNotOpen,
		"0xa45457c7": ErrJobNotAccepted, "0xd93c0665": ErrPaused, "0x8dfc202b": ErrNotPaused,
		"0x89051165": ErrRenounceDisabled,
		// Registry v2
		"0x9905827b": ErrZeroOwner, "0x4c91180b": ErrOwnerIsOperator, "0xa8c81623": ErrOwnerMismatch,
		"0x0819bdcd": ErrSignatureExpired, "0x8baa579f": ErrInvalidSignature, "0x85143c8e": ErrNodeIsFrozen,
		"0xa8d8567a": ErrInvalidOfficer, "0x8b7114df": ErrUnknownNode,
		// Agreements
		"0xb7bbdbe7": ErrZeroAgreementID, "0x00730588": ErrAgreementExists, "0x95a68634": ErrSelfAgreement,
		"0xf1ae58d5": ErrZeroHash, "0x12a8139c": ErrInvalidValidity, "0xa18b485a": ErrZeroMaxRuns,
		"0xae9c9e96": ErrWrongParty, "0xbaf3f0f7": ErrInvalidState, "0x36401891": ErrAgreementNotActive,
		"0x2dea5cd2": ErrReportExists, "0x2a27185f": ErrReportNotAnchored, "0xd47df598": ErrHashMatches,
		"0xd8e1332f": ErrCancellationPending, "0xf7f98f7c": ErrInvalidAuditIndex,
	}
	require.Len(t, sentinelBySelector, len(sentinels))
	for sel, want := range sentinels {
		err := DecodeRevert(hexutil.MustDecode(sel))
		require.Same(t, want, err, sel)
		require.ErrorIs(t, err, ErrContractRevert)
	}
	require.Equal(t, "0xb11cb7ea", hexutil.Encode(selScopeMismatch[:]))
	require.Equal(t, "0x26a17c38", hexutil.Encode(selStaleKeyVersion[:]))
	require.Equal(t, "0x9706b139", hexutil.Encode(selNodeInactive[:]))
	require.Equal(t, "0x118cdaa7", hexutil.Encode(selOwnableUnauthorizedAcc[:]))
	require.Equal(t, "0x8a8b41ec", hexutil.Encode(selNotAContract[:]))
	require.Equal(t, "0x25a781c0", hexutil.Encode(selNotOfficer[:]))
	signer := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	var notOff *ErrNotOfficer
	require.ErrorAs(t, DecodeRevert(append(hexutil.MustDecode("0x25a781c0"), common.LeftPadBytes(signer.Bytes(), 32)...)), &notOff)
	require.Equal(t, signer, notOff.Signer)
	require.ErrorIs(t, notOff, ErrContractRevert)
}

func TestDecodeRevert_TypedArgs(t *testing.T) {
	exp, act := Keccak256Hash([]byte("seen")), Keccak256Hash([]byte("pending"))
	data := append(hexutil.MustDecode("0xb11cb7ea"), append(exp[:], act[:]...)...)
	err := DecodeRevert(data)
	var sm *ErrScopeMismatch
	require.True(t, errors.As(err, &sm))
	require.Equal(t, exp, sm.Expected)
	require.Equal(t, act, sm.Actual)
	require.ErrorIs(t, err, ErrContractRevert)

	data = append(hexutil.MustDecode("0x26a17c38"), append(word(3), word(5)...)...)
	err = DecodeRevert(data)
	var sk *ErrStaleKeyVersion
	require.True(t, errors.As(err, &sk))
	require.Equal(t, ErrStaleKeyVersion{Provided: 3, Current: 5}, *sk)

	node := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	err = DecodeRevert(append(hexutil.MustDecode("0x9706b139"), common.LeftPadBytes(node.Bytes(), 32)...))
	var ni *ErrNodeInactive
	require.True(t, errors.As(err, &ni))
	require.Equal(t, node, ni.Node)

	err = DecodeRevert(append(hexutil.MustDecode("0x8a8b41ec"), common.LeftPadBytes(node.Bytes(), 32)...))
	var nc *ErrNotAContract
	require.True(t, errors.As(err, &nc))
	require.Equal(t, node, nc.Account)

	err = DecodeRevert(append(hexutil.MustDecode("0x118cdaa7"), common.LeftPadBytes(node.Bytes(), 32)...))
	var ou *ErrOwnableUnauthorized
	require.True(t, errors.As(err, &ou))
	require.Equal(t, node, ou.Account)

	// Unknown selector and empty revert data.
	err = DecodeRevert(hexutil.MustDecode("0xdeadbeef"))
	var ur *ErrUnknownRevert
	require.True(t, errors.As(err, &ur))
	require.Equal(t, "0xdeadbeef", hexutil.Encode(ur.Selector[:]))
	require.Contains(t, err.Error(), "0xdeadbeef")
	require.ErrorIs(t, err, ErrContractRevert)
	require.ErrorIs(t, DecodeRevert(nil), ErrContractRevert)

	// Truncated typed error falls back to unknown rather than panicking.
	require.True(t, errors.As(DecodeRevert(hexutil.MustDecode("0xb11cb7ea")), &ur))
}

func word(v uint64) []byte { return common.LeftPadBytes(new(big.Int).SetUint64(v).Bytes(), 32) }

func TestEmbassyTopics_MatchSignaturesAndABI(t *testing.T) {
	cases := []struct {
		topic common.Hash
		sig   string
		jobs  bool
	}{
		{TopicNodeRegistered, "NodeRegistered(address,bytes32,uint32,string,string)", false},
		{TopicNodeKeyRotated, "NodeKeyRotated(address,bytes32,uint32,bool)", false},
		{TopicNodeUpdated, "NodeUpdated(address,string,string)", false},
		{TopicNodeDeregistered, "NodeDeregistered(address)", false},
		{TopicNodeOwnerBound, "NodeOwnerBound(address,address)", false},
		{TopicOfficerSet, "OfficerSet(address,address,bool,uint256)", false},
		{TopicNodeFrozen, "NodeFrozen(address,address)", false},
		{TopicLinkProposed, "LinkProposed(address,address,bytes32)", true},
		{TopicLinkCountered, "LinkCountered(address,address,bytes32)", true},
		{TopicLinkActivated, "LinkActivated(address,address,bytes32,uint32)", true},
		{TopicLinkRejected, "LinkRejected(address,address,address)", true},
		{TopicLinkGrantSet, "LinkGrantSet(address,address,bytes32,uint32)", true},
		{TopicLinkRevoked, "LinkRevoked(address,address,address,uint32)", true},
		{TopicJobCreated, "JobCreated(uint256,address,address,uint32,uint32,bytes32,bytes32,uint32)", true},
		{TopicJobAccepted, "JobAccepted(uint256,address,address)", true},
		{TopicJobRejected, "JobRejected(uint256,address,address,uint8)", true},
		{TopicJobCancelled, "JobCancelled(uint256,address,address)", true},
		{TopicJobCompleted, "JobCompleted(uint256,address,address,bytes32,bytes32,uint32,bool)", true},
	}
	require.Len(t, embassyRegistryABI.Events, 7)
	require.Len(t, embassyJobsABI.Events, 11)
	for _, tc := range cases {
		require.Equal(t, crypto.Keccak256Hash([]byte(tc.sig)), tc.topic, tc.sig)
		parsed := embassyRegistryABI
		if tc.jobs {
			parsed = embassyJobsABI
		}
		name := tc.sig[:strings.IndexByte(tc.sig, '(')]
		require.Equal(t, parsed.Events[name].ID, tc.topic, tc.sig)
	}
}

// eventLog builds a log for event name with the given indexed topics and
// non-indexed values packed by the embedded ABI.
func eventLog(t *testing.T, jobs bool, name string, topics []common.Hash, data ...interface{}) types.Log {
	t.Helper()
	parsed := embassyRegistryABI
	if jobs {
		parsed = embassyJobsABI
	}
	ev := parsed.Events[name]
	packed, err := ev.Inputs.NonIndexed().Pack(data...)
	require.NoError(t, err)
	return types.Log{
		Address: common.HexToAddress("0x00000000000000000000000000000000000000c0"),
		Topics:  append([]common.Hash{ev.ID}, topics...),
		Data:    packed,
		TxHash:  common.HexToHash("0x01"),
	}
}

func addrTopic(a common.Address) common.Hash { return common.BytesToHash(a.Bytes()) }

func TestParseEmbassyEvents(t *testing.T) {
	A := common.HexToAddress("0x1111111111111111111111111111111111111111")
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	h1, h2, h3 := Keccak256Hash([]byte("1")), Keccak256Hash([]byte("2")), Keccak256Hash([]byte("3"))
	jobHash := Keccak256Hash([]byte("job"))
	id := new(big.Int).SetBytes(jobHash[:])
	idT := common.BigToHash(id)

	t.Run("registry", func(t *testing.T) {
		l := eventLog(t, false, "NodeRegistered", []common.Hash{addrTopic(A)}, h1, uint32(2), "https://a", "Acme")
		nr, err := ParseNodeRegistered(l)
		require.NoError(t, err)
		require.Equal(t, NodeRegisteredEvent{Node: A, EncPubKey: h1, KeyVersion: 2, BlobEndpoint: "https://a", DisplayName: "Acme", Raw: l}, *nr)

		l = eventLog(t, false, "NodeKeyRotated", []common.Hash{addrTopic(A)}, h2, uint32(3), true)
		kr, err := ParseNodeKeyRotated(l)
		require.NoError(t, err)
		require.Equal(t, NodeKeyRotatedEvent{Node: A, EncPubKey: h2, KeyVersion: 3, Compromised: true, Raw: l}, *kr)

		l = eventLog(t, false, "NodeUpdated", []common.Hash{addrTopic(A)}, "https://b", "Beta")
		nu, err := ParseNodeUpdated(l)
		require.NoError(t, err)
		require.Equal(t, NodeUpdatedEvent{Node: A, BlobEndpoint: "https://b", DisplayName: "Beta", Raw: l}, *nu)

		l = eventLog(t, false, "NodeDeregistered", []common.Hash{addrTopic(A)})
		nd, err := ParseNodeDeregistered(l)
		require.NoError(t, err)
		require.Equal(t, A, nd.Node)
	})

	t.Run("links", func(t *testing.T) {
		ab := []common.Hash{addrTopic(A), addrTopic(B)}
		l := eventLog(t, true, "LinkProposed", ab, h1)
		lp, err := ParseLinkProposed(l)
		require.NoError(t, err)
		require.Equal(t, LinkProposedEvent{From: A, To: B, ScopeHash: h1, Raw: l}, *lp)

		l = eventLog(t, true, "LinkCountered", ab, h2)
		lc, err := ParseLinkCountered(l)
		require.NoError(t, err)
		require.Equal(t, LinkCounteredEvent{From: A, To: B, ScopeHash: h2, Raw: l}, *lc)

		l = eventLog(t, true, "LinkActivated", ab, h2, uint32(1))
		la, err := ParseLinkActivated(l)
		require.NoError(t, err)
		require.Equal(t, LinkActivatedEvent{From: A, To: B, AgreedScopeHash: h2, Version: 1, Raw: l}, *la)

		l = eventLog(t, true, "LinkRejected", ab, B)
		lr, err := ParseLinkRejected(l)
		require.NoError(t, err)
		require.Equal(t, LinkRejectedEvent{From: A, To: B, By: B, Raw: l}, *lr)

		l = eventLog(t, true, "LinkGrantSet", ab, h3, uint32(2))
		lg, err := ParseLinkGrantSet(l)
		require.NoError(t, err)
		require.Equal(t, LinkGrantSetEvent{From: A, To: B, GrantScopeHash: h3, Version: 2, Raw: l}, *lg)

		l = eventLog(t, true, "LinkRevoked", ab, A, uint32(3))
		lv, err := ParseLinkRevoked(l)
		require.NoError(t, err)
		require.Equal(t, LinkRevokedEvent{From: A, To: B, By: A, Version: 3, Raw: l}, *lv)
	})

	t.Run("jobs", func(t *testing.T) {
		iab := []common.Hash{idT, addrTopic(A), addrTopic(B)}
		l := eventLog(t, true, "JobCreated", iab, uint32(1), uint32(4), h1, h2, uint32(4096))
		jc, err := ParseJobCreated(l)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(jc.JobID))
		jc.JobID = nil
		require.Equal(t, JobCreatedEvent{From: A, To: B, LinkVersion: 1, ToKeyVersion: 4, PayloadHash: h1, PayloadBlobID: h2, PayloadSize: 4096, Raw: l}, *jc)

		l = eventLog(t, true, "JobAccepted", iab)
		ja, err := ParseJobAccepted(l)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(ja.JobID))
		require.Equal(t, [2]common.Address{A, B}, [2]common.Address{ja.From, ja.To})

		l = eventLog(t, true, "JobRejected", iab, uint8(ReasonKeyRevoked))
		jr, err := ParseJobRejected(l)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(jr.JobID))
		require.Equal(t, ReasonKeyRevoked, jr.Reason())
		require.Equal(t, B, jr.To)

		l = eventLog(t, true, "JobCancelled", iab)
		jx, err := ParseJobCancelled(l)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(jx.JobID))
		require.Equal(t, A, jx.From)

		l = eventLog(t, true, "JobCompleted", iab, h3, h1, uint32(2048), true)
		jd, err := ParseJobCompleted(l)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(jd.JobID))
		jd.JobID = nil
		require.Equal(t, JobCompletedEvent{From: A, To: B, ResultHash: h3, ResultBlobID: h1, ResultSize: 2048, OK: true, Raw: l}, *jd)
	})

	t.Run("mismatch", func(t *testing.T) {
		l := eventLog(t, true, "JobAccepted", []common.Hash{idT, addrTopic(A), addrTopic(B)})
		_, err := ParseJobCancelled(l) // wrong topic0
		require.ErrorIs(t, err, ErrUnexpectedLog)
		_, err = ParseJobCreated(l)
		require.ErrorIs(t, err, ErrUnexpectedLog)
		l.Topics = l.Topics[:2] // wrong topic count
		_, err = ParseJobAccepted(l)
		require.ErrorIs(t, err, ErrUnexpectedLog)
		_, err = ParseNodeDeregistered(types.Log{})
		require.ErrorIs(t, err, ErrUnexpectedLog)
	})
}

// TestEmbassyGasLimits_MatchHardhatMeasurements keeps every per-method gas
// constant at ceil(measured × 1.25) of contracts/test/vectors/embassy-gas.json,
// so a contract change that grows gas fails here instead of out-of-gas on-chain.
func TestEmbassyGasLimits_MatchHardhatMeasurements(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(embassyVectorsPath), "embassy-gas.json"))
	require.NoError(t, err)
	var measured map[string]uint64
	require.NoError(t, json.Unmarshal(raw, &measured))

	limits := map[string]uint64{
		"EmbassyRegistry.register":              embassyGasRegister,
		"EmbassyRegistry.rotateKey":             embassyGasRotateKey,
		"EmbassyRegistry.updateEndpoint":        embassyGasUpdateEndpoint,
		"EmbassyRegistry.updateDisplayName":     embassyGasUpdateDisplayName,
		"EmbassyRegistry.deregister":            embassyGasDeregister,
		"EmbassyJobs.proposeLink":               embassyGasProposeLink,
		"EmbassyJobs.acceptLink":                embassyGasAcceptLink,
		"EmbassyJobs.counterLink":               embassyGasCounterLink,
		"EmbassyJobs.acceptCounter":             embassyGasAcceptCounter,
		"EmbassyJobs.rejectLink":                embassyGasRejectLink,
		"EmbassyJobs.revokeLink":                embassyGasRevokeLink,
		"EmbassyJobs.setGrant":                  embassyGasSetGrant,
		"EmbassyJobs.createJob":                 embassyGasCreateJob,
		"EmbassyJobs.acceptJob":                 embassyGasAcceptJob,
		"EmbassyJobs.rejectJob":                 embassyGasRejectJob,
		"EmbassyJobs.cancelJob":                 embassyGasCancelJob,
		"EmbassyJobs.completeJob":               embassyGasCompleteJob,
		"EmbassyRegistry.setOfficer":            embassyGasSetOfficer,
		"EmbassyRegistry.freezeNode":            embassyGasFreezeNode,
		"EmbassyAgreements.proposeAgreement":    embassyGasProposeAgreement,
		"EmbassyAgreements.acceptAgreement":     embassyGasAcceptAgreement,
		"EmbassyAgreements.rejectAgreement":     embassyGasRejectAgreement,
		"EmbassyAgreements.cancelAgreement":     embassyGasCancelAgreement,
		"EmbassyAgreements.requestCancellation": embassyGasRequestCancellation,
		"EmbassyAgreements.anchorReport":        embassyGasAnchorReport,
		"EmbassyAgreements.confirmReceipt":      embassyGasConfirmReceipt,
		"EmbassyAgreements.disputeReport":       embassyGasDisputeReport,
		"EmbassyAgreements.anchorAuditHead":     embassyGasAnchorAuditHead,
	}
	for method, limit := range limits {
		m, ok := measured[method]
		require.True(t, ok, "%s missing from embassy-gas.json", method)
		require.Equal(t, (m*5+3)/4, limit, "%s: want ceil(%d × 1.25)", method, m)
	}
}
