package embassyjobs

import (
	"context"
	"math/big"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Link half of fakeChain (ADR §3.2 state machine, the contract's guards) plus
// a raw job injector for the abuse tests.

var (
	tAddr         = mustType("address")
	hashArgs      = abi.Arguments{{Type: tB32}}
	activatedArgs = abi.Arguments{{Type: tB32}, {Type: tU32}}
	byArgs        = abi.Arguments{{Type: tAddr}}
	revokedArgs   = abi.Arguments{{Type: tAddr}, {Type: tU32}}
)

// emitLinkLocked appends one link log (topics: sig, from, to).
func (c *fakeChain) emitLinkLocked(topic common.Hash, from, to common.Address, data []byte) func() {
	c.block++
	c.tx++
	l := types.Log{Address: c.contract, BlockNumber: c.block, TxHash: common.BigToHash(new(big.Int).SetUint64(c.tx + 1_000_000)),
		Topics: []common.Hash{topic, common.BytesToHash(from.Bytes()), common.BytesToHash(to.Bytes())}, Data: data}
	c.logs = append(c.logs, l)
	subs := append([]func(types.Log){}, c.subs...)
	return func() {
		for _, s := range subs {
			s(l)
		}
	}
}

// activateLink force-activates from → to at version and emits LinkActivated
// (agreed hash = hash of scope) so every node's mirror sees it.
func (c *fakeChain) activateLink(from, to common.Address, version uint32, scope ...string) {
	h := chain.ScopeHash(scope)
	c.mu.Lock()
	c.links[[2]common.Address{from, to}] = chain.EmbassyLink{State: chain.LinkStateActive, Version: version, AgreedScopeHash: h}
	data, _ := activatedArgs.Pack(h, version)
	fire := c.emitLinkLocked(chain.TopicLinkActivated, from, to, data)
	c.mu.Unlock()
	fire()
}

// injectJob records an Open job and emits its JobCreated WITHOUT the
// createJob guards — a stand-in for traffic the node must not trust (link
// revoked in between, a hostile or buggy counterparty).
func (c *fakeChain) injectJob(from, to common.Address, linkVersion, keyVersion, size uint32, blob [32]byte) *big.Int {
	c.mu.Lock()
	id := chain.ComputeJobID(c.chainID, c.contract, from, c.nonces[from])
	c.nonces[from]++
	ph := [32]byte{1}
	c.jobs[id.String()] = &chain.EmbassyJob{From: from, To: to, State: chain.JobStateOpen, LinkVersion: linkVersion,
		ToKeyVersion: keyVersion, PayloadHash: ph}
	data, _ := createdArgs.Pack(linkVersion, keyVersion, ph, blob, size)
	fire := c.emitLocked(chain.TopicJobCreated, id, from, to, data)
	c.mu.Unlock()
	fire()
	return id
}

func (w *nodeWriter) linkTx(method string, from, to common.Address, apply func(l *chain.EmbassyLink) (common.Hash, []byte, error)) (string, error) {
	c := w.c
	c.mu.Lock()
	key := [2]common.Address{from, to}
	l := c.links[key]
	topic, data, err := apply(&l)
	if err != nil {
		c.mu.Unlock()
		return "", revert(method, err)
	}
	c.links[key] = l
	fire := c.emitLinkLocked(topic, from, to, data)
	hash := w.txHash()
	c.mu.Unlock()
	fire()
	return hash, nil
}

func (w *nodeWriter) activeBoth(a, b common.Address) error {
	if !w.c.nodes[a].Active || !w.c.nodes[b].Active {
		return &chain.ErrNodeInactive{Node: b}
	}
	return nil
}

func (w *nodeWriter) activate(l *chain.EmbassyLink, expected [32]byte) (common.Hash, []byte, error) {
	if expected != l.PendingScopeHash {
		return common.Hash{}, nil, &chain.ErrScopeMismatch{Expected: expected, Actual: l.PendingScopeHash}
	}
	l.Version++
	l.State, l.Pending, l.AgreedScopeHash, l.PendingScopeHash = chain.LinkStateActive, chain.PendingNone, l.PendingScopeHash, [32]byte{}
	data, _ := activatedArgs.Pack(l.AgreedScopeHash, l.Version)
	return chain.TopicLinkActivated, data, nil
}

func (w *nodeWriter) ProposeLink(_ context.Context, to common.Address, h [32]byte) (string, error) {
	return w.linkTx("proposeLink", w.self, to, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		switch {
		case to == w.self:
			return common.Hash{}, nil, chain.ErrSelfLink
		case h == [32]byte{}:
			return common.Hash{}, nil, chain.ErrZeroScopeHash
		}
		if err := w.activeBoth(w.self, to); err != nil {
			return common.Hash{}, nil, err
		}
		l.Pending, l.PendingScopeHash = chain.PendingProposed, h
		data, _ := hashArgs.Pack(h)
		return chain.TopicLinkProposed, data, nil
	})
}

func (w *nodeWriter) AcceptLink(_ context.Context, from common.Address, exp [32]byte) (string, error) {
	return w.linkTx("acceptLink", from, w.self, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		if l.Pending != chain.PendingProposed {
			return common.Hash{}, nil, chain.ErrNotProposed
		}
		return w.activate(l, exp)
	})
}

func (w *nodeWriter) CounterLink(_ context.Context, from common.Address, h [32]byte) (string, error) {
	return w.linkTx("counterLink", from, w.self, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		if l.Pending != chain.PendingProposed {
			return common.Hash{}, nil, chain.ErrNotProposed
		}
		l.Pending, l.PendingScopeHash = chain.PendingCountered, h
		data, _ := hashArgs.Pack(h)
		return chain.TopicLinkCountered, data, nil
	})
}

func (w *nodeWriter) AcceptCounter(_ context.Context, to common.Address, exp [32]byte) (string, error) {
	return w.linkTx("acceptCounter", w.self, to, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		if l.Pending != chain.PendingCountered {
			return common.Hash{}, nil, chain.ErrNotCountered
		}
		return w.activate(l, exp)
	})
}

func (w *nodeWriter) RejectLink(_ context.Context, from, to common.Address) (string, error) {
	return w.linkTx("rejectLink", from, to, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		switch {
		case w.self != from && w.self != to:
			return common.Hash{}, nil, chain.ErrNotAuthorized
		case l.Pending == chain.PendingNone:
			return common.Hash{}, nil, chain.ErrNoPendingProposal
		}
		l.Pending, l.PendingScopeHash = chain.PendingNone, [32]byte{}
		data, _ := byArgs.Pack(w.self)
		return chain.TopicLinkRejected, data, nil
	})
}

func (w *nodeWriter) RevokeLink(_ context.Context, from, to common.Address) (string, error) {
	return w.linkTx("revokeLink", from, to, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		if w.self != from && w.self != to {
			return common.Hash{}, nil, chain.ErrNotAuthorized
		}
		was := l.State == chain.LinkStateActive
		if !was && l.Pending == chain.PendingNone {
			return common.Hash{}, nil, chain.ErrNothingToRevoke
		}
		if was {
			l.Version++
			w.c.revoked[[2]common.Address{from, to}] = l.Version
		}
		l.State, l.Pending, l.PendingScopeHash, l.GrantScopeHash = chain.LinkStateRevoked, chain.PendingNone, [32]byte{}, [32]byte{}
		data, _ := revokedArgs.Pack(w.self, l.Version)
		return chain.TopicLinkRevoked, data, nil
	})
}

func (w *nodeWriter) SetGrant(_ context.Context, from common.Address, h [32]byte) (string, error) {
	return w.linkTx("setGrant", from, w.self, func(l *chain.EmbassyLink) (common.Hash, []byte, error) {
		if l.State != chain.LinkStateActive {
			return common.Hash{}, nil, chain.ErrLinkNotActive
		}
		l.Version++
		l.GrantScopeHash = h
		data, _ := activatedArgs.Pack(h, l.Version)
		return chain.TopicLinkGrantSet, data, nil
	})
}
