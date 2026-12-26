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
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// Throwaway key for tests — NEVER a real registrar key.
const testKeyHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestKeccak256Hash_Vectors(t *testing.T) {
	// keccak256("") and keccak256("abc") — canonical vectors.
	require.Equal(t,
		"0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470",
		HashToHex(Keccak256Hash(nil)))
	require.Equal(t,
		"0x4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45",
		HashToHex(Keccak256Hash([]byte("abc"))))
}

func TestRegisterAgentCalldata_Golden(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(registryABIJSON))
	require.NoError(t, err)

	contentHash := Keccak256Hash([]byte("prompt"))
	imageHash := Keccak256Hash([]byte("image"))
	data, err := parsed.Pack("registerAgent", big.NewInt(42), contentHash, imageHash)
	require.NoError(t, err)

	// 4-byte selector = keccak("registerAgent(uint256,bytes32,bytes32)")[:4]
	selector := crypto.Keccak256([]byte("registerAgent(uint256,bytes32,bytes32)"))[:4]
	require.Equal(t, selector, data[:4])
	require.Len(t, data, 4+32*3)
	// arg1: uint256 agentId = 42, left-padded.
	require.Equal(t, "000000000000000000000000000000000000000000000000000000000000002a",
		hex.EncodeToString(data[4:36]))
	require.Equal(t, contentHash[:], data[36:68])
	require.Equal(t, imageHash[:], data[68:100])
}

// fakeRPC is a minimal JSON-RPC server speaking just enough Ethereum for
// RegistryClient end-to-end: chain id, nonce, gas, send, call, receipt.
type fakeRPC struct {
	mined        atomic.Bool
	receiptPolls atomic.Int32
	sentRawTx    atomic.Value // string
	registeredAt int64        // value returned by agents() calls
}

func (f *fakeRPC) handler(w http.ResponseWriter, r *http.Request) {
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
		reply(`"0x279f"`) // 10143
	case "eth_getTransactionCount":
		reply(`"0x7"`)
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`) // 1 gwei
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		f.sentRawTx.Store(raw)
		f.mined.Store(true)
		// Hash value is irrelevant — the client computes the hash locally.
		reply(`"0x0000000000000000000000000000000000000000000000000000000000000001"`)
	case "eth_call":
		// agents(uint256) → (address,bytes32,bytes32,uint256,bool)
		word := func(v int64) string { return fmt.Sprintf("%064x", v) }
		out := "0x" + word(0) + word(0) + word(0) + word(f.registeredAt) + word(0)
		reply(`"` + out + `"`)
	case "eth_getTransactionReceipt":
		f.receiptPolls.Add(1)
		if !f.mined.Load() {
			reply(`null`)
			return
		}
		reply(`{"status":"0x1","transactionHash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func newTestClient(t *testing.T, f *fakeRPC) *RegistryClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	c, err := NewRegistryClient(srv.URL, "0x000000000000000000000000000000000000dEaD", testKeyHex, 10143)
	require.NoError(t, err)
	return c
}

func TestNewRegistryClient_Validation(t *testing.T) {
	_, err := NewRegistryClient("", "0xdead", testKeyHex, 1)
	require.Error(t, err)
	_, err = NewRegistryClient("http://localhost:1", "0xdead", "not-a-key", 1)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "not-a-key") // never echo the key
}

func TestIsRegistered(t *testing.T) {
	f := &fakeRPC{registeredAt: 0}
	c := newTestClient(t, f)

	ok, err := c.IsRegistered(t.Context(), 42)
	require.NoError(t, err)
	require.False(t, ok)

	f.registeredAt = 1700000000
	ok, err = c.IsRegistered(t.Context(), 42)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestRegisterAgent_EndToEnd(t *testing.T) {
	f := &fakeRPC{}
	c := newTestClient(t, f)

	txHash, err := c.RegisterAgent(t.Context(), 42,
		Keccak256Hash([]byte("prompt")), Keccak256Hash([]byte("image")))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(txHash, "0x"))
	require.NotNil(t, f.sentRawTx.Load()) // a signed raw tx actually went out
	require.GreaterOrEqual(t, f.receiptPolls.Load(), int32(1))
}
