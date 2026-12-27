// Assignment, run and approval-decision actions, backed by the agent
// runner.

package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Agreement binding, dry run and reject-and-rerun on the dashboard
// (F-EXE-02, F-EXE-09).

// AgentBinder is the part of embassy.Runner the binding routes need.
type AgentBinder interface {
	BindAgent(ctx context.Context, src embassy.BindSource, req embassy.BindRequest) (embassy.BindResult, error)
	DryRun(ctx context.Context, assignmentID uint) (embassy.BindResult, error)
	StartDryRun(ctx context.Context, assignmentID uint) (embassy.BindResult, error)
	RemoveAssignment(ctx context.Context, assignmentID uint, actor string) error
	RejectRerun(ctx context.Context, uid, reason, actor string) (embassy.Report, error)
}

// execError maps runner errors to catalogue codes.
func execError(err error) error {
	var ce *CatalogError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &ce):
		return err
	case errors.Is(err, embassy.ErrToolConfidential):
		return NewCatalogError(ErrCodeToolConfidential, err.Error())
	case errors.Is(err, embassy.ErrToolNotAllowed):
		return NewCatalogError(ErrCodeToolDenied, err.Error())
	case errors.Is(err, embassy.ErrAssignmentBusy):
		return NewCatalogError(ErrCodeConflict, err.Error())
	case errors.Is(err, embassy.ErrRerunLimit):
		return NewCatalogError(ErrCodeRerunLimitReached, err.Error())
	case errors.Is(err, embassy.ErrRunSkipped) && strings.Contains(err.Error(), embassy.SkipNotVerified):
		return NewCatalogError(ErrCodeDryRunRequired, err.Error())
	case errors.Is(err, embassyports.ErrRunLimitReached):
		return NewCatalogError(ErrCodeRunLimitReached, err.Error())
	case errors.Is(err, embassyports.ErrAgreementNotActive), errors.Is(err, embassy.ErrRunSkipped):
		return NewCatalogError(ErrCodeAgreementNotActive, err.Error())
	case errors.Is(err, embassy.ErrInvalidBinding):
		return NewCatalogError(ErrCodeBadRequest, err.Error())
	case errors.Is(err, embassy.ErrAssignmentNotFound), errors.Is(err, embassy.ErrReportNotFound), errors.Is(err, embassyports.ErrNotFound):
		return NewCatalogError(ErrCodeNotFound, err.Error())
	case errors.Is(err, embassy.ErrNoBindSource):
		return NewCatalogError(ErrCodeServiceUnavailable, err.Error())
	}
	return err
}

func stringList(v any) []string {
	var out []string
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
	case []string:
		out = x
	}
	return out
}

func bindResultView(res embassy.BindResult) map[string]any {
	a := res.Assignment
	return map[string]any{
		"assignmentId": a.ID,
		"agreementId":  a.AgreementID,
		"allowList":    a.AllowList,
		"maxTurns":     a.MaxTurns,
		"cron":         a.Schedule,
		"promptHash":   a.PromptHash,
		"enabled":      res.Enabled,
		"dryRun":       runDetail(res.DryRun),
	}
}

// CreateAssignment binds an agent to an agreement and runs the dry run.
func (p *embassyExecutionPort) CreateAssignment(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error) {
	if p.binder == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "assignment binding is not configured")
	}
	turns := 0
	if f, ok := req["maxTurns"].(float64); ok {
		turns = int(f)
	}
	cron, _ := req["cron"].(string)
	title, _ := req["title"].(string)
	background, _ := req["background"].(bool)
	res, err := p.binder.BindAgent(ctx, p.bindSource, embassy.BindRequest{AgreementID: agreementID,
		AllowList: stringList(req["allowList"]), MaxTurns: turns, Cron: cron, Title: title, Background: background})
	if err != nil {
		return nil, execError(err)
	}
	return bindResultView(res), nil
}

// RemoveAssignment deletes an assignment bound on this node.
func (p *embassyExecutionPort) RemoveAssignment(ctx context.Context, actor, assignmentID string) (map[string]any, error) {
	if p.binder == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "assignment binding is not configured")
	}
	id, err := parseAssignmentID(assignmentID)
	if err != nil {
		return nil, err
	}
	if err := p.binder.RemoveAssignment(ctx, uint(id), actor); err != nil {
		return nil, execError(err)
	}
	return map[string]any{"assignmentId": id, "removed": true}, nil
}

func (p *embassyExecutionPort) dryRun(ctx context.Context, id uint64, background bool) (map[string]any, error) {
	start := p.binder.DryRun
	if background {
		start = p.binder.StartDryRun
	}
	res, err := start(ctx, uint(id))
	if err != nil {
		return nil, execError(err)
	}
	return bindResultView(res), nil
}

// SubmitApprovalDecision handles {"decision":"reject","rerun":true,"reason":…}
// (F-EXE-09) and signed agreement report decisions (F-DLV-02).
func (p *embassyApprovalPort) SubmitApprovalDecision(ctx context.Context, actor, reportID string, req map[string]any) (map[string]any, error) {
	if p.decider != nil {
		if rep, ok, err := p.store.LoadReport(reportID); err == nil && ok && rep.AgreementID != "" {
			return p.decide(ctx, rep, req)
		}
	}
	decision, _ := req["decision"].(string)
	rerun, _ := req["rerun"].(bool)
	if p.binder == nil || decision != "reject" || !rerun {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "signed report approval is not available")
	}
	reason, _ := req["reason"].(string)
	next, err := p.binder.RejectRerun(ctx, reportID, reason, actor)
	if err != nil {
		return nil, execError(err)
	}
	return map[string]any{"reportId": reportID, "decision": "rejected", "rerun": reportSummary(next)}, nil
}

func parseAssignmentID(s string) (uint64, error) {
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, NewCatalogError(ErrCodeBadRequest, fmt.Sprintf("assignment must be a numeric id, got %q", s))
	}
	return id, nil
}

// ReportDecider is the Officer decision flow of agreement reports
// (F-DLV-02/03); the node binds it to the runner and the federation.
type ReportDecider interface {
	DecisionRequest(ctx context.Context, uid, decision, reason string) (embassy.SigningRequest, error)
	Decide(ctx context.Context, uid string, d embassy.Decision) (embassy.Report, error)
}

// InboundReader lists reports received from providers (F-DLV-07).
type InboundReader interface {
	InboundReports(ctx context.Context, limit int) ([]embassyfed.InboundReport, error)
	Inbound(ctx context.Context, id string) (embassyfed.InboundReport, error)
	PreviewInbound(ctx context.Context, actor, id string) ([]byte, string, error)
	DownloadInbound(ctx context.Context, actor, id string) ([]byte, string, error)
	ChunkVerifiedReport(ctx context.Context, reportID, agreementID string) (embassyports.ChunkingResult, error)
	RemoveReportFromLore(ctx context.Context, reportID string) error
	SearchLore(ctx context.Context, query string, limit int) ([]embassyfed.LoreChunk, error)
}

func reportError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, embassyfed.ErrNotOfficer):
		return NewCatalogError(ErrCodeNotOfficer, err.Error())
	case errors.Is(err, embassyfed.ErrSignatureExpired), errors.Is(err, embassyfed.ErrBadInput):
		return NewCatalogError(ErrCodeSignatureInvalid, err.Error())
	case errors.Is(err, embassy.ErrTamper):
		return NewCatalogError(ErrCodeTamperDetected, err.Error())
	case errors.Is(err, embassy.ErrDecisionState):
		return NewCatalogError(ErrCodeConflict, err.Error())
	case errors.Is(err, embassy.ErrReasonRequired), errors.Is(err, embassy.ErrNotAgreementReport):
		return NewCatalogError(ErrCodeBadRequest, err.Error())
	case errors.Is(err, embassyfed.ErrNoChain):
		return NewCatalogError(ErrCodeServiceUnavailable, err.Error())
	}
	if code, ok := CatalogCodeForChainError(err); ok {
		return NewCatalogError(code, err.Error())
	}
	return execError(err)
}

// decide handles an agreement report decision: without a signature it
// answers the message to sign; with one it applies the decision.
func (p *embassyApprovalPort) decide(ctx context.Context, original embassy.Report, req map[string]any) (map[string]any, error) {
	reportID := original.UID
	decision, _ := req["decision"].(string)
	reason, _ := req["reason"].(string)
	if rerun, _ := req["rerun"].(bool); rerun && decision == embassy.DecisionReject {
		decision = embassy.DecisionRejectRerun
	}
	sig, _ := req["signature"].(string)
	if sig == "" {
		sig, _ = req["officer_sig"].(string)
	}
	if sig == "" {
		sr, err := p.decider.DecisionRequest(ctx, reportID, decision, reason)
		if err != nil {
			return nil, reportError(err)
		}
		return map[string]any{"reportId": reportID, "needsSignature": true, "toSign": sr}, nil
	}
	var deadline int64
	if f, ok := req["deadline"].(float64); ok {
		deadline = int64(f)
	}
	out, err := p.decider.Decide(ctx, reportID, embassy.Decision{Decision: decision, Reason: reason, Deadline: deadline, Signature: sig})
	if err != nil {
		return nil, reportError(err)
	}
	if decision == embassy.DecisionRejectRerun {
		// Decide returns the successor. The reviewed report has already been rejected.
		original.State = embassy.StateReportRejected
		return map[string]any{"reportId": reportID, "decision": decision, "report": reportSummary(original), "rerun": reportSummary(out)}, nil
	}
	return map[string]any{"reportId": reportID, "decision": decision, "report": reportSummary(out)}, nil
}

func inboundView(r embassyfed.InboundReport) map[string]any {
	var ack embassyfed.InboundAck
	_ = json.Unmarshal([]byte(r.AckJSON), &ack)
	return map[string]any{"reportId": "0x" + r.ReportID, "agreementId": "0x" + r.AgreementID, "sender": r.SenderNodeID,
		"status": r.Status, "receivedHash": r.ReceivedHash, "recomputedHash": r.RecomputedHash, "anchoredHash": r.AnchoredHash,
		"schemaOk": r.SchemaOK, "violations": ack.Violations, "format": ack.Format, "receiptTx": r.ReceiptTx,
		"disputeTx": r.DisputeTx, "loreStatus": r.LoreStatus, "receivedAt": r.ReceivedAt}
}

// ListInbound lists the reports partners sent.
func (p *embassyDeliveryPort) ListInbound(ctx context.Context) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	list, err := p.inbound.InboundReports(ctx, 200)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(list))
	for _, r := range list {
		out = append(out, inboundView(r))
	}
	return map[string]any{"reports": out, "total": len(out)}, nil
}

// GetInbound returns one received report without its content.
func (p *embassyDeliveryPort) GetInbound(ctx context.Context, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	r, err := p.inbound.Inbound(ctx, reportID)
	if err != nil {
		return nil, execError(err)
	}
	view := inboundView(r)
	if reader, ok := p.inbound.(interface {
		FinalizedManualDispute(context.Context, string, string) (string, error)
	}); ok {
		tx, err := reader.FinalizedManualDispute(ctx, r.AgreementID, r.ReportID)
		if err != nil {
			return nil, execError(err)
		}
		if tx != "" {
			view["manualDisputeTx"] = tx
		}
	}
	return view, nil
}

// DownloadInbound returns the original of a verified report.
func (p *embassyDeliveryPort) DownloadInbound(ctx context.Context, actor, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	return inboundContent(reportID, func() ([]byte, string, error) {
		return p.inbound.DownloadInbound(ctx, actor, reportID)
	})
}

// PreviewInbound returns a verified report's content for reading in the
// panel.
func (p *embassyDeliveryPort) PreviewInbound(ctx context.Context, actor, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	return inboundContent(reportID, func() ([]byte, string, error) {
		return p.inbound.PreviewInbound(ctx, actor, reportID)
	})
}

func inboundContent(reportID string, read func() ([]byte, string, error)) (map[string]any, error) {
	body, format, err := read()
	switch {
	case errors.Is(err, embassyports.ErrHashMismatch):
		return nil, NewCatalogError(ErrCodeTamperDetected, "inbound report no longer matches its verified content")
	case errors.Is(err, embassyports.ErrInvalidState):
		return nil, NewCatalogError(ErrCodeConflict, "only reports in the verified state can be downloaded")
	case err != nil:
		return nil, reportError(err)
	}
	var content any = json.RawMessage(body)
	if format != "json" {
		content = string(body)
	}
	return map[string]any{"reportId": reportID, "format": format, "content": content}, nil
}

// AddInboundLore adds a verified report to the node's search index.
func (p *embassyDeliveryPort) AddInboundLore(ctx context.Context, _, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	result, err := p.inbound.ChunkVerifiedReport(ctx, reportID, "")
	switch {
	case errors.Is(err, embassyports.ErrNotVerified), errors.Is(err, embassyports.ErrLoreDisabled):
		return nil, NewCatalogError(ErrCodeConflict, err.Error())
	case errors.Is(err, embassyports.ErrHashMismatch):
		return nil, NewCatalogError(ErrCodeTamperDetected, "inbound report no longer matches its verified content")
	case err != nil:
		return nil, reportError(err)
	}
	return map[string]any{"reportId": reportID, "loreStatus": "InLore", "chunks": result.Chunks}, nil
}

// RemoveInboundLore removes a report from the search index.
func (p *embassyDeliveryPort) RemoveInboundLore(ctx context.Context, _, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	if err := p.inbound.RemoveReportFromLore(ctx, reportID); err != nil {
		return nil, reportError(err)
	}
	return map[string]any{"reportId": reportID, "loreStatus": "Confirmed"}, nil
}

// SearchInboundLore searches the received reports.
func (p *embassyDeliveryPort) SearchInboundLore(ctx context.Context, query string) (map[string]any, error) {
	if p.inbound == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "inbound delivery is not configured")
	}
	chunks, err := p.inbound.SearchLore(ctx, query, 25)
	if errors.Is(err, embassyfed.ErrBadInput) {
		return nil, NewCatalogError(ErrCodeBadRequest, "provide a nonempty search query of at most 512 bytes")
	}
	if err != nil {
		return nil, reportError(err)
	}
	return map[string]any{"chunks": chunks}, nil
}

// DisputeInbound raises an Officer's dispute on a received report.
func (p *embassyDeliveryPort) DisputeInbound(ctx context.Context, actor, id string, body map[string]any) (map[string]any, error) {
	service, ok := p.inbound.(interface {
		ManualDispute(context.Context, string, string, string, int64, string) (map[string]any, error)
	})
	if !ok {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "manual disputes are not configured")
	}
	reason, _ := body["reason"].(string)
	signature, _ := body["signature"].(string)
	if signature == "" {
		signature, _ = body["officer_sig"].(string)
	}
	deadline, _ := body["deadline"].(float64)
	if deadline < 0 || deadline > 1<<53 || float64(int64(deadline)) != deadline {
		return nil, NewCatalogError(ErrCodeBadRequest, "invalid deadline")
	}
	result, err := service.ManualDispute(ctx, actor, id, reason, int64(deadline), signature)
	if errors.Is(err, embassyports.ErrInvalidState) {
		return nil, NewValidationError(ErrCodeConflict, "dispute")
	}
	return result, reportError(err)
}
