package chaintq

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

const goodAddr = "0x00000000000000000000000000000000000000aa"

type fakeCredits struct {
	hash string
	err  error
	n    int
}

func (f *fakeCredits) SpendCredits(context.Context, string, int64, string) (string, error) {
	f.n++
	return f.hash, f.err
}

type fakeBridge struct {
	hash string
	err  error
	gotH [32]byte
	n    int
}

func (f *fakeBridge) RegisterAgreement(_ context.Context, _ uint, h [32]byte, _, _ common.Address) (string, error) {
	f.n++
	f.gotH = h
	return f.hash, f.err
}

func appErr(t *testing.T, err error) *temporal.ApplicationError {
	t.Helper()
	var a *temporal.ApplicationError
	require.True(t, errors.As(err, &a), "want ApplicationError, got %T %v", err, err)
	require.True(t, a.NonRetryable(), "chain write errors must be non-retryable")
	return a
}

func TestSpend_Success(t *testing.T) {
	a := &Activities{Credits: &fakeCredits{hash: "0xabc"}}
	res, err := a.SpendCredits(t.Context(), SpendInput{Wallet: goodAddr, Amount: 3})
	require.NoError(t, err)
	require.Equal(t, TxResult{TxHash: "0xabc"}, res)
}

func TestSpend_ReceiptTimeoutIsPendingNotError(t *testing.T) {
	a := &Activities{Credits: &fakeCredits{hash: "0xabc", err: chain.ErrReceiptTimeout}}
	res, err := a.SpendCredits(t.Context(), SpendInput{})
	require.NoError(t, err)
	require.Equal(t, TxResult{TxHash: "0xabc", Pending: true}, res)
}

// A receipt timeout WITHOUT a hash carries nothing to reconcile with → error.
func TestSpend_ReceiptTimeoutWithoutHashIsError(t *testing.T) {
	a := &Activities{Credits: &fakeCredits{err: chain.ErrReceiptTimeout}}
	_, err := a.SpendCredits(t.Context(), SpendInput{})
	require.Equal(t, ErrTypeTxFailed, appErr(t, err).Type())
}

func TestSpend_AmbiguousSendKeepsHashInMessage(t *testing.T) {
	h := common.HexToHash("0x1234")
	amb := &chain.ErrSendAmbiguous{TxHash: h, Err: errors.New("timeout")}
	a := &Activities{Credits: &fakeCredits{err: amb}}
	_, err := a.SpendCredits(t.Context(), SpendInput{})
	ae := appErr(t, err)
	require.Equal(t, ErrTypeSendAmbiguous, ae.Type())
	require.Contains(t, ae.Message(), h.Hex(), "operator needs the hash to reconcile")
}

func TestSpend_RevertIsNonRetryableError(t *testing.T) {
	a := &Activities{Credits: &fakeCredits{hash: "0xabc", err: errors.New("chain: spendCredits transaction reverted")}}
	_, err := a.SpendCredits(t.Context(), SpendInput{})
	ae := appErr(t, err)
	require.Equal(t, ErrTypeTxFailed, ae.Type())
	require.Contains(t, ae.Message(), "reverted")
}

func TestSpend_NoWriterConfigured(t *testing.T) {
	_, err := (&Activities{}).SpendCredits(t.Context(), SpendInput{})
	require.Equal(t, ErrTypeNotConfigured, appErr(t, err).Type())
}

func TestAttest_PassesHashAndParties(t *testing.T) {
	b := &fakeBridge{hash: "0xdef"}
	a := &Activities{CaseBridge: b}
	hexHash := strings.Repeat("ab", 32)
	res, err := a.RegisterAgreement(t.Context(), AttestInput{ID: 9, HashHex: hexHash, PartyA: goodAddr, PartyB: goodAddr})
	require.NoError(t, err)
	require.Equal(t, "0xdef", res.TxHash)
	require.Equal(t, byte(0xab), b.gotH[0])
	require.Equal(t, byte(0xab), b.gotH[31])
}

func TestAttest_RejectsBadInputBeforeSending(t *testing.T) {
	b := &fakeBridge{}
	a := &Activities{CaseBridge: b}
	for name, in := range map[string]AttestInput{
		"short hash": {HashHex: "abcd", PartyA: goodAddr, PartyB: goodAddr},
		"not hex":    {HashHex: strings.Repeat("zz", 32), PartyA: goodAddr, PartyB: goodAddr},
		"bad party":  {HashHex: strings.Repeat("ab", 32), PartyA: "nope", PartyB: goodAddr},
	} {
		_, err := a.RegisterAgreement(t.Context(), in)
		require.Equal(t, ErrTypeTxFailed, appErr(t, err).Type(), name)
	}
	require.Zero(t, b.n, "nothing may be signed for invalid input")
}

func TestAttest_NoWriterConfigured(t *testing.T) {
	_, err := (&Activities{}).RegisterAgreement(t.Context(), AttestInput{})
	require.Equal(t, ErrTypeNotConfigured, appErr(t, err).Type())
}
