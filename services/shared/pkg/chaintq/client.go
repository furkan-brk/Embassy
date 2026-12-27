// Starts chain writes from other services and waits for the result.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/temporalclient"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

var errNotConfigured = errors.New("chain: chain-tq client not configured")

// starter is the slice of client.Client the adapter uses (fakeable).
type starter interface {
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
}

// Client starts SpendWorkflow / AttestWorkflow and waits for the answer. It
// satisfies embassy's spend-write side and mcpbase.OnchainAttester without
// either package importing Temporal.
type Client struct {
	Temporal      starter
	PlatformQueue string        // where the (key-less) workflows run
	ChainQueue    string        // where the signing activity runs; empty = chain-tq
	Wait          time.Duration // 0 = DefaultWait
}

// ErrDisabled means chain writes are unavailable in this process because
// Temporal is off (USE_TEMPORAL=false). There is deliberately no in-process
// signing fallback: the wallet key lives only in cmd/chainworker.
var ErrDisabled = errors.New("chain writes need Temporal (USE_TEMPORAL=true): the wallet key is held only by the chain worker")

// Dial builds a Client from config, or returns (nil, err) when chain writes are
// unavailable. Callers must hand the result to an interface only when err == nil
// (a typed-nil *Client inside an interface would defeat their nil checks).
func Dial(cfg *config.Config) (*Client, error) {
	if !cfg.UseTemporal {
		return nil, ErrDisabled
	}
	tc, err := temporalclient.Dial(cfg)
	if err != nil {
		return nil, fmt.Errorf("chain: temporal dial: %w", err)
	}
	return NewClient(tc, cfg.TemporalPlatformQueue, cfg.TemporalChainQueue), nil
}

// NewClient wraps a real Temporal client.
func NewClient(c client.Client, platformQueue, chainQueue string) *Client {
	return &Client{Temporal: c, PlatformQueue: platformQueue, ChainQueue: chainQueue}
}

// SpendCredits charges amount credits on-chain through the chain worker.
// Same contract as chain.CreditsClient.SpendCredits as wrapped by embassy's
// chain gate: a receipt timeout is a pending SUCCESS (hash, nil) — the tool
// call already ran and is not rolled back.
func (c *Client) SpendCredits(ctx context.Context, wallet string, amount int64, reason string) (string, error) {
	if c == nil {
		return "", errNotConfigured
	}
	res, err := c.run(ctx, "chain-spend-"+uuid.NewString(), SpendWorkflow,
		SpendInput{Wallet: wallet, Amount: amount, Reason: reason, ChainQueue: c.ChainQueue})
	if err != nil {
		// An ambiguous send may still mine: watch it, and hand the caller the
		// typed error (*chain.ErrSendAmbiguous) so it can treat the charge as pending.
		var amb *chain.ErrSendAmbiguous
		if errors.As(err, &amb) {
			_ = c.StartReconcile(ctx, ReconcileSpend, amb.TxHash.Hex(), 0)
			return amb.TxHash.Hex(), err
		}
		return "", err
	}
	if res.Pending {
		_ = c.StartReconcile(ctx, ReconcileSpend, res.TxHash, 0)
	}
	return res.TxHash, nil
}

// RegisterAgreement anchors hash for case run id. A receipt timeout is an error
// (chain.ErrReceiptTimeout with the hash), exactly as before the move: AttestRun
// persists nothing unless the receipt was seen.
func (c *Client) RegisterAgreement(ctx context.Context, id uint, hash [32]byte, partyA, partyB common.Address) (string, error) {
	if c == nil {
		return "", errNotConfigured
	}
	res, err := c.run(ctx, fmt.Sprintf("chain-attest-%d-%s", id, uuid.NewString()), AttestWorkflow, AttestInput{
		ID: id, HashHex: hex.EncodeToString(hash[:]), PartyA: partyA.Hex(), PartyB: partyB.Hex(), ChainQueue: c.ChainQueue,
	})
	if err != nil {
		var amb *chain.ErrSendAmbiguous
		if errors.As(err, &amb) {
			_ = c.StartReconcile(ctx, ReconcileAttest, amb.TxHash.Hex(), id)
			return amb.TxHash.Hex(), err
		}
		return "", err
	}
	if res.Pending {
		_ = c.StartReconcile(ctx, ReconcileAttest, res.TxHash, id)
		return res.TxHash, chain.ErrReceiptTimeout
	}
	return res.TxHash, nil
}

func (c *Client) run(ctx context.Context, workflowID string, wf interface{}, in interface{}) (TxResult, error) {
	if c.Temporal == nil {
		return TxResult{}, errNotConfigured
	}
	wait := c.Wait
	if wait <= 0 {
		wait = DefaultWait
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()

	run, err := c.Temporal.ExecuteWorkflow(waitCtx, client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: c.PlatformQueue,
	}, wf, in)
	if err != nil {
		return TxResult{}, fmt.Errorf("chain: start %s: %w", workflowID, err)
	}
	var res TxResult
	if err := run.Get(waitCtx, &res); err != nil {
		return TxResult{}, unwrap(err, waitCtx)
	}
	return res, nil
}

// unwrap turns a workflow failure back into a plain error carrying the original
// message (revert reason, tx hash for ambiguous sends), and names a wait timeout.
func unwrap(err error, waitCtx context.Context) error {
	if waitCtx.Err() != nil {
		return fmt.Errorf("chain: no answer from chain-tq in time (workflow keeps running; a stale write is dropped by the activity's schedule-to-start timeout): %w", waitCtx.Err())
	}
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		if app.Type() == ErrTypeSendAmbiguous {
			var hash string
			if app.Details(&hash) == nil && hash != "" {
				return &chain.ErrSendAmbiguous{TxHash: common.HexToHash(hash), Err: errors.New(app.Message())}
			}
		}
		return errors.New(app.Message())
	}
	return err
}

// startWorkflow starts wf without waiting for it. A workflow that already runs
// (or ran) under the same ID is success: IDs are deterministic dedupe keys.
func (c *Client) startWorkflow(ctx context.Context, id string, wf interface{}, in interface{}) error {
	_, err := c.Temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:                                       id,
		TaskQueue:                                c.PlatformQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, wf, in)
	var already *serviceerror.WorkflowExecutionAlreadyStarted
	if errors.As(err, &already) {
		return nil
	}
	return err
}
