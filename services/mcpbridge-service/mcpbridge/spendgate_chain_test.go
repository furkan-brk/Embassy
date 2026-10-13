package mcpbridge

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/config"
	"github.com/stretchr/testify/require"
)

const gateContract = "0x000000000000000000000000000000000000dEaD"

type fakeWriter struct {
	hash string
	err  error
	got  []string
}

func (f *fakeWriter) SpendCredits(_ context.Context, wallet string, amount int64, reason string) (string, error) {
	f.got = append(f.got, wallet+"|"+reason)
	return f.hash, f.err
}

func gateCfg(contract string) *config.Config {
	return &config.Config{CreditsContract: contract, MonadRPCURL: "http://127.0.0.1:1", MonadChainID: 10143}
}

func TestNewSpendGate_NoContractIsLocal(t *testing.T) {
	var notified error
	g := NewSpendGate(gateCfg(""), &fakeWriter{}, func(_ *chain.CreditsClient, err error) { notified = err })
	require.Equal(t, "local", SpendGateMode(g))
	require.Error(t, notified)
}

// E9 #8: with a contract configured but no way to reach the chain worker the
// gate must NOT silently sign in-process — it degrades exactly like a failed
// client used to (local ledger), or refuses when chain metering is mandatory.
func TestNewSpendGate_ContractButNoWriter_FallsBackLocal(t *testing.T) {
	t.Setenv("MCPBRIDGE_REQUIRE_CHAIN_SPEND_GATE", "")
	g := NewSpendGate(gateCfg(gateContract), nil, nil)
	require.Equal(t, "local", SpendGateMode(g))
}

func TestNewSpendGate_ContractButNoWriter_FailsClosedWhenRequired(t *testing.T) {
	t.Setenv("MCPBRIDGE_REQUIRE_CHAIN_SPEND_GATE", "true")
	g := NewSpendGate(gateCfg(gateContract), nil, nil)
	require.Equal(t, "unavailable", SpendGateMode(g))
	_, err := g.Spend(t.Context(), "0xabc", 1, "tool")
	require.Error(t, err)
}

func TestNewSpendGate_ContractAndWriter_IsChainAndChargesThroughWriter(t *testing.T) {
	w := &fakeWriter{hash: "0xfeed"}
	var reader *chain.CreditsClient
	g := NewSpendGate(gateCfg(gateContract), w, func(c *chain.CreditsClient, _ error) { reader = c })
	require.Equal(t, "chain", SpendGateMode(g))
	require.NotNil(t, reader, "the balance pre-flight uses a key-less reader")

	hash, err := g.Spend(t.Context(), "0xabc", 2, "tool x")
	require.NoError(t, err)
	require.Equal(t, "0xfeed", hash)
	require.Equal(t, []string{"0xabc|tool x"}, w.got)
}

func TestChainSpendGate_ReceiptTimeoutWithHashIsPendingSuccess(t *testing.T) {
	g := chainSpendGate{w: &fakeWriter{hash: "0xfeed", err: chain.ErrReceiptTimeout}}
	hash, err := g.Spend(t.Context(), "0xabc", 1, "t")
	require.NoError(t, err)
	require.Equal(t, "0xfeed", hash)
}

func TestChainSpendGate_WriterErrorSurfaces(t *testing.T) {
	g := chainSpendGate{w: &fakeWriter{err: errors.New("chain: no answer from chain-tq in time")}}
	_, err := g.Spend(t.Context(), "0xabc", 1, "t")
	require.ErrorContains(t, err, "chain-tq")
}

// A reader holds no key: a charge attempted on it must fail loudly instead of
// panicking on a nil signer.
func TestCreditsReader_CannotSpend(t *testing.T) {
	r, err := chain.NewCreditsReader("http://127.0.0.1:1", gateContract)
	require.NoError(t, err)
	_, err = r.SpendCredits(t.Context(), "0x00000000000000000000000000000000000000aa", 1, "t")
	require.ErrorIs(t, err, chain.ErrNoSigner)
}

// The production writer: starting a chain-tq workflow must satisfy SpendWriter
// without this package importing Temporal.
var _ SpendWriter = (*chaintq.Client)(nil)
