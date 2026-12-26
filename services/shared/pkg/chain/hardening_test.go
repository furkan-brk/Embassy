package chain

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// setVar overrides a package timing var for one test.
func setVar(t *testing.T, v *time.Duration, d time.Duration) {
	t.Helper()
	old := *v
	*v = d
	t.Cleanup(func() { *v = old })
}

// intercept wraps a fake RPC handler: hook sees each JSON-RPC method first
// and returns true if it fully handled the request.
func intercept(next http.HandlerFunc, hook func(method string, w http.ResponseWriter, r *http.Request) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Method string `json:"method"`
		}
		_ = json.Unmarshal(body, &req)
		if hook(req.Method, w, r) {
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next(w, r)
	}
}

// hang blocks until the client gives up (its request context is cancelled).
func hang(r *http.Request) { <-r.Context().Done() }

// H1: a tx that was "sent" but dropped leaves pending at its nonce forever;
// after signerReconcileAfter the signer must fall back to the RPC nonce.
func TestSigner_ReconcilesDroppedTx(t *testing.T) {
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(5) // never advances: every sent tx is "dropped"
	reg, err := NewRegistryClient(f.start(t), testContract, freshKeyHex(t), 10143)
	require.NoError(t, err)
	h := Keccak256Hash([]byte("x"))

	_, err = reg.RegisterAgent(t.Context(), 1, h, h) // nonce 5
	require.NoError(t, err)
	_, err = reg.RegisterAgent(t.Context(), 2, h, h) // within window: local 6 wins
	require.NoError(t, err)

	setVar(t, &signerReconcileAfter, 0) // window elapsed
	_, err = reg.RegisterAgent(t.Context(), 3, h, h)
	require.NoError(t, err)

	require.Equal(t, []uint64{5, 6, 5}, f.sentNonces())
}

// H2: a hung RPC holds the lock for at most signerRPCTimeout, and a waiter
// whose ctx ends gives up instead of blocking behind it.
func TestSigner_HungRPCDoesNotBlockWaiters(t *testing.T) {
	setVar(t, &signerRPCTimeout, 400*time.Millisecond)
	f := &nonceFakeRPC{}
	var hangNonce atomic.Bool
	hangNonce.Store(true)
	srv := httptest.NewServer(intercept(f.handler, func(m string, _ http.ResponseWriter, r *http.Request) bool {
		if m == "eth_getTransactionCount" && hangNonce.Load() {
			hang(r)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)

	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	s := signerFor(key, big.NewInt(10143))
	ec, err := dialRPC(srv.URL)
	require.NoError(t, err)
	to := common.HexToAddress(testContract)

	first := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := s.send(context.Background(), ec, to, 21000, nil)
		first <- err
	}()
	require.Eventually(t, func() bool { return len(s.sem) == 1 }, time.Second, 5*time.Millisecond)

	// A second caller with a short ctx returns promptly with ctx's error.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	waitStart := time.Now()
	_, err = s.send(ctx, ec, to, 21000, nil)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Less(t, time.Since(waitStart), 300*time.Millisecond)

	// The lock holder is released by signerRPCTimeout, not the 30s HTTP timeout.
	select {
	case err := <-first:
		require.Error(t, err)
		require.Less(t, time.Since(start), 3*time.Second)
	case <-time.After(5 * time.Second):
		t.Fatal("hung RPC kept the signer lock")
	}

	// And the lock is free again.
	hangNonce.Store(false)
	_, err = s.send(t.Context(), ec, to, 21000, nil)
	require.NoError(t, err)
}

// M1: a transport-level send failure is ambiguous — the error carries the tx
// hash and the nonce stays advanced (a later send must not reuse it).
func TestSigner_AmbiguousSendKeepsNonce(t *testing.T) {
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(5)
	var fail502 atomic.Bool
	fail502.Store(true)
	srv := httptest.NewServer(intercept(f.handler, func(m string, w http.ResponseWriter, _ *http.Request) bool {
		if m == "eth_sendRawTransaction" && fail502.Load() {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)
	keyHex := freshKeyHex(t)
	reg, err := NewRegistryClient(srv.URL, testContract, keyHex, 10143)
	require.NoError(t, err)
	h := Keccak256Hash([]byte("x"))

	_, err = reg.RegisterAgent(t.Context(), 1, h, h)
	var amb *ErrSendAmbiguous
	require.True(t, errors.As(err, &amb), "got %v", err)
	require.NotEqual(t, common.Hash{}, amb.TxHash)
	require.NotContains(t, err.Error(), keyHex)

	fail502.Store(false)
	_, err = reg.RegisterAgent(t.Context(), 2, h, h)
	require.NoError(t, err)
	require.Equal(t, []uint64{6}, f.sentNonces(), "nonce 5 may still land; must not be reused")
}

// M1: "already known" is the node saying this exact tx is in its pool.
func TestSigner_AlreadyKnownIsSuccess(t *testing.T) {
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(3)
	var once atomic.Bool
	srv := httptest.NewServer(intercept(f.handler, func(m string, w http.ResponseWriter, _ *http.Request) bool {
		if m == "eth_sendRawTransaction" && once.CompareAndSwap(false, true) {
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"already known"}}`)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)
	reg, err := NewRegistryClient(srv.URL, testContract, freshKeyHex(t), 10143)
	require.NoError(t, err)
	h := Keccak256Hash([]byte("x"))

	txHash, err := reg.RegisterAgent(t.Context(), 1, h, h)
	require.NoError(t, err)
	require.NotEmpty(t, txHash)
	_, err = reg.RegisterAgent(t.Context(), 2, h, h)
	require.NoError(t, err)
	require.Equal(t, []uint64{4}, f.sentNonces(), "nonce 3 was consumed by the known tx")
}

// M1: definitive JSON-RPC rejections still reset tracking (nonce too low).
func TestSigner_DefinitiveRejectionResets(t *testing.T) {
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(8)
	var reject atomic.Bool
	srv := httptest.NewServer(intercept(f.handler, func(m string, w http.ResponseWriter, _ *http.Request) bool {
		if m == "eth_sendRawTransaction" && reject.Load() {
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"nonce too low"}}`)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)
	reg, err := NewRegistryClient(srv.URL, testContract, freshKeyHex(t), 10143)
	require.NoError(t, err)
	h := Keccak256Hash([]byte("x"))

	_, err = reg.RegisterAgent(t.Context(), 1, h, h) // 8; local next = 9
	require.NoError(t, err)
	reject.Store(true)
	_, err = reg.RegisterAgent(t.Context(), 2, h, h)
	require.Error(t, err)
	var amb *ErrSendAmbiguous
	require.False(t, errors.As(err, &amb))
	reject.Store(false)
	_, err = reg.RegisterAgent(t.Context(), 3, h, h) // reset → pending 8
	require.NoError(t, err)
	require.Equal(t, []uint64{8, 8}, f.sentNonces())
}

// M1 through the Embassy path: an ambiguous send still reports the tx hash.
func TestEmbassyWrite_AmbiguousSendReturnsHash(t *testing.T) {
	f := &embassyFakeRPC{}
	srv := httptest.NewServer(intercept(f.handler, func(m string, w http.ResponseWriter, _ *http.Request) bool {
		if m == "eth_sendRawTransaction" {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)
	jobs, err := NewEmbassyJobsClient(srv.URL, testJobsAddr.Hex(), freshKeyHex(t), 10143)
	require.NoError(t, err)

	txHash, err := jobs.CancelJob(t.Context(), big.NewInt(1))
	var amb *ErrSendAmbiguous
	require.True(t, errors.As(err, &amb))
	require.Equal(t, amb.TxHash.Hex(), txHash)
}

// M2: a receipt call that hangs cannot outlive the wait window.
func TestWaitForReceipt_HungCallBounded(t *testing.T) {
	f := &nonceFakeRPC{}
	srv := httptest.NewServer(intercept(f.handler, func(m string, _ http.ResponseWriter, r *http.Request) bool {
		if m == "eth_getTransactionReceipt" {
			hang(r)
			return true
		}
		return false
	}))
	t.Cleanup(srv.Close)
	ec, err := dialRPC(srv.URL)
	require.NoError(t, err)

	start := time.Now()
	_, err = waitForReceipt(context.Background(), ec, common.HexToHash("0x01"), 200*time.Millisecond, 10*time.Millisecond)
	require.ErrorIs(t, err, ErrReceiptTimeout)
	require.Less(t, time.Since(start), 2*time.Second)

	// A cancelled parent ctx still reports the parent's error.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = waitForReceipt(ctx, ec, common.HexToHash("0x01"), time.Second, 10*time.Millisecond)
	require.ErrorIs(t, err, context.Canceled)
}

// M3: provider API keys in the RPC URL never reach error text.
func TestRedactRPCError(t *testing.T) {
	inner := context.DeadlineExceeded
	err := fmt.Errorf("chain: call: %w", &url.Error{Op: "Post", URL: "https://x/v1/SECRETKEY?key=SECRET2", Err: inner})
	red := redactRPCError(err)
	require.NotContains(t, red.Error(), "SECRETKEY")
	require.NotContains(t, red.Error(), "SECRET2")
	require.Contains(t, red.Error(), "https://x/<redacted>")
	require.ErrorIs(t, red, context.DeadlineExceeded)
	var ue *url.Error
	require.False(t, errors.As(red, &ue), "the URL must not be reachable by unwrapping")

	plain := errors.New("no url here")
	require.Same(t, plain, redactRPCError(plain))
	require.NoError(t, redactRPCError(nil))
}

func TestClients_TransportErrorsAreRedacted(t *testing.T) {
	// A server that drops every connection → *url.Error carrying the URL.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	t.Cleanup(srv.Close)
	rpcURL := srv.URL + "/v1/SECRETKEY?apikey=SECRET2"
	key := freshKeyHex(t)
	h := Keccak256Hash([]byte("x"))
	assertClean := func(err error) {
		t.Helper()
		require.Error(t, err)
		require.NotContains(t, err.Error(), "SECRETKEY")
		require.NotContains(t, err.Error(), "SECRET2")
		require.Contains(t, err.Error(), "/<redacted>", "error should still name the host")
	}

	reg, err := NewRegistryClient(rpcURL, testContract, key, 10143)
	require.NoError(t, err)
	_, err = reg.IsRegistered(t.Context(), 1)
	assertClean(err)
	_, err = reg.RegisterAgent(t.Context(), 1, h, h) // PendingNonceAt path
	assertClean(err)

	cred, err := NewCreditsClient(rpcURL, testContract, key, 10143)
	require.NoError(t, err)
	_, err = cred.BalanceOf(t.Context(), testWallet)
	assertClean(err)

	cb, err := NewCaseBridgeClient(rpcURL, testContract, key, 10143)
	require.NoError(t, err)
	_, err = cb.IsApproved(t.Context(), 1)
	assertClean(err)

	jobs, err := NewEmbassyJobsClient(rpcURL, testJobsAddr.Hex(), key, 10143)
	require.NoError(t, err)
	_, err = jobs.SenderNonce(t.Context(), common.Address{})
	assertClean(err)
	_, err = jobs.CancelJob(t.Context(), big.NewInt(1)) // simulation path
	assertClean(err)
}

// M4: client Parse* methods reject other contracts, removed logs and
// malformed address topics.
func TestEmbassyClientParse_AddressAndRemovedChecks(t *testing.T) {
	reg, jobs := newTestEmbassyClients(t, &embassyFakeRPC{})
	A := common.HexToAddress("0x1111111111111111111111111111111111111111")
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	id := common.BigToHash(big.NewInt(9))

	l := eventLog(t, true, "JobCreated", []common.Hash{id, addrTopic(A), addrTopic(B)},
		uint32(1), uint32(1), ScopeHash(nil), ScopeHash(nil), uint32(1))
	_, err := jobs.ParseJobCreated(l) // eventLog uses a foreign address
	require.ErrorIs(t, err, ErrLogWrongContract)

	l.Address = testJobsAddr
	ev, err := jobs.ParseJobCreated(l)
	require.NoError(t, err)
	require.Equal(t, A, ev.From)

	l.Removed = true
	_, err = jobs.ParseJobCreated(l)
	require.ErrorIs(t, err, ErrLogRemoved)

	// The registry client only accepts the registry address.
	nl := eventLog(t, false, "NodeDeregistered", []common.Hash{addrTopic(A)})
	nl.Address = testJobsAddr
	_, err = reg.ParseNodeDeregistered(nl)
	require.ErrorIs(t, err, ErrLogWrongContract)
	nl.Address = testRegistryAddr
	_, err = reg.ParseNodeDeregistered(nl)
	require.NoError(t, err)

	// Non-zero top 12 bytes in an address topic.
	dirty := addrTopic(A)
	dirty[0] = 0x01
	_, err = ParseLinkProposed(eventLog(t, true, "LinkProposed", []common.Hash{dirty, addrTopic(B)}, ScopeHash(nil)))
	require.ErrorIs(t, err, ErrUnexpectedLog)
	_, err = ParseJobAccepted(eventLog(t, true, "JobAccepted", []common.Hash{id, addrTopic(A), dirty}))
	require.ErrorIs(t, err, ErrUnexpectedLog)
	_, err = ParseNodeDeregistered(eventLog(t, false, "NodeDeregistered", []common.Hash{dirty}))
	require.ErrorIs(t, err, ErrUnexpectedLog)
	// A jobId topic may use all 32 bytes.
	big32 := common.HexToHash("0xff00000000000000000000000000000000000000000000000000000000000001")
	_, err = ParseJobAccepted(eventLog(t, true, "JobAccepted", []common.Hash{big32, addrTopic(A), addrTopic(B)}))
	require.NoError(t, err)
}

// M5: CreateJob rejects a JobCreated log naming another sender/recipient.
func TestEmbassyCreateJob_LogMustMatchCall(t *testing.T) {
	B := common.HexToAddress("0x2222222222222222222222222222222222222222")
	C := common.HexToAddress("0x3333333333333333333333333333333333333333")
	f := &embassyFakeRPC{}
	_, jobs := newTestEmbassyClients(t, f)
	mk := func(from, to common.Address) *types.Log {
		l := eventLog(t, true, "JobCreated",
			[]common.Hash{common.BigToHash(big.NewInt(1)), addrTopic(from), addrTopic(to)},
			uint32(1), uint32(1), ScopeHash(nil), ScopeHash(nil), uint32(1))
		l.Address = testJobsAddr
		return &l
	}

	f.receiptLogs = []*types.Log{mk(C, B)} // wrong sender
	id, txHash, err := jobs.CreateJob(t.Context(), B, 1, Keccak256Hash([]byte("p")), Keccak256Hash([]byte("b")), 1)
	require.ErrorIs(t, err, ErrJobCreatedLogMismatch)
	require.Nil(t, id)
	require.NotEmpty(t, txHash)

	f.receiptLogs = []*types.Log{mk(jobs.From(), C)} // wrong recipient
	_, _, err = jobs.CreateJob(t.Context(), B, 1, Keccak256Hash([]byte("p")), Keccak256Hash([]byte("b")), 1)
	require.ErrorIs(t, err, ErrJobCreatedLogMismatch)
}

// L1: strict scope hashing refuses invalid UTF-8 instead of mapping to U+FFFD.
func TestScopeHashStrict(t *testing.T) {
	_, err := ScopeHashStrict([]string{"ok/tool", "bad\xff"})
	require.ErrorIs(t, err, ErrInvalidScopeTool)
	// The lossy variant collides with the literal replacement character.
	require.Equal(t, ScopeHash([]string{"bad\xff"}), ScopeHash([]string{"bad�"}))

	got, err := ScopeHashStrict([]string{"hastane/randevu_sorgula", "crm/musteri_ara"})
	require.NoError(t, err)
	require.Equal(t, ScopeHash([]string{"crm/musteri_ara", "hastane/randevu_sorgula"}), got)
	got, err = ScopeHashStrict(nil)
	require.NoError(t, err)
	require.Equal(t, ScopeHash(nil), got)
}

// L2: checked job-id derivation rejects bad chain ids instead of panicking.
func TestComputeJobIDChecked(t *testing.T) {
	c, from := common.HexToAddress("0x01"), common.HexToAddress("0x02")
	for _, bad := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 256)} {
		_, err := ComputeJobIDChecked(bad, c, from, 0)
		require.Error(t, err)
	}
	got, err := ComputeJobIDChecked(big.NewInt(10143), c, from, 3)
	require.NoError(t, err)
	require.Zero(t, ComputeJobID(big.NewInt(10143), c, from, 3).Cmp(got))
	// The largest 256-bit value is accepted.
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	_, err = ComputeJobIDChecked(max, c, from, 0)
	require.NoError(t, err)
}

// L3: formatting a signer (or a client holding one) never prints the key.
func TestTxSigner_FormattingHidesKey(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	s := signerFor(key, big.NewInt(10143))
	keyHex := common.Bytes2Hex(crypto.FromECDSA(key))
	keyDec := key.D.String()

	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d"} {
		out := fmt.Sprintf(verb, s)
		require.NotContains(t, strings.ToLower(out), keyHex, verb)
		require.NotContains(t, out, keyDec, verb)
		require.Contains(t, out, s.from.Hex(), verb)
	}

	reg, err := NewRegistryClient("http://127.0.0.1:1", testContract, keyHex, 10143)
	require.NoError(t, err)
	for _, verb := range []string{"%v", "%+v", "%#v"} {
		out := fmt.Sprintf(verb, reg)
		require.NotContains(t, strings.ToLower(out), keyHex, verb)
		require.NotContains(t, out, keyDec, verb)
	}
}

// L4: a mined revert that consumed the whole gas limit is reported as
// out-of-gas (the per-method constant is too low).
func TestEmbassyMinedRevert_OutOfGas(t *testing.T) {
	f := &embassyFakeRPC{
		receiptStatus:  "0x0",
		receiptGasUsed: fmt.Sprintf("0x%x", embassyGasCancelJob),
	}
	_, jobs := newTestEmbassyClients(t, f)
	txHash, err := jobs.CancelJob(t.Context(), big.NewInt(1))
	require.NotEmpty(t, txHash)
	require.ErrorIs(t, err, ErrTxReverted)
	require.ErrorIs(t, err, ErrOutOfGas)

	// Below the limit: a plain revert, not out-of-gas.
	f.receiptGasUsed = "0x5208"
	_, err = jobs.CancelJob(t.Context(), big.NewInt(1))
	require.ErrorIs(t, err, ErrTxReverted)
	require.NotErrorIs(t, err, ErrOutOfGas)
}

// Monad needs more gas than the Hardhat-measured constants. The simulation must
// not be capped by them, and the sent limit must follow the RPC's estimate.
func TestEmbassyWrite_ConstantBelowChainCost(t *testing.T) {
	const monadEstimate = 106_878 // proposeLink on Monad testnet, 2026-12-19
	require.Greater(t, uint64(monadEstimate), uint64(embassyGasProposeLink))
	f := &embassyFakeRPC{estimateGas: fmt.Sprintf("0x%x", monadEstimate)}
	_, jobs := newTestEmbassyClients(t, f)

	_, err := jobs.ProposeLink(t.Context(), common.HexToAddress("0x2"), [32]byte{1})
	require.NoError(t, err)
	require.NotEmpty(t, f.calls)
	require.Zero(t, uint64(f.calls[0].gas), "simulation must carry no gas cap")
	require.Len(t, f.sent, 1)
	require.GreaterOrEqual(t, f.sent[0].Gas(), uint64(monadEstimate))
}
