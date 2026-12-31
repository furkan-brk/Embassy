// Checks what the model wrote against the agreed template, asks for one
// repair, and stores the finished or failed report.

package embassy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/egress"
	"github.com/agenttale/shared/pkg/llm"
)

func failureKind(v []llm.Violation) string {
	for _, x := range v {
		if strings.HasPrefix(x.Kind, "egress:") {
			return FailEgress
		}
	}
	return FailOutputSchema
}

// checkOutput validates text against the assignment's template and egress
// policy. It returns the normalised output and value-free violations; egress
// kinds are prefixed "egress:".
func (r *Runner) checkOutput(text string, a Assignment) (string, []llm.Violation) {
	rules := egress.Rules{ForbiddenFields: a.Egress.ForbiddenFields, MinGroupSize: a.Egress.MinGroupSize, MaxBytes: a.Egress.MaxBytes}
	var out []llm.Violation
	addEgress := func(f []egress.Finding) {
		for _, x := range f {
			out = append(out, llm.Violation{Path: x.Path, Kind: "egress:" + x.Kind})
		}
	}
	switch {
	case a.Format == "csv" && a.CSV != nil:
		body := strings.TrimSpace(stripFence(text))
		res := llm.ValidateReportCSV([]byte(body), *a.CSV)
		out = append(out, res.Violations...)
		delim := ','
		if a.CSV.Delimiter != "" {
			delim = []rune(a.CSV.Delimiter)[0]
		}
		addEgress(egress.ScanCSV([]byte(body), delim, rules))
		return body, out
	case len(a.OutputSchema) > 0:
		extracted, ok := llm.ExtractJSONBytes(text)
		if !ok {
			return text, []llm.Violation{{Path: "$", Kind: "syntax"}}
		}
		out = append(out, llm.ValidateReportJSON(extracted, a.OutputSchema).Violations...)
		addEgress(egress.ScanJSON(extracted, rules))
		return string(extracted), out
	default:
		if rules.MaxBytes > 0 && len(text) > rules.MaxBytes {
			out = append(out, llm.Violation{Path: "$", Kind: "egress:" + egress.KindTooLarge})
		}
		for _, k := range egress.DetectText(text) {
			out = append(out, llm.Violation{Path: "$", Kind: "egress:" + k})
		}
		return text, out
	}
}

func stripFence(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") {
		return s
	}
	t = strings.TrimPrefix(t, "```")
	if i := strings.IndexByte(t, '\n'); i >= 0 {
		t = t[i+1:]
	}
	return strings.TrimSuffix(strings.TrimSpace(t), "```")
}

// repair runs the single repair turn of F-EXE-07.
func (r *Runner) repair(ctx context.Context, system string, msgs []llm.Message, rawText string, a Assignment, v []llm.Violation) (string, error) {
	var b strings.Builder
	b.WriteString("Your previous response broke the report rules at these places (path: problem):\n")
	for _, x := range v {
		b.WriteString("- " + x.Path + ": " + x.Kind + "\n")
	}
	b.WriteString("Problems starting with egress: mean personal or forbidden data; remove it or aggregate it. ")
	augSystem := system
	switch {
	case a.Format == "csv" && a.CSV != nil:
		cols := make([]string, 0, len(a.CSV.Columns))
		for _, c := range a.CSV.Columns {
			cols = append(cols, c.Name)
		}
		delim := a.CSV.Delimiter
		if delim == "" {
			delim = ","
		}
		fmt.Fprintf(&b, "Respond ONLY with the corrected CSV: header %q, delimiter %q.", strings.Join(cols, delim), delim)
	case len(a.OutputSchema) > 0:
		fmt.Fprintf(&b, "Required JSON Schema:\n%s\n\nRespond ONLY with the corrected valid JSON object.", string(a.OutputSchema))
		augSystem = system + "\n\n" + llm.BuildSchemaSystemSupplement(llm.ResponseFormat{
			Type:       llm.ResponseFormatJSONSchema,
			JSONSchema: &llm.JSONSchemaConfig{Name: "assignment_output", Schema: a.OutputSchema},
		})
	default:
		b.WriteString("Respond ONLY with the corrected report.")
	}
	repairMsgs := make([]llm.Message, 0, len(msgs)+2)
	repairMsgs = append(repairMsgs, msgs...)
	repairMsgs = append(repairMsgs, llm.TextMessage("assistant", egress.MaskSentinels(rawText)), llm.TextMessage("user", egress.MaskSentinels(b.String())))
	resp, _, err := r.completeRetry(ctx, augSystem, repairMsgs, nil)
	if err != nil {
		return "", err
	}
	return resp.Text(), nil
}

// fail persists a failed run: no output is kept (it may hold the very data
// the policy rejected), only the reason and the value-free violations.
func (r *Runner) fail(ctx context.Context, report Report, reason, msg string) (Report, error) {
	report.Status = StatusFailed
	report.FailureReason = reason
	report.LastError = egress.MaskSentinels(msg)
	report.FinishedAt = r.now()
	report.State = StateReportFailed
	report.Summary = ""
	report.OutputJSON = "null"
	for i := range report.Violations {
		report.Violations[i].Path = egress.MaskSentinels(report.Violations[i].Path)
	}
	report.TraceDigest = traceDigest(report.ToolCalls)
	if err := r.store.SaveReport(report); err != nil {
		return report, fmt.Errorf("embassy: save report: %w", err)
	}
	r.auditFailed(ctx, report)
	return report, nil
}

func (r *Runner) auditFailed(ctx context.Context, report Report) {
	r.audit(ctx, "RUN_FAILED", map[string]string{"report_uid": report.UID, "assignment_id": fmt.Sprint(report.AssignmentID), "agreement_id": report.AgreementID, "reason": report.FailureReason})
}

// Emit identifiers and progress only. Tool arguments and model output stay in the sealed report.
func (r *Runner) auditRun(ctx context.Context, report Report, event string, turn int) {
	refs := map[string]string{"report_uid": report.UID, "assignment_id": fmt.Sprint(report.AssignmentID), "agreement_id": report.AgreementID, "status": string(report.State)}
	if turn > 0 {
		refs["turn"] = fmt.Sprint(turn)
	}
	r.audit(ctx, event, refs)
}

// finish stamps the terminal fields, chooses the approval state and persists.
func (r *Runner) finish(ctx context.Context, report Report, summary, format, note string) (Report, error) {
	report.Summary = summary
	if note != "" {
		report.LastError = note
	}
	report.FinishedAt = r.now()
	report.State = StateReportPendingApproval
	if report.DryRun {
		report.State = StateReportDryRun
	} else if r.autoApprove && report.AgreementID == "" {
		// Auto-approve is a dev convenience for platform assignments only;
		// an agreement report always needs the Officer (F-DLV-01).
		report.State = StateReportApproved
	}
	// OutputJSON carries a structured result when the model produced one;
	// otherwise the summary is JSON-encoded so the field is always valid JSON
	// for the platform to store and for the TUI to render.
	hashFormat := "text"
	switch {
	case format == "csv":
		hashFormat = "csv"
		encoded, _ := json.Marshal(summary)
		report.OutputJSON = string(encoded)
	case json.Valid([]byte(summary)) && len(summary) > 0:
		hashFormat = "json"
		report.OutputJSON = summary
	default:
		encoded, _ := json.Marshal(summary)
		report.OutputJSON = string(encoded)
	}
	if h, err := canon.ReportContentHash(hashFormat, []byte(summary)); err == nil {
		report.ContentHash = h
	}
	report.Format = hashFormat
	report.TraceDigest = traceDigest(report.ToolCalls)
	if err := r.store.SaveReport(report); err != nil {
		return report, fmt.Errorf("embassy: save report: %w", err)
	}
	refs := map[string]string{"report_uid": report.UID, "assignment_id": fmt.Sprint(report.AssignmentID),
		"agreement_id": report.AgreementID, "content_hash": report.ContentHash, "trace_digest": report.TraceDigest, "state": string(report.State)}
	if r.Documents != nil {
		refs["document"] = "sandbox"
	}
	r.audit(ctx, "RUN_FINISHED", refs)
	if report.State == StateReportPendingApproval {
		r.auditRun(ctx, report, "REPORT_PENDING", 0)
	}
	return report, nil
}
