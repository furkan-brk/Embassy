package gateway

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/agenttale/mcpbase-service/embassy"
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
