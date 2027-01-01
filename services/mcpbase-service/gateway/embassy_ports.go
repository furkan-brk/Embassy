// Run, approval and delivery lists for the panel, backed by the report
// store.

package gateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
)

// Real port adapters over the node's existing runner state (F-GW-04 Step 2).
// Each adapter embeds the contract-first mock and overrides only the methods
// that have a real subsystem behind them today; the rest stay mock until
// their EPIC lands (agreements, inbound delivery, signed approvals,
// hash-chained audit).

// AssignmentRunner is the part of embassy.Runner the execution port needs.
type AssignmentRunner interface {
	RunAssignment(ctx context.Context, a embassy.Assignment) (embassy.Report, error)
}

// PeerOutbox is available on federated requesters even without a local LLM.
type PeerOutbox interface {
	PeerDeliveries(context.Context) ([]embassyfed.PeerDelivery, error)
	RetryPeerDelivery(context.Context, uint) error
}

// EmbassyPortsConfig wires the adapters.
type EmbassyPortsConfig struct {
	Store  embassy.Store
	Runner AssignmentRunner
	Audit  *MemoryAuditRecorder
	// MCPAdmin is the node's tool catalogue (toolgate.Gate).
	MCPAdmin MCPAdminPort
	// Integrity verifies the hash-chained log and signs exports (F-STO-07/09);
	// nil = no persistent log, verify/export answer SERVICE_UNAVAILABLE.
	Integrity AuditIntegrity
	// Federation / Agreement are the real EPIC 5 ports (node federation on);
	// nil = mocks.
	Federation FederationPort
	Agreement  AgreementPort
	// Binder + BindSource back agreement binding, dry run and
	// reject-and-rerun (F-EXE-02/09).
	Binder     AgentBinder
	BindSource embassy.BindSource
	// Decider / Inbound back Officer decisions on agreement reports and the
	// received-report list (EPIC 7).
	Decider    ReportDecider
	Inbound    InboundReader
	PeerOutbox PeerOutbox
}

// NewEmbassyPorts returns Ports whose Execution, Approval, Delivery and Audit
// ports read the runner's report store. Unconfigured subsystem ports stay nil.
func NewEmbassyPorts(cfg EmbassyPortsConfig) Ports {
	var p Ports
	if cfg.Store != nil {
		p.Execution = &embassyExecutionPort{store: cfg.Store, runner: cfg.Runner, binder: cfg.Binder, bindSource: cfg.BindSource}
		p.Approval = &embassyApprovalPort{store: cfg.Store, binder: cfg.Binder, decider: cfg.Decider}
	}
	if cfg.Store != nil || cfg.Inbound != nil || cfg.PeerOutbox != nil {
		p.Delivery = &embassyDeliveryPort{outbox: embassy.OutboxPort{Store: cfg.Store}, inbound: cfg.Inbound, peers: cfg.PeerOutbox, audit: cfg.Audit,
			retryLimit: NewIPRateLimiter(OutboxRetryRatePerSecond, OutboxRetryBurst)}
	}
	if cfg.Audit != nil {
		p.Audit = &recorderAuditPort{rec: cfg.Audit, integrity: cfg.Integrity}
	}
	if cfg.MCPAdmin != nil {
		p.MCPAdmin = cfg.MCPAdmin
	}
	if cfg.Federation != nil {
		p.Federation = cfg.Federation
	}
	if cfg.Agreement != nil {
		p.Agreement = cfg.Agreement
	}
	return p
}

func reportNotFound(id string) error {
	return NewCatalogError(ErrCodeNotFound, "report "+id+" not found")
}

// reportSummary is the list view of a report: metadata only, no tool results.
func reportSummary(r embassy.Report) map[string]any {
	return map[string]any{
		"reportId":      r.UID,
		"assignmentId":  r.AssignmentID,
		"agentId":       r.AgentID,
		"status":        r.Status,
		"state":         string(r.State),
		"provider":      r.Provider,
		"model":         r.Model,
		"startedAt":     r.StartedAt,
		"finishedAt":    r.FinishedAt,
		"toolCalls":     len(r.ToolCalls),
		"lastError":     r.LastError,
		"failureReason": r.FailureReason,
		"agreementId":   r.AgreementID,
		"dryRun":        r.DryRun,
		"rerunCount":    r.RerunCount,
		"format":        r.Format,
		"templateHash":  r.TemplateHash,
	}
}

// runDetail is the non-content execution view returned by GET /api/v1/runs/{id}
// and dry-run verdicts: metadata, violations, digest-only tool trace, and
// hashes — raw report content is reserved exclusively for Officers on
// GET /api/v1/approvals/{reportId} (F-UI-13 §4).
func runDetail(r embassy.Report) map[string]any {
	d := reportSummary(r)
	d["toolCallLog"] = r.ToolCalls
	d["attempts"] = r.Attempts
	d["approvedBy"] = r.ApprovedBy
	d["approvedAt"] = r.ApprovedAt
	d["deliveredAt"] = r.DeliveredAt
	d["violations"] = r.Violations
	d["contentHash"] = r.ContentHash
	d["traceDigest"] = r.TraceDigest
	d["promptHash"] = r.PromptHash
	d["rerunOf"] = r.RerunOf
	d["rerunNote"] = r.RerunNote
	d["approvedHash"] = r.ApprovedHash
	d["decisionBy"] = r.DecisionBy
	d["anchorTx"] = r.AnchorTx
	d["anchoredAt"] = r.AnchoredAt
	d["voidReason"] = r.VoidReason
	return d
}

// approvalDetail is the full Officer-only view returned by
// GET /api/v1/approvals/{reportId}: adds raw report content (summary and
// outputJson) on top of runDetail.
func approvalDetail(r embassy.Report) map[string]any {
	d := runDetail(r)
	d["summary"] = r.Summary
	d["outputJson"] = r.OutputJSON
	return d
}

func summaries(rs []embassy.Report) []map[string]any {
	out := make([]map[string]any, 0, len(rs))
	for _, r := range rs {
		out = append(out, reportSummary(r))
	}
	return out
}

// --- Execution ---------------------------------------------------------------

type embassyExecutionPort struct {
	store      embassy.Store
	runner     AssignmentRunner
	binder     AgentBinder
	bindSource embassy.BindSource
}

func parseRunFilter(assignmentID string) (uint64, error) {
	if assignmentID == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(assignmentID, 10, 64)
	if err != nil {
		return 0, NewCatalogError(ErrCodeBadRequest, "assignment must be a numeric id")
	}
	return v, nil
}

// ListRuns lists the agent runs.
func (p *embassyExecutionPort) ListRuns(_ context.Context, assignmentID string) (map[string]any, error) {
	want, err := parseRunFilter(assignmentID)
	if err != nil {
		return nil, err
	}
	reports, err := p.store.ListReports(func(r embassy.Report) bool {
		return want == 0 || uint64(r.AssignmentID) == want
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"runs": summaries(reports), "assignment": assignmentID, "total": len(reports), "executionEnabled": true}, nil
}

// GetRun returns one run with its steps.
func (p *embassyExecutionPort) GetRun(_ context.Context, runID string) (map[string]any, error) {
	r, ok, err := p.store.LoadReport(runID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, reportNotFound(runID)
	}
	return runDetail(r), nil
}

// TriggerAssignment starts a run in the background: a run can take minutes
// (several model turns) and must not be tied to the HTTP request. The report
// appears in ListRuns when it finishes.
func (p *embassyExecutionPort) TriggerAssignment(ctx context.Context, actor, assignmentID string, req map[string]any) (map[string]any, error) {
	if p.runner == nil {
		return nil, NewCatalogError(ErrCodeBadRequest, "no local runner is configured on this node")
	}
	id, err := parseAssignmentID(assignmentID)
	if err != nil {
		return nil, err
	}
	if mode, _ := req["mode"].(string); mode == "dry_run" {
		if p.binder == nil {
			return nil, NewCatalogError(ErrCodeServiceUnavailable, "dry run unavailable")
		}
		// Older panels wait for the verdict; "background" answers once the
		// dry run has started.
		background, _ := req["background"].(bool)
		return p.dryRun(ctx, id, background)
	}
	assignments, err := p.store.LoadAssignments()
	if err != nil {
		return nil, err
	}
	var found *embassy.Assignment
	for i := range assignments {
		if uint64(assignments[i].ID) == id {
			found = &assignments[i]
			break
		}
	}
	if found == nil {
		return nil, NewCatalogError(ErrCodeNotFound, "assignment "+assignmentID+" not found")
	}
	a := *found
	go func() {
		if _, err := p.runner.RunAssignment(context.Background(), a); err != nil {
			log.Printf("embassy: triggered run of assignment %d: %v", a.ID, err)
		}
	}()
	return map[string]any{
		"assignmentId": assignmentID,
		"status":       "started",
		"triggeredBy":  actor,
		"mode":         req["mode"],
	}, nil
}

// --- Approval (read side only) -------------------------------------------------

// embassyApprovalPort lists and shows reports waiting for approval. The
// decision itself (SubmitApprovalDecision) stays on the mock until officer
// EIP-712 approval signatures (F-DLV-02) exist.
type embassyApprovalPort struct {
	store   embassy.Store
	binder  AgentBinder
	decider ReportDecider
}

// ListApprovals lists the reports that wait for an Officer.
func (p *embassyApprovalPort) ListApprovals(_ context.Context) (map[string]any, error) {
	pending, err := p.listPendingOldestFirst()
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": summaries(pending), "total": len(pending)}, nil
}

// ListApprovalsPage returns one oldest-first page of pending approvals
// (F-DLV-01, F-UI-13: page >= 1, size 1..embassy.MaxPageSize).
func (p *embassyApprovalPort) ListApprovalsPage(_ context.Context, page, size int) (map[string]any, error) {
	return p.approvalHistory(page, size, "pending")
}

func (p *embassyApprovalPort) approvalHistory(page, size int, status string) (map[string]any, error) {
	if size <= 0 {
		size = 20
	}
	if size > embassy.MaxPageSize {
		size = embassy.MaxPageSize
	}
	if page < 1 {
		page = 1
	}
	var pending []embassy.Report
	var err error
	if status == "pending" {
		pending, err = p.listPendingOldestFirst()
	} else {
		pending, err = p.store.ListReports(func(r embassy.Report) bool {
			if status == "rejected" {
				return r.State == embassy.StateReportRejected
			}
			switch r.State {
			case embassy.StateReportApproved, embassy.StateReportAnchoring, embassy.StateReportDelivering, embassy.StateReportDelivered, embassy.StateReportDead, embassy.StateReportTampered:
				return true
			}
			return false
		})
		sort.SliceStable(pending, func(i, j int) bool { return pending[i].FinishedAt.After(pending[j].FinishedAt) })
	}
	if err != nil {
		return nil, err
	}
	total := len(pending)
	from := min(page-1, total+1) * size
	if from >= total {
		return map[string]any{
			"items":   []map[string]any{},
			"total":   total,
			"page":    page,
			"size":    size,
			"hasMore": false,
		}, nil
	}
	to := from + size
	if to > total {
		to = total
	}
	return map[string]any{
		"items":   summaries(pending[from:to]),
		"total":   total,
		"page":    page,
		"size":    size,
		"hasMore": to < total,
	}, nil
}

func (p *embassyApprovalPort) listPendingOldestFirst() ([]embassy.Report, error) {
	pending, err := p.store.ListReports(func(r embassy.Report) bool {
		return r.State == embassy.StateReportPendingApproval
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(pending, func(i, j int) bool {
		ti := pending[i].FinishedAt
		if ti.IsZero() {
			ti = pending[i].StartedAt
		}
		tj := pending[j].FinishedAt
		if tj.IsZero() {
			tj = pending[j].StartedAt
		}
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return pending[i].UID < pending[j].UID
	})
	return pending, nil
}

// GetApproval returns one waiting report with its content.
func (p *embassyApprovalPort) GetApproval(_ context.Context, reportID string) (map[string]any, error) {
	r, ok, err := p.store.LoadReport(reportID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, reportNotFound(reportID)
	}
	return approvalDetail(r), nil
}

// --- Delivery (outbox) ----------------------------------------------------------

// Outbox retry limit (F-DLV-08 risk "retry spam"): per Operator, a burst of
// OutboxRetryBurst retries, then one every 1/OutboxRetryRatePerSecond s. The
// edge's per-IP limit still applies on top.
const (
	OutboxRetryRatePerSecond = 0.1
	OutboxRetryBurst         = 5
)

type embassyDeliveryPort struct {
	outbox  embassy.OutboxPort
	peers   PeerOutbox
	inbound InboundReader
	audit   *MemoryAuditRecorder
	// retryLimit is keyed by actor; nil disables the per-actor limit.
	retryLimit *IPRateLimiter
}

// ':' is outside the report UID alphabet, so IDs cannot collide across stores.
const peerEnvelopePrefix = "peer:"

// ListOutbox lists the approved reports and where each delivery stands.
func (p *embassyDeliveryPort) ListOutbox(ctx context.Context) (map[string]any, error) {
	if p.outbox.Store == nil && p.peers == nil {
		return nil, ErrServiceUnavailable
	}
	var reports []embassy.Report
	if p.outbox.Store != nil {
		var err error
		reports, err = p.outbox.ListReports("")
		if err != nil {
			return nil, err
		}
	}
	envelopes := make([]map[string]any, 0, len(reports))
	for _, r := range reports {
		e := reportSummary(r)
		e["envelopeId"] = r.UID
		e["attempts"] = r.Attempts
		if !r.NextAttemptAt.IsZero() {
			e["nextAttemptAt"] = r.NextAttemptAt
		}
		envelopes = append(envelopes, e)
	}
	if p.peers != nil {
		rows, err := p.peers.PeerDeliveries(ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			e := map[string]any{
				"envelopeId":  peerEnvelopePrefix + strconv.FormatUint(uint64(row.ID), 10),
				"peerWallet":  row.AggregateID,
				"status":      row.State,
				"attempts":    row.Attempts,
				"maxAttempts": embassyfed.OutboxOptions.MaxAttempts,
				"startedAt":   row.CreatedAt,
				"finishedAt":  row.DeliveredAt,
			}
			if row.Kind != "" {
				e["kind"] = row.Kind
			}
			if row.AgreementID != "" {
				e["agreementId"] = row.AgreementID
			}
			if row.State == models.OutboxStatePending {
				e["nextAttemptAt"] = row.NextAttemptAt
			}
			envelopes = append(envelopes, e)
		}
	}
	return map[string]any{"envelopes": envelopes, "total": len(envelopes)}, nil
}

// RetryOutbox shares rate limiting and audit across both delivery stores.
func (p *embassyDeliveryPort) RetryOutbox(ctx context.Context, actor, envelopeID string) (map[string]any, error) {
	if p.outbox.Store == nil && p.peers == nil {
		return nil, ErrServiceUnavailable
	}
	if p.retryLimit != nil {
		if ok, _ := p.retryLimit.Allow("actor:" + strings.ToLower(actor)); !ok {
			return nil, NewCatalogError(ErrCodeRateLimited, "too many outbox retries; wait before retrying again")
		}
	}
	var err error
	status := string(embassy.StateReportApproved)
	if raw, peer := strings.CutPrefix(envelopeID, peerEnvelopePrefix); peer {
		id, parseErr := strconv.ParseUint(raw, 10, strconv.IntSize)
		if p.peers == nil || parseErr != nil || id == 0 || strconv.FormatUint(id, 10) != raw {
			return nil, ErrNotFound
		}
		err = p.peers.RetryPeerDelivery(ctx, uint(id))
		status = models.OutboxStatePending
	} else if p.outbox.Store != nil {
		err = p.outbox.RetryEnvelope(ctx, envelopeID)
	} else {
		return nil, ErrNotFound
	}
	if errors.Is(err, embassyports.ErrNotFound) {
		return nil, ErrNotFound
	}
	if errors.Is(err, embassyports.ErrInvalidState) {
		return nil, NewCatalogError(ErrCodeBadRequest, err.Error())
	}
	if err != nil {
		return nil, err
	}
	if p.audit != nil {
		p.audit.RecordAudit(ctx, AuditEvent{EventType: embassy.AuditOutboxRetried, Actor: actor, PayloadRefs: map[string]string{"envelope_id": envelopeID}})
	}
	return map[string]any{"envelopeId": envelopeID, "status": status}, nil
}

// --- Audit (query side) ---------------------------------------------------------

// recorderAuditPort serves the node's audit log: the in-memory recorder, or
// the hash-chained log when the recorder has a backend (F-STO-06). Integrity
// verification and signed export need the persistent log (F-STO-07/09).
type recorderAuditPort struct {
	rec       *MemoryAuditRecorder
	integrity AuditIntegrity
}

// QueryEntries returns the audit entries that match the filters.
func (p *recorderAuditPort) QueryEntries(ctx context.Context, eventType, actor, agreement, from, to string) (map[string]any, error) {
	return p.queryPage(ctx, eventType, actor, agreement, from, to, 0, -1, false, auditSearch{})
}

// QueryEntriesPage is QueryEntries, one page at a time.
func (p *recorderAuditPort) QueryEntriesPage(ctx context.Context, eventType, actor, agreement, from, to string, after int64, limit int) (map[string]any, error) {
	return p.queryPage(ctx, eventType, actor, agreement, from, to, after, limit, false, auditSearch{})
}

// auditSearch is the free search of the audit page. Types are the event types
// whose readable name matched, which only the panel's language knows.
type auditSearch struct {
	Text  string
	Types []string
}

const maxAuditSearch = 200

// newAuditSearch reads the search text and its comma-separated event types.
func newAuditSearch(text, types string) (auditSearch, error) {
	s := auditSearch{Text: strings.TrimSpace(text)}
	if len([]rune(s.Text)) > maxAuditSearch {
		return s, NewCatalogError(ErrCodeBadRequest, "q is too long")
	}
	if types != "" {
		s.Types = strings.Split(types, ",")
	}
	return s, nil
}

func (p *recorderAuditPort) queryPage(ctx context.Context, eventType, actor, agreement, from, to string, after int64, limit int, desc bool, search auditSearch) (map[string]any, error) {
	q, err := auditQuery(eventType, actor, from, to)
	if err != nil {
		return nil, err
	}
	q.Text, q.TextTypes = search.Text, search.Types
	q.Object, q.AfterIdx, q.Descending = agreement, after, desc
	if limit == 0 || limit > 1000 {
		limit = 1000
	}
	if limit > 0 {
		q.Limit = limit + 1
	}
	out := map[string]any{"filters": map[string]string{"type": eventType, "actor": actor, "agreement": agreement, "from": from, "to": to, "q": search.Text}}
	if b := p.rec.Backend(); b != nil {
		rows, err := b.Query(ctx, q)
		if err != nil {
			return nil, err
		}
		if limit > 0 && len(rows) > limit {
			rows = rows[:limit]
			out["next_after"] = rows[limit-1].Idx
		}
		out["entries"], out["total"], out["integrity"] = rows, len(rows), "hash_chained"
		return out, nil
	}
	events := p.rec.Events()
	entries := make([]AuditEvent, 0)
	for i := range events {
		if desc {
			i = len(events) - 1 - i
		}
		ev := events[i]
		if after > 0 && ((!desc && ev.Idx <= after) || (desc && ev.Idx >= after)) {
			continue
		}
		if eventType != "" && ev.EventType != eventType || actor != "" && !strings.EqualFold(ev.Actor, actor) || !q.MatchesObject(ev.PayloadRefs) {
			continue
		}
		if !q.MatchesText(embassyports.AuditEntry{Idx: ev.Idx, EventType: ev.EventType, Actor: ev.Actor, PayloadRefs: ev.PayloadRefs}) {
			continue
		}
		if !q.From.IsZero() && ev.Timestamp < q.From.UnixMilli() || !q.To.IsZero() && ev.Timestamp > q.To.UnixMilli() {
			continue
		}
		if limit > 0 && len(entries) == limit {
			out["next_after"] = entries[limit-1].Idx
			break
		}
		entries = append(entries, ev)
	}
	out["entries"], out["total"], out["integrity"] = entries, len(entries), "unverified"
	return out, nil
}

func auditQuery(eventType, actor, from, to string) (embassyports.AuditFilter, error) {
	q := embassyports.AuditFilter{EventType: eventType, Actor: actor}
	fromMs, err := parseAuditTime(from)
	if err != nil {
		return q, NewCatalogError(ErrCodeBadRequest, "from: "+err.Error())
	}
	toMs, err := parseAuditTime(to)
	if err != nil {
		return q, NewCatalogError(ErrCodeBadRequest, "to: "+err.Error())
	}
	if fromMs != 0 {
		q.From = time.UnixMilli(fromMs).UTC()
	}
	if toMs != 0 {
		q.To = time.UnixMilli(toMs).UTC()
	}
	if !q.From.IsZero() && !q.To.IsZero() && q.From.After(q.To) {
		return q, NewCatalogError(ErrCodeBadRequest, "from must not exceed to")
	}
	return q, nil
}

func reqString(req map[string]any, k string) string {
	switch v := req[k].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case int:
		return strconv.Itoa(v)
	}
	return ""
}

func reqIdx(req map[string]any, k string) (int64, error) {
	s := reqString(req, k)
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, NewCatalogError(ErrCodeBadRequest, k+": want an entry index")
	}
	return n, nil
}

var errNoAuditLog = NewCatalogError(ErrCodeServiceUnavailable,
	"no hash-chained audit log on this node (set EMBASSY_DB_DSN)")

// VerifyIntegrity recomputes the chain over [from, to] (entry indexes),
// compares the newest anchor with the finalized on-chain audit head, and
// cross-checks local audit entries against finalized on-chain events (FR-U4).
// Existing top-level keys (valid, checkedCount, firstBrokenIdx, chain) are
// preserved for backwards compatibility.
func (p *recorderAuditPort) VerifyIntegrity(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	if p.integrity == nil {
		return nil, errNoAuditLog
	}
	from, err := reqIdx(req, "from")
	if err != nil {
		return nil, err
	}
	to, err := reqIdx(req, "to")
	if err != nil {
		return nil, err
	}
	res, err := p.integrity.Verify(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"valid": res.Valid, "checkedCount": res.CheckedCount, "firstBrokenIdx": res.FirstBrokenIdx}
	valid := res.Valid
	var partialReasons []string
	if from > 1 || to > 0 {
		partialReasons = append(partialReasons, "subrange_only")
	}

	chainConfigured := false
	if chk, match, ok, err := p.integrity.ChainCheck(ctx); err != nil {
		chainConfigured = true
		out["chain"] = map[string]any{"error": "chain head could not be read"}
		partialReasons = append(partialReasons, "rpc_unreachable")
		log.Printf("[audit] chain check failed: %v", err)
	} else if ok {
		chainConfigured = true
		out["chain"] = chk
		valid = valid && match
		if cc, isCC := chk.(embassydb.ChainCheck); isCC && cc.NotAnchored {
			partialReasons = append(partialReasons, "audit_head_not_anchored")
		} else if cc, isCC := chk.(*embassydb.ChainCheck); isCC && cc != nil && cc.NotAnchored {
			partialReasons = append(partialReasons, "audit_head_not_anchored")
		}
	} else {
		partialReasons = append(partialReasons, "chain_not_configured")
	}

	eventsConfigured := false
	var firstMismatch *embassydb.EventMismatch
	if ecc, ok := p.integrity.(AuditEventCrossChecker); ok {
		evRes, configured, evErr := ecc.EventCrossCheck(ctx)
		if evErr != nil {
			eventsConfigured = true
			out["events"] = map[string]any{
				"status": "unavailable",
				"scope":  "error",
				"match":  false,
				"reason": "on-chain event cross-check could not be run",
			}
			partialReasons = append(partialReasons, "event_crosscheck_unavailable")
			log.Printf("[audit] event cross-check failed: %v", evErr)
		} else if configured {
			eventsConfigured = true
			out["events"] = evRes
			if !evRes.Match {
				valid = false
				if evRes.FirstMismatch != nil {
					firstMismatch = evRes.FirstMismatch
					out["firstMismatch"] = evRes.FirstMismatch
				}
			}
			if evRes.Status == "partial" {
				partialReasons = append(partialReasons, "no_finalized_event_projection")
			}
		} else {
			out["events"] = embassydb.EventCrossCheck{
				Status: "partial",
				Scope:  "unconfigured",
				Match:  true,
				Reason: "chain is not configured on this node",
			}
		}
	}

	scope := "full"
	switch {
	case !chainConfigured && !eventsConfigured:
		scope = "local_only"
	case len(partialReasons) > 0:
		scope = "partial"
	}
	status := "verified"
	partial := false
	if !valid {
		status = "failed"
	} else if len(partialReasons) > 0 {
		status = "partial"
		partial = true
	}

	out["valid"] = valid
	out["verificationScope"] = scope
	out["verificationStatus"] = status
	out["partial"] = partial
	if len(partialReasons) > 0 {
		out["partialReasons"] = partialReasons
	}

	refs := map[string]string{
		"checked": strconv.FormatInt(res.CheckedCount, 10),
		"scope":   scope,
		"status":  status,
	}
	ev := AuditEventIntegrityVerified
	if !valid {
		ev = AuditEventIntegrityFailure
		if res.FirstBrokenIdx != nil {
			refs["first_broken_idx"] = strconv.FormatInt(*res.FirstBrokenIdx, 10)
		}
		if firstMismatch != nil {
			refs["mismatch_kind"] = firstMismatch.Kind
			refs["mismatch_event"] = firstMismatch.ChainEvent
			if firstMismatch.TxHash != "" {
				refs["mismatch_tx"] = firstMismatch.TxHash
			}
		}
	}
	p.rec.RecordAudit(ctx, AuditEvent{EventType: ev, Actor: actor, PayloadRefs: refs})
	return out, nil
}

// ExportSigned returns an Ed25519-signed JSON or CSV bundle (F-STO-09).
func (p *recorderAuditPort) ExportSigned(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	if p.integrity == nil {
		return nil, errNoAuditLog
	}
	format := reqString(req, "format")
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "jsonl" && format != "csv" {
		return nil, NewCatalogError(ErrCodeBadRequest, "format must be json, jsonl, or csv")
	}
	q, err := auditQuery(reqString(req, "type"), reqString(req, "actor"), reqString(req, "from"), reqString(req, "to"))
	if err != nil {
		return nil, err
	}
	q.Object = reqString(req, "agreement")
	if q.Object == "" {
		q.Object = reqString(req, "object")
	}
	search, err := newAuditSearch(reqString(req, "q"), reqString(req, "q_types"))
	if err != nil {
		return nil, err
	}
	q.Text, q.TextTypes = search.Text, search.Types
	bundle, err := p.integrity.ExportSigned(ctx, q, format)
	if err != nil {
		return nil, err
	}
	p.rec.RecordAudit(ctx, AuditEvent{EventType: AuditEventExportCreated, Actor: actor,
		PayloadRefs: map[string]string{"format": format}})
	return map[string]any{"format": format, "bundle": bundle}, nil
}

// parseAuditTime accepts RFC 3339 or unix milliseconds; empty means unbounded.
func parseAuditTime(v string) (int64, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, nil
	}
	if ms, err := strconv.ParseInt(v, 10, 64); err == nil {
		return ms, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return 0, fmt.Errorf("want RFC 3339 or unix milliseconds")
	}
	return t.UTC().UnixMilli(), nil
}

// ListAssignments lists the agents bound to agreements.
func (p *embassyExecutionPort) ListAssignments(context.Context) (map[string]any, error) {
	if p.store == nil {
		return nil, NewCatalogError(ErrCodeServiceUnavailable, "no runner")
	}
	rows, err := p.store.LoadAssignments()
	if rows == nil {
		rows = []embassy.Assignment{}
	}
	return map[string]any{"assignments": rows, "executionEnabled": true}, err
}
