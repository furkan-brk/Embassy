package chain

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// freshKeyHex returns a throwaway key unique to the calling test, so the
// process-wide signer registry can't carry nonce state between tests.
func freshKeyHex(t *testing.T) string {
	t.Helper()
	k, err := crypto.GenerateKey()
	require.NoError(t, err)
	return common.Bytes2Hex(crypto.FromECDSA(k))
}

// nonceFakeRPC is a JSON-RPC server that records the nonce of every raw tx it
// receives. pendingNonce is what eth_getTransactionCount reports — held fixed
// to model an RPC whose pending view lags behind rapid back-to-back sends.
type nonceFakeRPC struct {
	pendingNonce  atomic.Uint64
	failSend      atomic.Bool
	receiptStatus atomic.Value // string, "0x1" or "0x0"; default "0x1"
	neverMine     atomic.Bool
	callWord      atomic.Int64 // value returned by eth_call

	mu     sync.Mutex
	nonces []uint64
}

func (f *nonceFakeRPC) sentNonces() []uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]uint64(nil), f.nonces...)
}

func (f *nonceFakeRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(result string) {
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
	}
	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		reply(fmt.Sprintf(`"0x%x"`, f.pendingNonce.Load()))
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_sendRawTransaction":
		if f.failSend.Load() {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"txpool is full"}}`, req.ID)
			return
		}
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		b, err := hexutil.Decode(raw)
		if err == nil {
			var tx types.Transaction
			if tx.UnmarshalBinary(b) == nil {
				f.mu.Lock()
				f.nonces = append(f.nonces, tx.Nonce())
				f.mu.Unlock()
			}
		}
		reply(`"0x0000000000000000000000000000000000000000000000000000000000000001"`)
	case "eth_call":
		reply(`"0x` + fmt.Sprintf("%064x", f.callWord.Load()) + `"`)
	case "eth_getTransactionReceipt":
		if f.neverMine.Load() {
			reply(`null`)
			return
		}
		status, _ := f.receiptStatus.Load().(string)
		if status == "" {
			status = "0x1"
		}
		reply(`{"status":"` + status + `","transactionHash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func (f *nonceFakeRPC) start(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	return srv.URL
}

const testContract = "0x000000000000000000000000000000000000dEaD"

func TestSignerFor_SameKeySameInstance(t *testing.T) {
	keyHex := freshKeyHex(t)
	url := (&nonceFakeRPC{}).start(t)

	reg, err := NewRegistryClient(url, testContract, keyHex, 10143)
	require.NoError(t, err)
	cred, err := NewCreditsClient(url, testContract, keyHex, 10143)
	require.NoError(t, err)
	cb, err := NewCaseBridgeClient(url, testContract, keyHex, 10143)
	require.NoError(t, err)
	require.Same(t, reg.signer, cred.signer)
	require.Same(t, reg.signer, cb.signer)

	// A different chain is a different account namespace → different signer.
	other, err := NewRegistryClient(url, testContract, keyHex, 1)
	require.NoError(t, err)
	require.NotSame(t, reg.signer, other.signer)

	// A different key → different signer.
	diff, err := NewRegistryClient(url, testContract, freshKeyHex(t), 10143)
	require.NoError(t, err)
	require.NotSame(t, reg.signer, diff.signer)
}

// Two different clients sharing one key must never hand out the same nonce,
// even when the RPC's pending nonce lags (stays fixed) under rapid sends.
func TestSharedSigner_ConcurrentSendsAcrossClients(t *testing.T) {
	keyHex := freshKeyHex(t)
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(4)
	url := f.start(t)

	reg, err := NewRegistryClient(url, testContract, keyHex, 10143)
	require.NoError(t, err)
	cred, err := NewCreditsClient(url, testContract, keyHex, 10143)
	require.NoError(t, err)

	const perClient = 10
	var wg sync.WaitGroup
	errs := make(chan error, 2*perClient)
	for i := 0; i < perClient; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			_, err := reg.RegisterAgent(t.Context(), uint64(i),
				Keccak256Hash([]byte("p")), Keccak256Hash([]byte("i")))
			errs <- err
		}(i)
		go func() {
			defer wg.Done()
			_, err := cred.SpendCredits(t.Context(), testWallet, 1, "tool")
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	nonces := f.sentNonces()
	require.Len(t, nonces, 2*perClient)
	sort.Slice(nonces, func(i, j int) bool { return nonces[i] < nonces[j] })
	for i, n := range nonces {
		require.Equal(t, uint64(4+i), n, "nonces must be unique and contiguous: %v", nonces)
	}
}

// An RPC that has seen transactions from elsewhere (pending ahead of local)
// wins over the local counter.
func TestSharedSigner_PendingAheadOfLocalWins(t *testing.T) {
	keyHex := freshKeyHex(t)
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(2)
	reg, err := NewRegistryClient(f.start(t), testContract, keyHex, 10143)
	require.NoError(t, err)

	h := Keccak256Hash([]byte("x"))
	_, err = reg.RegisterAgent(t.Context(), 1, h, h)
	require.NoError(t, err)
	f.pendingNonce.Store(10) // someone else sent 7 txs with this key
	_, err = reg.RegisterAgent(t.Context(), 2, h, h)
	require.NoError(t, err)

	require.Equal(t, []uint64{2, 10}, f.sentNonces())
}

// A failed send must drop local tracking so the next call re-reads the RPC's
// pending nonce instead of skipping ahead and leaving a nonce gap.
func TestSharedSigner_SendErrorResetsNonceTracking(t *testing.T) {
	keyHex := freshKeyHex(t)
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(5)
	reg, err := NewRegistryClient(f.start(t), testContract, keyHex, 10143)
	require.NoError(t, err)
	h := Keccak256Hash([]byte("x"))

	// Pending stays at 5 (lagging RPC); local tracking advances to 5, 6.
	_, err = reg.RegisterAgent(t.Context(), 1, h, h)
	require.NoError(t, err)
	_, err = reg.RegisterAgent(t.Context(), 2, h, h)
	require.NoError(t, err)

	f.failSend.Store(true)
	_, err = reg.RegisterAgent(t.Context(), 3, h, h)
	require.Error(t, err)
	require.NotContains(t, err.Error(), keyHex) // never echo key material
	f.failSend.Store(false)

	// Without the reset, local next (7) would win over pending (5).
	_, err = reg.RegisterAgent(t.Context(), 4, h, h)
	require.NoError(t, err)

	require.Equal(t, []uint64{5, 6, 5}, f.sentNonces())
}
