// Owner, Officer and freeze calls of EmbassyRegistry v2.

package chain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
)

// EmbassyRegistry v2 (ADR-K01/K02, F-CHN-01/03): owner binding, officers and
// the owner's emergency freeze. The owner never sends a transaction; it signs
// EIP-712 messages that this client relays.

const (
	embassyGasSetOfficer = 78_150 // 62_520
	embassyGasFreezeNode = 80_865 // 64_692
)

// Domain is this registry's EIP-712 domain ("EmbassyRegistry" / "2").
func (c *EmbassyRegistryClient) Domain() eip712.Domain {
	return eip712.RegistryDomain(new(big.Int).Set(c.signer.chainID), c.addr)
}

// OwnerOf returns the owner bound to node (zero address = never registered).
func (c *EmbassyRegistryClient) OwnerOf(ctx context.Context, node common.Address) (common.Address, error) {
	return callAddress(ctx, &c.embassyContract, "ownerOf", node)
}

// OwnerNonce is the nonce the next owner signature for node must carry.
func (c *EmbassyRegistryClient) OwnerNonce(ctx context.Context, node common.Address) (*big.Int, error) {
	vals, err := c.call(ctx, "ownerNonce", node)
	if err != nil {
		return nil, err
	}
	v, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chain: ownerNonce: unexpected output type %T", vals[0])
	}
	return v, nil
}

// IsOfficer reports whether account is an officer of node.
func (c *EmbassyRegistryClient) IsOfficer(ctx context.Context, node, account common.Address) (bool, error) {
	return callBool(ctx, &c.embassyContract, "isOfficer", node, account)
}

// Frozen reports whether node's owner froze it (permanent).
func (c *EmbassyRegistryClient) Frozen(ctx context.Context, node common.Address) (bool, error) {
	return callBool(ctx, &c.embassyContract, "frozen", node)
}

// RegisterDigest is what the owner signs before Register: it reads the
// current owner nonce of this node, so call it right before asking for the
// signature.
func (c *EmbassyRegistryClient) RegisterDigest(ctx context.Context, owner common.Address, encPubKey [32]byte, deadline *big.Int) (common.Hash, error) {
	nonce, err := c.OwnerNonce(ctx, c.From())
	if err != nil {
		return common.Hash{}, err
	}
	return eip712.RegisterNodeDigest(c.Domain(), c.From(), owner, encPubKey, nonce, deadline)
}

// SetOfficerDigest is what this node's owner signs before SetOfficer.
func (c *EmbassyRegistryClient) SetOfficerDigest(ctx context.Context, officer common.Address, active bool, deadline *big.Int) (common.Hash, error) {
	nonce, err := c.OwnerNonce(ctx, c.From())
	if err != nil {
		return common.Hash{}, err
	}
	return eip712.SetOfficerDigest(c.Domain(), c.From(), officer, active, nonce, deadline)
}

// FreezeDigest is what node's owner signs before FreezeNode.
func (c *EmbassyRegistryClient) FreezeDigest(ctx context.Context, node common.Address, deadline *big.Int) (common.Hash, error) {
	nonce, err := c.OwnerNonce(ctx, node)
	if err != nil {
		return common.Hash{}, err
	}
	return eip712.FreezeNodeDigest(c.Domain(), node, nonce, deadline)
}

// SetOfficer adds (active) or removes officer for this node with the owner's
// signature (auth.Owner is informational; the contract checks the bound owner).
func (c *EmbassyRegistryClient) SetOfficer(ctx context.Context, officer common.Address, active bool, auth OwnerAuth) (string, error) {
	if officer == (common.Address{}) || officer == c.From() {
		return "", fmt.Errorf("chain: officer must be non-zero and not the node wallet: %w", ErrInvalidOfficer)
	}
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "setOfficer", embassyGasSetOfficer, officer, active, auth.Deadline, auth.Signature)
}

// FreezeNode relays node's owner's freeze signature. Any funded wallet can
// send it — the client's key does not have to belong to node.
func (c *EmbassyRegistryClient) FreezeNode(ctx context.Context, node common.Address, auth OwnerAuth) (string, error) {
	if node == (common.Address{}) {
		return "", fmt.Errorf("chain: node address is required: %w", ErrUnknownNode)
	}
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "freezeNode", embassyGasFreezeNode, node, auth.Deadline, auth.Signature)
}

func callBool(ctx context.Context, c *embassyContract, method string, args ...interface{}) (bool, error) {
	vals, err := c.call(ctx, method, args...)
	if err != nil {
		return false, err
	}
	v, ok := vals[0].(bool)
	if !ok {
		return false, fmt.Errorf("chain: %s: unexpected output type %T", method, vals[0])
	}
	return v, nil
}

func callAddress(ctx context.Context, c *embassyContract, method string, args ...interface{}) (common.Address, error) {
	vals, err := c.call(ctx, method, args...)
	if err != nil {
		return common.Address{}, err
	}
	v, ok := vals[0].(common.Address)
	if !ok {
		return common.Address{}, fmt.Errorf("chain: %s: unexpected output type %T", method, vals[0])
	}
	return v, nil
}
