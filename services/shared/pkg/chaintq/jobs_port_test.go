package chaintq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/stretchr/testify/require"
)

// Link and job writes share the agreement queue: the same (op, ref) is one
// task, and a write the client could not send ends "failed" with its cause.
func TestAnchorPort_QueuesLinkAndJobWrites(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			port, err := NewAnchorPort(AnchorPortConfig{DB: db,
				Jobs: func() (*chain.EmbassyJobsClient, error) { return nil, errors.New("vault is locked") }})
			require.NoError(t, err)
			defer port.Close()

			in := JobsWriteInput{Op: JobsOpLinkPropose, Peer: nodeB.Hex(), ScopeHash: "0x" + h32([32]byte{1})}
			id1, err := port.SubmitLinkOrJob(ctx, in, "propose-1")
			require.NoError(t, err)
			id2, err := port.SubmitLinkOrJob(ctx, in, "propose-1")
			require.NoError(t, err)
			require.Equal(t, id1, id2, "same op and ref is one task")

			var task embassyports.ChainTask
			require.Eventually(t, func() bool {
				task, err = port.TaskStatus(ctx, id1)
				return err == nil && task.Status == "failed"
			}, 5*time.Second, 10*time.Millisecond)
			typ, msg := JobsTaskOutcome(task)
			require.Equal(t, "", typ)
			require.Contains(t, msg, "vault is locked")

			_, err = port.SubmitLinkOrJob(ctx, JobsWriteInput{Op: "propose"}, "x")
			require.Error(t, err, "agreement ops are not link/job ops")
			_, err = port.SubmitLinkOrJob(ctx, in, "")
			require.Error(t, err, "ref id is required")
		})
	}
}

func TestJobsTaskOutcome_SplitsTypedError(t *testing.T) {
	typ, msg := JobsTaskOutcome(embassyports.ChainTask{Error: ErrTypeEmbassyStaleKey + ": key version 2 is not current"})
	require.Equal(t, ErrTypeEmbassyStaleKey, typ)
	require.Equal(t, "key version 2 is not current", msg)
	typ, msg = JobsTaskOutcome(embassyports.ChainTask{Error: "dial tcp: refused"})
	require.Equal(t, "", typ)
	require.Equal(t, "dial tcp: refused", msg)
}

func TestChainRegistryPort_QueuesLinkOrJob(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			port, err := NewAnchorPort(AnchorPortConfig{DB: db,
				Jobs: func() (*chain.EmbassyJobsClient, error) { return nil, errors.New("offline") }})
			require.NoError(t, err)
			defer port.Close()
			reg := ChainRegistryPort{Queue: port}
			tk, err := reg.SubmitLinkOrJob(ctx, embassyports.LinkOrJobOp{Op: JobsOpJobAccept, JobID: "42", Payload: []byte(`{}`)})
			require.NoError(t, err)
			require.NotEmpty(t, tk.TaskID)
			require.Equal(t, JobsTaskKind(JobsOpJobAccept), tk.Kind)
			_, err = reg.SubmitLinkOrJob(ctx, embassyports.LinkOrJobOp{Op: "submit_job", JobID: "1"})
			require.Error(t, err)
		})
	}
}
