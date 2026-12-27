// Reads Owner and Officer roles from the Registry's finalized state, with a
// cache.

package gateway

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/common"
)

// FinalizedRoleSource reads EmbassyRegistry v2 roles at the FINALIZED block
// with no key (*chain.EmbassyNodeReader implements it; K-10, ADR-K01/K02).
type FinalizedRoleSource interface {
	OwnerOfFinalized(ctx context.Context, node common.Address) (common.Address, error)
	IsOfficerFinalized(ctx context.Context, node, account common.Address) (bool, error)
}

// RegistryChainRoles is the production ChainRoleReader (F-GW-03 "roller
// zincirden", F-CHN-04): owner and officer come from the registry contract's
// finalized state, so a role exists only once the owner's signature is on
// chain and final. Answers are cached for TTL (errors are not cached, so an
// RPC outage fails closed rather than serving a stale "yes" forever).
// Pending officers are a local notion (the owner signed, the tx is not final
// yet) and live in Pending.
type RegistryChainRoles struct {
	Source  FinalizedRoleSource
	Pending *InMemoryChainProjection
	TTL     time.Duration

	now   func() time.Time
	mu    sync.Mutex
	cache map[string]cachedRole
}

type cachedRole struct {
	owner   string
	officer bool
	at      time.Time
}

// DefaultChainRoleTTL bounds how long a revoked officer can keep acting after
// the revocation is final.
const DefaultChainRoleTTL = 15 * time.Second

// NewRegistryChainRoles wires a finalized-state reader; ttl <= 0 uses DefaultChainRoleTTL.
func NewRegistryChainRoles(src FinalizedRoleSource, ttl time.Duration) *RegistryChainRoles {
	if ttl <= 0 {
		ttl = DefaultChainRoleTTL
	}
	return &RegistryChainRoles{Source: src, Pending: NewInMemoryChainProjection(), TTL: ttl, now: time.Now,
		cache: map[string]cachedRole{}}
}

var errBadRoleAddress = errors.New("rbac: invalid wallet address")

func (r *RegistryChainRoles) fresh(key string) (cachedRole, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.cache[key]
	if !ok || r.now().Sub(c.at) >= r.TTL {
		return cachedRole{}, false
	}
	return c, true
}

func (r *RegistryChainRoles) store(key string, c cachedRole) {
	c.at = r.now()
	r.mu.Lock()
	r.cache[key] = c
	r.mu.Unlock()
}

// OwnerOf implements ChainRoleReader ("" = no owner bound).
func (r *RegistryChainRoles) OwnerOf(ctx context.Context, nodeAddr string) (string, error) {
	node := walletauth.NormalizeWallet(nodeAddr)
	if !walletauth.IsValidWalletAddress(node) {
		return "", errBadRoleAddress
	}
	key := "owner|" + node
	if c, ok := r.fresh(key); ok {
		return c.owner, nil
	}
	owner, err := r.Source.OwnerOfFinalized(ctx, common.HexToAddress(node))
	if err != nil {
		return "", err
	}
	out := ""
	if owner != (common.Address{}) {
		out = walletauth.NormalizeWallet(owner.Hex())
	}
	r.store(key, cachedRole{owner: out})
	return out, nil
}

// IsOfficer implements ChainRoleReader.
func (r *RegistryChainRoles) IsOfficer(ctx context.Context, nodeAddr, wallet string) (bool, error) {
	node, w := walletauth.NormalizeWallet(nodeAddr), walletauth.NormalizeWallet(wallet)
	if !walletauth.IsValidWalletAddress(node) || !walletauth.IsValidWalletAddress(w) {
		return false, errBadRoleAddress
	}
	if node == w {
		return false, nil // the operator is never an officer (ADR-K02)
	}
	key := "officer|" + node + "|" + w
	if c, ok := r.fresh(key); ok {
		return c.officer, nil
	}
	ok, err := r.Source.IsOfficerFinalized(ctx, common.HexToAddress(node), common.HexToAddress(w))
	if err != nil {
		return false, err
	}
	r.store(key, cachedRole{officer: ok})
	if ok {
		_ = r.Pending.SetPendingOfficer(node, w, false) // final on chain: no longer pending
	}
	return ok, nil
}

// IsPendingOfficer implements ChainRoleReader.
func (r *RegistryChainRoles) IsPendingOfficer(ctx context.Context, nodeAddr, wallet string) (bool, error) {
	return r.Pending.IsPendingOfficer(ctx, nodeAddr, wallet)
}

// Invalidate drops every cached answer (call after a finalized OfficerSet /
// NodeOwnerBound / NodeFrozen event).
func (r *RegistryChainRoles) Invalidate() {
	r.mu.Lock()
	r.cache = map[string]cachedRole{}
	r.mu.Unlock()
}

var _ ChainRoleReader = (*RegistryChainRoles)(nil)
