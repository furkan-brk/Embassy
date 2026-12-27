// Picks how a call is paid for: local credits, on-chain credits, or refused
// when neither works.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/config"
)

// SpendGateMode names the gate actually in use, so health output and logs can
// distinguish the intended mode from the effective one.
func SpendGateMode(g SpendGate) string {
	switch g.(type) {
	case chainSpendGate:
		return "chain"
	case LocalSpendGate:
		return "local"
	case unavailableSpendGate:
		return "unavailable"
	default:
		return "unknown"
	}
}

// unavailableSpendGate refuses every charged call. Used only when the operator
// set MCPBRIDGE_REQUIRE_CHAIN_SPEND_GATE=true and the chain gate could not be
// built: better a visible refusal than metering that silently skips the chain.
type unavailableSpendGate struct{ err error }

func (g unavailableSpendGate) HasEnough(context.Context, string, int64) (bool, error) {
	return false, g.err
}

func (g unavailableSpendGate) Spend(context.Context, string, int64, string) (string, error) {
	return "", g.err
}

// SpendWriter is the WRITE side of the on-chain gate. This package holds no
// signing key (E9 #8): the charge is handed to the chain worker through
// *chaintq.Client, which satisfies this interface by starting a workflow on
// chain-tq and waiting for its answer. A nil SpendWriter means chain writes are
// unavailable in this process (Temporal off or not dialled).
type SpendWriter interface {
	SpendCredits(ctx context.Context, wallet string, amount int64, reason string) (string, error)
}

// NewSpendGate picks the spend-gate implementation from config: on-chain
// (AgentTaleCredits) when the credits contract is configured AND writer can
// reach the chain worker, the local DB ledger otherwise. The balance pre-flight
// (HasEnough) is a key-less eth_call made here; only the charge goes through
// writer. notify receives the outcome so callers can log it without this
// package choosing the log format.
func NewSpendGate(cfg *config.Config, writer SpendWriter, notify func(*chain.CreditsClient, error)) SpendGate {
	if cfg.CreditsContract == "" {
		if notify != nil {
			notify(nil, errors.New("credits contract not configured"))
		}
		return LocalSpendGate{}
	}
	var (
		reader *chain.CreditsClient
		err    error
	)
	if writer == nil {
		err = errors.New("chain writes unavailable (need USE_TEMPORAL=true and a running chainworker on chain-tq)")
	} else {
		reader, err = chain.NewCreditsReader(cfg.MonadRPCURL, cfg.CreditsContract)
	}
	if err != nil {
		// Distinct from the not-configured branch above: the operator ASKED for
		// on-chain metering and did not get it. Silently metering locally means
		// spends never reach the chain, so say so loudly — and fail closed
		// instead when the deployment declares chain metering mandatory.
		err = fmt.Errorf("credits contract configured but the on-chain gate failed to start; spends will NOT be recorded on-chain: %w", err)
		if notify != nil {
			notify(nil, err)
		}
		if os.Getenv("MCPBRIDGE_REQUIRE_CHAIN_SPEND_GATE") == "true" {
			log.Printf("[embassy] FATAL-MODE: %v — MCPBRIDGE_REQUIRE_CHAIN_SPEND_GATE=true, refusing all charged tool calls", err)
			return unavailableSpendGate{err}
		}
		log.Printf("[embassy] WARNING: %v — falling back to the local ledger", err)
		return LocalSpendGate{}
	}
	if notify != nil {
		notify(reader, nil)
	}
	return chainSpendGate{c: reader, w: writer}
}

// chainSpendGate adapts the key-less credits reader + the chain-tq writer to
// the SpendGate interface.
type chainSpendGate struct {
	c *chain.CreditsClient // read-only (HasEnough)
	w SpendWriter          // charge, signed by the chain worker
}

func (g chainSpendGate) HasEnough(ctx context.Context, wallet string, amount int64) (bool, error) {
	return g.c.HasEnough(ctx, wallet, amount)
}

// Spend submits the on-chain charge. A receipt timeout is treated as a
// pending success — the tx was accepted, the tool call must not be failed
// retroactively; the hash stays in the audit log for reconciliation.
// (chaintq already folds a pending receipt into (hash, nil); the check below
// also covers any other SpendWriter that still reports the raw sentinel.)
func (g chainSpendGate) Spend(ctx context.Context, wallet string, amount int64, reason string) (string, error) {
	hash, err := g.w.SpendCredits(ctx, wallet, amount, reason)
	if errors.Is(err, chain.ErrReceiptTimeout) && hash != "" {
		return hash, nil
	}
	return hash, err
}
