package chaintq

// live_test.go drives the chain-tq path (E9 #8) against a REAL Temporal server,
// a REAL chainworker and a real EVM chain (a local Hardhat node is enough). The
// unit tests cover the workflows with a fake signer; they cannot show that one
// wallet really signs every write without nonce collisions, or that a stopped
// chainworker fails fast instead of queueing a stale payment.
//
// Everything is env-gated, so plain `go test ./...` skips it. Setup (throwaway
// stack only — it spends credits):
//
//	chain:    cd contracts && npx hardhat node --hostname 0.0.0.0
//	          npm run deploy:local          # AgentTaleCredits, AgentRegistry, CaseBridgeConsensus
//	stack:    aipipelineworker (platform-tq) + chainworker (chain-tq), key = the deployer
//	wallet:   grantCredits(<CHAIN_LIVE_WALLET>, 10000, "live") as the deployer
//
//	CHAIN_LIVE_TEMPORAL=localhost:7233 CHAIN_LIVE_RPC=http://127.0.0.1:8545 \
//	CHAIN_LIVE_CREDITS=0x… CHAIN_LIVE_WALLET=0x… \
//	  go test ./pkg/chaintq -run Live -v
//
// TestLive_ChainWorkerDown additionally needs CHAIN_LIVE_DOWN=1 and the
// chainworker STOPPED when it starts.

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/client"
)

type liveEnv struct {
	cl     *Client
	reader *chain.CreditsClient
	wallet string
}

func liveSetup(t *testing.T) liveEnv {
	t.Helper()
	addr, rpc, credits, wallet := os.Getenv("CHAIN_LIVE_TEMPORAL"), os.Getenv("CHAIN_LIVE_RPC"),
		os.Getenv("CHAIN_LIVE_CREDITS"), os.Getenv("CHAIN_LIVE_WALLET")
	if addr == "" || rpc == "" || credits == "" || wallet == "" {
		t.Skip("set CHAIN_LIVE_TEMPORAL, CHAIN_LIVE_RPC, CHAIN_LIVE_CREDITS, CHAIN_LIVE_WALLET (see file header)")
	}
	tc, err := client.Dial(client.Options{HostPort: addr})
	require.NoError(t, err)
	t.Cleanup(tc.Close)
	reader, err := chain.NewCreditsReader(rpc, credits)
	require.NoError(t, err)
	return liveEnv{cl: NewClient(tc, "platform-tq", "chain-tq"), reader: reader, wallet: wallet}
}

func (e liveEnv) balance(t *testing.T) int64 {
	t.Helper()
	b, err := e.reader.BalanceOf(context.Background(), e.wallet)
	require.NoError(t, err)
	return b
}

// One signer, many writers: a burst of concurrent spends must all land, each
// with its own transaction, and charge exactly once.
func TestLive_ParallelSpendsHaveNoNonceCollisionsAndChargeOnce(t *testing.T) {
	e := liveSetup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	start := e.balance(t)
	require.GreaterOrEqual(t, start, int64(60), "seed the wallet first (see file header)")

	// A single, observable spend first.
	hash, err := e.cl.SpendCredits(ctx, e.wallet, 3, "live single")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(hash, "0x"), "a transaction hash comes back: %q", hash)
	require.Equal(t, start-3, e.balance(t), "exactly one charge of 3 on-chain")

	const n = 50
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		hashes = map[string]bool{}
		errs   []error
	)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h, err := e.cl.SpendCredits(ctx, e.wallet, 1, "live burst")
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			hashes[h] = true
		}()
	}
	wg.Wait()

	require.Empty(t, errs, "no spend failed (nonce too low / replacement underpriced would show here)")
	require.Len(t, hashes, n, "every spend is its own transaction")
	require.Equal(t, start-3-n, e.balance(t), "each of the %d spends charged exactly once", n)
}

// The attestation path through the same signer.
func TestLive_AttestReturnsATransactionHash(t *testing.T) {
	e := liveSetup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var h [32]byte
	copy(h[:], []byte("e9-live-attest-"+time.Now().Format("150405.000000")))
	hash, err := e.cl.RegisterAgreement(ctx, uint(time.Now().Unix()%1_000_000), h,
		common.HexToAddress("0x00000000000000000000000000000000000000a1"),
		common.HexToAddress("0x00000000000000000000000000000000000000b2"))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(hash, "0x"), "attest tx hash: %q", hash)
}

// A stopped chainworker must fail the call quickly (ScheduleToStart) and — the
// money property — must not leave a payment queued that executes later.
func TestLive_ChainWorkerDownFailsFastAndLeavesNoStaleSpend(t *testing.T) {
	if os.Getenv("CHAIN_LIVE_DOWN") != "1" {
		t.Skip("set CHAIN_LIVE_DOWN=1 with the chainworker STOPPED")
	}
	e := liveSetup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	before := e.balance(t)

	began := time.Now()
	_, err := e.cl.SpendCredits(ctx, e.wallet, 7, "live worker down")
	took := time.Since(began)
	require.Error(t, err, "no chainworker: the spend must not report success")
	require.Less(t, took, 35*time.Second, "fails fast instead of hanging (ScheduleToStart ~20s)")
	require.Equal(t, before, e.balance(t), "nothing was charged")

	// Bring the worker back (the operator does), give it time to drain: the
	// abandoned payment must NOT execute now.
	t.Log("start the chainworker now; waiting 45s to prove no stale spend runs")
	time.Sleep(45 * time.Second)
	require.Equal(t, before, e.balance(t), "a payment abandoned while the worker was down is never applied later")
}
