// Toolsets whose tools run on a linked node of another organisation.

package embassy

// peer_toolset.go executes Kind "embassy_peer" toolsets (E9 #A1): the way an
// agent, a Legend node or the assistant calls a tool on ANOTHER Agent Tale
// node over the chain. The rows are written by the embassyjobs worker (it owns
// the links); this file only runs them, by submitting a federation job through
// that worker's internal jobs API as the calling wallet — so the link scope,
// the operator policy and the peer's own approval all apply exactly as they do
// for a job sent from the TUI or the web.
//
// The remote node's tool schemas are not visible from here (only the names the
// link scope allows), so a peer toolset exposes two generic tools instead of
// one tool per remote tool: call_remote_tool {tool, args} and get_remote_job
// {job_id}. A remote operator may take minutes to approve, so a call waits only
// peerCallWait and otherwise hands back the job id to poll.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/models"
)

// KindEmbassyPeer is a toolset that fronts one linked remote node.
const KindEmbassyPeer = models.ToolSetKindEmbassyPeer

// SourceEmbassyInbound is the call source of a tool run for an inbound
// federation job (the embassyjobs worker's runner).
const SourceEmbassyInbound = "embassy-inbound"

// ErrPeerRelay: an inbound job asked this node to forward the call onward.
var ErrPeerRelay = errors.New("a remote node's job cannot be relayed to another node")

const (
	peerScheme = "embassy-peer://"
	// peerCallWait stays under the 30 s tool-call budgets the chat loop and the
	// Legend runner give a single call.
	peerCallWait = 25 * time.Second
	// Tool names of every peer toolset.
	toolCallRemote = "call_remote_tool"
	toolGetJob     = "get_remote_job"
	maxPeerBody    = 1 << 20
)

// PeerCaller submits and reads federation jobs as a wallet. The production
// implementation talks to the embassyjobs internal API; tests inject a fake.
type PeerCaller interface {
	// Submit sends a job to peer and waits up to wait for it to end.
	Submit(ctx context.Context, wallet, peer, tool string, args map[string]any, wait time.Duration) (status int, body []byte, err error)
	// Job reads one of wallet's own jobs.
	Job(ctx context.Context, wallet string, id uint64) (status int, body []byte, err error)
}

// SetPeerCaller wires the jobs API into Kind "embassy_peer" execution. Left
// unset (the embassyjobs worker itself), such a call is refused.
func (e *Executor) SetPeerCaller(c PeerCaller) { e.peer = c }

// peerOf extracts the peer address from a peer toolset's BaseURL.
func peerOf(ts *models.ToolSet) string { return strings.TrimPrefix(ts.BaseURL, peerScheme) }

// callPeer runs one tool of a peer toolset and flattens the outcome into the
// (body, statusCode) shape the other branches return. A job that ended badly
// is a served call (HTTP 400, and the toolset is free); an unreachable jobs
// API is a Go error.
func (e *Executor) callPeer(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, wallet string, args map[string]any) ([]byte, int, error) {
	if e.peer == nil {
		return nil, 0, fmt.Errorf("remote node calls are not available on this deployment")
	}
	var (
		status int
		body   []byte
		err    error
	)
	switch def.Name {
	case toolCallRemote:
		tool, _ := args["tool"].(string)
		if strings.TrimSpace(tool) == "" || !strings.Contains(tool, "/") {
			return []byte(`tool is required as "<toolset>/<tool>"`), http.StatusBadRequest, nil
		}
		call, _ := args["args"].(map[string]any)
		status, body, err = e.peer.Submit(ctx, wallet, peerOf(ts), tool, call, peerCallWait)
	case toolGetJob:
		id := argInt(args, "job_id", 0)
		if id <= 0 {
			return []byte("job_id is required"), http.StatusBadRequest, nil
		}
		status, body, err = e.peer.Job(ctx, wallet, uint64(id))
	default:
		return nil, 0, fmt.Errorf("unknown peer tool %q", def.Name)
	}
	if err != nil {
		return nil, 0, err
	}
	if status >= 500 {
		return nil, 0, fmt.Errorf("jobs API answered HTTP %d", status)
	}
	if status >= 400 {
		return []byte(apiErrorText(body, status)), http.StatusBadRequest, nil
	}
	text, ok := renderPeerJob(body)
	if !ok {
		return []byte(text), http.StatusBadRequest, nil
	}
	return []byte(text), http.StatusOK, nil
}

func apiErrorText(body []byte, status int) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error != "" {
		return e.Error
	}
	return fmt.Sprintf("the jobs API refused the request (HTTP %d)", status)
}

// renderPeerJob turns a JobView into text a model can act on. ok is false when
// the job ended without a usable result.
func renderPeerJob(body []byte) (text string, ok bool) {
	var j struct {
		ID         uint   `json:"id"`
		State      string `json:"state"`
		ReasonCode int    `json:"reason_code"`
		Error      string `json:"error"`
		Result     *struct {
			OK     bool            `json:"ok"`
			Output json.RawMessage `json:"output"`
			Error  string          `json:"error"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return "the jobs API returned an unreadable answer", false
	}
	switch j.State {
	case "completed":
		if j.Result == nil {
			return fmt.Sprintf("Remote job #%d completed, but its result is no longer available.", j.ID), true
		}
		if !j.Result.OK {
			msg := j.Result.Error
			if msg == "" {
				msg = "the remote tool reported an error"
			}
			return fmt.Sprintf("Remote job #%d failed on the remote node: %s", j.ID, msg), false
		}
		if out := bytes.TrimSpace(j.Result.Output); len(out) > 0 && string(out) != "null" {
			return string(out), true
		}
		return fmt.Sprintf("Remote job #%d completed with no output.", j.ID), true
	case "rejected":
		return fmt.Sprintf("The remote operator rejected job #%d (reason code %d).", j.ID, j.ReasonCode), false
	case "cancelled", "expired", "failed":
		msg := j.Error
		if msg == "" {
			msg = "no further detail"
		}
		return fmt.Sprintf("Remote job #%d ended as %s: %s", j.ID, j.State, msg), false
	}
	return fmt.Sprintf("Remote job #%d is still %q. The remote operator may need to approve it first. "+
		"Check again later with %s {\"job_id\": %d}.", j.ID, j.State, toolGetJob, j.ID), true
}

// httpPeerCaller is the PeerCaller over the embassyjobs internal API. That API
// trusts X-Wallet-Address (it sits behind the same network boundary as every
// internal service and is never published), so the caller's wallet is simply
// forwarded.
type httpPeerCaller struct {
	base   string
	client *http.Client
}

// NewHTTPPeerCaller targets the embassyjobs internal API (EMBASSY_JOBS_SERVICE_URL).
func NewHTTPPeerCaller(baseURL string) PeerCaller {
	return &httpPeerCaller{
		base:   strings.TrimRight(baseURL, "/"),
		client: &http.Client{Timeout: peerCallWait + 15*time.Second},
	}
}

func (c *httpPeerCaller) Submit(ctx context.Context, wallet, peer, tool string, args map[string]any, wait time.Duration) (int, []byte, error) {
	if args == nil {
		args = map[string]any{}
	}
	payload, err := json.Marshal(map[string]any{
		"peer": peer, "tool": tool, "args": args, "wait_seconds": int(wait / time.Second),
	})
	if err != nil {
		return 0, nil, err
	}
	return c.do(ctx, http.MethodPost, "/api/v1/embassy/jobs", wallet, payload)
}

func (c *httpPeerCaller) Job(ctx context.Context, wallet string, id uint64) (int, []byte, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/embassy/jobs/"+url.PathEscape(strconv.FormatUint(id, 10)), wallet, nil)
}

func (c *httpPeerCaller) do(ctx context.Context, method, path, wallet string, payload []byte) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("X-Wallet-Address", wallet)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("embassyjobs unreachable: %w", err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, maxPeerBody))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, out, nil
}
