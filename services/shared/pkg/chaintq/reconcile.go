// Settles payments and attestations whose outcome was unknown.

package chaintq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gorm.io/gorm"
)

// Reconciliation (E9 #10). A write whose receipt did not arrive in time (or
// whose send outcome was ambiguous) leaves a tx hash nobody ever looked at
// again: a spend recorded as paid might have reverted, an attestation shown as
// anchored might never have mined. ReconcileWorkflow watches that hash until it
// is FINAL and then repairs the business row.

// Reconcile kinds.
const (
	ReconcileSpend  = "spend"
	ReconcileAttest = "attest"
)

// Outcomes a reconciliation can reach.
const (
	OutcomeVerified    = "verified"    // mined and finalized, status 1
	OutcomeReverted    = "reverted"    // mined and finalized, status 0
	OutcomeDropped     = "dropped"     // never mined within the deadline
	OutcomeUnconfirmed = "unconfirmed" // mined but not finalized in time: row left as is
)

// Tx states returned by CheckTx.
const (
	TxNotFound = "not_found"
	TxUnfinal  = "mined_unfinalized"
	TxSuccess  = "success"
	TxReverted = "reverted"

	// spendFailRef is ToolCallLog.SpendTxRef for a charge that did not happen
	// (the value the embassy executor writes when Spend errors).
	spendFailRef = "spend-failed"
)

const (
	reconcileDeadline    = 30 * time.Minute
	reconcileFirstPoll   = 15 * time.Second
	reconcileMaxInterval = 2 * time.Minute
)

// ReconcileInput names the hash to watch and the row it belongs to.
type ReconcileInput struct {
	Kind       string
	TxHash     string
	RefID      uint // attest: CaseRun id (spend rows are found by tx hash)
	ChainQueue string
}

// ReconcileResult is the workflow's answer.
type ReconcileResult struct {
	Outcome string
}

// CheckTxInput / TxCheck are the read activity's I/O.
type CheckTxInput struct{ TxHash string }

// TxCheck is what the chain says about a transaction.
type TxCheck struct {
	State string
	Block uint64
}

// ApplyInput is the repair activity's input.
type ApplyInput struct {
	Kind    string
	TxHash  string
	RefID   uint
	Outcome string
}

// TxChecker is the read-only slice of an RPC node CheckTx needs
// (chain.RPCLogSource satisfies it).
type TxChecker interface {
	Receipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
	FinalizedBlock(ctx context.Context) (uint64, error)
}

// CheckTx classifies a transaction. Success/reverted are only reported once
// the block is finalized, so a reorg can never flip a verdict already acted on.
func (a *Activities) CheckTx(ctx context.Context, in CheckTxInput) (TxCheck, error) {
	if a.Chain == nil {
		return TxCheck{}, notConfigured("tx checker (rpc)")
	}
	if !strings.HasPrefix(in.TxHash, "0x") || len(in.TxHash) != 66 {
		return TxCheck{}, temporal.NewNonRetryableApplicationError("check tx: malformed hash", ErrTypeTxFailed, nil)
	}
	r, err := a.Chain.Receipt(ctx, common.HexToHash(in.TxHash))
	if err != nil {
		return TxCheck{}, err // transient: Temporal retries
	}
	if r == nil {
		return TxCheck{State: TxNotFound}, nil
	}
	fin, err := a.Chain.FinalizedBlock(ctx)
	if err != nil {
		return TxCheck{}, err
	}
	block := r.BlockNumber.Uint64()
	switch {
	case block > fin:
		return TxCheck{State: TxUnfinal, Block: block}, nil
	case r.Status == types.ReceiptStatusSuccessful:
		return TxCheck{State: TxSuccess, Block: block}, nil
	default:
		return TxCheck{State: TxReverted, Block: block}, nil
	}
}

// ApplyReconcile writes the verdict back to the business row. Idempotent: it
// keys on the tx hash, so a retry or a replay changes nothing the second time.
func (a *Activities) ApplyReconcile(ctx context.Context, in ApplyInput) error {
	if a.DB == nil {
		return notConfigured("database")
	}
	db := a.DB.WithContext(ctx)
	switch in.Kind {
	case ReconcileSpend:
		return applySpend(db, in)
	case ReconcileAttest:
		return applyAttest(db, in)
	default:
		return temporal.NewNonRetryableApplicationError("reconcile: unknown kind "+in.Kind, ErrTypeTxFailed, nil)
	}
}

// applySpend: a charge that reverted or never mined did not take credits, so
// the call must stop counting against the toolset's budget (credit_cost = 0)
// and read as a failed spend, exactly what the executor writes when Spend errors.
func applySpend(db *gorm.DB, in ApplyInput) error {
	switch in.Outcome {
	case OutcomeReverted, OutcomeDropped:
		why := "spend reverted on-chain (tx " + in.TxHash + ")"
		if in.Outcome == OutcomeDropped {
			why = "spend never mined (tx " + in.TxHash + ")"
		}
		return db.Model(&models.ToolCallLog{}).
			Where("spend_tx_ref = ?", in.TxHash).
			Updates(map[string]any{"spend_tx_ref": spendFailRef, "credit_cost": 0, "error": why}).Error
	}
	return nil // verified: the row is already right
}

// applyAttest: verified stamps attested_at; reverted/dropped means the anchor
// does not exist, so the pending hash is cleared and the owner can attest again.
func applyAttest(db *gorm.DB, in ApplyInput) error {
	q := db.Model(&models.CaseRun{}).Where("id = ? AND attest_tx = ? AND attested_at IS NULL", in.RefID, in.TxHash)
	switch in.Outcome {
	case OutcomeVerified:
		return q.Update("attested_at", time.Now()).Error
	case OutcomeReverted, OutcomeDropped:
		return q.Updates(map[string]any{"attest_tx": "", "attest_hash": ""}).Error
	}
	return nil
}

func readCtx(ctx workflow.Context, chainQueue string) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		TaskQueue: chainQueueOrDefault(chainQueue),
		// The chain worker may be restarting; reads are safe to wait for.
		ScheduleToStartTimeout: 10 * time.Minute,
		StartToCloseTimeout:    30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: 2 * time.Second, BackoffCoefficient: 2, MaximumInterval: time.Minute, MaximumAttempts: 6,
		},
	})
}

// ReconcileWorkflow polls a transaction until it is final or the deadline
// passes, then repairs the row once. Workflow ID: chain-reconcile-<kind>-<hash>
// (a duplicate start for the same hash is rejected, so a retried caller is a no-op).
func ReconcileWorkflow(ctx workflow.Context, in ReconcileInput) (ReconcileResult, error) {
	var a *Activities
	deadline := workflow.Now(ctx).Add(reconcileDeadline)
	interval := reconcileFirstPoll
	outcome := ""

	for outcome == "" {
		var chk TxCheck
		if err := workflow.ExecuteActivity(readCtx(ctx, in.ChainQueue), a.CheckTx, CheckTxInput{TxHash: in.TxHash}).Get(ctx, &chk); err != nil {
			return ReconcileResult{}, err
		}
		switch chk.State {
		case TxSuccess:
			outcome = OutcomeVerified
		case TxReverted:
			outcome = OutcomeReverted
		}
		if outcome != "" {
			break
		}
		if !workflow.Now(ctx).Before(deadline) {
			outcome = OutcomeDropped
			if chk.State == TxUnfinal {
				outcome = OutcomeUnconfirmed
			}
			break
		}
		if err := workflow.Sleep(ctx, interval); err != nil {
			return ReconcileResult{}, err
		}
		if interval *= 2; interval > reconcileMaxInterval {
			interval = reconcileMaxInterval
		}
	}

	if outcome != OutcomeUnconfirmed {
		err := workflow.ExecuteActivity(readCtx(ctx, in.ChainQueue), a.ApplyReconcile,
			ApplyInput{Kind: in.Kind, TxHash: in.TxHash, RefID: in.RefID, Outcome: outcome}).Get(ctx, nil)
		if err != nil {
			return ReconcileResult{}, err
		}
	}
	return ReconcileResult{Outcome: outcome}, nil
}

// StartReconcile starts the watch for a hash, fire-and-forget. A duplicate
// (same kind+hash) is success. Failures are logged and returned; the caller's
// own result must not depend on it.
func (c *Client) StartReconcile(ctx context.Context, kind, txHash string, refID uint) error {
	if c == nil || c.Temporal == nil {
		return errNotConfigured
	}
	if txHash == "" {
		return errors.New("chain: reconcile needs a tx hash")
	}
	// Detached from the caller: its wait context may already be spent.
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	err := c.startWorkflow(sctx, "chain-reconcile-"+kind+"-"+txHash, ReconcileWorkflow,
		ReconcileInput{Kind: kind, TxHash: txHash, RefID: refID, ChainQueue: c.ChainQueue})
	if err != nil {
		log.Printf("[chaintq] reconcile %s %s not started: %v", kind, txHash, err)
		return fmt.Errorf("chain: start reconcile: %w", err)
	}
	return nil
}
