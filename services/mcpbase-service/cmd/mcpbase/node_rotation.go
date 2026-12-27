// Rotates or removes the node's keys and recovers a rotation that was
// interrupted.

package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chain"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

func (p *dashboardNodePort) gas(ctx context.Context, addr common.Address, limit uint64) map[string]any {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	reader := p.node.chain.reader
	balance, err := reader.Balance(ctx, addr)
	if err != nil {
		return nil
	}
	price, err := reader.GasPrice(ctx)
	if err != nil {
		return nil
	}
	cost := new(big.Int).Mul(price, new(big.Int).SetUint64(limit))
	thresholds, err := embassyjobs.ParseGasThresholds(os.Getenv("EMBASSY_GAS_LOW_WEI"), os.Getenv("EMBASSY_GAS_CRITICAL_WEI"))
	if err != nil {
		return nil
	}
	status := embassyjobs.ClassifyGas(balance, price, thresholds)
	return map[string]any{"balanceWei": balance.String(), "priceWei": price.String(), "insufficient": balance.Cmp(cost) < 0, "low": status.Level == embassyjobs.GasLow || status.Level == embassyjobs.GasCritical}
}
func (p *dashboardNodePort) checkGas(ctx context.Context, addr common.Address, limit uint64) error {
	gas := p.gas(ctx, addr, limit)
	if gas == nil {
		return gateway.ErrRPCUnreachable
	}
	if gas["insufficient"] == true {
		return gateway.ErrInsufficientGas
	}
	return nil
}

// DeregisterNode removes the node from the Registry.
func (p *dashboardNodePort) DeregisterNode(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	p.node.rotationMu.Lock()
	defer p.node.rotationMu.Unlock()
	client, err := p.registryClient()
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(str(body, "confirm"), client.From().Hex()) {
		return nil, gateway.ErrBadRequest
	}
	if err = p.checkGas(ctx, client.From(), chain.EmbassyGasLimitDeregister); err != nil {
		return nil, err
	}
	rec, err := client.Node(ctx, client.From())
	if err != nil {
		return nil, registryError(err)
	}
	version, _ := p.node.wizard.Vault().Version()
	if !rec.Active || version > rec.KeyVersion {
		return nil, gateway.ErrConflict
	}
	hash, err := client.Deregister(ctx)
	return p.registryOutcome(ctx, actor, "NODE_DEREGISTER_SUBMITTED", hash, err)
}

// RotateNodeKey replaces the node's encryption key, on the Registry and in
// the vault.
func (p *dashboardNodePort) RotateNodeKey(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	emergency, ok := body["compromised"].(bool)
	if !ok {
		return nil, gateway.ErrBadRequest
	}
	n := p.node
	n.rotationMu.Lock()
	defer n.rotationMu.Unlock()
	queue, ok := n.anchorSvc.(*chaintq.AnchorPort)
	if !ok || n.fed == nil {
		return nil, gateway.ErrChainWritesDisabled
	}
	client, err := p.registryClient()
	if err != nil {
		return nil, err
	}
	self := client.From()
	if err = p.checkGas(ctx, self, chain.EmbassyGasLimitRotateKey); err != nil {
		return nil, err
	}
	rec, err := n.chain.reader.NodeFinalized(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	if !rec.Active {
		return nil, gateway.ErrConflict
	}
	v := n.wizard.Vault()
	version, mode := v.Version()
	if version <= rec.KeyVersion {
		pub, err := v.PublicKey(embassyports.PurposeEnvelope)
		if err != nil || !bytes.Equal(pub, rec.EncPubKey[:]) {
			return nil, gateway.ErrConflict
		}
		if err = v.EnsureArchive(); err != nil {
			return nil, err
		}
		if err = n.fed.ArchiveInbox(ctx); err != nil {
			return nil, err
		}
		retain := envDuration("EMBASSY_KEY_GRACE", 24*time.Hour) + inboundTTLFromEnv()
		if err = v.RotateEnvelope(ctx, rec.KeyVersion, emergency, retain); err != nil {
			return nil, err
		}
		version, mode = v.Version()
	}
	if version != rec.KeyVersion+1 || mode != emergency {
		return nil, gateway.ErrConflict
	}
	pub, err := v.PublicKey(embassyports.PurposeEnvelope)
	if err != nil {
		return nil, err
	}
	n.pendingRotation = version
	id, err := queue.SubmitRotation(ctx, version, [32]byte(pub), mode)
	if err != nil {
		return nil, err
	}
	n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "NODE_ROTATION_SUBMITTED", Actor: actor, PayloadRefs: map[string]string{"task_id": id, "emergency": fmt.Sprint(mode), "version": fmt.Sprint(version)}})
	return map[string]any{"status": "pending", "taskId": id, "keyVersion": version}, nil
}

// Reconcile the file/SQL boundary after a restart or a late vault unlock.
func (n *nodeAPI) recoverRotations(ctx context.Context, queue *chaintq.AnchorPort, self common.Address) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	migrated := false

	for {
		if v := n.wizard.Vault(); v != nil && v.Unlocked() {
			if !migrated {
				if err := n.fed.ArchiveInbox(ctx); err != nil {
					log.Printf("archive migration: %v", err)
				} else {
					migrated = true
				}
			}
			if err := v.EnsureArchive(); err == nil {
				n.rotationMu.Lock()
				ver, mode := v.Version()
				if ver > 1 {
					rec, err := n.chain.reader.NodeFinalized(ctx, self)
					pub, keyErr := v.PublicKey(embassyports.PurposeEnvelope)
					if err == nil && keyErr == nil && rec.Active {
						if rec.KeyVersion+1 == ver {
							n.pendingRotation = ver
							if _, err := queue.SubmitRotation(ctx, ver, [32]byte(pub), mode); err != nil {
								log.Printf("resume rotation: %v", err)
							}
						} else if n.pendingRotation == ver && rec.KeyVersion == ver && bytes.Equal(rec.EncPubKey[:], pub) {
							n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "NODE_ROTATION_CONFIRMED", Actor: "system", PayloadRefs: map[string]string{"version": fmt.Sprint(ver)}})
							n.pendingRotation = 0
						}
					}
				}
				n.rotationMu.Unlock()
			}
		}
		if err := queue.RecoverPending(ctx); err != nil && ctx.Err() == nil {
			log.Printf("chain recovery: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
