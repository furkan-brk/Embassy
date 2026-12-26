package chain

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

const testWallet = "0x70997970C51812dc3A010C7d01b50e0d17dc79C8"

// creditsFakeRPC is a minimal JSON-RPC server for CreditsClient: chain id,
// nonce, gas, send, receipt, and an eth_call that returns a single bool word
// (hasEnough) or a uint256 word (balanceOf) per callWord.
type creditsFakeRPC struct {
	mined     atomic.Bool
	sentRawTx atomic.Value // string
	callWord  int64        // value returned by eth_call (bool: 0/1, or balance)
}

func (f *creditsFakeRPC) handler(w http.ResponseWriter, r *http.Request) {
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
		reply(`"0x7"`)
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		f.sentRawTx.Store(raw)
		f.mined.Store(true)
		reply(`"0x0000000000000000000000000000000000000000000000000000000000000001"`)
	case "eth_call":
		reply(`"0x` + fmt.Sprintf("%064x", f.callWord) + `"`)
	case "eth_getTransactionReceipt":
		if !f.mined.Load() {
			reply(`null`)
			return
		}
		reply(`{"status":"0x1","transactionHash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func newTestCreditsClient(t *testing.T, f *creditsFakeRPC) *CreditsClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	c, err := NewCreditsClient(srv.URL, "0x000000000000000000000000000000000000dEaD", testKeyHex, 10143)
	require.NoError(t, err)
	return c
}

func TestSpendCreditsCalldata_Golden(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(creditsABIJSON))
	require.NoError(t, err)

	data, err := parsed.Pack("spendCredits", common.HexToAddress(testWallet), big.NewInt(5), "tool:weather")
	require.NoError(t, err)

	selector := crypto.Keccak256([]byte("spendCredits(address,uint256,string)"))[:4]
	require.Equal(t, selector, data[:4])
	require.Equal(t,
		"00000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8",
		hex.EncodeToString(data[4:36]))
	require.Equal(t,
		"0000000000000000000000000000000000000000000000000000000000000005",
		hex.EncodeToString(data[36:68]))
}

func TestHasEnough(t *testing.T) {
	f := &creditsFakeRPC{callWord: 1}
	c := newTestCreditsClient(t, f)
	ok, err := c.HasEnough(t.Context(), testWallet, 5)
	require.NoError(t, err)
	require.True(t, ok)

	f.callWord = 0
	ok, err = c.HasEnough(t.Context(), testWallet, 5)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestBalanceOf(t *testing.T) {
	f := &creditsFakeRPC{callWord: 42}
	c := newTestCreditsClient(t, f)
	bal, err := c.BalanceOf(t.Context(), testWallet)
	require.NoError(t, err)
	require.Equal(t, int64(42), bal)
}

func TestHasEnough_InvalidWallet(t *testing.T) {
	c := newTestCreditsClient(t, &creditsFakeRPC{})
	_, err := c.HasEnough(t.Context(), "not-an-address", 5)
	require.Error(t, err)
}

func TestSpendCredits_EndToEnd(t *testing.T) {
	f := &creditsFakeRPC{}
	c := newTestCreditsClient(t, f)
	txHash, err := c.SpendCredits(t.Context(), testWallet, 5, "tool:weather")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(txHash, "0x"))
	require.NotNil(t, f.sentRawTx.Load())
}

func TestNewCreditsClient_Validation(t *testing.T) {
	_, err := NewCreditsClient("", "0xdead", testKeyHex, 1)
	require.Error(t, err)
	_, err = NewCreditsClient("http://localhost:1", "0xdead", "not-a-key", 1)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "not-a-key")
}
