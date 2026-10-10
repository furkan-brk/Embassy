package chain

import (
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func newTestCaseBridge(t *testing.T, f *nonceFakeRPC) *CaseBridgeClient {
	t.Helper()
	c, err := NewCaseBridgeClient(f.start(t), testContract, freshKeyHex(t), 10143)
	require.NoError(t, err)
	return c
}

func TestNewCaseBridgeClient_Validation(t *testing.T) {
	_, err := NewCaseBridgeClient("", testContract, testKeyHex, 1)
	require.Error(t, err)
	_, err = NewCaseBridgeClient("http://localhost:1", "not-an-address", testKeyHex, 1)
	require.Error(t, err)
	_, err = NewCaseBridgeClient("http://localhost:1", testContract, "not-a-key", 1)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "not-a-key") // never echo the key
}

func TestCaseBridgeCalldata_Golden(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(caseBridgeABIJSON))
	require.NoError(t, err)

	reg, err := parsed.Pack("registerAgreement", common.Big1, Keccak256Hash([]byte("a")),
		common.HexToAddress("0x01"), common.HexToAddress("0x02"))
	require.NoError(t, err)
	require.Equal(t, crypto.Keccak256([]byte("registerAgreement(uint256,bytes32,address,address)"))[:4], reg[:4])
	require.Len(t, reg, 4+32*4)

	sig, err := parsed.Pack("sign", common.Big1, []byte{0xaa})
	require.NoError(t, err)
	require.Equal(t, crypto.Keccak256([]byte("sign(uint256,bytes)"))[:4], sig[:4])
}

func TestCaseBridge_RegisterAndSign_EndToEnd(t *testing.T) {
	f := &nonceFakeRPC{}
	f.pendingNonce.Store(3)
	c := newTestCaseBridge(t, f)

	hash, err := c.RegisterAgreement(t.Context(), 7, Keccak256Hash([]byte("agreement")),
		common.HexToAddress("0x01"), common.HexToAddress("0x02"))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(hash, "0x"))

	hash, err = c.SignOnChain(t.Context(), 7, []byte{0x01, 0x02})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(hash, "0x"))

	// Both writes went through the shared signer with consecutive nonces.
	require.Equal(t, []uint64{3, 4}, f.sentNonces())
}

func TestCaseBridge_RevertedReceipt(t *testing.T) {
	f := &nonceFakeRPC{}
	f.receiptStatus.Store("0x0")
	c := newTestCaseBridge(t, f)

	hash, err := c.SignOnChain(t.Context(), 7, []byte{0x01})
	require.ErrorContains(t, err, "reverted")
	require.True(t, strings.HasPrefix(hash, "0x"), "hash is returned even on revert")
}

func TestCaseBridge_ReceiptTimeout(t *testing.T) {
	origTimeout, origPoll := caseBridgeReceiptTimeout, caseBridgePollInterval
	caseBridgeReceiptTimeout, caseBridgePollInterval = 50*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { caseBridgeReceiptTimeout, caseBridgePollInterval = origTimeout, origPoll })

	f := &nonceFakeRPC{}
	f.neverMine.Store(true)
	c := newTestCaseBridge(t, f)

	hash, err := c.RegisterAgreement(t.Context(), 1, Keccak256Hash(nil),
		common.HexToAddress("0x01"), common.HexToAddress("0x02"))
	require.ErrorIs(t, err, ErrReceiptTimeout)
	require.True(t, strings.HasPrefix(hash, "0x"), "hash is returned so the caller can treat it as pending")
}

func TestCaseBridge_SendErrorReturnsNoHash(t *testing.T) {
	f := &nonceFakeRPC{}
	f.failSend.Store(true)
	c := newTestCaseBridge(t, f)

	hash, err := c.SignOnChain(t.Context(), 1, []byte{0x01})
	require.Error(t, err)
	require.Empty(t, hash)
}

func TestCaseBridge_IsApproved(t *testing.T) {
	f := &nonceFakeRPC{}
	f.callWord.Store(1)
	c := newTestCaseBridge(t, f)
	ok, err := c.IsApproved(t.Context(), 1)
	require.NoError(t, err)
	require.True(t, ok)

	f.callWord.Store(0)
	ok, err = c.IsApproved(t.Context(), 1)
	require.NoError(t, err)
	require.False(t, ok)
}
