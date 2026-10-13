package chaintq

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// strictRPC is a JSON-RPC node that REJECTS what a real one rejects: a nonce
// that was already used ("nonce too low"). Its pending-nonce view is frozen at
// zero — a node that lags behind rapid sends — so only the signer's own
// bookkeeping can keep nonces unique.
type strictRPC struct {
	mu    sync.Mutex
	seen  map[uint64]bool
	order []uint64
	dups  int
}

func (f *strictRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(result string) { fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result) }
	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		reply(`"0x0"`)
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		b, _ := hexutil.Decode(raw)
		var tx types.Transaction
		if err := tx.UnmarshalBinary(b); err != nil {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"bad tx"}}`, req.ID)
			return
		}
		f.mu.Lock()
		if f.seen[tx.Nonce()] {
			f.dups++
			f.mu.Unlock()
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"nonce too low"}}`, req.ID)
			return
		}
		f.seen[tx.Nonce()] = true
		f.order = append(f.order, tx.Nonce())
		f.mu.Unlock()
		reply(`"` + tx.Hash().Hex() + `"`)
	case "eth_getTransactionReceipt":
		reply(`{"status":"0x1","transactionHash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

// E9 #8 acceptance: "paralel yük testinde nonce hatası yok". 50 concurrent
// spends and 20 concurrent attests share ONE key through the chain activities —
// what the chain worker does — and no tx may collide on a nonce.
func TestChainActivities_ParallelLoadNoNonceErrors(t *testing.T) {
	f := &strictRPC{seen: map[uint64]bool{}}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	defer srv.Close()

	k, err := crypto.GenerateKey()
	require.NoError(t, err)
	keyHex := common.Bytes2Hex(crypto.FromECDSA(k))
	const contract = "0x000000000000000000000000000000000000dEaD"

	credits, err := chain.NewCreditsClient(srv.URL, contract, keyHex, 10143)
	require.NoError(t, err)
	bridge, err := chain.NewCaseBridgeClient(srv.URL, contract, keyHex, 10143)
	require.NoError(t, err)
	a := &Activities{Credits: credits, CaseBridge: bridge}

	const spends, attests = 50, 20
	var wg sync.WaitGroup
	errs := make(chan error, spends+attests)
	for i := 0; i < spends; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := a.SpendCredits(t.Context(), SpendInput{Wallet: goodAddr, Amount: 1, Reason: "tool"})
			errs <- err
		}()
	}
	for i := 0; i < attests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := a.RegisterAgreement(t.Context(), AttestInput{
				ID: uint(i), HashHex: strings.Repeat("cd", 32), PartyA: goodAddr, PartyB: goodAddr})
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	require.Zero(t, f.dups, "a duplicate nonce reached the node")
	require.Len(t, f.order, spends+attests)
	sorted := append([]uint64(nil), f.order...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	for i, n := range sorted {
		require.Equal(t, uint64(i), n, "nonces must be contiguous: %v", sorted)
	}
}
