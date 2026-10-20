package embassyjobs

import (
	"context"
	"fmt"
	"math/big"
	"sync"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// fakeChain is an in-memory EmbassyJobs + EmbassyRegistry that enforces the
// ADR §3.3 job state machine (the guards the real contract has) and emits
// ABI-encoded, "finalized" logs to every subscribed node, so each node's REAL
// chaintq.Dispatcher parses and routes them.
type fakeChain struct {
	mu       sync.Mutex
	chainID  *big.Int
	contract common.Address
	nodes    map[common.Address]chain.EmbassyNode
	links    map[[2]common.Address]chain.EmbassyLink
	revoked  map[[2]common.Address]uint32
	jobs     map[string]*chain.EmbassyJob
	nonces   map[common.Address]uint64
	block    uint64
	tx       uint64
	subs     []func(types.Log)
	logs     []types.Log

	// Hooks (run without the lock, once each when set).
	beforeCreate func(from common.Address)
	beforeAccept func(jobID *big.Int)
}

func newFakeChain(contract common.Address) *fakeChain {
	return &fakeChain{chainID: big.NewInt(10143), contract: contract,
		nodes: map[common.Address]chain.EmbassyNode{}, links: map[[2]common.Address]chain.EmbassyLink{},
		revoked: map[[2]common.Address]uint32{}, jobs: map[string]*chain.EmbassyJob{}, nonces: map[common.Address]uint64{}}
}

func (c *fakeChain) subscribe(f func(types.Log)) {
	c.mu.Lock()
	c.subs = append(c.subs, f)
	c.mu.Unlock()
}

func (c *fakeChain) setNode(addr common.Address, n chain.EmbassyNode) {
	c.mu.Lock()
	c.nodes[addr] = n
	c.mu.Unlock()
}

func (c *fakeChain) node(addr common.Address) chain.EmbassyNode {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nodes[addr]
}

func (c *fakeChain) activateLink(from, to common.Address, version uint32) {
	c.mu.Lock()
	c.links[[2]common.Address{from, to}] = chain.EmbassyLink{State: chain.LinkStateActive, Version: version}
	c.mu.Unlock()
}

func (c *fakeChain) job(id string) chain.EmbassyJob {
	c.mu.Lock()
	defer c.mu.Unlock()
	if j := c.jobs[id]; j != nil {
		return *j
	}
	return chain.EmbassyJob{}
}

// ── event encoding ────────────────────────────────────────────────────────

func mustType(s string) abi.Type {
	t, err := abi.NewType(s, "", nil)
	if err != nil {
		panic(err)
	}
	return t
}

var (
	tU32, tB32, tU8, tBool = mustType("uint32"), mustType("bytes32"), mustType("uint8"), mustType("bool")
	createdArgs            = abi.Arguments{{Type: tU32}, {Type: tU32}, {Type: tB32}, {Type: tB32}, {Type: tU32}}
	rejectedArgs           = abi.Arguments{{Type: tU8}}
	completedArgs          = abi.Arguments{{Type: tB32}, {Type: tB32}, {Type: tU32}, {Type: tBool}}
)

// emitLocked appends one log (its own tx) and returns the subscriber calls.
func (c *fakeChain) emitLocked(topic common.Hash, id *big.Int, from, to common.Address, data []byte) func() {
	c.block++
	c.tx++
	l := types.Log{Address: c.contract, BlockNumber: c.block, TxHash: common.BigToHash(new(big.Int).SetUint64(c.tx + 1_000_000)),
		Topics: []common.Hash{topic, common.BigToHash(id), common.BytesToHash(from.Bytes()), common.BytesToHash(to.Bytes())},
		Data:   data}
	c.logs = append(c.logs, l)
	subs := append([]func(types.Log){}, c.subs...)
	return func() {
		for _, s := range subs {
			s(l)
		}
	}
}

func revert(method string, err error) error {
	return fmt.Errorf("chain: %s simulation: %w", method, err)
}

// ── writer / reader per node ──────────────────────────────────────────────

type nodeWriter struct {
	c    *fakeChain
	self common.Address
}

func (w *nodeWriter) txHash() string {
	return common.BigToHash(new(big.Int).SetUint64(w.c.tx + 1_000_000)).Hex()
}

func (w *nodeWriter) CreateJob(_ context.Context, to common.Address, toKeyVersion uint32, ph, bid [32]byte, size uint32) (*big.Int, string, error) {
	c := w.c
	if h := c.takeCreateHook(); h != nil {
		h(w.self)
	}
	c.mu.Lock()
	link := c.links[[2]common.Address{w.self, to}]
	switch {
	case to == w.self:
		c.mu.Unlock()
		return nil, "", revert("createJob", chain.ErrSelfJob)
	case ph == [32]byte{}:
		c.mu.Unlock()
		return nil, "", revert("createJob", chain.ErrZeroPayloadHash)
	case size == 0:
		c.mu.Unlock()
		return nil, "", revert("createJob", chain.ErrZeroPayloadSize)
	case link.State != chain.LinkStateActive:
		c.mu.Unlock()
		return nil, "", revert("createJob", chain.ErrLinkNotActive)
	case !c.nodes[w.self].Active || !c.nodes[to].Active:
		c.mu.Unlock()
		return nil, "", revert("createJob", &chain.ErrNodeInactive{Node: to})
	case toKeyVersion != c.nodes[to].KeyVersion:
		cur := c.nodes[to].KeyVersion
		c.mu.Unlock()
		return nil, "", revert("createJob", &chain.ErrStaleKeyVersion{Provided: toKeyVersion, Current: cur})
	}
	id := chain.ComputeJobID(c.chainID, c.contract, w.self, c.nonces[w.self])
	c.nonces[w.self]++
	c.jobs[id.String()] = &chain.EmbassyJob{From: w.self, To: to, State: chain.JobStateOpen, LinkVersion: link.Version,
		ToKeyVersion: toKeyVersion, PayloadHash: ph}
	data, _ := createdArgs.Pack(link.Version, toKeyVersion, ph, bid, size)
	fire := c.emitLocked(chain.TopicJobCreated, id, w.self, to, data)
	hash := w.txHash()
	c.mu.Unlock()
	fire()
	return id, hash, nil
}

func (c *fakeChain) takeCreateHook() func(common.Address) {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := c.beforeCreate
	c.beforeCreate = nil
	return h
}

func (c *fakeChain) takeAcceptHook() func(*big.Int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := c.beforeAccept
	c.beforeAccept = nil
	return h
}

func (w *nodeWriter) transition(method string, id *big.Int, check func(j *chain.EmbassyJob) error,
	apply func(j *chain.EmbassyJob) (common.Hash, []byte)) (string, error) {
	c := w.c
	c.mu.Lock()
	j := c.jobs[id.String()]
	if j == nil {
		j = &chain.EmbassyJob{}
	}
	if err := check(j); err != nil {
		c.mu.Unlock()
		return "", revert(method, err)
	}
	topic, data := apply(j)
	fire := c.emitLocked(topic, id, j.From, j.To, data)
	hash := w.txHash()
	c.mu.Unlock()
	fire()
	return hash, nil
}

func (w *nodeWriter) AcceptJob(_ context.Context, id *big.Int) (string, error) {
	if h := w.c.takeAcceptHook(); h != nil {
		h(id)
	}
	return w.transition("acceptJob", id, func(j *chain.EmbassyJob) error {
		switch {
		case j.To != w.self:
			return chain.ErrNotJobRecipient
		case j.State != chain.JobStateOpen:
			return chain.ErrJobNotOpen
		}
		key := [2]common.Address{j.From, j.To}
		if w.c.links[key].State != chain.LinkStateActive || j.LinkVersion < w.c.revoked[key] {
			return chain.ErrLinkNotActive
		}
		return nil
	}, func(j *chain.EmbassyJob) (common.Hash, []byte) {
		j.State = chain.JobStateAccepted
		return chain.TopicJobAccepted, nil
	})
}

func (w *nodeWriter) RejectJob(_ context.Context, id *big.Int, reason chain.ReasonCode) (string, error) {
	return w.transition("rejectJob", id, func(j *chain.EmbassyJob) error {
		switch {
		case j.To != w.self:
			return chain.ErrNotJobRecipient
		case j.State != chain.JobStateOpen:
			return chain.ErrJobNotOpen
		}
		return nil
	}, func(j *chain.EmbassyJob) (common.Hash, []byte) {
		j.State = chain.JobStateRejected
		data, _ := rejectedArgs.Pack(uint8(reason))
		return chain.TopicJobRejected, data
	})
}

func (w *nodeWriter) CancelJob(_ context.Context, id *big.Int) (string, error) {
	return w.transition("cancelJob", id, func(j *chain.EmbassyJob) error {
		switch {
		case j.From != w.self:
			return chain.ErrNotJobSender
		case j.State != chain.JobStateOpen:
			return chain.ErrJobNotOpen
		}
		return nil
	}, func(j *chain.EmbassyJob) (common.Hash, []byte) {
		j.State = chain.JobStateCancelled
		return chain.TopicJobCancelled, nil
	})
}

func (w *nodeWriter) CompleteJob(_ context.Context, id *big.Int, rh, rb [32]byte, size uint32, ok bool) (string, error) {
	return w.transition("completeJob", id, func(j *chain.EmbassyJob) error {
		switch {
		case j.To != w.self:
			return chain.ErrNotJobRecipient
		case j.State != chain.JobStateAccepted:
			return chain.ErrJobNotAccepted
		case rh == [32]byte{}:
			return chain.ErrZeroResultHash
		}
		return nil
	}, func(j *chain.EmbassyJob) (common.Hash, []byte) {
		j.State, j.ResultHash = chain.JobStateCompleted, rh
		data, _ := completedArgs.Pack(rh, rb, size, ok)
		return chain.TopicJobCompleted, data
	})
}

func (w *nodeWriter) Link(_ context.Context, from, to common.Address) (chain.EmbassyLink, error) {
	w.c.mu.Lock()
	defer w.c.mu.Unlock()
	return w.c.links[[2]common.Address{from, to}], nil
}

func (w *nodeWriter) RevokedAtVersion(_ context.Context, from, to common.Address) (uint32, error) {
	w.c.mu.Lock()
	defer w.c.mu.Unlock()
	return w.c.revoked[[2]common.Address{from, to}], nil
}

type fakeRegistry struct{ c *fakeChain }

func (r *fakeRegistry) Node(_ context.Context, n common.Address) (chain.EmbassyNode, error) {
	return r.c.node(n), nil
}
