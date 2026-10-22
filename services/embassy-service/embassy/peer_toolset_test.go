package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const peerAddr = "0x00000000000000000000000000000000000000b2"

// fakePeerCaller records what the executor asked the jobs API for and answers
// with a canned status/body.
type fakePeerCaller struct {
	status int
	body   string
	err    error

	calls                       int
	wallet, peer, tool, jobsGet string
	args                        map[string]any
	wait                        time.Duration
	jobID                       uint64
}

func (f *fakePeerCaller) Submit(_ context.Context, wallet, peer, tool string, args map[string]any, wait time.Duration) (int, []byte, error) {
	f.calls++
	f.wallet, f.peer, f.tool, f.args, f.wait = wallet, peer, tool, args, wait
	return f.status, []byte(f.body), f.err
}

func (f *fakePeerCaller) Job(_ context.Context, wallet string, id uint64) (int, []byte, error) {
	f.calls++
	f.wallet, f.jobID, f.jobsGet = wallet, id, "get"
	return f.status, []byte(f.body), f.err
}

// peerFixture creates a peer toolset the way embassyjobs' sync does.
func peerFixture(t *testing.T, db *gorm.DB) (*models.ToolSet, []models.ToolDef) {
	t.Helper()
	ts := &models.ToolSet{
		Slug: "peer-" + peerAddr[2:], Name: "Remote node", OwnerWallet: "0xselfnode",
		BaseURL: peerScheme + peerAddr, Kind: KindEmbassyPeer, AuthType: "none",
		Visibility: "published", SpendCost: 0, Status: "active", RevisionID: 1,
	}
	require.NoError(t, db.Create(ts).Error)
	// ToolSet.SpendCost has `default:1`, which Create applies to a zero value;
	// the real sync (embassyjobs) zeroes it the same way.
	require.NoError(t, db.Model(ts).Update("spend_cost", 0).Error)
	defs := []models.ToolDef{
		{ToolSetID: ts.ID, Name: toolCallRemote, Status: "active", InputSchema: `{"type":"object"}`},
		{ToolSetID: ts.ID, Name: toolGetJob, Status: "active", InputSchema: `{"type":"object"}`},
	}
	require.NoError(t, db.Create(&defs).Error)
	return ts, defs
}

func callPeerTool(t *testing.T, exec *Executor, ts *models.ToolSet, defs []models.ToolDef, wallet, tool string, args map[string]any, agentID uint) (string, bool) {
	t.Helper()
	res, err := exec.Call(context.Background(), ts, defs, wallet, "mcp", tool, args, agentID)
	require.NoError(t, err)
	require.NotEmpty(t, res.Content)
	return res.Content[0].Text, res.IsError
}

func TestPeerToolset_CompletedCallReturnsTheRemoteOutput(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)
	fake := &fakePeerCaller{status: 200, body: `{"id":7,"state":"completed","result":{"v":1,"ok":true,"output":{"rows":3}}}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)

	text, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote,
		map[string]any{"tool": "crm/lookup", "args": map[string]any{"q": "acme"}}, 0)
	require.False(t, isErr, text)
	require.JSONEq(t, `{"rows":3}`, text)
	require.Equal(t, "0xcaller", fake.wallet, "the job is submitted as the calling wallet")
	require.Equal(t, peerAddr, fake.peer, "the peer comes from the toolset, never from the model")
	require.Equal(t, "crm/lookup", fake.tool)
	require.Equal(t, map[string]any{"q": "acme"}, fake.args)
	require.Equal(t, peerCallWait, fake.wait)
}

func TestPeerToolset_StillRunningHandsBackAJobIDToPoll(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)
	fake := &fakePeerCaller{status: 200, body: `{"id":9,"state":"waiting_approval"}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)

	text, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 0)
	require.False(t, isErr, "an in-flight job is not an error")
	require.Contains(t, text, "#9")
	require.Contains(t, text, toolGetJob)
	require.Contains(t, text, `"job_id": 9`)

	fake.body = `{"id":9,"state":"completed","result":{"ok":true,"output":"done"}}`
	text, isErr = callPeerTool(t, exec, ts, defs, "0xcaller", toolGetJob, map[string]any{"job_id": float64(9)}, 0)
	require.False(t, isErr)
	require.Equal(t, `"done"`, text)
	require.Equal(t, uint64(9), fake.jobID)
	require.Equal(t, "0xcaller", fake.wallet, "only the submitter can read the job")
}

func TestPeerToolset_FailuresAreToolErrorsNotCrashes(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)
	exec := NewExecutor(svc, LocalSpendGate{})

	for name, tc := range map[string]struct {
		status   int
		body     string
		contains string
	}{
		"rejected":     {200, `{"id":3,"state":"rejected","reason_code":5}`, "rejected job #3"},
		"remote error": {200, `{"id":3,"state":"completed","result":{"ok":false,"error":"boom"}}`, "boom"},
		"expired":      {200, `{"id":3,"state":"expired","error":"no answer"}`, "no answer"},
		"no link":      {409, `{"error":"no active link to that node"}`, "no active link"},
		"not yours":    {404, `{"error":"job not found"}`, "job not found"},
	} {
		t.Run(name, func(t *testing.T) {
			exec.SetPeerCaller(&fakePeerCaller{status: tc.status, body: tc.body})
			text, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 0)
			require.True(t, isErr)
			require.Contains(t, text, tc.contains)
			require.NotContains(t, text, "HTTP 4", "no fictional HTTP prefix")
		})
	}

	t.Run("jobs API down is a free upstream failure", func(t *testing.T) {
		exec.SetPeerCaller(&fakePeerCaller{err: errors.New("connection refused")})
		text, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 0)
		require.True(t, isErr)
		require.Contains(t, text, "upstream call failed")
	})
	t.Run("jobs API 5xx", func(t *testing.T) {
		exec.SetPeerCaller(&fakePeerCaller{status: 503, body: `{}`})
		_, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 0)
		require.True(t, isErr)
	})
}

func TestPeerToolset_RefusesWithoutACallerAndBadArguments(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)

	noCaller := NewExecutor(svc, LocalSpendGate{}) // embassyjobs worker / monolith
	text, isErr := callPeerTool(t, noCaller, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 0)
	require.True(t, isErr)
	require.Contains(t, text, "not available on this deployment")

	fake := &fakePeerCaller{status: 200, body: `{}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)
	for _, args := range []map[string]any{{}, {"tool": ""}, {"tool": "no-slash"}} {
		_, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, args, 0)
		require.True(t, isErr, "%v", args)
	}
	_, isErr = callPeerTool(t, exec, ts, defs, "0xcaller", toolGetJob, map[string]any{}, 0)
	require.True(t, isErr)
	require.Zero(t, fake.calls, "bad arguments never reach the jobs API")
}

// The agent grant layer applies to peer toolsets like to any other: an agent
// with no enabled grant cannot reach a remote node.
func TestPeerToolset_AgentNeedsAGrant(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)
	fake := &fakePeerCaller{status: 200, body: `{"id":1,"state":"completed","result":{"ok":true,"output":1}}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)

	text, isErr := callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 77)
	require.True(t, isErr)
	require.Contains(t, text, "agent not authorized")
	require.Zero(t, fake.calls)

	require.NoError(t, db.Create(&models.AgentToolSetGrant{AgentID: 77, ToolSetID: ts.ID, ToolSetSlug: ts.Slug, OwnerWallet: "0xcaller", Enabled: true}).Error)
	_, isErr = callPeerTool(t, exec, ts, defs, "0xcaller", toolCallRemote, map[string]any{"tool": "crm/lookup"}, 77)
	require.False(t, isErr)
	require.Equal(t, 1, fake.calls)
}

// A peer must not be able to use this node as a relay: an inbound job that
// names one of our peer toolsets is refused before anything is forwarded,
// even when a caller happens to be wired.
func TestPeerToolset_InboundJobsCannotRelay(t *testing.T) {
	svc, db := newTestService(t)
	ts, defs := peerFixture(t, db)
	fake := &fakePeerCaller{status: 200, body: `{"id":1,"state":"completed","result":{"ok":true,"output":1}}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)

	res, err := exec.Call(context.Background(), ts, defs, ts.OwnerWallet, SourceEmbassyInbound, toolCallRemote,
		map[string]any{"tool": "crm/lookup"}, 0)
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].Text, "cannot be relayed")
	require.Zero(t, fake.calls)
}

// The periodic health pass must neither probe a peer (that would submit a job
// to another institution) nor rewrite the status the link sync owns.
func TestPeerToolset_HealthPassLeavesItAlone(t *testing.T) {
	svc, db := newTestService(t)
	ts, _ := peerFixture(t, db)
	require.NoError(t, db.Model(ts).Update("status", "inactive").Error)
	fake := &fakePeerCaller{status: 200, body: `{}`}
	exec := NewExecutor(svc, LocalSpendGate{})
	exec.SetPeerCaller(fake)

	checked, broken, err := svc.ValidateToolSet(context.Background(), exec, ts.Slug)
	require.NoError(t, err)
	require.Zero(t, checked+broken)
	require.Zero(t, fake.calls)
	var after models.ToolSet
	require.NoError(t, db.First(&after, ts.ID).Error)
	require.Equal(t, "inactive", after.Status, "the sync's verdict stands")
}

func TestHTTPPeerCaller_ForwardsTheWalletAndBody(t *testing.T) {
	var gotWallet, gotPath, gotMethod string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotWallet, gotPath, gotMethod = r.Header.Get("X-Wallet-Address"), r.URL.Path, r.Method
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1,"state":"open"}`))
	}))
	defer srv.Close()
	c := NewHTTPPeerCaller(srv.URL + "/")

	status, body, err := c.Submit(context.Background(), "0xcaller", peerAddr, "crm/lookup", nil, 25*time.Second)
	require.NoError(t, err)
	require.Equal(t, 200, status)
	require.JSONEq(t, `{"id":1,"state":"open"}`, string(body))
	require.Equal(t, "0xcaller", gotWallet)
	require.Equal(t, http.MethodPost, gotMethod)
	require.Equal(t, "/api/v1/embassy/jobs", gotPath)
	require.Equal(t, peerAddr, gotBody["peer"])
	require.Equal(t, "crm/lookup", gotBody["tool"])
	require.EqualValues(t, 25, gotBody["wait_seconds"])
	require.Equal(t, map[string]any{}, gotBody["args"], "nil args become {}")

	_, _, err = c.Job(context.Background(), "0xcaller", 12)
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, gotMethod)
	require.Equal(t, "/api/v1/embassy/jobs/12", gotPath)

	srv.Close()
	_, _, err = c.Job(context.Background(), "0xcaller", 12)
	require.Error(t, err, "an unreachable jobs API is an error, not a status")
}
