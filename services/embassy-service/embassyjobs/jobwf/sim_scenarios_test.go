package jobwf

import (
	"context"
	"github.com/agenttale/embassy-service/embassyjobs"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/workflow"
)

func workflowOpts(name string) workflow.RegisterOptions { return workflow.RegisterOptions{Name: name} }

func autoApprove() embassyjobs.InboundPolicy { return approvePolicy{} }

type approvePolicy struct{}

func (approvePolicy) Decide(context.Context, embassyjobs.PolicyInput) (embassyjobs.PolicyDecision, error) {
	return embassyjobs.PolicyDecision{Action: embassyjobs.DecisionApprove}, nil
}

// Happy path: A → B tool call with operator approval; A gets the result.
func TestSim_HappyPath(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()

	in := s.inboundRow(models.EmbassyJobWaitingApproval)
	require.Equal(t, "tools/echo", in.Tool)
	require.Equal(t, 0, s.b.runner.count(), "nothing runs before approval")
	s.approve(in, true, 0)

	done := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.True(t, done.ResultOK)
	require.Equal(t, chain.JobStateCompleted.String(), done.ChainState)
	v, err := s.a.svc.Get(context.Background(), "0xabc0000000000000000000000000000000000001", out.ID, false)
	require.NoError(t, err)
	require.NotNil(t, v.Result)
	require.Contains(t, string(v.Result.Output), "RESULT-SECRET-"+argSecret)
	require.Equal(t, 1, s.b.runner.count())

	bin := s.inboundRow(models.EmbassyJobCompleted)
	require.Equal(t, "0xop00000000000000000000000000000000000001", bin.DecidedBy)
	require.Equal(t, chain.JobStateCompleted, s.chain.job(*done.JobID).State)

	// Decrypted content is in the DB only sealed.
	require.NotContains(t, done.ContentEnc, "RESULT-SECRET")
	require.NotContains(t, bin.ContentEnc, argSecret)

	checkHistories(t, s.tc, "happy", out.WorkflowID, chaintq.OutboundJobWorkflowID(*done.JobID), chaintq.InboundJobWorkflowID(*done.JobID))
}

func TestSim_OperatorReject(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()
	s.approve(s.inboundRow(models.EmbassyJobWaitingApproval), false, 0)
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonOperator, r.ReasonCode)
	require.Equal(t, 0, s.b.runner.count())
	checkHistories(t, s.tc, "operator_reject", out.WorkflowID, chaintq.InboundJobWorkflowID(*r.JobID))
}

func TestSim_SignedOfficerDecisionAcceptedOnce(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()
	row := s.inboundRow(models.EmbassyJobWaitingApproval)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	actor := "0x0000000000000000000000000000000000000001"
	submit := func(approve bool, signature string) error {
		_, err := s.b.svc.DecideSigned(ctx, actor, row.ID, approve,
			embassyjobs.OfficerDecisionRequest{ReasonCode: 5, Signature: signature})
		return err
	}
	require.NoError(t, submit(false, "0x01"))
	require.ErrorIs(t, submit(true, "0x02"), embassyjobs.ErrConflict)
	result := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonOperator, result.ReasonCode)
	require.Zero(t, s.b.runner.count())
}

func TestSim_ScopeViolation(t *testing.T) {
	s := newSim(t, simOpts{scope: []string{"tools/other"}})
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonPolicyScope, r.ReasonCode)
	require.Equal(t, 0, s.b.runner.count())
}

func TestSim_UnfetchableBlob(t *testing.T) {
	s := newSim(t, simOpts{})
	s.a.serve.Store(http.Handler(http.NotFoundHandler()))
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonBlobFetch, r.ReasonCode)
	require.GreaterOrEqual(t, s.a.hits.Load(), int64(embassyjobs.FetchAttempts), "B retried the fetch")
}

func TestSim_HashMismatch(t *testing.T) {
	s := newSim(t, simOpts{})
	// A's endpoint serves bytes of the right length that do not hash right.
	s.a.serve.Store(http.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var row models.EmbassyJob
		require.NoError(t, s.a.db.Where("direction = ?", models.EmbassyJobOut).Take(&row).Error)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, row.PayloadSize))
	})))
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonBlobFetch, r.ReasonCode)
	require.Equal(t, 0, s.b.runner.count())
}

// The peer rotates between A's registry read and createJob: StaleKeyVersion
// revert, A re-reads, re-seals to the new key and the job goes through.
func TestSim_StaleKeyVersionRetry(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove()})
	s.chain.beforeCreate = func(common.Address) {
		pub, err := s.b.keys.Rotate(context.Background(), s.b.kr, 2, false, time.Now())
		require.NoError(t, err)
		n := s.chain.node(s.b.addr)
		n.EncPubKey, n.KeyVersion = pub, 2
		s.chain.setNode(s.b.addr, n)
	}
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.EqualValues(t, 2, r.ToKeyVersion)
	require.Equal(t, 1, s.b.runner.count())
}

// B emergency-rotated locally; a job sealed to the compromised version is
// rejected with 6 without fetching the blob.
func TestSim_EmergencyRotatedKey(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove()})
	_, err := s.b.keys.Rotate(context.Background(), s.b.kr, 2, true, time.Now()) // chain still says v1
	require.NoError(t, err)
	s.b.restartWorkers() // and the tombstone survives a restart
	require.True(t, s.b.acts.Keyring.IsCompromised(1))
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonKeyRevoked, r.ReasonCode)
	require.Zero(t, s.a.hits.Load(), "no blob fetch for a revoked key")
}

// A reused payload blob id (e.g. a retried createJob) is rejected with 8.
func TestSim_DuplicateBlob(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove()})
	out := s.submit()
	first := s.outRow(out.ID, models.EmbassyJobCompleted)
	ph, _ := hex32(first.PayloadHash)
	bid, _ := hex32(first.PayloadBlobID)
	w := &nodeWriter{c: s.chain, self: s.a.addr}
	id2, _, err := w.CreateJob(context.Background(), s.b.addr, 1, ph, bid, first.PayloadSize)
	require.NoError(t, err)
	r := waitRow(t, s.b.db, 20*time.Second, stateIs(models.EmbassyJobRejected), "job_id = ?", id2.String())
	require.EqualValues(t, chain.ReasonDuplicateBlob, r.ReasonCode)
	require.Equal(t, 1, s.b.runner.count())
	require.Equal(t, chain.JobStateRejected, s.chain.job(id2.String()).State)
}

func TestSim_Oversize(t *testing.T) {
	s := newSim(t, simOpts{bMax: 512, bPolicy: autoApprove()})
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobRejected)
	require.EqualValues(t, chain.ReasonSize, r.ReasonCode)
	require.Zero(t, s.a.hits.Load(), "oversize is rejected before any fetch")
}

// Race, cancel first: A's open-timeout cancel lands while B waits for its
// operator → B sees the finalized cancel and never runs the tool.
func TestSim_Race_CancelBeforeAccept(t *testing.T) {
	s := newSim(t, simOpts{settings: func(st *embassyjobs.Settings) { st.OpenTimeout = 3 * time.Second }})
	out := s.submit()
	s.inboundRow(models.EmbassyJobWaitingApproval)
	r := s.outRow(out.ID, models.EmbassyJobCancelled)
	require.Equal(t, chain.JobStateCancelled, s.chain.job(*r.JobID).State)
	s.inboundRow(models.EmbassyJobCancelled)
	require.Equal(t, 0, s.b.runner.count())
}

// Race, cancel lands between B's approval and B's acceptJob: acceptJob
// reverts JobNotOpen → B records cancelled, tool never runs.
func TestSim_Race_CancelWinsAcceptTx(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()
	in := s.inboundRow(models.EmbassyJobWaitingApproval)
	s.chain.beforeAccept = func(id *big.Int) {
		_, err := (&nodeWriter{c: s.chain, self: s.a.addr}).CancelJob(context.Background(), id)
		require.NoError(t, err)
	}
	s.approve(in, true, 0)
	s.inboundRow(models.EmbassyJobCancelled)
	s.outRow(out.ID, models.EmbassyJobCancelled)
	require.Equal(t, 0, s.b.runner.count())
}

// Race, accept first: B accepts; A does not see it yet (its listener is held)
// and its open-timeout cancel reverts JobNotOpen → A keeps waiting and gets
// the result.
func TestSim_Race_AcceptBeforeCancel(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove(), settings: func(st *embassyjobs.Settings) { st.OpenTimeout = 2 * time.Second }})
	block := make(chan struct{})
	s.b.runner.block = block
	out := s.submit()
	s.outRow(out.ID, models.EmbassyJobOpen)
	s.a.hold.Store(true) // A's listener stalls: it will not learn about the accept
	in := waitRow(t, s.b.db, 20*time.Second, stateIs(models.EmbassyJobRunning), "direction = ?", models.EmbassyJobIn)
	require.Equal(t, chain.JobStateAccepted, s.chain.job(*in.JobID).State)
	time.Sleep(3 * time.Second) // A's open timeout fires; cancelJob loses (JobNotOpen)
	require.Equal(t, chain.JobStateAccepted, s.chain.job(*in.JobID).State)
	close(block)
	s.a.hold.Store(false)
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.Equal(t, models.EmbassyJobCompleted, r.State)
	require.Equal(t, 1, s.b.runner.count())
	// A really tried to cancel, and the attempt lost (JobNotOpen).
	h := fetchHistory(t, s.tc, chaintq.OutboundJobWorkflowID(*r.JobID))
	tried, lost := false, false
	for _, ev := range h.Events {
		if a := ev.GetActivityTaskScheduledEventAttributes(); a != nil && a.GetActivityType().GetName() == "CancelJob" {
			tried = true
		}
		if f := ev.GetActivityTaskFailedEventAttributes(); f != nil &&
			f.GetFailure().GetApplicationFailureInfo().GetType() == chaintq.ErrTypeEmbassyJobNotOpen {
			lost = true
		}
	}
	require.True(t, tried && lost, "cancel attempted=%v lost=%v", tried, lost)
	checkHistories(t, s.tc, "accept_before_cancel", out.WorkflowID, chaintq.OutboundJobWorkflowID(*r.JobID))
}

// The listener "crashes" after indexing B's JobAccepted and A's JobCompleted
// but before signalling: both workflows recover from the event index.
func TestSim_LostSignalsRecoverFromIndex(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove()})
	s.b.dt.setDrop(func(_ string, e chaintq.JobEvent) bool { return e.Kind == chaintq.JobEventAccepted })
	s.a.dt.setDrop(func(_ string, e chaintq.JobEvent) bool { return e.Kind == chaintq.JobEventCompleted })
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.Equal(t, 1, s.b.runner.count())
	checkHistories(t, s.tc, "lost_signals", chaintq.OutboundJobWorkflowID(*r.JobID), chaintq.InboundJobWorkflowID(*r.JobID))
}

// Both jobs workers restart mid-flight (B parked in waiting_approval, A
// watching): Temporal replays the histories on the new workers and the job
// completes. The keyring is reloaded from its KEK-sealed rows.
func TestSim_WorkerRestartMidFlight(t *testing.T) {
	s := newSim(t, simOpts{})
	out := s.submit()
	in := s.inboundRow(models.EmbassyJobWaitingApproval)
	s.a.restartWorkers()
	s.b.restartWorkers()
	s.approve(in, true, 0)
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	require.Equal(t, 1, s.b.runner.count())
	checkHistories(t, s.tc, "restart", chaintq.InboundJobWorkflowID(*r.JobID))
}

// A replayed JobCreated log (listener crash before its checkpoint) starts
// nothing new: one inbound row, one workflow, one tool run.
func TestSim_DuplicateJobCreatedDelivery(t *testing.T) {
	s := newSim(t, simOpts{bPolicy: autoApprove()})
	out := s.submit()
	r := s.outRow(out.ID, models.EmbassyJobCompleted)
	var created types.Log
	for _, l := range s.chain.logs {
		if l.Topics[0] == chain.TopicJobCreated {
			created = l
			break
		}
	}
	require.Equal(t, chain.TopicJobCreated, created.Topics[0])
	s.b.feed <- created
	s.b.feed <- created
	time.Sleep(time.Second)
	var n int64
	require.NoError(t, s.b.db.Model(&models.EmbassyJob{}).Where("direction = ?", models.EmbassyJobIn).Count(&n).Error)
	require.EqualValues(t, 1, n)
	require.Equal(t, 1, s.b.runner.count())
	require.True(t, strings.HasPrefix(r.WorkflowID, "embassy-job-out-"))
}
