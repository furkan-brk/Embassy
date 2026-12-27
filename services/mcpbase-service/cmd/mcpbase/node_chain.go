// Chain side of setup: sends the registration and waits until it is final.

package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/ethereum/go-ethereum/common"
)

// Node registration on EmbassyRegistry v2 (F-GW-08, F-CHN-02, ADR-K01):
// the SetupWizard's register step sends register(...) signed by the node
// wallet that lives in the keyring vault — no private key in the
// environment — and moves to "registered" once the FINALIZED block shows the
// owner binding (ADR-K10).
//
//	MONAD_RPC_URL + EMBASSY_REGISTRY_ADDRESS  enable it (otherwise the wizard
//	                                          keeps its offline mock registrar)
//	MONAD_CHAIN_ID                            EIP-712 / tx chain id (default 10143)

// finalizedPoll is how often a pending registration checks the finalized
// block; registrationWait bounds the wait. Vars so tests can shorten them.
var (
	finalizedPoll    = 2 * time.Second
	registrationWait = 15 * time.Minute
)

type chainSetup struct {
	rpcURL   string
	registry string
	chainID  int64
	reader   *chainpkg.EmbassyNodeReader
}

// chainSetupFromEnv returns nil when the node has no chain configured.
func chainSetupFromEnv() (*chainSetup, error) {
	rpcURL := strings.TrimSpace(os.Getenv("MONAD_RPC_URL"))
	registry := strings.TrimSpace(os.Getenv("EMBASSY_REGISTRY_ADDRESS"))
	if rpcURL == "" || registry == "" {
		return nil, nil
	}
	chainID := int64(10143)
	if v := strings.TrimSpace(os.Getenv("MONAD_CHAIN_ID")); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("MONAD_CHAIN_ID must be a positive integer, got %q", v)
		}
		chainID = id
	}
	reader, err := chainpkg.NewEmbassyNodeReader(rpcURL, registry)
	if err != nil {
		return nil, err
	}
	return &chainSetup{rpcURL: rpcURL, registry: registry, chainID: chainID, reader: reader}, nil
}

// RegistryPort returns the Registry client, or nil when the chain is not
// configured.
func (c *chainSetup) RegistryPort() embassyports.IChainRegistry {
	return chainpkg.RegistryPort{R: c.reader}
}

// ownerNonce is the wizard's OwnerNonce source.
func (c *chainSetup) ownerNonce(ctx context.Context, node common.Address) (uint64, error) {
	n, err := c.reader.OwnerNonce(ctx, node)
	if err != nil {
		return 0, err
	}
	if !n.IsUint64() {
		return 0, errors.New("chain: owner nonce out of range")
	}
	return n.Uint64(), nil
}

// vaultRegistrar submits register(...) with the vault-held node wallet.
type vaultRegistrar struct {
	chain  *chainSetup
	vault  func() *keyring.Vault
	wizard func() *gateway.SetupWizard
}

// SubmitRegister signs the registration with the vault's wallet and sends
// it.
func (r *vaultRegistrar) SubmitRegister(ctx context.Context, in gateway.RegisterNodeTxInput) (gateway.RegisterNodeTxResult, error) {
	v := r.vault()
	if v == nil || !v.Unlocked() {
		return gateway.RegisterNodeTxResult{}, errors.New("keyring vault is locked")
	}
	addr, err := v.Address()
	if err != nil {
		return gateway.RegisterNodeTxResult{}, err
	}
	from := common.HexToAddress(addr)
	if !strings.EqualFold(from.Hex(), in.OperatorAddr) {
		return gateway.RegisterNodeTxResult{}, errors.New("operator address does not match the vault wallet")
	}
	encPub, err := decodeFixed32(in.EncPubKey)
	if err != nil {
		return gateway.RegisterNodeTxResult{}, fmt.Errorf("encPubKey: %w", err)
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(in.OwnerSig), "0x"))
	if err != nil || len(sig) != 65 {
		return gateway.RegisterNodeTxResult{}, errors.New("owner signature must be 65 bytes hex")
	}
	client, err := chainpkg.NewEmbassyRegistryClientWithSigner(r.chain.rpcURL, r.chain.registry, from, v.SignTransaction, r.chain.chainID)
	if err != nil {
		return gateway.RegisterNodeTxResult{}, err
	}
	owner := common.HexToAddress(in.OwnerAddr)
	txHash, err := client.Register(ctx, encPub, in.BlobEndpoint, in.DisplayName, chainpkg.OwnerAuth{
		Owner: owner, Deadline: new(big.Int).SetUint64(in.Deadline), Signature: sig,
	})
	if err != nil {
		return gateway.RegisterNodeTxResult{}, err
	}
	go r.awaitFinalized(context.WithoutCancel(ctx), from, owner, txHash)
	return gateway.RegisterNodeTxResult{TxHash: txHash, Finalized: false}, nil
}

// awaitFinalized moves the wizard to "registered" once the finalized block
// binds owner to node (the chain, not the tx receipt, is the authority).
func (r *vaultRegistrar) awaitFinalized(ctx context.Context, node, owner common.Address, txHash string) {
	ctx, cancel := context.WithTimeout(ctx, registrationWait)
	defer cancel()
	t := time.NewTicker(finalizedPoll)
	defer t.Stop()
	for {
		got, err := r.chain.reader.OwnerOfFinalized(ctx, node)
		if err == nil && got == owner {
			if w := r.wizard(); w != nil {
				w.ConfirmFinalizedRegistration(ctx, txHash)
			}
			log.Printf("embassy: node %s registered (owner %s, tx %s finalized)", node.Hex(), owner.Hex(), txHash)
			return
		}
		select {
		case <-ctx.Done():
			log.Printf("embassy: registration tx %s not finalized within %s — check the chain, then restart the node", txHash, registrationWait)
			return
		case <-t.C:
		}
	}
}

// resumePending restarts the finalized wait for a registration that was
// still pending when the node stopped.
func (r *vaultRegistrar) resumePending(ctx context.Context) {
	w := r.wizard()
	if w == nil {
		return
	}
	state, op, owner, tx := w.RegistrationState()
	if state != gateway.SetupStateRegistering || op == "" || owner == "" {
		return
	}
	go r.awaitFinalized(ctx, common.HexToAddress(op), common.HexToAddress(owner), tx)
}

func decodeFixed32(s string) ([32]byte, error) {
	var out [32]byte
	raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(s), "0x"))
	if err != nil || len(raw) != 32 {
		return out, errors.New("must be 32 bytes hex")
	}
	copy(out[:], raw)
	return out, nil
}
