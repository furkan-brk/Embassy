package chain

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// embassyFakeRPC answers just enough JSON-RPC for simulate → send → receipt.
// onCall decides every eth_call: return (result, nil) for success or
// (nil, revertData) to answer with a code-3 revert carrying that data.
type embassyFakeRPC struct {
	mu             sync.Mutex
	onCall         func(from common.Address, input []byte, block string) (result []byte, revert []byte)
	callErrNoData  bool // answer eth_call with an RPC error that has no data
	receiptStatus  string
	receiptGasUsed string // hex; default 0x5208
	receiptLogs    []*types.Log
	estimateGas    string // hex answer to eth_estimateGas; "" = null (client falls back to the constant)
	sendRejects    int    // answer this many eth_sendRawTransaction calls with a JSON-RPC error first
	sendRejectMsg  string
	estimates      int
	sendAttempts   int
	nonceReads     int
	gasPriceReads  int
	gasPriceStep   int64

	calls []fakeCall
	sent  []*types.Transaction
}

type fakeCall struct {
	from  common.Address
	input []byte
	block string
	gas   hexutil.Uint64 // 0 = the call carried no gas cap
}

func (f *embassyFakeRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(result string) {
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		f.nonceReads++
		reply(`"0x0"`)
	case "eth_gasPrice":
		f.gasPriceReads++
		price := int64(1_000_000_000) + int64(f.gasPriceReads-1)*f.gasPriceStep
		reply(fmt.Sprintf(`"0x%x"`, price))
	case "eth_call":
		var msg struct {
			From  common.Address `json:"from"`
			Input hexutil.Bytes  `json:"input"`
			Data  hexutil.Bytes  `json:"data"`
			Gas   hexutil.Uint64 `json:"gas"`
		}
		_ = json.Unmarshal(req.Params[0], &msg)
		input := msg.Input
		if len(input) == 0 {
			input = msg.Data
		}
		var block string
		if len(req.Params) > 1 {
			_ = json.Unmarshal(req.Params[1], &block)
		}
		f.calls = append(f.calls, fakeCall{from: msg.From, input: input, block: block, gas: msg.Gas})
		if f.callErrNoData {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"upstream unavailable"}}`, req.ID)
			return
		}
		var result, revert []byte
		if f.onCall != nil {
			result, revert = f.onCall(msg.From, input, block)
		}
		if revert != nil {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":3,"message":"execution reverted","data":"%s"}}`,
				req.ID, hexutil.Encode(revert))
			return
		}
		reply(`"` + hexutil.Encode(result) + `"`)
	case "eth_estimateGas":
		f.estimates++
		if f.estimateGas == "" {
			reply(`null`)
			return
		}
		reply(`"` + f.estimateGas + `"`)
	case "eth_sendRawTransaction":
		f.sendAttempts++
		if f.sendRejects > 0 {
			f.sendRejects--
			msg := f.sendRejectMsg
			if msg == "" {
				msg = "replacement transaction underpriced"
			}
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":%q}}`, req.ID, msg)
			return
		}
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		var tx types.Transaction
		if b, err := hexutil.Decode(raw); err == nil && tx.UnmarshalBinary(b) == nil {
			f.sent = append(f.sent, &tx)
		}
		reply(`"0x0000000000000000000000000000000000000000000000000000000000000001"`)
	case "eth_getTransactionReceipt":
		status := f.receiptStatus
		if status == "" {
			status = "0x1"
		}
		gasUsed := f.receiptGasUsed
		if gasUsed == "" {
			gasUsed = "0x5208"
		}
		logs := f.receiptLogs
		if logs == nil {
			logs = []*types.Log{}
		}
		logsJSON, _ := json.Marshal(logs)
		reply(`{"status":"` + status + `","transactionHash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"` + gasUsed + `","gasUsed":"` + gasUsed + `","logs":` + string(logsJSON) + `,"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func (f *embassyFakeRPC) sentTxs() []*types.Transaction {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*types.Transaction(nil), f.sent...)
}

func (f *embassyFakeRPC) callLog() []fakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeCall(nil), f.calls...)
}

var (
	testRegistryAddr = common.HexToAddress("0x00000000000000000000000000000000000000e1")
	testJobsAddr     = common.HexToAddress("0x00000000000000000000000000000000000000e2")
)

func startEmbassyFake(t *testing.T, f *embassyFakeRPC) string {
	t.Helper()
	oldTimeout, oldPoll := embassyReceiptTimeout, embassyPollInterval
	embassyReceiptTimeout, embassyPollInterval = 2*time.Second, 10*time.Millisecond
	t.Cleanup(func() { embassyReceiptTimeout, embassyPollInterval = oldTimeout, oldPoll })
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	return srv.URL
}

func newTestEmbassyClients(t *testing.T, f *embassyFakeRPC) (*EmbassyRegistryClient, *EmbassyJobsClient) {
	t.Helper()
	url := startEmbassyFake(t, f)
	key := freshKeyHex(t)
	reg, err := NewEmbassyRegistryClient(url, testRegistryAddr.Hex(), key, 10143)
	require.NoError(t, err)
	jobs, err := NewEmbassyJobsClient(url, testJobsAddr.Hex(), key, 10143)
	require.NoError(t, err)
	return reg, jobs
}

// hexWords concatenates 0x-less hex fragments (selector + 32-byte words).
func hexWords(parts ...string) string { return strings.Join(parts, "") }

func wAddr(a common.Address) string { return hex.EncodeToString(common.LeftPadBytes(a.Bytes(), 32)) }
func wUint(v uint64) string         { return fmt.Sprintf("%064x", v) }
func wBytes32(h [32]byte) string    { return hex.EncodeToString(h[:]) }
func wStr(s string) string {
	padded := make([]byte, (len(s)+31)/32*32)
	copy(padded, s)
	return wUint(uint64(len(s))) + hex.EncodeToString(padded)
}

// wBytesDyn is the tail of a dynamic bytes value: length word + right-padded data.
func wBytesDyn(b []byte) string {
	padded := make([]byte, (len(b)+31)/32*32)
	copy(padded, b)
	return wUint(uint64(len(b))) + hex.EncodeToString(padded)
}

func selectorHex(sig string) string { return hex.EncodeToString(crypto.Keccak256([]byte(sig))[:4]) }

func TestEmbassyWrites_GoldenCalldata(t *testing.T) {
	A := common.HexToAddress("0x1111111111111111111111111111111111111111")
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	key := Keccak256Hash([]byte("x25519"))
	scope := ScopeHash([]string{"crm/musteri_ara"})
	ph, bid := Keccak256Hash([]byte("payload")), Keccak256Hash([]byte("blob"))
	rh, rb := Keccak256Hash([]byte("result")), Keccak256Hash([]byte("rblob"))
	id := big.NewInt(0xabc)

	owner := common.HexToAddress("0x3333333333333333333333333333333333333333")
	sig := make([]byte, 65)
	sig[64] = 27

	f := &embassyFakeRPC{}
	reg, jobs := newTestEmbassyClients(t, f)

	cases := []struct {
		name string
		to   common.Address
		gas  uint64
		do   func() error
		want string // selector + words, hex without 0x
	}{
		{"register", testRegistryAddr, embassyGasRegister, func() error {
			_, err := reg.Register(t.Context(), key, "https://a", "Acme", OwnerAuth{Owner: owner, Deadline: big.NewInt(0x77), Signature: sig})
			return err
		}, hexWords(selectorHex("register(bytes32,string,string,address,uint256,bytes)"), wBytes32(key), wUint(0xc0), wUint(0x100),
			wAddr(owner), wUint(0x77), wUint(0x140), wStr("https://a"), wStr("Acme"), wBytesDyn(sig))},
		{"setOfficer", testRegistryAddr, embassyGasSetOfficer, func() error {
			_, err := reg.SetOfficer(t.Context(), B, true, OwnerAuth{Deadline: big.NewInt(0x77), Signature: sig})
			return err
		}, hexWords(selectorHex("setOfficer(address,bool,uint256,bytes)"), wAddr(B), wUint(1), wUint(0x77), wUint(0x80), wBytesDyn(sig))},
		{"freezeNode", testRegistryAddr, embassyGasFreezeNode, func() error {
			_, err := reg.FreezeNode(t.Context(), B, OwnerAuth{Deadline: big.NewInt(0x77), Signature: sig})
			return err
		}, hexWords(selectorHex("freezeNode(address,uint256,bytes)"), wAddr(B), wUint(0x77), wUint(0x60), wBytesDyn(sig))},
		{"rotateKey", testRegistryAddr, embassyGasRotateKey, func() error { _, err := reg.RotateKey(t.Context(), key, true); return err },
			hexWords("37ecce16", wBytes32(key), wUint(1))},
		{"updateEndpoint", testRegistryAddr, embassyGasUpdateEndpoint, func() error { _, err := reg.UpdateEndpoint(t.Context(), "https://a"); return err },
			hexWords("5c019d2e", wUint(0x20), wStr("https://a"))},
		{"updateDisplayName", testRegistryAddr, embassyGasUpdateDisplayName, func() error { _, err := reg.UpdateDisplayName(t.Context(), "Acme"); return err },
			hexWords("401d3518", wUint(0x20), wStr("Acme"))},
		{"deregister", testRegistryAddr, embassyGasDeregister, func() error { _, err := reg.Deregister(t.Context()); return err },
			"aff5edb1"},
		{"proposeLink", testJobsAddr, embassyGasProposeLink, func() error { _, err := jobs.ProposeLink(t.Context(), B, scope); return err },
			hexWords("fe7c2295", wAddr(B), wBytes32(scope))},
		{"acceptLink", testJobsAddr, embassyGasAcceptLink, func() error { _, err := jobs.AcceptLink(t.Context(), A, scope); return err },
			hexWords("d20efb04", wAddr(A), wBytes32(scope))},
		{"counterLink", testJobsAddr, embassyGasCounterLink, func() error { _, err := jobs.CounterLink(t.Context(), A, scope); return err },
			hexWords("b078ba4a", wAddr(A), wBytes32(scope))},
		{"acceptCounter", testJobsAddr, embassyGasAcceptCounter, func() error { _, err := jobs.AcceptCounter(t.Context(), B, scope); return err },
			hexWords("d1721fb5", wAddr(B), wBytes32(scope))},
		{"rejectLink", testJobsAddr, embassyGasRejectLink, func() error { _, err := jobs.RejectLink(t.Context(), A, B); return err },
			hexWords("dbb7a7ef", wAddr(A), wAddr(B))},
		{"revokeLink", testJobsAddr, embassyGasRevokeLink, func() error { _, err := jobs.RevokeLink(t.Context(), A, B); return err },
			hexWords("624937a0", wAddr(A), wAddr(B))},
		{"setGrant", testJobsAddr, embassyGasSetGrant, func() error { _, err := jobs.SetGrant(t.Context(), A, scope); return err },
			hexWords("94d304f3", wAddr(A), wBytes32(scope))},
		{"createJob", testJobsAddr, embassyGasCreateJob, func() error {
			_, _, err := jobs.CreateJob(t.Context(), B, 3, ph, bid, 1024)
			if errors.Is(err, ErrJobCreatedLogMissing) { // no log in this fake receipt
				return nil
			}
			return err
		}, hexWords("2676c3c6", wAddr(B), wUint(3), wBytes32(ph), wBytes32(bid), wUint(1024))},
		{"acceptJob", testJobsAddr, embassyGasAcceptJob, func() error { _, err := jobs.AcceptJob(t.Context(), id); return err },
			hexWords("63b2f3c9", wUint(0xabc))},
		{"rejectJob", testJobsAddr, embassyGasRejectJob, func() error { _, err := jobs.RejectJob(t.Context(), id, ReasonQuota); return err },
			hexWords("4d4a4fce", wUint(0xabc), wUint(2))},
		{"cancelJob", testJobsAddr, embassyGasCancelJob, func() error { _, err := jobs.CancelJob(t.Context(), id); return err },
			hexWords("1dffa3dc", wUint(0xabc))},
		{"completeJob", testJobsAddr, embassyGasCompleteJob, func() error {
			_, err := jobs.CompleteJob(t.Context(), id, rh, rb, 2048, true)
			return err
		}, hexWords("2eb6abff", wUint(0xabc), wBytes32(rh), wBytes32(rb), wUint(2048), wUint(1))},
	}

	for i, tc := range cases {
		require.NoError(t, tc.do(), tc.name)
		sent := f.sentTxs()
		require.Len(t, sent, i+1, tc.name)
		tx := sent[i]
		require.Equal(t, tc.want, hex.EncodeToString(tx.Data()), tc.name)
		require.Equal(t, tc.to, *tx.To(), tc.name)
		require.Equal(t, tc.gas, tx.Gas(), tc.name)

		// The simulation ran first, from the signer, with the same calldata.
		calls := f.callLog()
		sim := calls[len(calls)-1]
		require.Equal(t, tx.Data(), []byte(sim.input), tc.name)
		require.Equal(t, jobs.From(), sim.from, tc.name)
		require.Equal(t, "latest", sim.block, tc.name)
	}
	require.Equal(t, reg.From(), jobs.From())
	probe := Keccak256Hash([]byte("probe"))
	sig, err := jobs.signer.sign(probe)
	require.NoError(t, err)
	pub, err := crypto.SigToPub(probe[:], sig)
	require.NoError(t, err)
	require.Equal(t, crypto.PubkeyToAddress(*pub), jobs.From())
}

// F-CHN-02: a client whose key lives outside the process (the keyring vault)
// signs through SignHashFunc; a signature from another key is never sent.
func TestEmbassyRegistry_ExternalSigner(t *testing.T) {
	f := &embassyFakeRPC{}
	url := startEmbassyFake(t, f)
	key, _ := crypto.GenerateKey()
	from := crypto.PubkeyToAddress(key.PublicKey)
	sign := func(d [32]byte) ([]byte, error) { return crypto.Sign(d[:], key) }
	reg, err := NewEmbassyRegistryClientWithSigner(url, testRegistryAddr.Hex(), from, sign, 10143)
	require.NoError(t, err)
	require.Equal(t, from, reg.From())
	_, err = reg.UpdateDisplayName(t.Context(), "Vault node")
	require.NoError(t, err)
	sent := f.sentTxs()
	require.Len(t, sent, 1)
	got, err := types.Sender(types.LatestSignerForChainID(big.NewInt(10143)), sent[0])
	require.NoError(t, err)
	require.Equal(t, from, got)

	other, _ := crypto.GenerateKey()
	f2 := &embassyFakeRPC{}
	bad, err := NewEmbassyRegistryClientWithSigner(startEmbassyFake(t, f2), testRegistryAddr.Hex(), common.HexToAddress("0x00000000000000000000000000000000000000a1"),
		func(d [32]byte) ([]byte, error) { return crypto.Sign(d[:], other) }, 10143)
	require.NoError(t, err)
	_, err = bad.UpdateDisplayName(t.Context(), "Vault node")
	require.ErrorContains(t, err, "does not belong")
	require.Empty(t, f2.sentTxs())

	_, err = NewEmbassyRegistryClientWithSigner(url, testRegistryAddr.Hex(), common.Address{}, sign, 10143)
	require.Error(t, err)
}

func TestEmbassySimulationRevert_PreventsSend(t *testing.T) {
	expected, actual := ScopeHash([]string{"a/x"}), ScopeHash([]string{"a/x", "a/y"})
	f := &embassyFakeRPC{onCall: func(_ common.Address, _ []byte, _ string) ([]byte, []byte) {
		return nil, append(hexutil.MustDecode("0xb11cb7ea"), append(expected[:], actual[:]...)...)
	}}
	_, jobs := newTestEmbassyClients(t, f)

	txHash, err := jobs.AcceptLink(t.Context(), common.HexToAddress("0x01"), expected)
	require.Empty(t, txHash)
	require.ErrorIs(t, err, ErrContractRevert)
	var sm *ErrScopeMismatch
	require.True(t, errors.As(err, &sm))
	require.Equal(t, expected, sm.Expected)
	require.Equal(t, actual, sm.Actual)
	require.Empty(t, f.sentTxs(), "a reverting simulation must not send a tx")

	// StaleKeyVersion args survive through CreateJob as well.
	f.onCall = func(_ common.Address, _ []byte, _ string) ([]byte, []byte) {
		return nil, append(hexutil.MustDecode("0x26a17c38"), append(word(1), word(2)...)...)
	}
	jobID, txHash, err := jobs.CreateJob(t.Context(), common.HexToAddress("0x02"), 1, ScopeHash(nil), ScopeHash(nil), 1)
	require.Nil(t, jobID)
	require.Empty(t, txHash)
	var sk *ErrStaleKeyVersion
	require.True(t, errors.As(err, &sk))
	require.Equal(t, uint32(2), sk.Current)

	// Accept↔cancel race seen at simulation time.
	f.onCall = func(_ common.Address, _ []byte, _ string) ([]byte, []byte) {
		return nil, hexutil.MustDecode("0xd76ebd0f")
	}
	_, err = jobs.AcceptJob(t.Context(), big.NewInt(1))
	require.ErrorIs(t, err, ErrJobNotOpen)
	require.Empty(t, f.sentTxs())
}

func TestEmbassySimulation_TransportErrorIsNotRevert(t *testing.T) {
	f := &embassyFakeRPC{callErrNoData: true}
	_, jobs := newTestEmbassyClients(t, f)
	_, err := jobs.CancelJob(t.Context(), big.NewInt(1))
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrContractRevert)
	require.Empty(t, f.sentTxs())
}

func TestEmbassyMinedRevert_ReplaysReason(t *testing.T) {
	f := &embassyFakeRPC{
		receiptStatus: "0x0",
		onCall: func(_ common.Address, _ []byte, block string) ([]byte, []byte) {
			if block == "latest" {
				return nil, nil // simulation passes…
			}
			return nil, hexutil.MustDecode("0xd76ebd0f") // …but a cancel landed first
		},
	}
	_, jobs := newTestEmbassyClients(t, f)
	txHash, err := jobs.AcceptJob(t.Context(), big.NewInt(7))
	require.NotEmpty(t, txHash)
	require.ErrorIs(t, err, ErrTxReverted)
	require.ErrorIs(t, err, ErrJobNotOpen)
	calls := f.callLog()
	require.Equal(t, "0x1", calls[len(calls)-1].block, "replay must run at the receipt block")
}

func TestEmbassyCreateJob_ReturnsJobIDFromReceipt(t *testing.T) {
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	f := &embassyFakeRPC{}
	_, jobs := newTestEmbassyClients(t, f)

	wantID := ComputeJobID(big.NewInt(10143), testJobsAddr, jobs.From(), 0)
	created := eventLog(t, true, "JobCreated",
		[]common.Hash{common.BigToHash(wantID), addrTopic(jobs.From()), addrTopic(B)},
		uint32(1), uint32(4), ScopeHash(nil), ScopeHash(nil), uint32(512))
	created.Address = testJobsAddr
	// A JobCreated-shaped log from another contract must be ignored.
	spoof := created
	spoof.Address = common.HexToAddress("0x00000000000000000000000000000000000000ff")
	spoof.Topics = []common.Hash{TopicJobCreated, common.BigToHash(big.NewInt(1)), addrTopic(jobs.From()), addrTopic(B)}
	f.receiptLogs = []*types.Log{&spoof, &created}

	jobID, txHash, err := jobs.CreateJob(t.Context(), B, 4, Keccak256Hash([]byte("p")), Keccak256Hash([]byte("b")), 512)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(txHash, "0x"))
	require.Zero(t, wantID.Cmp(jobID))

	// No matching log → explicit error, tx hash still returned.
	f.receiptLogs = []*types.Log{&spoof}
	jobID, txHash, err = jobs.CreateJob(t.Context(), B, 4, Keccak256Hash([]byte("p")), Keccak256Hash([]byte("b")), 512)
	require.ErrorIs(t, err, ErrJobCreatedLogMissing)
	require.Nil(t, jobID)
	require.NotEmpty(t, txHash)
}

func TestEmbassyRegistry_ClientSideValidation(t *testing.T) {
	f := &embassyFakeRPC{}
	reg, _ := newTestEmbassyClients(t, f)
	key := Keccak256Hash([]byte("k"))
	ctx := t.Context()

	sig := make([]byte, 65)
	auth := OwnerAuth{Owner: common.HexToAddress("0x3333333333333333333333333333333333333333"), Deadline: big.NewInt(1), Signature: sig}
	_, err := reg.Register(ctx, [32]byte{}, "https://a", "A", auth)
	require.ErrorIs(t, err, ErrZeroEncKey)
	_, err = reg.Register(ctx, key, "", "A", auth)
	require.ErrorIs(t, err, ErrInvalidEndpoint)
	_, err = reg.Register(ctx, key, "https://"+strings.Repeat("e", EmbassyMaxEndpointBytes-7), "A", auth)
	require.ErrorIs(t, err, ErrInvalidEndpoint)
	_, err = reg.Register(ctx, key, "https://a", "", auth)
	require.ErrorIs(t, err, ErrInvalidDisplayName)
	// v2 owner rules (ADR-K01), checked before any RPC.
	_, err = reg.Register(ctx, key, "https://a", "A", OwnerAuth{Deadline: big.NewInt(1), Signature: sig})
	require.ErrorIs(t, err, ErrZeroOwner)
	_, err = reg.Register(ctx, key, "https://a", "A", OwnerAuth{Owner: reg.From(), Deadline: big.NewInt(1), Signature: sig})
	require.ErrorIs(t, err, ErrOwnerIsOperator)
	_, err = reg.Register(ctx, key, "https://a", "A", OwnerAuth{Owner: auth.Owner, Signature: sig})
	require.ErrorIs(t, err, ErrSignatureExpired)
	_, err = reg.Register(ctx, key, "https://a", "A", OwnerAuth{Owner: auth.Owner, Deadline: big.NewInt(1), Signature: sig[:64]})
	require.ErrorIs(t, err, ErrInvalidSignature)
	_, err = reg.SetOfficer(ctx, reg.From(), true, auth)
	require.ErrorIs(t, err, ErrInvalidOfficer)
	_, err = reg.SetOfficer(ctx, common.Address{}, true, auth)
	require.ErrorIs(t, err, ErrInvalidOfficer)
	_, err = reg.FreezeNode(ctx, common.Address{}, auth)
	require.ErrorIs(t, err, ErrUnknownNode)
	_, err = reg.UpdateDisplayName(ctx, strings.Repeat("n", EmbassyMaxDisplayNameBytes+1))
	require.ErrorIs(t, err, ErrInvalidDisplayName)
	_, err = reg.UpdateEndpoint(ctx, strings.Repeat("e", EmbassyMaxEndpointBytes+1))
	require.ErrorIs(t, err, ErrInvalidEndpoint)
	_, err = reg.RotateKey(ctx, [32]byte{}, false)
	require.ErrorIs(t, err, ErrZeroEncKey)
	// Control bytes (< 0x20, 0x7F) are rejected like the contract does.
	_, err = reg.UpdateEndpoint(ctx, "https://a\n")
	require.ErrorIs(t, err, ErrInvalidEndpoint)
	_, err = reg.UpdateDisplayName(ctx, "Ac\x7fme")
	require.ErrorIs(t, err, ErrInvalidDisplayName)
	_, err = reg.Register(ctx, key, "https://a", "A\tB", auth)
	require.ErrorIs(t, err, ErrInvalidDisplayName)
	require.Empty(t, f.callLog(), "client-side validation must not reach the RPC")

	// Limits are inclusive: exactly 256 / 64 bytes are accepted.
	_, err = reg.Register(ctx, key, "https://"+strings.Repeat("e", EmbassyMaxEndpointBytes-8), strings.Repeat("n", EmbassyMaxDisplayNameBytes), auth)
	require.NoError(t, err)
	// Non-ASCII UTF-8 is not a control byte.
	_, err = reg.UpdateDisplayName(ctx, "Çukurova Üniversitesi")
	require.NoError(t, err)
}

func TestNewEmbassyClients_Validation(t *testing.T) {
	const secretLooking = "not-a-key-0123456789"
	for _, ctor := range []func(string, string, string, int64) error{
		func(u, a, k string, c int64) error { _, err := NewEmbassyRegistryClient(u, a, k, c); return err },
		func(u, a, k string, c int64) error { _, err := NewEmbassyJobsClient(u, a, k, c); return err },
	} {
		require.Error(t, ctor("", testJobsAddr.Hex(), testKeyHex, 1))
		require.Error(t, ctor("http://localhost:1", "", testKeyHex, 1))
		require.Error(t, ctor("http://localhost:1", testJobsAddr.Hex(), "", 1))
		err := ctor("http://localhost:1", testJobsAddr.Hex(), secretLooking, 1)
		require.Error(t, err)
		require.NotContains(t, err.Error(), secretLooking) // never echo the key
		err = ctor("http://localhost:1", "0xnot-an-address", testKeyHex, 1)
		require.Error(t, err)
		require.NotContains(t, err.Error(), testKeyHex)
		require.Error(t, ctor("http://localhost:1", testJobsAddr.Hex(), testKeyHex, 0))
	}
}

func TestEmbassyReads(t *testing.T) {
	A := common.HexToAddress("0x1111111111111111111111111111111111111111")
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	h1, h2, h3 := Keccak256Hash([]byte("1")), Keccak256Hash([]byte("2")), Keccak256Hash([]byte("3"))
	id := big.NewInt(99)

	f := &embassyFakeRPC{}
	f.onCall = func(_ common.Address, input []byte, _ string) ([]byte, []byte) {
		var out []byte
		var err error
		switch hex.EncodeToString(input[:4]) {
		case "189a5a17": // nodes(address)
			out, err = embassyRegistryABI.Methods["nodes"].Outputs.Pack(h1, uint32(3), true, false, uint64(1700000000), "https://a", "Acme")
		case "9f8a13d7": // isActive(address)
			out, err = embassyRegistryABI.Methods["isActive"].Outputs.Pack(true)
		case "b73f4877": // keyVersionOf(address)
			out, err = embassyRegistryABI.Methods["keyVersionOf"].Outputs.Pack(uint32(7))
		case "a673630c": // links(address,address)
			out, err = embassyJobsABI.Methods["links"].Outputs.Pack(uint8(1), uint8(2), uint32(4), h1, h2, h3)
		case "180aedf3": // jobs(uint256)
			out, err = embassyJobsABI.Methods["jobs"].Outputs.Pack(A, uint8(2), uint32(4), uint32(3), B, h1, h2)
		case "7d1e5aba": // revokedAtVersion(address,address)
			out, err = embassyJobsABI.Methods["revokedAtVersion"].Outputs.Pack(uint32(5))
		case "9c90b443": // senderNonce(address)
			out, err = embassyJobsABI.Methods["senderNonce"].Outputs.Pack(uint64(12))
		default:
			return nil, hexutil.MustDecode("0xdeadbeef")
		}
		if err != nil {
			panic(err)
		}
		return out, nil
	}
	reg, jobs := newTestEmbassyClients(t, f)
	ctx := t.Context()

	node, err := reg.Node(ctx, A)
	require.NoError(t, err)
	require.Equal(t, EmbassyNode{EncPubKey: h1, KeyVersion: 3, Active: true, UpdatedAt: 1700000000, BlobEndpoint: "https://a", DisplayName: "Acme"}, node)

	active, err := reg.IsActive(ctx, A)
	require.NoError(t, err)
	require.True(t, active)

	kv, err := reg.KeyVersionOf(ctx, A)
	require.NoError(t, err)
	require.Equal(t, uint32(7), kv)

	link, err := jobs.Link(ctx, A, B)
	require.NoError(t, err)
	require.Equal(t, EmbassyLink{State: LinkStateActive, Pending: PendingCountered, Version: 4, PendingScopeHash: h1, AgreedScopeHash: h2, GrantScopeHash: h3}, link)
	require.Equal(t, "active", link.State.String())
	require.Equal(t, "countered", link.Pending.String())

	job, err := jobs.Job(ctx, id)
	require.NoError(t, err)
	require.Equal(t, EmbassyJob{From: A, State: JobStateAccepted, LinkVersion: 4, ToKeyVersion: 3, To: B, PayloadHash: h1, ResultHash: h2}, job)
	require.Equal(t, "accepted", job.State.String())

	nonce, err := jobs.SenderNonce(ctx, A)
	require.NoError(t, err)
	require.Equal(t, uint64(12), nonce)

	revokedAt, err := jobs.RevokedAtVersion(ctx, A, B)
	require.NoError(t, err)
	require.Equal(t, uint32(5), revokedAt)

	// Read calldata is exactly selector + args.
	calls := f.callLog()
	require.Equal(t, hexWords("a673630c", wAddr(A), wAddr(B)), hex.EncodeToString(calls[3].input))
	require.Equal(t, hexWords("180aedf3", wUint(99)), hex.EncodeToString(calls[4].input))
	require.Equal(t, hexWords("7d1e5aba", wAddr(A), wAddr(B)), hex.EncodeToString(calls[6].input))
}
