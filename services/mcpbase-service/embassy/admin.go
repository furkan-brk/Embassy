// Node maintenance tools offered over MCP (status, runs, approvals,
// backup), behind an admin token.

package embassy

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/mcp"
)

// AdminHandler exposes the operator approval surface as its own MCP server —
// deliberately reusing the wire protocol so the TUI's existing JSON-RPC client
// needs zero changes to talk to it. It is a separate mcp.Handler from the
// project toolset served at /mcp, so none of these tools can ever appear in the
// tool list the platform introspects; mounting it is conditional on
// MCP_ADMIN_TOKEN (see Config.AdminEnabled).
type AdminHandler struct {
	store              Store
	runner             *Runner
	providerName       string
	providerModel      string
	approvalAuthorizer func(ctx context.Context, approvedBy, reportID string) error
	prodMode           bool
	maintenanceEnabled bool
	auditRecorder      func(ctx context.Context, eventType string, refs map[string]string)
	auditVerifyFn      func(ctx context.Context, args map[string]any) (any, error)
	auditExportFn      func(ctx context.Context, args map[string]any) (any, error)
	backupFn           func(ctx context.Context, dest string) (any, error)
	restoreFn          func(ctx context.Context, src string) (any, error)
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
		prodMode:      isProductionEnv(),
	}
}

func isProductionEnv() bool {
	for _, key := range []string{"EMBASSY_ENV", "APP_ENV", "MCP_ENV"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
		if v == "prod" || v == "production" {
			return true
		}
	}
	return false
}

// SetProductionMode controls whether approve_report is disabled and omitted
// from ListTools (Plan §8 F-GW-09, K-14: Admin/Operator cannot approve reports
// in production).
func (h *AdminHandler) SetProductionMode(prod bool) {
	h.prodMode = prod
}

// IsProductionMode reports whether production restrictions (K-14) are active.
func (h *AdminHandler) IsProductionMode() bool {
	return h.prodMode
}

// EnableMaintenanceTools controls whether ListTools advertises the F-GW-09
// maintenance tools (audit_verify, audit_export, backup, restore) in addition
// to the core runner tools. CallTool always accepts them.
func (h *AdminHandler) EnableMaintenanceTools(enabled bool) {
	h.maintenanceEnabled = enabled
}

// SetAuditRecorder wires an optional audit callback for operator maintenance
// actions (INTEGRITY_VERIFIED, EXPORT_CREATED, ACCESS_DENIED).
func (h *AdminHandler) SetAuditRecorder(fn func(ctx context.Context, eventType string, refs map[string]string)) {
	h.auditRecorder = fn
}

// SetAuditHandlers wires custom audit verification and signed export callbacks.
func (h *AdminHandler) SetAuditHandlers(
	verifyFn func(ctx context.Context, args map[string]any) (any, error),
	exportFn func(ctx context.Context, args map[string]any) (any, error),
) {
	h.auditVerifyFn = verifyFn
	h.auditExportFn = exportFn
}

// SetBackupHandlers wires custom backup and restore callbacks. When unset,
// AdminHandler uses its built-in atomic store snapshot backup/restore.
func (h *AdminHandler) SetBackupHandlers(
	backupFn func(ctx context.Context, dest string) (any, error),
	restoreFn func(ctx context.Context, src string) (any, error),
) {
	h.backupFn = backupFn
	h.restoreFn = restoreFn
}

// SetApprovalAuthorizer wires the Layer-2 service check (F-GW-03) that
// verifies approvedBy is an on-chain finalized Officer and not an
// Operator/Admin wallet.
func (h *AdminHandler) SetApprovalAuthorizer(fn func(ctx context.Context, approvedBy, reportID string) error) {
	h.approvalAuthorizer = fn
}

func (h *AdminHandler) ServerName() string { return "mcpbase-admin" }

// Tool names of the admin surface, exported so the wiring, embassyctl CLI, and
// the TUI agree on spelling without duplicating string literals.
const (
	ToolListReports   = "list_reports"
	ToolGetReport     = "get_report"
	ToolApproveReport = "approve_report"
	ToolRejectReport  = "reject_report"
	ToolRetryReport   = "retry_report"
	ToolRunAssignment = "run_assignment"
	ToolRunnerStatus  = "runner_status"

	ToolListAssignments = "list_assignments"

	// Maintenance tools for embassyctl (Plan §8 F-GW-09 & F-STO-11).
	ToolAuditVerify = "audit_verify"
	ToolAuditExport = "audit_export"
	ToolBackup      = "backup"
	ToolRestore     = "restore"
)

// ListTools returns the operator tools. These are intentionally absent from the
// project handler's list: approval must not be reachable from the route the
// platform (or the local model) talks to. In production mode (K-14, F-GW-09),
// ToolApproveReport is omitted so the admin surface cannot be used to approve
// reports.
func (h *AdminHandler) ListTools(context.Context) ([]mcp.Tool, error) {
	tools := []mcp.Tool{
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
	}
	if !h.prodMode {
		tools = append(tools, mcp.Tool{
			Name:        ToolApproveReport,
			Description: "Approves a pending report, releasing it to the delivery outbox (dev mode only; disabled in production per K-14)",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"report_id":{"type":"string"},"approved_by":{"type":"string","description":"operator identity recorded on the report"}},"required":["report_id","approved_by"]}`),
		})
	}
	tools = append(tools,
		mcp.Tool{
			Name:        ToolRejectReport,
			Description: "Rejects a pending report; a rejected report is never delivered",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"report_id":{"type":"string"},"reason":{"type":"string"}},"required":["report_id","reason"]}`),
		},
		mcp.Tool{
			Name:        ToolRetryReport,
			Description: "Returns a dead report to the outbox with its attempt counter reset",
			InputSchema: reportIDSchema(),
		},
		mcp.Tool{
			Name:        ToolRunAssignment,
			Description: "Runs one synced assignment now with the local model; blocks until the run finishes",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"assignment_id":{"type":"integer","minimum":1}},"required":["assignment_id"]}`),
		},
		mcp.Tool{
			Name:        ToolRunnerStatus,
			Description: "Reports assignment count, report counts per state and the configured local model",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
		mcp.Tool{
			Name:        ToolListAssignments,
			Description: "Lists this embassy's synced assignments, including each one's next and last scheduled run",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		},
	)
	if h.maintenanceEnabled {
		tools = append(tools,
			mcp.Tool{
				Name:        ToolAuditVerify,
				Description: "Verifies the integrity of the local hash-chain audit trail over an optional index range",
				InputSchema: json.RawMessage(`{"type":"object","properties":{"from":{"type":"string"},"to":{"type":"string"}}}`),
			},
			mcp.Tool{
				Name:        ToolAuditExport,
				Description: "Exports a signed audit bundle in JSON or CSV format",
				InputSchema: json.RawMessage(`{"type":"object","properties":{"format":{"type":"string","description":"json or csv"},"from":{"type":"string"},"to":{"type":"string"}}}`),
			},
			mcp.Tool{
				Name:        ToolBackup,
				Description: "Creates an atomic online backup snapshot of the embassy state",
				InputSchema: json.RawMessage(`{"type":"object","properties":{"dest":{"type":"string","description":"destination file path"}},"required":["dest"]}`),
			},
			mcp.Tool{
				Name:        ToolRestore,
				Description: "Restores embassy state from a backup snapshot and returns a gap report",
				InputSchema: json.RawMessage(`{"type":"object","properties":{"src":{"type":"string","description":"source backup file path"}},"required":["src"]}`),
			},
		)
	}
	return tools, nil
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
		return h.approveReport(ctx, args)
	case ToolRejectReport:
		return h.rejectReport(args)
	case ToolRetryReport:
		return h.retryReport(ctx, args)
	case ToolRunAssignment:
		return h.runAssignment(ctx, args)
	case ToolRunnerStatus:
		return h.runnerStatus()
	case ToolListAssignments:
		return h.listAssignments()
	case ToolAuditVerify:
		return h.auditVerify(ctx, args)
	case ToolAuditExport:
		return h.auditExport(ctx, args)
	case ToolBackup:
		return h.backupState(ctx, args)
	case ToolRestore:
		return h.restoreState(ctx, args)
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

func (h *AdminHandler) approveReport(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	if h.prodMode {
		if h.auditRecorder != nil {
			h.auditRecorder(ctx, "ACCESS_DENIED", map[string]string{
				"reason": "ADMIN_CANNOT_APPROVE_PROD_K14",
				"tool":   ToolApproveReport,
			})
		}
		return mcp.TextResult("ADMIN_CANNOT_APPROVE: approve_report is disabled in production (K-14: Admin/Operator cannot approve reports)", true), nil
	}
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	approvedBy, err := requiredString(args, "approved_by")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	if h.approvalAuthorizer != nil {
		if authErr := h.approvalAuthorizer(ctx, approvedBy, uid); authErr != nil {
			return mcp.TextResult("approval denied: "+authErr.Error(), true), nil
		}
	}

	err = h.store.UpdateReport(uid, func(r *Report) error {
		if r.State != StateReportPendingApproval {
			return fmt.Errorf("report is %s, not %s", r.State, StateReportPendingApproval)
		}
		// An agreement report needs the Officer's signed decision and a
		// finalized anchor (F-DLV-02/03); the admin token cannot stand in.
		if r.AgreementID != "" {
			return fmt.Errorf("agreement reports are approved by an Officer signature, not by approve_report")
		}
		// A failed run (including output that broke its schema twice,
		// F-EXE-07) must never be delivered: reject it or re-run it.
		if r.Status == StatusFailed {
			return fmt.Errorf("report run failed (%s); reject it or run the assignment again", r.LastError)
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

type backupSnapshot struct {
	Version     int          `json:"version"`
	BackedUpAt  time.Time    `json:"backed_up_at"`
	Assignments []Assignment `json:"assignments"`
	Reports     []Report     `json:"reports"`
}

func (h *AdminHandler) auditVerify(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	from, _ := optionalString(args, "from")
	to, _ := optionalString(args, "to")
	if h.auditRecorder != nil {
		h.auditRecorder(ctx, "INTEGRITY_VERIFIED", map[string]string{
			"from": from,
			"to":   to,
		})
	}
	if h.auditVerifyFn != nil {
		res, err := h.auditVerifyFn(ctx, args)
		if err != nil {
			return mcp.TextResult("audit verify failed: "+err.Error(), true), nil
		}
		return jsonResult(res)
	}
	// No hash-chained log wired: say so instead of claiming the trail is valid.
	return mcp.TextResult("audit verify unavailable: this node has no hash-chained audit log (set EMBASSY_DB_DSN)", true), nil
}

func (h *AdminHandler) auditExport(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	format, err := optionalString(args, "format")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "csv" {
		return mcp.TextResult("format must be json or csv", true), nil
	}
	from, _ := optionalString(args, "from")
	to, _ := optionalString(args, "to")
	if h.auditRecorder != nil {
		h.auditRecorder(ctx, "EXPORT_CREATED", map[string]string{
			"format": format,
			"from":   from,
			"to":     to,
		})
	}
	if h.auditExportFn != nil {
		res, err := h.auditExportFn(ctx, args)
		if err != nil {
			return mcp.TextResult("audit export failed: "+err.Error(), true), nil
		}
		return jsonResult(res)
	}
	return mcp.TextResult("audit export unavailable: this node has no hash-chained audit log (set EMBASSY_DB_DSN)", true), nil
}

func (h *AdminHandler) backupState(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	dest, err := requiredString(args, "dest")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	if h.backupFn != nil {
		res, err := h.backupFn(ctx, dest)
		if err != nil {
			return mcp.TextResult("backup failed: "+err.Error(), true), nil
		}
		return jsonResult(res)
	}
	res, err := h.BackupStateFile(dest)
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	return jsonResult(res)
}

// BackupStateFile writes the file-store snapshot (assignments and reports)
// to dest atomically. Custom backup handlers call it to keep the file state
// next to their own (database) dump.
func (h *AdminHandler) BackupStateFile(dest string) (map[string]any, error) {
	if h.store == nil {
		return nil, errors.New("no state store configured")
	}
	assignments, err := h.store.LoadAssignments()
	if err != nil {
		return nil, fmt.Errorf("loading assignments for backup failed: %w", err)
	}
	reports, err := h.store.ListReports(nil)
	if err != nil {
		return nil, fmt.Errorf("listing reports for backup failed: %w", err)
	}
	snap := backupSnapshot{
		Version:     1,
		BackedUpAt:  time.Now().UTC(),
		Assignments: assignments,
		Reports:     reports,
	}
	if err := writeJSONAtomic(dest, snap); err != nil {
		return nil, fmt.Errorf("writing backup snapshot failed: %w", err)
	}
	return map[string]any{
		"dest":         dest,
		"assignments":  len(assignments),
		"reports":      len(reports),
		"backed_up_at": snap.BackedUpAt.Format(time.RFC3339),
	}, nil
}

func (h *AdminHandler) restoreState(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	src, err := requiredString(args, "src")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	if h.restoreFn != nil {
		res, err := h.restoreFn(ctx, src)
		if err != nil {
			return mcp.TextResult("restore failed: "+err.Error(), true), nil
		}
		return jsonResult(res)
	}
	if h.store == nil {
		return mcp.TextResult("no state store configured", true), nil
	}
	var snap backupSnapshot
	if err := readJSON(src, &snap); err != nil {
		return mcp.TextResult("reading backup snapshot failed: "+err.Error(), true), nil
	}
	existingReports, _ := h.store.ListReports(nil)
	existingByUID := make(map[string]bool, len(existingReports))
	for _, r := range existingReports {
		existingByUID[r.UID] = true
	}

	if err := h.store.SaveAssignments(snap.Assignments); err != nil {
		return mcp.TextResult("restoring assignments failed: "+err.Error(), true), nil
	}
	missingRestored := 0
	for _, r := range snap.Reports {
		if !existingByUID[r.UID] {
			missingRestored++
		}
		if err := h.store.SaveReport(r); err != nil {
			return mcp.TextResult("restoring report "+r.UID+" failed: "+err.Error(), true), nil
		}
	}
	return jsonResult(map[string]any{
		"src":                  src,
		"restored_assignments": len(snap.Assignments),
		"restored_reports":     len(snap.Reports),
		"gap_report": map[string]any{
			"missing_before_restore": missingRestored,
			"gap_detected":           missingRestored > 0,
		},
	})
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

func (h *AdminHandler) retryReport(ctx context.Context, args map[string]any) (*mcp.CallResult, error) {
	uid, err := requiredString(args, "report_id")
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}

	err = (OutboxPort{Store: h.store}).RetryEnvelope(ctx, uid)
	if errors.Is(err, embassyports.ErrNotFound) {
		err = ErrReportNotFound
	}
	if err == nil && h.auditRecorder != nil {
		h.auditRecorder(ctx, AuditOutboxRetried, map[string]string{"envelope_id": uid})
	}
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
