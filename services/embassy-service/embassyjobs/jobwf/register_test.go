package jobwf

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

var peerB = common.HexToAddress("0x00000000000000000000000000000000000000b2")

// hex32 decodes a 0x-prefixed 32-byte hex string (test copy of the package's).
func hex32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil || len(b) != 32 {
		return out, errors.New("want 32 bytes of hex")
	}
	copy(out[:], b)
	return out, nil
}

func TestWorkerOptions_Bounded(t *testing.T) {
	o := WorkerOptions(0, 0)
	require.Equal(t, 16, o.MaxConcurrentActivityExecutionSize)
	require.Equal(t, 16, o.MaxConcurrentWorkflowTaskExecutionSize)
	o = WorkerOptions(3, 1)
	require.Equal(t, 3, o.MaxConcurrentActivityExecutionSize)
	require.GreaterOrEqual(t, o.MaxConcurrentWorkflowTaskPollers, 2)
}

func TestSubmitHandler_StartsOutboundWorkflowFromIDsOnly(t *testing.T) {
	st := &fakeStarter{}
	h := SubmitHandler(st, "embassy-jobs-tq")
	body, _ := json.Marshal(embassyjobs.SubmitPayload{RowID: 4, Peer: peerB.Hex(), WorkflowID: "embassy-job-sub-4-abcd"})
	require.NoError(t, h(context.Background(), outbox.Event{ID: 1, Topic: embassyjobs.TopicJobSubmit, Payload: body}))
	require.Equal(t, "embassy-job-sub-4-abcd", st.opts.ID)
	require.Equal(t, "embassy-jobs-tq", st.opts.TaskQueue)
	require.Equal(t, embassyjobs.OutboundInput{RowID: 4, Peer: peerB.Hex()}, st.args[0])

	st.err = &serviceerror.WorkflowExecutionAlreadyStarted{}
	require.NoError(t, h(context.Background(), outbox.Event{ID: 1, Topic: embassyjobs.TopicJobSubmit, Payload: body}), "redelivery is a dedupe")
	require.Error(t, h(context.Background(), outbox.Event{ID: 2, Topic: embassyjobs.TopicJobSubmit, Payload: []byte(`{"row_id":0}`)}))
}

type fakeStarter struct {
	opts client.StartWorkflowOptions
	args []interface{}
	err  error
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, _ interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.opts, f.args = o, args
	return nil, f.err
}
