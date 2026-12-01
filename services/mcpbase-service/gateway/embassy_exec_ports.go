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
		"dryRun":       reportDetail(res.DryRun),
	}
}

// CreateAssignment binds an agent to an agreement and runs the dry run.
func (p *embassyExecutionPort) CreateAssignment(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error) {
	if p.binder == nil {
		return p.ExecutionPort.CreateAssignment(ctx, actor, agreementID, req)
	}
	turns := 0
	if f, ok := req["maxTurns"].(float64); ok {
		turns = int(f)
	}
	cron, _ := req["cron"].(string)
	title, _ := req["title"].(string)
	res, err := p.binder.BindAgent(ctx, p.bindSource, embassy.BindRequest{AgreementID: agreementID,
		AllowList: stringList(req["allowList"]), MaxTurns: turns, Cron: cron, Title: title})
	if err != nil {
		return nil, execError(err)
	}
	return bindResultView(res), nil
}

func (p *embassyExecutionPort) dryRun(ctx context.Context, id uint64) (map[string]any, error) {
	res, err := p.binder.DryRun(ctx, uint(id))
	if err != nil {
		return nil, execError(err)
	}
	return bindResultView(res), nil
}

// SubmitApprovalDecision handles {"decision":"reject","rerun":true,"reason":…}
// (F-EXE-09); every other decision stays on the mock until officer approval
// signatures land (F-DLV-02).
func (p *embassyApprovalPort) SubmitApprovalDecision(ctx context.Context, actor, reportID string, req map[string]any) (map[string]any, error) {
	if p.decider != nil {
		if rep, ok, err := p.store.LoadReport(reportID); err == nil && ok && rep.AgreementID != "" {
			return p.decide(ctx, reportID, req)
		}
	}
	decision, _ := req["decision"].(string)
	rerun, _ := req["rerun"].(bool)
	if p.binder == nil || decision != "reject" || !rerun {
		return p.ApprovalPort.SubmitApprovalDecision(ctx, actor, reportID, req)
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
func (p *embassyApprovalPort) decide(ctx context.Context, reportID string, req map[string]any) (map[string]any, error) {
	decision, _ := req["decision"].(string)
	reason, _ := req["reason"].(string)
	if rerun, _ := req["rerun"].(bool); rerun && decision == embassy.DecisionReject {
		decision = embassy.DecisionRejectRerun
	}
	sig, _ := req["signature"].(string)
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
	return map[string]any{"reportId": reportID, "decision": decision, "report": reportSummary(out)}, nil
}

func inboundView(r embassyfed.InboundReport) map[string]any {
	var ack embassyfed.InboundAck
	_ = json.Unmarshal([]byte(r.AckJSON), &ack)
	return map[string]any{"reportId": "0x" + r.ReportID, "agreementId": "0x" + r.AgreementID, "sender": r.SenderNodeID,
		"status": r.Status, "receivedHash": r.ReceivedHash, "recomputedHash": r.RecomputedHash, "anchoredHash": r.AnchoredHash,
		"schemaOk": r.SchemaOK, "violations": ack.Violations, "format": ack.Format, "receiptTx": r.ReceiptTx,
		"disputeTx": r.DisputeTx, "receivedAt": r.ReceivedAt}
}

func (p *embassyDeliveryPort) ListInbound(ctx context.Context) (map[string]any, error) {
	if p.inbound == nil {
		return p.DeliveryPort.ListInbound(ctx)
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

func (p *embassyDeliveryPort) GetInbound(ctx context.Context, reportID string) (map[string]any, error) {
	if p.inbound == nil {
		return p.DeliveryPort.GetInbound(ctx, reportID)
	}
	r, err := p.inbound.Inbound(ctx, reportID)
	if err != nil {
		return nil, execError(err)
	}
	return inboundView(r), nil
}
