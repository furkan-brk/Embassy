package chaintq

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

const txHash = "0x00000000000000000000000000000000000000000000000000000000000000ab"

type fakeChecker struct {
	receipt   *types.Receipt
	finalized uint64
	err       error
}

func (f fakeChecker) Receipt(context.Context, common.Hash) (*types.Receipt, error) {
	return f.receipt, f.err
}
func (f fakeChecker) FinalizedBlock(context.Context) (uint64, error) { return f.finalized, f.err }

func receiptAt(block int64, status uint64) *types.Receipt {
	return &types.Receipt{BlockNumber: big.NewInt(block), Status: status}
}

func TestCheckTx_Classification(t *testing.T) {
	cases := []struct {
		name string
		c    fakeChecker
		want string
	}{
		{"unknown to the node", fakeChecker{}, TxNotFound},
		{"mined, not finalized", fakeChecker{receipt: receiptAt(10, types.ReceiptStatusSuccessful), finalized: 9}, TxUnfinal},
		{"finalized success", fakeChecker{receipt: receiptAt(10, types.ReceiptStatusSuccessful), finalized: 10}, TxSuccess},
		{"finalized revert", fakeChecker{receipt: receiptAt(10, types.ReceiptStatusFailed), finalized: 12}, TxReverted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (&Activities{Chain: tc.c}).CheckTx(t.Context(), CheckTxInput{TxHash: txHash})
			require.NoError(t, err)
			require.Equal(t, tc.want, got.State)
		})
	}
}

func TestCheckTx_ErrorsAndGuards(t *testing.T) {
	_, err := (&Activities{}).CheckTx(t.Context(), CheckTxInput{TxHash: txHash})
	require.Error(t, err, "no RPC configured")

	_, err = (&Activities{Chain: fakeChecker{}}).CheckTx(t.Context(), CheckTxInput{TxHash: "nope"})
	require.Error(t, err)
	var app *temporal.ApplicationError
	require.True(t, errors.As(err, &app) && app.NonRetryable(), "a malformed hash can never succeed on retry")

	_, err = (&Activities{Chain: fakeChecker{err: errors.New("rpc down")}}).CheckTx(t.Context(), CheckTxInput{TxHash: txHash})
	require.Error(t, err)
	require.False(t, errors.As(err, &app), "transient RPC errors stay retryable")
}

func TestApplySpend_RevertedAndDroppedUndoTheCharge(t *testing.T) {
	for _, outcome := range []string{OutcomeReverted, OutcomeDropped} {
		t.Run(outcome, func(t *testing.T) {
			db := testutil.NewTestDB(t)
			require.NoError(t, db.Create(&models.ToolCallLog{ToolSetSlug: "s", SpendTxRef: txHash, CreditCost: 3}).Error)
			require.NoError(t, db.Create(&models.ToolCallLog{ToolSetSlug: "s", SpendTxRef: "0xother", CreditCost: 3}).Error)
			a := &Activities{DB: db}
			in := ApplyInput{Kind: ReconcileSpend, TxHash: txHash, Outcome: outcome}

			require.NoError(t, a.ApplyReconcile(t.Context(), in))
			require.NoError(t, a.ApplyReconcile(t.Context(), in), "idempotent")

			var logs []models.ToolCallLog
			require.NoError(t, db.Order("id").Find(&logs).Error)
			require.Equal(t, "spend-failed", logs[0].SpendTxRef)
			require.EqualValues(t, 0, logs[0].CreditCost, "a failed charge stops counting against the toolset budget")
			require.Contains(t, logs[0].Error, txHash)
			require.Equal(t, "0xother", logs[1].SpendTxRef, "other calls untouched")
			require.EqualValues(t, 3, logs[1].CreditCost)
		})
	}
}

func TestApplySpend_VerifiedChangesNothing(t *testing.T) {
	db := testutil.NewTestDB(t)
	require.NoError(t, db.Create(&models.ToolCallLog{SpendTxRef: txHash, CreditCost: 3}).Error)
	require.NoError(t, (&Activities{DB: db}).ApplyReconcile(t.Context(), ApplyInput{Kind: ReconcileSpend, TxHash: txHash, Outcome: OutcomeVerified}))
	var l models.ToolCallLog
	require.NoError(t, db.First(&l).Error)
	require.Equal(t, txHash, l.SpendTxRef)
	require.EqualValues(t, 3, l.CreditCost)
}

func TestApplyAttest(t *testing.T) {
	seed := func(t *testing.T) (*Activities, uint, func() models.CaseRun) {
		db := testutil.NewTestDB(t)
		run := models.CaseRun{AttestTx: txHash, AttestHash: "ff"}
		require.NoError(t, db.Create(&run).Error)
		return &Activities{DB: db}, run.ID, func() models.CaseRun {
			var r models.CaseRun
			require.NoError(t, db.First(&r, run.ID).Error)
			return r
		}
	}
	t.Run("verified stamps attested_at once", func(t *testing.T) {
		a, id, get := seed(t)
		in := ApplyInput{Kind: ReconcileAttest, TxHash: txHash, RefID: id, Outcome: OutcomeVerified}
		require.NoError(t, a.ApplyReconcile(t.Context(), in))
		first := get()
		require.NotNil(t, first.AttestedAt)
		time.Sleep(5 * time.Millisecond)
		require.NoError(t, a.ApplyReconcile(t.Context(), in))
		require.True(t, first.AttestedAt.Equal(*get().AttestedAt), "replay must not move the timestamp")
	})
	t.Run("reverted clears the pending anchor", func(t *testing.T) {
		a, id, get := seed(t)
		require.NoError(t, a.ApplyReconcile(t.Context(), ApplyInput{Kind: ReconcileAttest, TxHash: txHash, RefID: id, Outcome: OutcomeReverted}))
		r := get()
		require.Empty(t, r.AttestTx)
		require.Empty(t, r.AttestHash)
		require.Nil(t, r.AttestedAt)
	})
	t.Run("a newer attestation is not clobbered by an old hash", func(t *testing.T) {
		a, id, get := seed(t)
		require.NoError(t, a.ApplyReconcile(t.Context(), ApplyInput{Kind: ReconcileAttest, TxHash: "0xold", RefID: id, Outcome: OutcomeReverted}))
		require.Equal(t, txHash, get().AttestTx)
	})
}

func TestApplyReconcile_UnknownKindAndNoDB(t *testing.T) {
	require.Error(t, (&Activities{}).ApplyReconcile(t.Context(), ApplyInput{Kind: ReconcileSpend}))
	require.Error(t, (&Activities{DB: testutil.NewTestDB(t)}).ApplyReconcile(t.Context(), ApplyInput{Kind: "bogus"}))
}

// ── workflow ────────────────────────────────────────────────────────────────

func reconcileEnv() *testsuite.TestWorkflowEnvironment {
	env := (&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment()
	env.RegisterWorkflow(ReconcileWorkflow)
	env.RegisterActivity(&Activities{})
	return env
}

func TestReconcileWorkflow_VerifiesOnceFinal(t *testing.T) {
	env := reconcileEnv()
	a := &Activities{}
	in := ReconcileInput{Kind: ReconcileSpend, TxHash: txHash}
	env.OnActivity(a.CheckTx, mock.Anything, CheckTxInput{TxHash: txHash}).Return(TxCheck{State: TxNotFound}, nil).Once()
	env.OnActivity(a.CheckTx, mock.Anything, CheckTxInput{TxHash: txHash}).Return(TxCheck{State: TxUnfinal, Block: 5}, nil).Once()
	env.OnActivity(a.CheckTx, mock.Anything, CheckTxInput{TxHash: txHash}).Return(TxCheck{State: TxSuccess, Block: 5}, nil).Once()
	env.OnActivity(a.ApplyReconcile, mock.Anything, ApplyInput{Kind: ReconcileSpend, TxHash: txHash, Outcome: OutcomeVerified}).Return(nil).Once()

	env.ExecuteWorkflow(ReconcileWorkflow, in)

	require.NoError(t, env.GetWorkflowError())
	var res ReconcileResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, OutcomeVerified, res.Outcome)
	env.AssertExpectations(t)
}

func TestReconcileWorkflow_RevertedIsRepaired(t *testing.T) {
	env := reconcileEnv()
	a := &Activities{}
	env.OnActivity(a.CheckTx, mock.Anything, mock.Anything).Return(TxCheck{State: TxReverted}, nil).Once()
	env.OnActivity(a.ApplyReconcile, mock.Anything, ApplyInput{Kind: ReconcileAttest, TxHash: txHash, RefID: 9, Outcome: OutcomeReverted}).Return(nil).Once()
	env.ExecuteWorkflow(ReconcileWorkflow, ReconcileInput{Kind: ReconcileAttest, TxHash: txHash, RefID: 9})
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestReconcileWorkflow_NeverMinedIsDroppedAfterDeadline(t *testing.T) {
	env := reconcileEnv()
	a := &Activities{}
	env.OnActivity(a.CheckTx, mock.Anything, mock.Anything).Return(TxCheck{State: TxNotFound}, nil)
	env.OnActivity(a.ApplyReconcile, mock.Anything, ApplyInput{Kind: ReconcileSpend, TxHash: txHash, Outcome: OutcomeDropped}).Return(nil).Once()

	env.ExecuteWorkflow(ReconcileWorkflow, ReconcileInput{Kind: ReconcileSpend, TxHash: txHash})

	require.NoError(t, env.GetWorkflowError())
	var res ReconcileResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, OutcomeDropped, res.Outcome)
	env.AssertExpectations(t)
}

func TestReconcileWorkflow_UnfinalizedAtDeadlineLeavesRowAlone(t *testing.T) {
	env := reconcileEnv()
	a := &Activities{}
	env.OnActivity(a.CheckTx, mock.Anything, mock.Anything).Return(TxCheck{State: TxUnfinal, Block: 7}, nil)

	env.ExecuteWorkflow(ReconcileWorkflow, ReconcileInput{Kind: ReconcileSpend, TxHash: txHash})

	require.NoError(t, env.GetWorkflowError())
	var res ReconcileResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, OutcomeUnconfirmed, res.Outcome)
	env.AssertNotCalled(t, "ApplyReconcile", mock.Anything, mock.Anything)
}

// ── client: pending / ambiguous writes start a reconcile ─────────────────────

func reconcileCalls(s *fakeStarter) []startCall {
	var out []startCall
	for _, c := range s.calls {
		if len(c.opts.ID) > 16 && c.opts.ID[:16] == "chain-reconcile-" {
			out = append(out, c)
		}
	}
	return out
}

func TestClientSpend_PendingStartsReconcile(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: txHash, Pending: true}}}
	hash, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")
	require.NoError(t, err)
	require.Equal(t, txHash, hash)

	rc := reconcileCalls(s)
	require.Len(t, rc, 1)
	require.Equal(t, "chain-reconcile-spend-"+txHash, rc[0].opts.ID)
	require.Equal(t, "platform-tq", rc[0].opts.TaskQueue)
	require.True(t, rc[0].opts.WorkflowExecutionErrorWhenAlreadyStarted)
	require.Equal(t, ReconcileInput{Kind: ReconcileSpend, TxHash: txHash, ChainQueue: "chain-tq"}, rc[0].args[0])
}

func TestClientSpend_ConfirmedDoesNotReconcile(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: txHash}}}
	_, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")
	require.NoError(t, err)
	require.Empty(t, reconcileCalls(s))
}

func TestClientSpend_AmbiguousSendIsTypedAndReconciled(t *testing.T) {
	appE := temporal.NewNonRetryableApplicationError("send outcome unknown", ErrTypeSendAmbiguous, nil, txHash)
	s := &fakeStarter{run: fakeRun{err: appE}}
	hash, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")

	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)
	require.Equal(t, txHash, amb.TxHash.Hex())
	require.Equal(t, txHash, hash)
	require.Len(t, reconcileCalls(s), 1)
}

func TestClientAttest_PendingAndAmbiguousReconcileWithRunID(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: txHash, Pending: true}}}
	_, err := newClient(s).RegisterAgreement(t.Context(), 7, [32]byte{1}, common.HexToAddress(goodAddr), common.HexToAddress(goodAddr))
	require.ErrorIs(t, err, chain.ErrReceiptTimeout)
	rc := reconcileCalls(s)
	require.Len(t, rc, 1)
	require.Equal(t, ReconcileInput{Kind: ReconcileAttest, TxHash: txHash, RefID: 7, ChainQueue: "chain-tq"}, rc[0].args[0])

	appE := temporal.NewNonRetryableApplicationError("send outcome unknown", ErrTypeSendAmbiguous, nil, txHash)
	s2 := &fakeStarter{run: fakeRun{err: appE}}
	hash, err := newClient(s2).RegisterAgreement(t.Context(), 8, [32]byte{1}, common.HexToAddress(goodAddr), common.HexToAddress(goodAddr))
	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)
	require.Equal(t, txHash, hash)
	require.Len(t, reconcileCalls(s2), 1)
}

func TestClient_ReconcileStartFailureNeverFailsTheWrite(t *testing.T) {
	s := &fakeStarter{run: fakeRun{res: TxResult{TxHash: txHash, Pending: true}}, reconcileErr: errors.New("temporal down")}
	hash, err := newClient(s).SpendCredits(t.Context(), goodAddr, 5, "tool")
	require.NoError(t, err, "the tool call already ran; a failed watch must not fail it")
	require.Equal(t, txHash, hash)
}

func TestClient_DuplicateReconcileIsSuccess(t *testing.T) {
	s := &fakeStarter{reconcileErr: &serviceerror.WorkflowExecutionAlreadyStarted{}}
	require.NoError(t, newClient(s).StartReconcile(t.Context(), ReconcileSpend, txHash, 0))
}
