// Health probes for the RPC, wallet balance, chain listener and partners.

package main

import (
	"context"
	"math/big"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
)

// Chain-side health probes (F-GW-06). Each probe has its own short
// deadline; the HealthMonitor raises an alarm when a component stays down
// for 2 minutes.

const (
	probeTimeout = 3 * time.Second
	// listenerLagDegraded / listenerLagDown: blocks between the RPC head and
	// the finalized listener's checkpoint (finality depth is subtracted).
	listenerLagDegraded = 60
	listenerLagDown     = 600
)

// chainProber is the read side the probes need (*chainpkg.EmbassyNodeReader).
type chainProber interface {
	BlockNumber(ctx context.Context) (uint64, error)
	Balance(ctx context.Context, account common.Address) (*big.Int, error)
	GasPrice(ctx context.Context) (*big.Int, error)
}

var _ chainProber = (*chainpkg.EmbassyNodeReader)(nil)

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, probeTimeout)
}

// rpcProbe: the RPC answers eth_blockNumber.
func rpcProbe(r chainProber) gateway.ComponentProbeFunc {
	return func(ctx context.Context) gateway.HealthStatus {
		ctx, cancel := withTimeout(ctx)
		defer cancel()
		if _, err := r.BlockNumber(ctx); err != nil {
			return gateway.HealthStatusDown
		}
		return gateway.HealthStatusOK
	}
}

// walletProbe ("chain_worker"): the node wallet that signs every chain
// write (ADR-K16) can pay for about 20 writes at the current gas price.
func walletProbe(r chainProber, wallet func() (common.Address, bool)) gateway.ComponentProbeFunc {
	const writeGas = 300_000
	return func(ctx context.Context) gateway.HealthStatus {
		addr, ok := wallet()
		if !ok {
			return gateway.HealthStatusDisabled
		}
		ctx, cancel := withTimeout(ctx)
		defer cancel()
		bal, err := r.Balance(ctx, addr)
		if err != nil {
			return gateway.HealthStatusDown
		}
		price, err := r.GasPrice(ctx)
		if err != nil {
			return gateway.HealthStatusDown
		}
		need := new(big.Int).Mul(price, big.NewInt(writeGas))
		switch {
		case bal.Cmp(need) < 0:
			return gateway.HealthStatusDown
		case bal.Cmp(new(big.Int).Mul(need, big.NewInt(20))) < 0:
			return gateway.HealthStatusDegraded
		}
		return gateway.HealthStatusOK
	}
}

// listenerProbe: the finalized listener keeps up with the chain head.
func listenerProbe(r chainProber, checkpoint func(ctx context.Context) (uint64, bool)) gateway.ComponentProbeFunc {
	return func(ctx context.Context) gateway.HealthStatus {
		ctx, cancel := withTimeout(ctx)
		defer cancel()
		next, ok := checkpoint(ctx)
		if !ok {
			return gateway.HealthStatusDisabled
		}
		head, err := r.BlockNumber(ctx)
		if err != nil {
			return gateway.HealthStatusDown
		}
		var lag uint64
		if head+1 > next {
			lag = head + 1 - next
		}
		switch {
		case lag > listenerLagDown:
			return gateway.HealthStatusDown
		case lag > listenerLagDegraded:
			return gateway.HealthStatusDegraded
		}
		return gateway.HealthStatusOK
	}
}

// peersProbe: every trusted peer answers a signed ping; one silent peer is
// degraded, all silent is down. While the vault is locked the node cannot sign
// a ping, so that is not a peer fault: report disabled until the vault opens.
// A nil vaultOpen treats the vault as open.
func peersProbe(vaultOpen func() bool, peers func(ctx context.Context) ([]embassyfed.PeerLink, error), ping func(ctx context.Context, endpoint string) error) gateway.ComponentProbeFunc {
	return func(ctx context.Context) gateway.HealthStatus {
		if vaultOpen != nil && !vaultOpen() {
			return gateway.HealthStatusDisabled
		}
		ctx, cancel := withTimeout(ctx)
		defer cancel()
		list, err := peers(ctx)
		if err != nil {
			return gateway.HealthStatusDown
		}
		total, failed := 0, 0
		for _, p := range list {
			if p.TrustState != embassyfed.TrustTrusted || p.Endpoint == "" {
				continue
			}
			total++
			if ping(ctx, p.Endpoint) != nil {
				failed++
			}
		}
		switch {
		case total == 0:
			return gateway.HealthStatusDisabled
		case failed == total:
			return gateway.HealthStatusDown
		case failed > 0:
			return gateway.HealthStatusDegraded
		}
		return gateway.HealthStatusOK
	}
}

// withChainProbes fills the RPC, wallet, listener and peer probes when the
// node has a chain (and federation) configured.
func (n *nodeAPI) withChainProbes(p gateway.HealthProbes) gateway.HealthProbes {
	cs, err := chainSetupFromEnv()
	if err != nil || cs == nil || cs.reader == nil {
		return p
	}
	r := cs.reader
	p.RPC = rpcProbe(r)
	p.ChainWorker = walletProbe(r, func() (common.Address, bool) {
		if n.wizard == nil {
			return common.Address{}, false
		}
		op := n.wizard.Status().OperatorAddr
		if !common.IsHexAddress(op) {
			return common.Address{}, false
		}
		return common.HexToAddress(op), true
	})
	if n.db != nil {
		p.ListenerLag = listenerProbe(r, func(ctx context.Context) (uint64, bool) {
			var cp models.ChainCheckpoint
			if err := n.db.WithContext(ctx).Where("name = ?", nodeListenerName).Limit(1).Find(&cp).Error; err != nil || cp.Name == "" {
				return 0, false
			}
			return cp.NextBlock, true
		})
	}
	if n.fed != nil && n.peerClient != nil {
		p.Peers = peersProbe(n.vaultOpen, n.fed.Peers, func(ctx context.Context, endpoint string) error {
			_, err := n.peerClient.Ping(ctx, endpoint)
			return err
		})
	}
	return p
}

// vaultOpen reports whether the node keyring is unlocked.
func (n *nodeAPI) vaultOpen() bool {
	return n.wizard != nil && n.wizard.Vault() != nil && n.wizard.Vault().Unlocked()
}
