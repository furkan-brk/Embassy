package chaintq

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

type fakeRun struct {
	client.WorkflowRun
	res   TxResult
	err   error
	block bool // Get waits for ctx
}

func (f fakeRun) Get(ctx context.Context, out interface{}) error {
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}
	if f.err != nil {
		return f.err
	}
	*(out.(*TxResult)) = f.res
	return nil
}

type startCall struct {
	opts client.StartWorkflowOptions
	args []interface{}
}

type fakeStarter struct {
	run      fakeRun
	startErr error
	gotOpts  client.StartWorkflowOptions // the FIRST start (the write workflow)
	gotArgs  []interface{}
	calls    []startCall // every start, including fire-and-forget reconciles
	// reconcileErr, when set, fails only workflows started under chain-reconcile-*.
	reconcileErr error
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, _ interface{}, args ...interface{}) (client.WorkflowRun, error) {
	if len(f.calls) == 0 {
		f.gotOpts, f.gotArgs = o, args
	}
	f.calls = append(f.calls, startCall{o, args})
	if strings.HasPrefix(o.ID, "chain-reconcile-") && f.reconcileErr != nil {
		return nil, f.reconcileErr
	}
	if f.startErr != nil {
		return nil, f.startErr
	}
	return f.run, nil
}

func newClient(s *fakeStarter) *Client {
	return &Client{Temporal: s, PlatformQueue: "platform-tq", ChainQueue: "chain-tq", Wait: time.Second}
}

func TestClientSpend_StartsOnPlatformQueueAndReturnsHash(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: "0xaa"}}}
	hash, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")
	require.NoError(t, err)
	require.Equal(t, "0xaa", hash)
	require.Equal(t, "platform-tq", s.gotOpts.TaskQueue)
	require.Contains(t, s.gotOpts.ID, "chain-spend-")
	in := s.gotArgs[0].(SpendInput)
	require.Equal(t, SpendInput{Wallet: goodAddr, Amount: 5, Reason: "tool", ChainQueue: "chain-tq"}, in)
}

// Pending spend = success, as chainSpendGate treated ErrReceiptTimeout before.
func TestClientSpend_PendingIsSuccess(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: "0xaa", Pending: true}}}
	hash, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")
	require.NoError(t, err)
	require.Equal(t, "0xaa", hash)
}

// Pending attest = error with the hash, as AttestRun saw ErrReceiptTimeout before.
func TestClientAttest_PendingIsReceiptTimeout(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: "0xbb", Pending: true}}}
	hash, err := newClient(s).RegisterAgreement(t.Context(), 7, [32]byte{1}, common.HexToAddress(goodAddr), common.HexToAddress(goodAddr))
	require.ErrorIs(t, err, chain.ErrReceiptTimeout)
	require.Equal(t, "0xbb", hash)
	in := s.gotArgs[0].(AttestInput)
	require.Equal(t, uint(7), in.ID)
	require.Len(t, in.HashHex, 64)
	require.Contains(t, s.gotOpts.ID, "chain-attest-7-")
}

func TestClient_WorkflowFailureKeepsOriginalMessage(t *testing.T) {
	appE := temporal.NewNonRetryableApplicationError("chain: spendCredits transaction reverted", ErrTypeTxFailed, nil)
	s := &fakeStarter{run: fakeRun{err: appE}}
	_, err := newClient(s).SpendCredits(t.Context(), goodAddr, 1, "x")
	require.EqualError(t, err, "chain: spendCredits transaction reverted")
}

func TestClient_StartErrorSurfaces(t *testing.T) {
	s := &fakeStarter{startErr: errors.New("temporal down")}
	_, err := newClient(s).SpendCredits(t.Context(), goodAddr, 1, "x")
	require.ErrorContains(t, err, "temporal down")
}

func TestClient_WaitTimeoutFailsFast(t *testing.T) {
	s := &fakeStarter{run: fakeRun{block: true}}
	c := newClient(s)
	c.Wait = 30 * time.Millisecond
	start := time.Now()
	_, err := c.SpendCredits(t.Context(), goodAddr, 1, "x")
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.ErrorContains(t, err, "chain-tq")
	require.Less(t, time.Since(start), time.Second)
}

func TestClient_NilIsNotConfigured(t *testing.T) {
	var c *Client
	_, err := c.SpendCredits(t.Context(), goodAddr, 1, "x")
	require.Error(t, err)
	_, err = (&Client{}).RegisterAgreement(t.Context(), 1, [32]byte{}, common.Address{}, common.Address{})
	require.Error(t, err)
}
