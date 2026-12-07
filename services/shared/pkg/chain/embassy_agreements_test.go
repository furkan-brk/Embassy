package chain

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

var testAgreementsAddr = common.HexToAddress("0x00000000000000000000000000000000000000e3")

func newTestAgreements(t *testing.T, f *embassyFakeRPC) *EmbassyAgreementsClient {
	t.Helper()
	c, err := NewEmbassyAgreementsClient(startEmbassyFake(t, f), testAgreementsAddr.Hex(), freshKeyHex(t), 10143)
	require.NoError(t, err)
	return c
}

func TestAgreementTopics_MatchSignaturesAndABI(t *testing.T) {
	sigs := map[common.Hash]string{
		TopicAgreementProposed:      "AgreementProposed(bytes32,address,address,bytes32,bytes32,uint64,uint32,address)",
		TopicAgreementAccepted:      "AgreementAccepted(bytes32,address,address)",
		TopicAgreementRejected:      "AgreementRejected(bytes32,address,address,bytes32)",
		TopicAgreementCancelled:     "AgreementCancelled(bytes32,address,address)",
		TopicCancellationRequested:  "CancellationRequested(bytes32,address,address)",
		TopicAgreementFulfilled:     "AgreementFulfilled(bytes32,uint32)",
		TopicReportAnchored:         "ReportAnchored(bytes32,bytes32,address,bytes32,address)",
		TopicReceiptConfirmed:       "ReceiptConfirmed(bytes32,bytes32,address,uint32)",
		TopicReportDisputed:         "ReportDisputed(bytes32,bytes32,address,bytes32)",
		TopicReportManuallyDisputed: "ReportManuallyDisputed(bytes32,bytes32,address,address,bytes32)",
		TopicAuditHeadAnchored:      "AuditHeadAnchored(address,uint64,bytes32)",
	}
	require.Len(t, embassyAgreementsABI.Events, len(sigs))
	require.Len(t, AgreementTopics(), len(sigs))
	for topic, sig := range sigs {
		require.Equal(t, crypto.Keccak256Hash([]byte(sig)), topic, sig)
		name := sig[:strings.IndexByte(sig, '(')]
		require.Equal(t, topic, embassyAgreementsABI.Events[name].ID, name)
	}
	require.Len(t, RegistryTopics(), 7)
}

// agreementLog builds a log for event name with the given topics and ABI-packed data.
func agreementLog(t *testing.T, parsed abi.ABI, name string, topics []common.Hash, data ...interface{}) types.Log {
	t.Helper()
	ev := parsed.Events[name]
	packed, err := ev.Inputs.NonIndexed().Pack(data...)
	require.NoError(t, err)
	return types.Log{Address: testAgreementsAddr, Topics: append([]common.Hash{ev.ID}, topics...), Data: packed,
		BlockNumber: 7, TxHash: common.HexToHash("0x01"), Index: 2}
}

func TestParseAgreementEvents(t *testing.T) {
	id, rid := Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r"))
	req := common.HexToAddress("0x1111111111111111111111111111111111111111")
	prov := common.HexToAddress("0x2222222222222222222222222222222222222222")
	off := common.HexToAddress("0x3333333333333333333333333333333333333333")
	tH, trH := Keccak256Hash([]byte("tpl")), Keccak256Hash([]byte("terms"))

	got, err := ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "AgreementProposed",
		[]common.Hash{id, addrTopic(req), addrTopic(prov)}, tH, trH, uint64(99), uint32(3), off))
	require.NoError(t, err)
	p := got.(*AgreementProposedEvent)
	require.Equal(t, AgreementProposedEvent{AgreementID: id, Requester: req, Provider: prov, TemplateHash: tH,
		TermsHash: trH, ValidUntil: 99, MaxRuns: 3, Officer: off, Raw: p.Raw}, *p)

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "AgreementRejected",
		[]common.Hash{id, addrTopic(prov)}, off, Keccak256Hash([]byte("why"))))
	require.NoError(t, err)
	d := got.(*AgreementDecisionEvent)
	require.Equal(t, "AgreementRejected", d.Name)
	require.Equal(t, prov, d.By)
	require.Equal(t, off, d.Officer)
	require.Equal(t, Keccak256Hash([]byte("why")), d.ReasonHash)

	for _, name := range []string{"AgreementAccepted", "AgreementCancelled", "CancellationRequested"} {
		got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, name, []common.Hash{id, addrTopic(prov)}, off))
		require.NoError(t, err, name)
		require.Equal(t, name, got.(*AgreementDecisionEvent).Name)
		require.Equal(t, off, got.(*AgreementDecisionEvent).Officer)
	}

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "ReportAnchored",
		[]common.Hash{id, rid, addrTopic(prov)}, Keccak256Hash([]byte("c")), off))
	require.NoError(t, err)
	require.Equal(t, off, got.(*ReportAnchoredEvent).Officer)
	require.Equal(t, rid, got.(*ReportAnchoredEvent).ReportID)

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "ReceiptConfirmed",
		[]common.Hash{id, rid, addrTopic(req)}, uint32(2)))
	require.NoError(t, err)
	require.Equal(t, uint32(2), got.(*ReceiptConfirmedEvent).Confirmed)

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "ReportDisputed",
		[]common.Hash{id, rid, addrTopic(req)}, Keccak256Hash([]byte("x"))))
	require.NoError(t, err)
	require.Equal(t, Keccak256Hash([]byte("x")), got.(*ReportDisputedEvent).ComputedHash)

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "AgreementFulfilled", []common.Hash{id}, uint32(5)))
	require.NoError(t, err)
	require.Equal(t, uint32(5), got.(*AgreementFulfilledEvent).Confirmed)

	got, err = ParseAgreementsLog(agreementLog(t, embassyAgreementsABI, "AuditHeadAnchored",
		[]common.Hash{addrTopic(req)}, uint64(100), Keccak256Hash([]byte("h"))))
	require.NoError(t, err)
	require.Equal(t, uint64(100), got.(*AuditHeadAnchoredEvent).Index)

	// Registry v2 events.
	got, err = ParseRegistryLog(agreementLog(t, embassyRegistryABI, "OfficerSet",
		[]common.Hash{addrTopic(req), addrTopic(off)}, true, big.NewInt(4)))
	require.NoError(t, err)
	os := got.(*OfficerSetEvent)
	require.True(t, os.Active)
	require.Equal(t, int64(4), os.Nonce.Int64())
	require.Equal(t, off, os.Officer)
	got, err = ParseRegistryLog(agreementLog(t, embassyRegistryABI, "NodeFrozen", []common.Hash{addrTopic(req), addrTopic(off)}))
	require.NoError(t, err)
	require.Equal(t, off, got.(*NodeFrozenEvent).Owner)
	got, err = ParseRegistryLog(agreementLog(t, embassyRegistryABI, "NodeOwnerBound", []common.Hash{addrTopic(req), addrTopic(off)}))
	require.NoError(t, err)
	require.Equal(t, req, got.(*NodeOwnerBoundEvent).Node)

	// Shape errors.
	bad := agreementLog(t, embassyAgreementsABI, "ReportAnchored", []common.Hash{id, rid, addrTopic(prov)}, Keccak256Hash(nil), off)
	bad.Topics[3][0] = 1 // not an address
	_, err = ParseAgreementsLog(bad)
	require.ErrorIs(t, err, ErrUnexpectedLog)
	_, err = ParseAgreementsLog(types.Log{})
	require.ErrorIs(t, err, ErrUnexpectedLog)
	_, err = ParseRegistryLog(types.Log{Topics: []common.Hash{TopicJobCreated}})
	require.ErrorIs(t, err, ErrUnexpectedLog)

	// Checked variant: address and reorg gates.
	c := &EmbassyAgreementsClient{embassyContract{addr: testAgreementsAddr}}
	l := agreementLog(t, embassyAgreementsABI, "AgreementFulfilled", []common.Hash{id}, uint32(1))
	_, err = c.ParseLog(l)
	require.NoError(t, err)
	l.Address = common.HexToAddress("0xbad")
	_, err = c.ParseLog(l)
	require.ErrorIs(t, err, ErrLogWrongContract)
	l.Address, l.Removed = testAgreementsAddr, true
	_, err = c.ParseLog(l)
	require.ErrorIs(t, err, ErrLogRemoved)
}

func TestAgreementWrites_GoldenCalldataAndEstimate(t *testing.T) {
	f := &embassyFakeRPC{estimateGas: "0x2710"} // 10_000 → limit 12_000
	c := newTestAgreements(t, f)
	id, rid, ch := Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r")), Keccak256Hash([]byte("c"))
	prov := common.HexToAddress("0x2222222222222222222222222222222222222222")
	sig := make([]byte, 65)
	sig[64] = 28
	auth := OfficerAuth{Deadline: big.NewInt(0x99), Signature: sig}
	p := eip712.Proposal{AgreementID: id, Requester: c.From(), Provider: prov, TemplateHash: Keccak256Hash([]byte("t")),
		TermsHash: Keccak256Hash([]byte("terms")), ValidUntil: 1000, MaxRuns: 3, Deadline: big.NewInt(0x99)}

	cases := []struct {
		name string
		do   func() (string, error)
		want string
	}{
		{"propose", func() (string, error) { return c.Propose(t.Context(), p, auth) },
			hexWords(selectorHex("proposeAgreement(bytes32,address,bytes32,bytes32,uint64,uint32,uint256,bytes)"),
				wBytes32(id), wAddr(prov), wBytes32(p.TemplateHash), wBytes32(p.TermsHash), wUint(1000), wUint(3), wUint(0x99),
				wUint(0x100), wBytesDyn(sig))},
		{"accept", func() (string, error) { return c.Accept(t.Context(), id, auth) },
			hexWords(selectorHex("acceptAgreement(bytes32,uint256,bytes)"), wBytes32(id), wUint(0x99), wUint(0x60), wBytesDyn(sig))},
		{"reject", func() (string, error) { return c.Reject(t.Context(), id, ch, auth) },
			hexWords(selectorHex("rejectAgreement(bytes32,bytes32,uint256,bytes)"), wBytes32(id), wBytes32(ch), wUint(0x99), wUint(0x80), wBytesDyn(sig))},
		{"cancel", func() (string, error) { return c.Cancel(t.Context(), id, auth) },
			hexWords(selectorHex("cancelAgreement(bytes32,uint256,bytes)"), wBytes32(id), wUint(0x99), wUint(0x60), wBytesDyn(sig))},
		{"requestCancellation", func() (string, error) { return c.RequestCancellation(t.Context(), id, auth) },
			hexWords(selectorHex("requestCancellation(bytes32,uint256,bytes)"), wBytes32(id), wUint(0x99), wUint(0x60), wBytesDyn(sig))},
		{"anchorReport", func() (string, error) { return c.AnchorReport(t.Context(), id, rid, ch, auth) },
			hexWords(selectorHex("anchorReport(bytes32,bytes32,bytes32,uint256,bytes)"), wBytes32(id), wBytes32(rid), wBytes32(ch),
				wUint(0x99), wUint(0xa0), wBytesDyn(sig))},
		{"confirmReceipt", func() (string, error) { return c.ConfirmReceipt(t.Context(), id, rid) },
			hexWords(selectorHex("confirmReceipt(bytes32,bytes32)"), wBytes32(id), wBytes32(rid))},
		{"disputeReport", func() (string, error) { return c.DisputeReport(t.Context(), id, rid, ch) },
			hexWords(selectorHex("disputeReport(bytes32,bytes32,bytes32)"), wBytes32(id), wBytes32(rid), wBytes32(ch))},
		{"anchorAuditHead", func() (string, error) { return c.AnchorAuditHead(t.Context(), 7, ch) },
			hexWords(selectorHex("anchorAuditHead(uint64,bytes32)"), wUint(7), wBytes32(ch))},
	}
	for i, tc := range cases {
		hash, err := tc.do()
		require.NoError(t, err, tc.name)
		require.NotEmpty(t, hash, tc.name)
		sent := f.sentTxs()
		require.Len(t, sent, i+1, tc.name)
		require.Equal(t, tc.want, hex.EncodeToString(sent[i].Data()), tc.name)
		require.Equal(t, testAgreementsAddr, *sent[i].To(), tc.name)
		require.Equal(t, uint64(12_000), sent[i].Gas(), "%s: limit = ceil(estimate × 1.2)", tc.name)
	}
	require.Equal(t, len(cases), f.estimates)

	// Non-multiple-of-5 estimate rounding: ceil(10_001 * 6 / 5) = 12_002.
	fRound := &embassyFakeRPC{estimateGas: "0x2711"} // 10_001
	cRound := newTestAgreements(t, fRound)
	_, err := cRound.ConfirmReceipt(t.Context(), id, rid)
	require.NoError(t, err)
	require.Equal(t, uint64(12_002), fRound.sentTxs()[0].Gas())

	// est == 0 falls back to the measured worst-case constant.
	fZero := &embassyFakeRPC{estimateGas: "0x0"}
	cZero := newTestAgreements(t, fZero)
	_, err = cZero.ConfirmReceipt(t.Context(), id, rid)
	require.NoError(t, err)
	require.Equal(t, uint64(embassyGasConfirmReceipt), fZero.sentTxs()[0].Gas())
}

func TestAgreementWrites_ClientSideValidation(t *testing.T) {
	f := &embassyFakeRPC{}
	c := newTestAgreements(t, f)
	ctx := t.Context()
	sig := make([]byte, 65)
	auth := OfficerAuth{Deadline: big.NewInt(1), Signature: sig}
	other := common.HexToAddress("0x2222222222222222222222222222222222222222")
	h := Keccak256Hash([]byte("x"))
	ok := eip712.Proposal{AgreementID: h, Requester: c.From(), Provider: other, TemplateHash: h, TermsHash: h, ValidUntil: 9, MaxRuns: 1}

	bad := ok
	bad.Requester = other
	_, err := c.Propose(ctx, bad, auth)
	require.ErrorIs(t, err, ErrWrongParty)
	bad = ok
	bad.AgreementID = [32]byte{}
	_, err = c.Propose(ctx, bad, auth)
	require.ErrorIs(t, err, ErrZeroAgreementID)
	bad = ok
	bad.Provider = c.From()
	_, err = c.Propose(ctx, bad, auth)
	require.ErrorIs(t, err, ErrSelfAgreement)
	bad = ok
	bad.TermsHash = [32]byte{}
	_, err = c.Propose(ctx, bad, auth)
	require.ErrorIs(t, err, ErrZeroHash)
	bad = ok
	bad.MaxRuns = 0
	_, err = c.Propose(ctx, bad, auth)
	require.ErrorIs(t, err, ErrZeroMaxRuns)
	_, err = c.Propose(ctx, ok, OfficerAuth{Signature: sig})
	require.ErrorIs(t, err, ErrSignatureExpired)
	_, err = c.Accept(ctx, h, OfficerAuth{Deadline: big.NewInt(1), Signature: sig[:10]})
	require.ErrorIs(t, err, ErrInvalidSignature)
	_, err = c.AnchorReport(ctx, h, [32]byte{}, h, auth)
	require.ErrorIs(t, err, ErrZeroHash)
	_, err = c.AnchorAuditHead(ctx, 0, h)
	require.ErrorIs(t, err, ErrInvalidAuditIndex)
	_, err = c.AnchorAuditHead(ctx, 1, [32]byte{})
	require.ErrorIs(t, err, ErrZeroHash)
	require.Empty(t, f.callLog(), "client-side validation must not reach the RPC")
	require.Equal(t, eip712.AgreementsDomain(big.NewInt(10143), testAgreementsAddr), c.Domain())
}

func TestAgreementSimulationRevert_TypedNotOfficer(t *testing.T) {
	officer := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	f := &embassyFakeRPC{onCall: func(_ common.Address, _ []byte, _ string) ([]byte, []byte) {
		return nil, append(hexWordsBytes(t, "25a781c0"), common.LeftPadBytes(officer.Bytes(), 32)...)
	}}
	c := newTestAgreements(t, f)
	sig := make([]byte, 65)
	_, err := c.Accept(t.Context(), Keccak256Hash([]byte("a")), OfficerAuth{Deadline: big.NewInt(1), Signature: sig})
	var notOff *ErrNotOfficer
	require.ErrorAs(t, err, &notOff)
	require.Equal(t, officer, notOff.Signer)
	require.Empty(t, f.sentTxs(), "a reverting simulation sends nothing")
}

func hexWordsBytes(t *testing.T, s string) []byte {
	b, err := hex.DecodeString(s)
	require.NoError(t, err)
	return b
}

// F-CHN-02: a send the node rejected (definitely not in the pool) is retried
// with a fresh nonce/price; after SendRetries more failures the error surfaces.
func TestSend_RetriesDefinitiveRejections(t *testing.T) {
	old := sendRetryBackoff
	sendRetryBackoff = time.Millisecond
	t.Cleanup(func() { sendRetryBackoff = old })

	f := &embassyFakeRPC{sendRejects: 2, gasPriceStep: 1_000_000_000}
	c := newTestAgreements(t, f)
	_, err := c.ConfirmReceipt(t.Context(), Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r")))
	require.NoError(t, err)
	require.Equal(t, 3, f.sendAttempts)
	require.Equal(t, 3, f.nonceReads, "PendingNonceAt must be refreshed on each retry")
	require.Equal(t, 3, f.gasPriceReads, "SuggestGasPrice must be refreshed on each retry")
	require.Equal(t, int64(3_000_000_000), f.sentTxs()[0].GasPrice().Int64(), "final retry must use refreshed gas price")

	f2 := &embassyFakeRPC{sendRejects: SendRetries + 5}
	c2 := newTestAgreements(t, f2)
	_, err = c2.ConfirmReceipt(t.Context(), Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r")))
	require.Error(t, err)
	require.Equal(t, 1+SendRetries, f2.sendAttempts)

	// Lack of funds is not retried.
	f3 := &embassyFakeRPC{sendRejects: 5, sendRejectMsg: "insufficient funds for gas * price + value"}
	c3 := newTestAgreements(t, f3)
	_, err = c3.ConfirmReceipt(t.Context(), Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r")))
	require.True(t, IsInsufficientFunds(err), "%v", err)
	require.Equal(t, 1, f3.sendAttempts)
}

func TestRetryableSend(t *testing.T) {
	ctx := t.Context()
	require.False(t, retryableSend(ctx, nil))
	require.False(t, retryableSend(ctx, &ErrSendAmbiguous{Err: errors.New("timeout")}))
	require.False(t, retryableSend(ctx, errors.New("insufficient funds")))
	require.False(t, retryableSend(ctx, errors.Join(errors.New("send"), context.Canceled)))
	require.True(t, retryableSend(ctx, errors.New("nonce too low")))
}

// F-CHN-02 fallback RPC: a dead or 5xx primary moves the request to the next
// endpoint; a JSON-RPC error answer does not.
func TestDialRPC_FailsOverToNextEndpoint(t *testing.T) {
	var primaryHits, backupHits atomic.Int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		primaryHits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(primary.Close)
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backupHits.Add(1)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x279f"}`))
	}))
	t.Cleanup(backup.Close)
	dead := "http://127.0.0.1:1" // nothing listens here

	ec, err := dialRPC(dead + " , " + primary.URL + "," + backup.URL)
	require.NoError(t, err)
	id, err := ec.ChainID(t.Context())
	require.NoError(t, err)
	require.Equal(t, int64(10143), id.Int64())
	require.Equal(t, int32(1), primaryHits.Load())
	require.Equal(t, int32(1), backupHits.Load())

	// All endpoints down → one error, no URL path/query leaked.
	ec, err = dialRPC(dead + "/secret-key," + dead + "/other-key?token=x")
	require.NoError(t, err)
	_, err = ec.ChainID(t.Context())
	require.Error(t, err)
	err = redactRPCError(err) // every client wraps transport errors this way
	require.NotContains(t, err.Error(), "secret-key")
	require.NotContains(t, err.Error(), "other-key")

	_, err = dialRPC("http://a, ftp://b")
	require.Error(t, err)
	_, err = dialRPC(" , ")
	require.Error(t, err)
	require.Equal(t, []string{"a", "b"}, SplitRPCURLs(" a ,, b "))

	// HTTP 429 fails over to next endpoint.
	var hits429, hits429Backup atomic.Int32
	srv429 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits429.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv429.Close)
	srv429Backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits429Backup.Add(1)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x279f"}`))
	}))
	t.Cleanup(srv429Backup.Close)
	ec429, err := dialRPC(srv429.URL + "," + srv429Backup.URL)
	require.NoError(t, err)
	id429, err := ec429.ChainID(t.Context())
	require.NoError(t, err)
	require.Equal(t, int64(10143), id429.Int64())
	require.Equal(t, int32(1), hits429.Load())
	require.Equal(t, int32(1), hits429Backup.Load())

	// JSON-RPC error on HTTP 200 is an answer, NOT an outage — must NOT fail over.
	var hitsRPCPrimary, hitsRPCBackup atomic.Int32
	srvRPCPrimary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hitsRPCPrimary.Add(1)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"execution reverted"}}`))
	}))
	t.Cleanup(srvRPCPrimary.Close)
	srvRPCBackup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hitsRPCBackup.Add(1)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x279f"}`))
	}))
	t.Cleanup(srvRPCBackup.Close)
	ecNoFailover, err := dialRPC(srvRPCPrimary.URL + "," + srvRPCBackup.URL)
	require.NoError(t, err)
	_, err = ecNoFailover.ChainID(t.Context())
	require.Error(t, err)
	require.Equal(t, int32(1), hitsRPCPrimary.Load())
	require.Zero(t, hitsRPCBackup.Load(), "JSON-RPC error on HTTP 200 must not fail over")
}

type dataErr struct{ data interface{} }

func (e dataErr) Error() string          { return "execution reverted" }
func (e dataErr) ErrorData() interface{} { return e.data }

// Geth/Monad put revert bytes in error.data as a string; Hardhat wraps them
// in {"message", "data"} (found running the Hardhat integration test).
func TestRevertFromRPC_StringAndObjectShapes(t *testing.T) {
	for name, data := range map[string]interface{}{
		"string": "0x8baa579f",
		"object": map[string]interface{}{"message": "reverted with custom error", "data": "0x8baa579f"},
	} {
		got, ok := revertFromRPC(dataErr{data})
		require.True(t, ok, name)
		require.ErrorIs(t, got, ErrInvalidSignature, name)
	}
	for name, data := range map[string]interface{}{
		"number":         42,
		"object no data": map[string]interface{}{"message": "x"},
		"bad hex":        "0xzz",
	} {
		_, ok := revertFromRPC(dataErr{data})
		require.False(t, ok, name)
	}
	_, ok := revertFromRPC(errors.New("plain"))
	require.False(t, ok)
}

// abiReplier answers eth_call by method selector with ABI-packed outputs.
func abiReplier(t *testing.T, parsed abi.ABI, outputs map[string][]interface{}) func(common.Address, []byte, string) ([]byte, []byte) {
	return func(_ common.Address, input []byte, _ string) ([]byte, []byte) {
		m, err := parsed.MethodById(input[:4])
		if err != nil {
			return nil, nil // writes' simulations: empty success
		}
		out, ok := outputs[m.Name]
		if !ok {
			return nil, nil
		}
		packed, err := m.Outputs.Pack(out...)
		require.NoError(t, err, m.Name)
		return packed, nil
	}
}

func TestAgreementReads(t *testing.T) {
	req := common.HexToAddress("0x1111111111111111111111111111111111111111")
	prov := common.HexToAddress("0x2222222222222222222222222222222222222222")
	off := common.HexToAddress("0x3333333333333333333333333333333333333333")
	tpl, terms, ch := Keccak256Hash([]byte("t")), Keccak256Hash([]byte("terms")), Keccak256Hash([]byte("c"))
	f := &embassyFakeRPC{}
	f.onCall = abiReplier(t, embassyAgreementsABI, map[string][]interface{}{
		"agreements":     {req, uint64(99), uint32(3), prov, uint32(1), uint8(2), tpl, terms, uint64(5), uint64(0)},
		"anchors":        {ch, off, uint64(77), uint8(1)},
		"isActive":       {true},
		"lastAuditIndex": {uint64(12)},
	})
	c := newTestAgreements(t, f)
	ctx := t.Context()
	a, err := c.Agreement(ctx, Keccak256Hash([]byte("a")))
	require.NoError(t, err)
	require.Equal(t, OnchainAgreement{Requester: req, Provider: prov, ValidUntil: 99, MaxRuns: 3, Confirmed: 1,
		Status: AgreementActive, TemplateHash: tpl, TermsHash: terms, CancelRequestedByRequester: 5}, a)
	require.Equal(t, "active", a.Status.String())
	an, err := c.Anchor(ctx, Keccak256Hash([]byte("a")), Keccak256Hash([]byte("r")))
	require.NoError(t, err)
	require.Equal(t, OnchainAnchor{ContentHash: ch, Officer: off, AnchoredAt: 77, State: AnchorAnchored}, an)
	ok, err := c.IsActive(ctx, Keccak256Hash([]byte("a")))
	require.NoError(t, err)
	require.True(t, ok)
	idx, err := c.LastAuditIndex(ctx, req)
	require.NoError(t, err)
	require.Equal(t, uint64(12), idx)
	for s, want := range map[AgreementStatus]string{AgreementNone: "none", AgreementProposed: "proposed",
		AgreementRejected: "rejected", AgreementCancelled: "cancelled", AgreementFulfilled: "fulfilled"} {
		require.Equal(t, want, s.String())
	}
}

func TestRegistryV2Reads(t *testing.T) {
	owner := common.HexToAddress("0x3333333333333333333333333333333333333333")
	f := &embassyFakeRPC{}
	f.onCall = abiReplier(t, embassyRegistryABI, map[string][]interface{}{
		"ownerOf":    {owner},
		"ownerNonce": {big.NewInt(4)},
		"isOfficer":  {true},
		"frozen":     {false},
	})
	reg, _ := newTestEmbassyClients(t, f)
	ctx := t.Context()
	got, err := reg.OwnerOf(ctx, reg.From())
	require.NoError(t, err)
	require.Equal(t, owner, got)
	n, err := reg.OwnerNonce(ctx, reg.From())
	require.NoError(t, err)
	require.Equal(t, int64(4), n.Int64())
	ok, err := reg.IsOfficer(ctx, reg.From(), owner)
	require.NoError(t, err)
	require.True(t, ok)
	fr, err := reg.Frozen(ctx, reg.From())
	require.NoError(t, err)
	require.False(t, fr)

	// Digests use the live nonce and match the eip712 helpers.
	key := Keccak256Hash([]byte("k"))
	d, err := reg.RegisterDigest(ctx, owner, key, big.NewInt(9))
	require.NoError(t, err)
	want, _ := eip712.RegisterNodeDigest(reg.Domain(), reg.From(), owner, key, big.NewInt(4), big.NewInt(9))
	require.Equal(t, want, d)
	d, err = reg.SetOfficerDigest(ctx, owner, true, big.NewInt(9))
	require.NoError(t, err)
	want, _ = eip712.SetOfficerDigest(reg.Domain(), reg.From(), owner, true, big.NewInt(4), big.NewInt(9))
	require.Equal(t, want, d)
	d, err = reg.FreezeDigest(ctx, owner, big.NewInt(9))
	require.NoError(t, err)
	want, _ = eip712.FreezeNodeDigest(reg.Domain(), owner, big.NewInt(4), big.NewInt(9))
	require.Equal(t, want, d)

	// The key-less reader: finalized role reads and the nonce.
	r, err := NewEmbassyNodeReader(startEmbassyFake(t, f), testRegistryAddr.Hex())
	require.NoError(t, err)
	require.Equal(t, testRegistryAddr, r.RegistryAddress())
	got, err = r.OwnerOfFinalized(ctx, reg.From())
	require.NoError(t, err)
	require.Equal(t, owner, got)
	ok, err = r.IsOfficerFinalized(ctx, reg.From(), owner)
	require.NoError(t, err)
	require.True(t, ok)
	fr, err = r.FrozenFinalized(ctx, reg.From())
	require.NoError(t, err)
	require.False(t, fr)
	n, err = r.OwnerNonce(ctx, reg.From())
	require.NoError(t, err)
	require.Equal(t, int64(4), n.Int64())
	calls := f.callLog()
	require.Equal(t, "finalized", calls[len(calls)-2].block, "role reads use the finalized tag")

	// Without a registry address every role read says so.
	none, err := NewEmbassyNodeReader(startEmbassyFake(t, f), "")
	require.NoError(t, err)
	_, err = none.OwnerOfFinalized(ctx, owner)
	require.ErrorIs(t, err, ErrRegistryNotConfigured)
	_, err = none.IsOfficerFinalized(ctx, owner, owner)
	require.ErrorIs(t, err, ErrRegistryNotConfigured)
	_, err = none.FrozenFinalized(ctx, owner)
	require.ErrorIs(t, err, ErrRegistryNotConfigured)
	_, err = none.OwnerNonce(ctx, owner)
	require.ErrorIs(t, err, ErrRegistryNotConfigured)
}
