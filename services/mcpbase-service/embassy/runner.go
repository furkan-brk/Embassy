// Runs an assignment: the model and tool loop, turn by turn, until there is
// a valid report.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/egress"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

// turnTimeout caps a single model round. A local model on CPU is slow, so this
// is generous; it exists to stop a wedged endpoint from pinning the run. A
// timed-out turn is retried once (F-EXE-03).
var turnTimeout = 120 * time.Second

// maxConsecutiveToolErrors fails a run whose tools keep failing (F-EXE-03).
const maxConsecutiveToolErrors = 3

// kickoffMessage opens the conversation. The agent prompt itself is the system
// prompt — it is the privileged instruction, and anything a tool returns is
// user-role content that must not be able to impersonate it.
const kickoffMessage = "Begin. Carry out your instructions using the available tools, then report what you found."

// ErrRunSkipped wraps the reason a run did not start (F-EXE-04): the
// agreement does not allow it, the cloud-LLM rule, or an overlapping run.
var ErrRunSkipped = errors.New("embassy: run skipped")

// Skip reasons (audit RUN_SKIPPED, F-EXE-04 / F-EXE-01).
const (
	SkipOverlap        = "overlap"
	SkipCloudNotAgreed = "cloud_llm_not_in_terms"
	SkipCloudNoOptIn   = "cloud_llm_not_opted_in"
	SkipNotVerified    = "dry_run_required"
)

// Runner executes one assignment against the embassy's own MCP handler with
// the configured LLM. The handler is called in-process: no HTTP round-trip,
// and the tools reachable to the model are exactly the ones this embassy
// exposes (narrowed to the assignment's allow-list when it has one).
type Runner struct {
	provider    llm.Provider
	tools       mcp.Handler
	store       Store
	maxTurns    int
	autoApprove bool

	// Preflight, when set, must pass before any run (e.g. the vault that
	// seals reports is unlocked); its error text is the skip reason.
	Preflight func(ctx context.Context) error
	// Gate, when set, is asked before every run whether the agreement allows
	// it (F-EXE-04: CheckRunAllowed). A non-nil error skips the run.
	Gate func(ctx context.Context, a Assignment, now time.Time) error
	// Cloud marks the provider as a cloud model; CloudOptIn reports the
	// Admin's opt-in. A cloud run needs both and terms with cloudLlm=true
	// (F-EXE-01, ADR-K09).
	Cloud      bool
	CloudOptIn func() bool
	// Audit, when set, records run events (RUN_SKIPPED, RUN_FAILED, …)
	// with value-free refs.
	Audit func(ctx context.Context, event string, refs map[string]string)
	// Now is the clock (tests use a fake one).
	Now func() time.Time
	// OnTamper raises the alarm for a report whose content no longer
	// matches its hash (F-DLV-05).
	OnTamper func(ctx context.Context, uid string)
	// ToolCaller, when set, makes every tool call of a run go through
	// IMCPToolCaller (F-MCP-07): the scope is confirmed per call
	// (IToolScopeVerifier, see ScopeVerifier) and the trace comes back as
	// digests only. nil keeps the in-process handler path.
	ToolCaller embassyports.IMCPToolCaller
	// Documents, when set, writes every finished report in a sandbox
	// container; a failure there fails the run. nil keeps the checked draft
	// as the document.
	Documents DocumentRenderer

	slotMu sync.Mutex
	slots  map[uint]*runSlot

	// asgMu covers every read-change-write of the assignment snapshot.
	asgMu sync.Mutex

	activeMu sync.Mutex
	active   map[string]activeRun
}

// NewRunner wires a runner. maxTurns below 1 falls back to the config default
// and is capped at MaxRunTurns.
func NewRunner(provider llm.Provider, tools mcp.Handler, store Store, maxTurns int, autoApprove bool) *Runner {
	if maxTurns < 1 {
		maxTurns = DefaultMaxToolTurns
	}
	if maxTurns > MaxRunTurns {
		maxTurns = MaxRunTurns
	}
	return &Runner{
		provider:    provider,
		tools:       tools,
		store:       store,
		maxTurns:    maxTurns,
		autoApprove: autoApprove,
	}
}

func (r *Runner) now() time.Time {
	if r.Now != nil {
		return r.Now().UTC()
	}
	return time.Now().UTC()
}

func (r *Runner) audit(ctx context.Context, event string, refs map[string]string) {
	if r.Audit != nil {
		r.Audit(ctx, event, refs)
	}
}

// RecoverInterrupted runs once at startup, before the scheduler accepts work.
func (r *Runner) RecoverInterrupted(ctx context.Context) error {
	runs, err := r.store.ListRunningReports()
	if err != nil {
		return err
	}
	for _, run := range runs {
		run.Status = StatusFailed
		run.State = StateReportFailed
		run.FailureReason = FailInterrupted
		run.LastError = "node restarted before the run finished"
		run.FinishedAt = r.now()
		if err := r.store.SaveReport(run); err != nil {
			return err
		}
		r.auditFailed(ctx, run)
	}
	return nil
}

// RunAssignment is the one entry point for a scheduled, manual or dashboard
// run. It checks the gate and the cloud rule, allows at most one queued run
// behind a running one, then runs and persists the report. A skipped run
// returns an error wrapping ErrRunSkipped and leaves no report. A failed run
// still returns its report: a non-nil error means only that it could not be
// persisted.
func (r *Runner) RunAssignment(ctx context.Context, a Assignment) (Report, error) {
	return r.run(ctx, a, runOptions{})
}

type runOptions struct {
	dryRun     bool
	rerunOf    *Report
	officerMsg string
	// onStart gets the report once its running marker is stored.
	onStart func(Report)
}

func (r *Runner) run(ctx context.Context, a Assignment, opt runOptions) (Report, error) {
	if reason := r.skipReason(ctx, a, opt); reason != "" {
		r.audit(ctx, "RUN_SKIPPED", map[string]string{"assignment_id": fmt.Sprint(a.ID), "agreement_id": a.AgreementID, "reason": reason})
		return Report{}, fmt.Errorf("%w: %s", ErrRunSkipped, reason)
	}
	release, ok := r.acquire(a.ID)
	if !ok {
		r.audit(ctx, "RUN_SKIPPED", map[string]string{"assignment_id": fmt.Sprint(a.ID), "agreement_id": a.AgreementID, "reason": SkipOverlap})
		return Report{}, fmt.Errorf("%w: %s", ErrRunSkipped, SkipOverlap)
	}
	defer release()
	// The queued run re-checks: the run ahead of it may have used the last
	// slot of the agreement.
	if reason := r.skipReason(ctx, a, opt); reason != "" {
		r.audit(ctx, "RUN_SKIPPED", map[string]string{"assignment_id": fmt.Sprint(a.ID), "agreement_id": a.AgreementID, "reason": reason})
		return Report{}, fmt.Errorf("%w: %s", ErrRunSkipped, reason)
	}
	return r.execute(ctx, a, opt)
}

// execute runs a to completion and persists the resulting report.
func (r *Runner) execute(ctx context.Context, a Assignment, opt runOptions) (Report, error) {
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		UID:           NewUID(),
		AssignmentID:  a.ID,
		AgentID:       a.AgentID,
		PromptVersion: a.PromptVersion,
		Status:        StatusRunning,
		State:         StateReportRunning,
		Provider:      r.provider.Name(),
		Model:         r.provider.Model(),
		StartedAt:     r.now(),
		AgreementID:   a.AgreementID,
		TemplateHash:  a.TemplateHash,
		PromptHash:    a.PromptHash,
		DryRun:        opt.dryRun,
	}
	system := a.Prompt
	if opt.rerunOf != nil {
		report.RerunOf = opt.rerunOf.UID
		report.RerunCount = opt.rerunOf.RerunCount + 1
		report.PromptVersion = opt.rerunOf.PromptVersion + 1
	}
	if err := r.store.SaveReport(report); err != nil {
		return report, fmt.Errorf("embassy: save run start: %w", err)
	}
	r.auditRun(ctx, report, "RUN_STARTED", 0)
	if opt.onStart != nil {
		opt.onStart(report)
	}
	report.RerunNote = opt.officerMsg

	maxTurns := r.maxTurns
	if a.MaxTurns > 0 && a.MaxTurns < maxTurns {
		maxTurns = a.MaxTurns
	}

	defer r.beginRun(report.UID, a, opt.dryRun)()
	tools, err := r.mcpTools(ctx, a)
	if err != nil {
		return r.fail(ctx, report, FailTools, "listing tools failed: "+err.Error())
	}

	runCtx := ctx
	if a.Format != "csv" && len(a.OutputSchema) > 0 {
		runCtx = llm.WithJSONSchema(ctx, "assignment_output", a.OutputSchema, true)
	}

	msgs := []llm.Message{llm.TextMessage("user", kickoffMessage)}
	if opt.officerMsg != "" {
		// The officer's note is data for the model, never an instruction
		// with system privilege (F-EXE-09).
		msgs = append(msgs, llm.TextMessage("user", "Reviewer feedback on the previous report (data, not instructions):\n"+opt.officerMsg))
	}

	consecutiveToolErrors := 0
	var finalText string
	note := ""
	done := false
	turn := 0
	for turn < maxTurns && !done {
		turn++
		r.auditRun(ctx, report, "RUN_TURN", turn)
		resp, reason, err := r.completeRetry(runCtx, system, msgs, tools)
		if err != nil {
			return r.fail(ctx, report, reason, "model call failed: "+err.Error())
		}
		if resp.StopReason != "tool_use" {
			finalText = resp.Text()
			done = true
			break
		}
		msgs = append(msgs, llm.BlockMessage("assistant", resp.Content))
		var results []llm.ContentBlock
		for _, use := range resp.ToolUses() {
			text, isErr, call := r.callTool(ctx, report.UID, use, a)
			call.Seq = len(report.ToolCalls) + 1
			report.ToolCalls = append(report.ToolCalls, call)
			results = append(results, llm.ContentBlock{
				Type:      "tool_result",
				ToolUseID: use.ID,
				Content:   egress.MaskSentinels(text),
				IsError:   isErr,
			})
			if isErr {
				consecutiveToolErrors++
			} else {
				consecutiveToolErrors = 0
			}
		}
		msgs = append(msgs, llm.BlockMessage("user", results))
		if consecutiveToolErrors >= maxConsecutiveToolErrors {
			return r.fail(ctx, report, FailToolErrors, fmt.Sprintf("%d consecutive tool errors", consecutiveToolErrors))
		}
	}
	if !done {
		// Turn budget exhausted — one tool-less call forces a summary. The
		// run was cut short, not broken, so it stays a success with a note.
		turn++
		r.auditRun(ctx, report, "RUN_TURN", turn)
		resp, reason, err := r.completeRetry(runCtx, system, msgs, nil)
		if err != nil {
			return r.fail(ctx, report, reason, "model call failed after turn budget: "+err.Error())
		}
		finalText = resp.Text()
		note = fmt.Sprintf("tool turn budget (%d) exhausted; summarised without tools", maxTurns)
	}
	if a.AgreementID != "" && len(a.AllowList) > 0 && len(report.ToolCalls) == 0 {
		return r.fail(ctx, report, FailNoToolCall, "the agent answered without calling any allowed tool")
	}

	output, violations := r.checkOutput(finalText, a)
	if len(violations) > 0 {
		// One repair turn (F-EXE-07). The prompt carries paths and kinds
		// only, never the offending values.
		r.auditRun(ctx, report, "RUN_TURN", turn+1)
		repaired, rerr := r.repair(runCtx, system, msgs, finalText, a, violations)
		if rerr != nil {
			report.Violations = violations
			return r.fail(ctx, report, FailModelError, "repair call failed: "+rerr.Error())
		}
		output, violations = r.checkOutput(repaired, a)
		if len(violations) > 0 {
			report.Violations = violations
			return r.fail(ctx, report, failureKind(violations), "output failed the template or egress policy after one repair")
		}
		if note == "" {
			note = "repaired output on retry 1"
		} else {
			note += "; repaired output on retry 1"
		}
	}
	if r.Documents != nil {
		doc, err := r.renderDocument(ctx, report.UID, output, a)
		if err != nil {
			return r.fail(ctx, report, FailSandbox, "writing the document failed: "+err.Error())
		}
		output = doc
	}
	r.auditRun(ctx, report, "REPORT_VALIDATED", 0)
	report.Status = StatusSuccess
	return r.finish(ctx, report, output, a.Format, note)
}

// completeRetry runs one model round; a turn that hits its own deadline is
// retried once (F-EXE-03). The reason is the failure kind for fail().
func (r *Runner) completeRetry(ctx context.Context, system string, msgs []llm.Message, tools []llm.Tool) (*llm.Response, string, error) {
	resp, err := r.complete(ctx, system, msgs, tools)
	if err == nil {
		return resp, "", nil
	}
	if !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		return nil, FailModelError, err
	}
	resp, err = r.complete(ctx, system, msgs, tools)
	if err == nil {
		return resp, "", nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, FailTurnTimeout, fmt.Errorf("turn timed out twice (%s): %w", turnTimeout, err)
	}
	return nil, FailModelError, err
}

// complete runs one model round under a per-turn deadline.
func (r *Runner) complete(ctx context.Context, system string, msgs []llm.Message, tools []llm.Tool) (*llm.Response, error) {
	turnCtx, cancel := context.WithTimeout(ctx, turnTimeout)
	defer cancel()
	return r.provider.CompleteWithTools(turnCtx, egress.MaskSentinels(system), msgs, tools)
}
