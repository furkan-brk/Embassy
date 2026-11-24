package embassy

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

// turnTimeout caps a single model round. A local model on CPU is slow, so this
// is generous; it exists to stop a wedged endpoint from pinning the run.
const turnTimeout = 120 * time.Second

// kickoffMessage opens the conversation. The agent prompt itself is the system
// prompt — it is the privileged instruction, and anything a tool returns is
// user-role content that must not be able to impersonate it.
const kickoffMessage = "Begin. Carry out your instructions using the available tools, then report what you found."

// Runner executes one synced assignment against the embassy's own MCP handler
// with a local LLM. The handler is called in-process: no HTTP round-trip, and
// the tools reachable to the model are exactly the ones this embassy exposes.
type Runner struct {
	provider    llm.Provider
	tools       mcp.Handler
	store       Store
	maxTurns    int
	autoApprove bool

	// OnReportPending, when set, is called after a report is saved as
	// pending_approval, with the number of reports now waiting. The node uses
	// it to send the content-free "approval pending" push (F-GW-10).
	OnReportPending func(ctx context.Context, pending int)
}

// NewRunner wires a runner. maxTurns below 1 falls back to the config default.
func NewRunner(provider llm.Provider, tools mcp.Handler, store Store, maxTurns int, autoApprove bool) *Runner {
	if maxTurns < 1 {
		maxTurns = DefaultMaxToolTurns
	}
	return &Runner{
		provider:    provider,
		tools:       tools,
		store:       store,
		maxTurns:    maxTurns,
		autoApprove: autoApprove,
	}
}

// RunAssignment runs a to completion and persists the resulting report. The
// report is returned even when the run failed — a failed run is a legitimate
// record for the operator to see, not an error to swallow. A non-nil error
// means the report could not be persisted.
func (r *Runner) RunAssignment(ctx context.Context, a Assignment) (Report, error) {
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		UID:           NewUID(),
		AssignmentID:  a.ID,
		AgentID:       a.AgentID,
		PromptVersion: a.PromptVersion,
		Status:        StatusFailed,
		Provider:      r.provider.Name(),
		Model:         r.provider.Model(),
		StartedAt:     time.Now().UTC(),
	}

	maxTurns := r.maxTurns
	if a.MaxTurns > 0 {
		maxTurns = a.MaxTurns
	}

	tools, err := r.mcpTools(ctx)
	if err != nil {
		return r.finish(report, "listing tools failed: "+err.Error(), "")
	}

	runCtx := ctx
	if len(a.OutputSchema) > 0 {
		runCtx = llm.WithJSONSchema(ctx, "assignment_output", a.OutputSchema, true)
	}

	msgs := []llm.Message{llm.TextMessage("user", kickoffMessage)}

	for turn := 0; turn < maxTurns; turn++ {
		resp, err := r.complete(runCtx, a.Prompt, msgs, tools)
		if err != nil {
			return r.finish(report, "model call failed: "+err.Error(), "")
		}
		if resp.StopReason != "tool_use" {
			finalText, repairNote, repairErr := r.ensureSchemaCompliance(runCtx, a.Prompt, msgs, resp.Text(), a.OutputSchema)
			if repairErr != nil {
				return r.finish(report, finalText, repairErr.Error())
			}
			report.Status = StatusSuccess
			return r.finish(report, finalText, repairNote)
		}

		msgs = append(msgs, llm.BlockMessage("assistant", resp.Content))
		var results []llm.ContentBlock
		for _, use := range resp.ToolUses() {
			text, isErr := r.callTool(ctx, use)
			// Args and Result stay raw and uncropped: the operator approves
			// what the model actually did, not a summary of it.
			report.ToolCalls = append(report.ToolCalls, ToolCall{
				Name:    use.Name,
				Args:    string(use.Input),
				Result:  text,
				IsError: isErr,
			})
			results = append(results, llm.ContentBlock{
				Type:      "tool_result",
				ToolUseID: use.ID,
				Content:   text,
				IsError:   isErr,
			})
		}
		msgs = append(msgs, llm.BlockMessage("user", results))
	}

	// Turn budget exhausted — one tool-less call forces a summary. The run was
	// cut short, not broken, so it stays a success with a note.
	resp, err := r.complete(runCtx, a.Prompt, msgs, nil)
	if err != nil {
		return r.finish(report, "model call failed after turn budget: "+err.Error(), "")
	}
	finalText, _, repairErr := r.ensureSchemaCompliance(runCtx, a.Prompt, msgs, resp.Text(), a.OutputSchema)
	if repairErr != nil {
		return r.finish(report, finalText, repairErr.Error())
	}
	report.Status = StatusSuccess
	return r.finish(report, finalText, fmt.Sprintf("tool turn budget (%d) exhausted; summarised without tools", maxTurns))
}

// ensureSchemaCompliance validates rawText against schema (when provided) and
// runs a single repair turn (F-EXE-07) if the model output violates the schema.
func (r *Runner) ensureSchemaCompliance(
	ctx context.Context,
	system string,
	msgs []llm.Message,
	rawText string,
	schema json.RawMessage,
) (string, string, error) {
	if len(schema) == 0 {
		return rawText, "", nil
	}
	extracted, ok := llm.ExtractJSONBytes(rawText)
	var violations []string
	var valErr error
	if !ok {
		violations = []string{"response did not contain a valid JSON object"}
		valErr = fmt.Errorf("response is not valid JSON")
	} else {
		violations, valErr = llm.ValidateStructuredJSON(extracted, schema)
	}
	if valErr == nil {
		return string(extracted), "", nil
	}

	// Single repair retry (F-EXE-07).
	rf := llm.ResponseFormat{
		Type: llm.ResponseFormatJSONSchema,
		JSONSchema: &llm.JSONSchemaConfig{
			Name:   "assignment_output",
			Schema: schema,
		},
	}
	repairPrompt := fmt.Sprintf(
		"Your previous response failed JSON Schema validation (%v).\nRequired JSON Schema:\n%s\n\nRespond ONLY with the corrected valid JSON object.",
		violations,
		string(schema),
	)
	repairMsgs := make([]llm.Message, 0, len(msgs)+2)
	repairMsgs = append(repairMsgs, msgs...)
	repairMsgs = append(repairMsgs,
		llm.TextMessage("assistant", rawText),
		llm.TextMessage("user", repairPrompt),
	)
	augSystem := system + "\n\n" + llm.BuildSchemaSystemSupplement(rf)
	retryResp, err := r.complete(ctx, augSystem, repairMsgs, nil)
	if err != nil {
		return rawText, "", fmt.Errorf("schema repair call failed: %w", err)
	}
	retryExtracted, retryOK := llm.ExtractJSONBytes(retryResp.Text())
	if !retryOK {
		return retryResp.Text(), "", fmt.Errorf("schema repair failed: output is not valid JSON")
	}
	if _, retryValErr := llm.ValidateStructuredJSON(retryExtracted, schema); retryValErr != nil {
		return string(retryExtracted), "", fmt.Errorf("schema repair failed: %w", retryValErr)
	}
	return string(retryExtracted), "repaired structured output on retry 1", nil
}

// finish stamps the terminal fields, chooses the approval state and persists.
func (r *Runner) finish(report Report, summary, lastErr string) (Report, error) {
	report.Summary = summary
	if lastErr != "" {
		report.LastError = lastErr
	}
	report.FinishedAt = time.Now().UTC()
	report.State = StateReportPendingApproval
	// Auto-approve only ever applies to a run that worked; a failed run waits
	// for the operator, who can reject or re-run it but not approve it.
	if r.autoApprove && report.Status == StatusSuccess {
		report.State = StateReportApproved
	}
	// OutputJSON carries a structured result when the model produced one;
	// otherwise the summary is JSON-encoded so the field is always valid JSON
	// for the platform to store and for the TUI to render.
	if json.Valid([]byte(report.Summary)) && len(report.Summary) > 0 {
		report.OutputJSON = report.Summary
	} else {
		encoded, err := json.Marshal(report.Summary)
		if err != nil {
			return report, err
		}
		report.OutputJSON = string(encoded)
	}
	if err := r.store.SaveReport(report); err != nil {
		return report, fmt.Errorf("embassy: save report: %w", err)
	}
	if report.State == StateReportPendingApproval && r.OnReportPending != nil {
		pending, err := r.store.ListReports(func(x Report) bool { return x.State == StateReportPendingApproval })
		if err == nil {
			// The push carries no report data and must not hold up the run's
			// caller, hence a detached context.
			r.OnReportPending(context.Background(), len(pending))
		}
	}
	return report, nil
}

// complete runs one model round under a per-turn deadline.
func (r *Runner) complete(ctx context.Context, system string, msgs []llm.Message, tools []llm.Tool) (*llm.Response, error) {
	turnCtx, cancel := context.WithTimeout(ctx, turnTimeout)
	defer cancel()
	return r.provider.CompleteWithTools(turnCtx, system, msgs, tools)
}

// callTool invokes one tool and renders its outcome as tool_result text. A
// failure is reported back to the model rather than aborting the run: the model
// can correct itself, and the operator still sees the failure in the report.
func (r *Runner) callTool(ctx context.Context, use llm.ContentBlock) (string, bool) {
	args := map[string]any{}
	if len(use.Input) > 0 {
		if err := json.Unmarshal(use.Input, &args); err != nil {
			return "invalid tool arguments: " + err.Error(), true
		}
	}
	result, err := r.tools.CallTool(ctx, use.Name, args)
	if err != nil {
		return "tool execution failed: " + err.Error(), true
	}
	if result == nil || len(result.Content) == 0 {
		return "", false
	}
	return result.Content[0].Text, result.IsError
}

// mcpTools converts the embassy's own tool definitions into the LLM shape.
func (r *Runner) mcpTools(ctx context.Context) ([]llm.Tool, error) {
	defs, err := r.tools.ListTools(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]llm.Tool, 0, len(defs))
	for _, d := range defs {
		out = append(out, llm.Tool{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: d.InputSchema,
		})
	}
	return out, nil
}

// SyncLoop pulls the assignment snapshot from the platform on interval until
// ctx is cancelled. A failed sync is logged and retried on the next tick — the
// embassy keeps running the snapshot it already has.
func (r *Runner) SyncLoop(ctx context.Context, client *PlatformClient, interval time.Duration, runnerVersion string) {
	if interval <= 0 {
		interval = DefaultSyncInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	r.syncOnce(ctx, client, runnerVersion)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.syncOnce(ctx, client, runnerVersion)
		}
	}
}

// syncOnce merges rather than overwrites: the snapshot the platform sends
// carries no schedule run state, so writing it verbatim would wipe the
// NextRunAt/LastRunAt that ScheduleLoop maintains on every sync tick.
func (r *Runner) syncOnce(ctx context.Context, client *PlatformClient, runnerVersion string) {
	incoming, err := client.Sync(ctx, runnerVersion)
	if err != nil {
		log.Printf("embassy: sync failed: %v", err)
		return
	}
	existing, err := r.store.LoadAssignments()
	if err != nil {
		// Losing run state is better than losing the sync itself; the next
		// tick reschedules what it cannot carry over.
		log.Printf("embassy: loading existing assignments for merge failed: %v", err)
		existing = nil
	}
	if err := r.store.SaveAssignments(mergeAssignments(incoming, existing)); err != nil {
		log.Printf("embassy: persisting assignments failed: %v", err)
	}
}
