package embassy

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/mcp"
)

// AdminHandler exposes the operator approval surface as its own MCP server —
// deliberately reusing the wire protocol so the TUI's existing JSON-RPC client
// needs zero changes to talk to it. It is a separate mcp.Handler from the
// project toolset served at /mcp, so none of these tools can ever appear in the
// tool list the platform introspects; mounting it is conditional on
// MCP_ADMIN_TOKEN (see Config.AdminEnabled).
type AdminHandler struct {
	store          Store
	runner         *Runner
	providerName   string
	providerModel  string
}

var _ mcp.Handler = (*AdminHandler)(nil)

// NewAdminHandler wires the approval surface. runner may be nil on an embassy
// with no local LLM configured — run_assignment then reports that plainly
// instead of the binary refusing to serve the read-only tools.
func NewAdminHandler(store Store, runner *Runner, providerName, providerModel string) *AdminHandler {
	return &AdminHandler{
		store:         store,
		runner:        runner,
		providerName:  providerName,
		providerModel: providerModel,
	}
}

func (h *AdminHandler) ServerName() string { return "mcpbase-admin" }

// Tool names of the admin surface, exported so the wiring and the TUI agree on
// spelling without duplicating string literals.
const (
	ToolListReports   = "list_reports"
	ToolGetReport     = "get_report"
	ToolApproveReport = "approve_report"
	ToolRejectReport  = "reject_report"
	ToolRetryReport   = "retry_report"
	ToolRunAssignment = "run_assignment"
	ToolRunnerStatus  = "runner_status"

	ToolListAssignments = "list_assignments"
)

// ListTools returns the eight operator tools. These are intentionally absent
// from the project handler's list: approval must not be reachable from the
// route the platform (or the local model) talks to.
func (h *AdminHandler) ListTools(context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{
		{
			Name:        ToolListReports,
			Description: "Lists local run reports as summaries, optionally filtered by state",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"state":{"type":"string","description":"pending_approval, approved, delivering, delivered, rejected or dead; omit for all"}}}`),
		},
		{
			Name:        ToolGetReport,
			Description: "Returns one report in full, including every tool call's arguments and result uncropped",
			InputSchema: reportIDSchema(),
		},
		{
			Name:        ToolApproveReport,
			Description: "Approves a pending report, releasing it to the delivery outbox",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"report_id":{"type":"string"},"approved_by":{"type":"string","description":"operator identity recorded on the report"}},"required":["report_id","approved_by"]}`),
		},
		{
			Name:        ToolRejectReport,
			Description: "Rejects a pending report; a rejected report is never delivered",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"report_id":{"type":"string"},"reason":{"type":"string"}},"required":["report_id","reason"]}`),
		},
		{
			Name:        ToolRetryReport,
			Description: "Returns a dead report to the outbox with its attempt counter reset",
			InputSchema: reportIDSchema(),
		},
		{
			Name:        ToolRunAssignment,
			Description: "Runs one synced assignment now with the local model; blocks until the run finishes",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"assignment_id":{"type":"integer","minimum":1}},"required":["assignment_id"]}`),
		},
		{
			Name:        ToolRunnerStatus,
			Description: "Reports assignment count, report counts per state and the configured local model",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
		{
			Name:        ToolListAssignments,
			Description: "Lists this embassy's synced assignments, including each one's next and last scheduled run",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
	}, nil
}

func reportIDSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"report_id":{"type":"string"}},"required":["report_id"]}`)
}

// CallTool dispatches one operator tool. Bad input and state-machine refusals
// come back as IsError results rather than JSON-RPC errors, matching the
// project handler: the operator sees the reason in their client instead of a
// transport-level failure.
func (h *AdminHandler) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	switch name {
	case ToolListReports:
		return h.listReports(args)
	case ToolGetReport:
		return h.getReport(args)
	case ToolApproveReport:
		return h.approveReport(args)
	case ToolRejectReport:
		return h.rejectReport(args)
	case ToolRetryReport:
		return h.retryReport(args)
	case ToolRunAssignment:
		return h.runAssignment(ctx, args)
	case ToolRunnerStatus:
		return h.runnerStatus()
	case ToolListAssignments:
		return h.listAssignments()
	default:
		return mcp.TextResult("unknown tool: "+name, true), nil
	}
}

// reportSummary is the list projection: enough to triage, without the tool-call
// payloads that make a full report large. get_report serves the detail.
type reportSummary struct {
	UID          string      `json:"uid"`
	AssignmentID uint        `json:"assignment_id"`
	AgentID      uint        `json:"agent_id"`
	Status       string      `json:"status"`
	State        ReportState `json:"state"`
	Summary      string      `json:"summary,omitempty"`
	ToolCalls    int         `json:"tool_calls"`
	StartedAt    time.Time   `json:"started_at"`
	FinishedAt   time.Time   `json:"finished_at"`
	Attempts     int         `json:"attempts"`
	LastError    string      `json:"last_error,omitempty"`
}

const summaryPreviewLimit = 280

func (h *AdminHandler) listReports(args map[string]any) (*mcp.CallResult, error) {
	state, err := optionalString(args, "state")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}

	var filter func(Report) bool
	if state != "" {
		want := ReportState(state)
		filter = func(r Report) bool { return r.State == want }
	}
	reports, err := h.store.ListReports(filter)
	if err != nil {
		return mcp.TextResult("listing reports failed: "+err.Error(), true), nil
	}

	out := make([]reportSummary, 0, len(reports))
	for _, r := range reports {
		out = append(out, reportSummary{
			UID:          r.UID,
			AssignmentID: r.AssignmentID,
			AgentID:      r.AgentID,
			Status:       r.Status,
			State:        r.State,
			Summary:      truncate(r.Summary, summaryPreviewLimit),
			ToolCalls:    len(r.ToolCalls),
			StartedAt:    r.StartedAt,
			FinishedAt:   r.FinishedAt,
			Attempts:     r.Attempts,
			LastError:    r.LastError,
		})
	}
	return jsonResult(map[string]any{"reports": out, "count": len(out)})
}

func (h *AdminHandler) getReport(args map[string]any) (*mcp.CallResult, error) {
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	report, ok, err := h.store.LoadReport(uid)
	if err != nil {
		return mcp.TextResult("loading report failed: "+err.Error(), true), nil
	}
	if !ok {
		return mcp.TextResult("report not found: "+uid, true), nil
	}
	// Deliberately the whole record: the operator approves what the model
	// actually did, so tool arguments and results are never cropped here.
	return jsonResult(report)
}

func (h *AdminHandler) approveReport(args map[string]any) (*mcp.CallResult, error) {
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	approvedBy, err := requiredString(args, "approved_by")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}

	err = h.store.UpdateReport(uid, func(r *Report) error {
		if r.State != StateReportPendingApproval {
			return fmt.Errorf("report is %s, not %s", r.State, StateReportPendingApproval)
		}
		now := time.Now().UTC()
		r.State = StateReportApproved
		r.ApprovedBy = approvedBy
		r.ApprovedAt = &now
		r.LastError = ""
		r.NextAttemptAt = time.Time{}
		return nil
	})
	return h.mutationResult(uid, "approved", err)
}

func (h *AdminHandler) rejectReport(args map[string]any) (*mcp.CallResult, error) {
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	reason, err := requiredString(args, "reason")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}

	// The outbox pump only picks up approved/delivering reports, so setting the
	// state is the whole of "never deliver this".
	err = h.store.UpdateReport(uid, func(r *Report) error {
		if r.State != StateReportPendingApproval {
			return fmt.Errorf("report is %s, not %s", r.State, StateReportPendingApproval)
		}
		r.State = StateReportRejected
		r.LastError = reason
		return nil
	})
	return h.mutationResult(uid, "rejected", err)
}

func (h *AdminHandler) retryReport(args map[string]any) (*mcp.CallResult, error) {
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}

	err = h.store.UpdateReport(uid, func(r *Report) error {
		if r.State != StateReportDead {
			return fmt.Errorf("report is %s, not %s", r.State, StateReportDead)
		}
		r.State = StateReportApproved
		r.Attempts = 0
		r.NextAttemptAt = time.Time{} // zero value: due on the next sweep
		r.LastError = ""
		return nil
	})
	return h.mutationResult(uid, "requeued", err)
}

func (h *AdminHandler) runAssignment(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	id, err := requiredUint(args, "assignment_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	if h.runner == nil {
		return mcp.TextResult("no local runner is configured on this embassy", true), nil
	}

	assignments, err := h.store.LoadAssignments()
	if err != nil {
		return mcp.TextResult("loading assignments failed: "+err.Error(), true), nil
	}
	var found *Assignment
	for i := range assignments {
		if assignments[i].ID == id {
			found = &assignments[i]
			break
		}
	}
	if found == nil {
		return mcp.TextResult(fmt.Sprintf("assignment not found: %d", id), true), nil
	}

	report, err := h.runner.RunAssignment(ctx, *found)
	if err != nil {
		return mcp.TextResult("run failed: "+err.Error(), true), nil
	}
	return jsonResult(map[string]any{
		"uid":        report.UID,
		"status":     report.Status,
		"state":      report.State,
		"summary":    truncate(report.Summary, summaryPreviewLimit),
		"tool_calls": len(report.ToolCalls),
	})
}

func (h *AdminHandler) runnerStatus() (*mcp.CallResult, error) {
	reports, err := h.store.ListReports(nil)
	if err != nil {
		return mcp.TextResult("listing reports failed: "+err.Error(), true), nil
	}
	assignments, err := h.store.LoadAssignments()
	if err != nil {
		return mcp.TextResult("loading assignments failed: "+err.Error(), true), nil
	}

	byState := map[ReportState]int{}
	for _, r := range reports {
		byState[r.State]++
	}
	return jsonResult(map[string]any{
		"assignments":      len(assignments),
		"reports":          len(reports),
		"pending_approval": byState[StateReportPendingApproval],
		"rejected":         byState[StateReportRejected],
		// The outbox is everything waiting to reach the platform, whether it is
		// queued or mid-flight.
		"outbox":         byState[StateReportApproved] + byState[StateReportDelivering],
		"delivered":      byState[StateReportDelivered],
		"dead":           byState[StateReportDead],
		"provider":       h.providerName,
		"model":          h.providerModel,
		"runner_enabled": h.runner != nil,
	})
}

// listAssignments returns the synced snapshot verbatim, including the
// embassy-local NextRunAt/LastRunAt the schedule loop maintains — without it
// the operator has no way to see when an assignment runs next.
func (h *AdminHandler) listAssignments() (*mcp.CallResult, error) {
	assignments, err := h.store.LoadAssignments()
	if err != nil {
		return mcp.TextResult("loading assignments failed: "+err.Error(), true), nil
	}
	if assignments == nil {
		assignments = []Assignment{}
	}
	return jsonResult(map[string]any{"assignments": assignments, "count": len(assignments)})
}

// mutationResult renders the outcome of a CAS update uniformly.
func (h *AdminHandler) mutationResult(uid, action string, err error) (*mcp.CallResult, error) {
	switch {
	case errors.Is(err, ErrReportNotFound):
		return mcp.TextResult("report not found: "+uid, true), nil
	case err != nil:
		return mcp.TextResult(err.Error(), true), nil
	}
	return jsonResult(map[string]any{"uid": uid, "result": action})
}

func jsonResult(v any) (*mcp.CallResult, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return mcp.TextResult("encoding result failed: "+err.Error(), true), nil
	}
	return mcp.TextResult(string(raw), false), nil
}

func requiredString(args map[string]any, key string) (string, error) {
	v, ok := args[key]
	if !ok {
		return "", fmt.Errorf("%s is required", key)
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("%s must be a non-empty string", key)
	}
	return s, nil
}

func optionalString(args map[string]any, key string) (string, error) {
	v, ok := args[key]
	if !ok || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return s, nil
}

// requiredUint accepts the float64 a JSON number decodes to, as well as the
// integer types a Go caller may pass directly.
func requiredUint(args map[string]any, key string) (uint, error) {
	v, ok := args[key]
	if !ok {
		return 0, fmt.Errorf("%s is required", key)
	}
	var n float64
	switch t := v.(type) {
	case float64:
		n = t
	case int:
		n = float64(t)
	case uint:
		n = float64(t)
	case json.Number:
		parsed, err := t.Float64()
		if err != nil {
			return 0, fmt.Errorf("%s must be a positive integer", key)
		}
		n = parsed
	default:
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	if n < 1 || n != float64(uint(n)) {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return uint(n), nil
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…"
}

// ConstantTimeTokenEqual compares a bearer token in constant time, avoiding a
// timing side-channel on the comparison itself. An empty want never matches:
// "no token configured" is a separate decision the caller makes before this.
func ConstantTimeTokenEqual(got, want string) bool {
	if want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
