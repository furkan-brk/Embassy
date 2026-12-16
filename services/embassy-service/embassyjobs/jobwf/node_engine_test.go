package jobwf

import (
	"context"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// fakeQueue is the node's chain task queue over the fake chain: every write
// is sent at once and its outcome kept as a task, typed like AnchorPort does.
type fakeQueue struct {
	w     *nodeWriter
	mu    sync.Mutex
	tasks map[string]embassyports.ChainTask
	refs  map[string]string
	ops   []string
}

func newFakeQueue(w *nodeWriter) *fakeQueue {
	return &fakeQueue{w: w, tasks: map[string]embassyports.ChainTask{}, refs: map[string]string{}}
}

func (q *fakeQueue) SubmitLinkOrJob(ctx context.Context, in chaintq.JobsWriteInput, ref string) (string, error) {
	q.mu.Lock()
	if id, ok := q.refs[in.Op+"|"+ref]; ok {
		q.mu.Unlock()
		return id, nil
	}
	q.mu.Unlock()
	id := new(big.Int)
	id.SetString(in.JobID, 10)
	h32 := func(s string) [32]byte { b, _ := hex32(s); return b }
	var tx string
	var err error
	switch in.Op {
	case chaintq.JobsOpJobCreate:
		_, tx, err = q.w.CreateJob(ctx, common.HexToAddress(in.Peer), in.ToKeyVersion, h32(in.PayloadHash), h32(in.PayloadBlobID), in.PayloadSize)
	case chaintq.JobsOpJobAccept:
		tx, err = q.w.AcceptJob(ctx, id)
	case chaintq.JobsOpJobReject:
		tx, err = q.w.RejectJob(ctx, id, chain.ReasonCode(in.ReasonCode))
	case chaintq.JobsOpJobCancel:
		tx, err = q.w.CancelJob(ctx, id)
	case chaintq.JobsOpJobComplete:
		tx, err = q.w.CompleteJob(ctx, id, h32(in.ResultHash), h32(in.ResultBlobID), in.ResultSize, in.OK)
	case chaintq.JobsOpLinkPropose:
		tx, err = q.w.ProposeLink(ctx, common.HexToAddress(in.Peer), h32(in.ScopeHash))
	case chaintq.JobsOpLinkAccept:
		tx, err = q.w.AcceptLink(ctx, common.HexToAddress(in.Peer), h32(in.ScopeHash))
	case chaintq.JobsOpLinkCounter:
		tx, err = q.w.CounterLink(ctx, common.HexToAddress(in.Peer), h32(in.ScopeHash))
	case chaintq.JobsOpLinkAcceptCounter:
		tx, err = q.w.AcceptCounter(ctx, common.HexToAddress(in.Peer), h32(in.ScopeHash))
	case chaintq.JobsOpLinkGrant:
		tx, err = q.w.SetGrant(ctx, common.HexToAddress(in.Peer), h32(in.ScopeHash))
	case chaintq.JobsOpLinkReject:
		tx, err = q.w.RejectLink(ctx, common.HexToAddress(in.From), common.HexToAddress(in.To))
	case chaintq.JobsOpLinkRevoke:
		tx, err = q.w.RevokeLink(ctx, common.HexToAddress(in.From), common.HexToAddress(in.To))
	default:
		return "", fmt.Errorf("fake queue: op %s", in.Op)
	}
	t := embassyports.ChainTask{TaskID: fmt.Sprintf("t%d", len(q.tasks)+1), Kind: chaintq.JobsTaskKind(in.Op), Status: "confirmed", TxHash: tx}
	if err != nil {
		t.Status, t.Error = "reverted", err.Error()
		typ := chaintq.EmbassyErrorType(err)
		if typ == "" {
			typ = chaintq.LinkErrorType(err)
		}
		if typ != "" {
			t.Error = typ + ": " + err.Error()
		}
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.tasks[t.TaskID], q.refs[in.Op+"|"+ref] = t, t.TaskID
	q.ops = append(q.ops, in.Op)
	return t.TaskID, nil
}

func (q *fakeQueue) TaskStatus(_ context.Context, id string) (embassyports.ChainTask, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.tasks[id], nil
}

type fakeReads struct {
	reg *fakeRegistry
	w   *nodeWriter
}

func (r fakeReads) Node(ctx context.Context, n common.Address) (chain.EmbassyNode, error) {
	return r.reg.Node(ctx, n)
}
func (r fakeReads) Link(ctx context.Context, from, to common.Address) (chain.EmbassyLink, error) {
	return r.w.Link(ctx, from, to)
}
func (r fakeReads) RevokedAtVersion(ctx context.Context, from, to common.Address) (uint32, error) {
	return r.w.RevokedAtVersion(ctx, from, to)
}

type nodeSim struct {
	*sim
	engA, engB *embassyjobs.NodeEngine
}

// newNodeSim is the two-node simulation without Temporal: each node records
// finalized logs (Dispatcher with no Temporal) and its embassyjobs.NodeEngine steps.
func newNodeSim(t *testing.T, scope ...string) *nodeSim {
	t.Helper()
	fc := newFakeChain(common.HexToAddress("0x00000000000000000000000000000000000e1b05"))
	s := &sim{t: t, chain: fc}
	s.a, s.b = s.newNode("A", simOpts{}), s.newNode("B", simOpts{})
	if scope == nil {
		scope = []string{"tools/echo"}
	}
	fc.activateLink(s.a.addr, s.b.addr, 1, scope...)
	require.NoError(t, embassyjobs.SaveLinkScope(s.b.db, s.a.addr, s.b.addr, 1, models.EmbassyScopeAgreed, scope))
	ns := &nodeSim{sim: s}
	mk := func(n *simNode) *embassyjobs.NodeEngine {
		n.disp.Temporal = nil
		w := &nodeWriter{c: fc, self: n.addr}
		return &embassyjobs.NodeEngine{A: n.acts, JobState: func(_ context.Context, id *big.Int) (chain.EmbassyJob, error) { return fc.job(id.String()), nil }, Chain: newFakeQueue(w), Reads: fakeReads{reg: &fakeRegistry{c: fc}, w: w},
			Signer: embassyblob.NewKeySigner(n.key)}
	}
	ns.engA, ns.engB = mk(s.a), mk(s.b)
	return ns
}

// pump hands recorded logs to each node and steps both engines.
func (s *nodeSim) pump(t *testing.T, rounds int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < rounds; i++ {
		for _, n := range []*simNode{s.a, s.b} {
			for done := false; !done; {
				select {
				case l := <-n.feed:
					require.NoError(t, n.disp.Handle(ctx, l))
				default:
					done = true
				}
			}
		}
		require.NoError(t, s.engA.Step(ctx))
		require.NoError(t, s.engB.Step(ctx))
	}
}

func (s *nodeSim) rowB(t *testing.T) models.EmbassyJob {
	t.Helper()
	var r models.EmbassyJob
	require.NoError(t, s.b.db.Where("direction = ?", models.EmbassyJobIn).Take(&r).Error)
	return r
}

func TestNodeEngine_JobRoundTripWithApproval(t *testing.T) {
	s := newNodeSim(t)
	ctx := context.Background()
	out, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/echo", map[string]any{"msg": "hi"})
	require.NoError(t, err)

	s.pump(t, 4)
	in := s.rowB(t)
	require.Equal(t, models.EmbassyJobWaitingApproval, in.State, "policy asks the operator")
	require.Zero(t, s.b.runner.count(), "nothing runs before approval")

	_, err = s.engB.Decide(ctx, "0xop", in.ID, true, 0)
	require.NoError(t, err)
	s.pump(t, 6)

	require.Equal(t, 1, s.b.runner.count(), "the tool ran exactly once")
	require.Equal(t, models.EmbassyJobCompleted, s.rowB(t).State)
	var a models.EmbassyJob
	require.NoError(t, s.a.db.First(&a, out.ID).Error)
	require.Equal(t, models.EmbassyJobCompleted, a.State, "A fetched, checked and opened the result: %s", a.Error)
	require.True(t, a.ResultOK)

	// More steps change nothing: the tool never runs again.
	s.pump(t, 3)
	require.Equal(t, 1, s.b.runner.count())
}

func TestNodeEngine_RejectsResultThatDoesNotMatchFinalizedHash(t *testing.T) {
	s := newNodeSim(t)
	ctx := t.Context()
	out, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/echo", map[string]any{"msg": "hi"})
	require.NoError(t, err)
	s.pump(t, 4)
	in := s.rowB(t)
	require.Equal(t, models.EmbassyJobWaitingApproval, in.State)
	s.b.serve.Store(http.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var result models.EmbassyJob
		if err := s.b.db.First(&result, in.ID).Error; err != nil || result.ResultSize == 0 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(make([]byte, result.ResultSize))
	})))
	_, err = s.engB.Decide(ctx, "0xop", in.ID, true, 0)
	require.NoError(t, err)
	s.pump(t, 6)
	var got models.EmbassyJob
	require.NoError(t, s.a.db.First(&got, out.ID).Error)
	require.Equal(t, models.EmbassyJobFailed, got.State)
	require.Equal(t, "result blob unusable (hash/size)", got.Error)
	require.False(t, got.ResultOK)
}

func TestNodeEngine_OutOfScopeToolIsRejected(t *testing.T) {
	s := newNodeSim(t, "tools/echo")
	ctx := context.Background()
	out, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/other", map[string]any{})
	require.NoError(t, err)
	s.pump(t, 6)

	in := s.rowB(t)
	require.Equal(t, models.EmbassyJobRejected, in.State)
	require.EqualValues(t, chain.ReasonPolicyScope, in.ReasonCode)
	var a models.EmbassyJob
	require.NoError(t, s.a.db.First(&a, out.ID).Error)
	require.Equal(t, models.EmbassyJobRejected, a.State)
	require.EqualValues(t, chain.ReasonPolicyScope, a.ReasonCode)
	require.Zero(t, s.b.runner.count())
}

func TestNodeEngine_OperatorRejectionReachesSender(t *testing.T) {
	s := newNodeSim(t)
	ctx := context.Background()
	out, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/echo", map[string]any{})
	require.NoError(t, err)
	s.pump(t, 4)
	_, err = s.engB.Decide(ctx, "0xop", s.rowB(t).ID, false, 0)
	require.NoError(t, err)
	_, err = s.engB.Decide(ctx, "0xop", s.rowB(t).ID, true, 0)
	require.Error(t, err, "a second decision is refused")
	s.pump(t, 4)
	var a models.EmbassyJob
	require.NoError(t, s.a.db.First(&a, out.ID).Error)
	require.Equal(t, models.EmbassyJobRejected, a.State)
	require.EqualValues(t, chain.ReasonOperator, a.ReasonCode)
}

func TestNodeEngine_InterruptedRunIsNotRepeated(t *testing.T) {
	s := newNodeSim(t)
	ctx := context.Background()
	_, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/echo", map[string]any{})
	require.NoError(t, err)
	s.pump(t, 4)
	in := s.rowB(t)
	// The node died after moving the row to running, before completeJob.
	require.NoError(t, s.b.db.Model(&models.EmbassyJob{}).Where("id = ?", in.ID).
		Updates(map[string]any{"state": models.EmbassyJobRunning, "workflow_id": ""}).Error)
	s.pump(t, 2)
	got := s.rowB(t)
	require.Equal(t, models.EmbassyJobFailed, got.State)
	require.True(t, strings.Contains(got.Error, "interrupted"))
	require.Zero(t, s.b.runner.count())
}

func TestNodeEngine_StaleKeyIsResealedOnce(t *testing.T) {
	s := newNodeSim(t)
	ctx := context.Background()
	// B rotates between A's registry read and its createJob.
	s.chain.beforeCreate = func(common.Address) {
		n := s.chain.node(s.b.addr)
		pub, err := s.b.keys.Rotate(ctx, s.b.kr, 2, false, time.Now())
		require.NoError(t, err)
		n.EncPubKey, n.KeyVersion = pub, 2
		s.chain.setNode(s.b.addr, n)
	}
	out, err := s.a.svc.Submit(ctx, "0xuser", s.b.addr.Hex(), "tools/echo", map[string]any{})
	require.NoError(t, err)
	s.pump(t, 4)
	var a models.EmbassyJob
	require.NoError(t, s.a.db.First(&a, out.ID).Error)
	require.NotNil(t, a.JobID, "createJob landed on the second try: %s %s", a.State, a.Error)
	require.EqualValues(t, 2, a.ToKeyVersion)
}

// Links on the node: the shared embassyjobs.LinksService over the node queue, with the
// finalized mirror written by the node's own listener.
func TestNodeLinks_ProposeAcceptGrantWidensScope(t *testing.T) {
	fc := newFakeChain(common.HexToAddress("0x00000000000000000000000000000000000e1b06"))
	s := &sim{t: t, chain: fc}
	s.a, s.b = s.newNode("A", simOpts{}), s.newNode("B", simOpts{})
	ns := &nodeSim{sim: s}
	ctx := context.Background()
	links := map[*simNode]*embassyjobs.LinksService{}
	for _, n := range []*simNode{s.a, s.b} {
		n.disp.Temporal = nil
		q := newFakeQueue(&nodeWriter{c: fc, self: n.addr})
		links[n] = &embassyjobs.LinksService{DB: n.db, Self: n.addr, Chain: &embassyjobs.NodeLinkChain{Queue: q, Poll: time.Millisecond}}
	}
	drain := func() {
		for _, n := range []*simNode{s.a, s.b} {
			for done := false; !done; {
				select {
				case l := <-n.feed:
					require.NoError(t, n.disp.Handle(ctx, l))
				default:
					done = true
				}
			}
		}
	}
	_ = ns
	res, err := links[s.a].Do(ctx, "0xop-a", chaintq.LinkOpPropose, s.b.addr.Hex(), embassyjobs.LinkRequest{Tools: []string{"tools/echo"}})
	require.NoError(t, err)
	require.False(t, res.Pending)
	drain()
	// B accepts the list it was offered (here typed; the gateway fetches it
	// from A over /peer/v1 and checks the hash).
	_, err = links[s.b].Do(ctx, "0xop-b", chaintq.LinkOpAccept, s.a.addr.Hex(), embassyjobs.LinkRequest{Tools: []string{"tools/other"}})
	var le *embassyjobs.LinkOpError
	require.ErrorAs(t, err, &le, "a list that does not hash to the pending scope is refused before sending")
	require.Equal(t, "scope_mismatch", le.Code)
	_, err = links[s.b].Do(ctx, "0xop-b", chaintq.LinkOpAccept, s.a.addr.Hex(), embassyjobs.LinkRequest{Tools: []string{"tools/echo"}})
	require.NoError(t, err)
	drain()
	_, err = links[s.b].Do(ctx, "0xop-b", chaintq.LinkOpGrant, s.a.addr.Hex(), embassyjobs.LinkRequest{Tools: []string{"tools/more"}})
	require.NoError(t, err)
	drain()

	views, err := links[s.b].List(ctx)
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, "active", views[0].State)
	require.ElementsMatch(t, []string{"tools/echo", "tools/more"}, views[0].EffectiveTools)
	scope, err := (&embassyjobs.DBScopeProvider{DB: s.b.db}).EffectiveScope(ctx, s.a.addr, s.b.addr, views[0].Version)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"tools/echo", "tools/more"}, scope)
}

func TestNodeCancelDurableAndScoped(t *testing.T) {
	for _, rounds := range []int{0, 1, 4} {
		t.Run(fmt.Sprint(rounds), func(t *testing.T) {
			s := newNodeSim(t)
			ctx := t.Context()
			row, err := s.a.svc.Submit(ctx, "sender", s.b.addr.Hex(), "tools/echo", map[string]any{})
			require.NoError(t, err)
			s.pump(t, rounds)
			_, err = s.engA.Cancel(ctx, "other", row.ID)
			require.ErrorIs(t, err, embassyjobs.ErrNotFound)
			for i := 0; i < 2; i++ {
				_, err = s.engA.Cancel(ctx, "sender", row.ID)
				require.NoError(t, err)
			}
			s.pump(t, 6)
			result, err := s.a.svc.Get(ctx, "sender", row.ID, false)
			require.NoError(t, err)
			require.Equal(t, models.EmbassyJobCancelled, result.State)
			require.Zero(t, s.b.runner.count())
		})
	}
}

func TestNodeConcurrentDecisionAndAcceptedCancel(t *testing.T) {
	s := newNodeSim(t)
	ctx := t.Context()
	row, err := s.a.svc.Submit(ctx, "sender", s.b.addr.Hex(), "tools/echo", map[string]any{})
	require.NoError(t, err)
	require.NoError(t, s.b.db.Create(&models.EmbassyToolPolicy{Peer: "*", Tool: "*", Mode: "auto"}).Error)
	s.b.acts.Policy = &embassyjobs.DBPolicy{DB: s.b.db}
	s.pump(t, 4)
	in := s.rowB(t)
	require.Equal(t, models.EmbassyJobWaitingApproval, in.State)
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { _, err := s.engB.Decide(ctx, "officer", in.ID, true, 0); results <- err }()
	}
	first, second := <-results, <-results
	require.NotEqual(t, first == nil, second == nil)
	require.Len(t, s.engB.Chain.(*fakeQueue).ops, 1)
	_, err = s.engA.Cancel(ctx, "sender", row.ID)
	require.ErrorIs(t, err, embassyjobs.ErrConflict)
}
