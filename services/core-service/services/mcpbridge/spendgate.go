package mcpbridge

import (
	"context"
	"errors"

	"github.com/agentstore/backend/pkg/chain"
	"github.com/agentstore/backend/pkg/config"
)

// NewSpendGate picks the spend-gate implementation from config: on-chain
// (AgentStoreCredits via the registrar/minter key) when the credits contract
// is configured, the local DB ledger otherwise. notify receives the outcome
// so callers can log it without this package choosing the log format.
func NewSpendGate(cfg *config.Config, notify func(*chain.CreditsClient, error)) SpendGate {
	if cfg.CreditsContract == "" || cfg.RegistryPrivateKey == "" {
		if notify != nil {
			notify(nil, errors.New("credits contract or minter key not configured"))
		}
		return LocalSpendGate{}
	}
	client, err := chain.NewCreditsClient(cfg.MonadRPCURL, cfg.CreditsContract, cfg.RegistryPrivateKey, cfg.MonadChainID)
	if err != nil {
		if notify != nil {
			notify(nil, err)
		}
		return LocalSpendGate{}
	}
	if notify != nil {
		notify(client, nil)
	}
	return chainSpendGate{client}
}

// chainSpendGate adapts chain.CreditsClient to the SpendGate interface.
type chainSpendGate struct {
	c *chain.CreditsClient
}

func (g chainSpendGate) HasEnough(ctx context.Context, wallet string, amount int64) (bool, error) {
	return g.c.HasEnough(ctx, wallet, amount)
}

// Spend submits the on-chain charge. A receipt timeout is treated as a
// pending success — the tx was accepted, the tool call must not be failed
// retroactively; the hash stays in the audit log for reconciliation.
func (g chainSpendGate) Spend(ctx context.Context, wallet string, amount int64, reason string) (string, error) {
	hash, err := g.c.SpendCredits(ctx, wallet, amount, reason)
	if errors.Is(err, chain.ErrReceiptTimeout) && hash != "" {
		return hash, nil
	}
	return hash, err
}
