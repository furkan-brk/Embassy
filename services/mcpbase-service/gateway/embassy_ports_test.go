package gateway

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
)

func newTestReportStore(t *testing.T) embassy.Store {
	t.Helper()
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	reports := []embassy.Report{
		{UID: "rep-pending", AssignmentID: 7, Status: embassy.StatusSuccess, State: embassy.StateReportPendingApproval, Summary: "ok", ToolCalls: []embassy.ToolCall{{Name: "get_stock", ResultSHA256: "aa", ResultBytes: 3}}},
		{UID: "rep-dead", AssignmentID: 7, Status: embassy.StatusSuccess, State: embassy.StateReportDead, Attempts: 5, LastError: "peer down"},
		{UID: "rep-approved", AssignmentID: 9, Status: embassy.StatusSuccess, State: embassy.StateReportApproved},
		{UID: "rep-rejected", AssignmentID: 9, Status: embassy.StatusFailed, State: embassy.StateReportRejected},
	}
	for _, r := range reports {
		r.StartedAt = time.Now().UTC()
		if err := store.SaveReport(r); err != nil {
			t.Fatalf("SaveReport: %v", err)
		}
	}
	if err := store.SaveAssignments([]embassy.Assignment{{ID: 7, Prompt: "p", Enabled: true}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	return store
}

func catalogCode(err error) string {
	var ce *CatalogError
	if errors.As(err, &ce) {
		return ce.Code
	}
	return ""
}

func TestEmbassyPortsFallBackToMocksWithoutStore(t *testing.T) {
	p := NewEmbassyPorts(EmbassyPortsConfig{})
	if p.Execution != nil || p.Approval != nil || p.Delivery != nil || p.Audit != nil {
		t.Fatal("ports without a store/audit must stay nil so withDefaults uses mocks")
	}
}

func TestEmbassyApprovalPortListsOnlyPending(t *testing.T) {
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: newTestReportStore(t)})
	ctx := context.Background()

	res, err := p.Approval.ListApprovals(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items := res["items"].([]map[string]any)
	if len(items) != 1 || items[0]["reportId"] != "rep-pending" || res["total"] != 1 {
		t.Fatalf("ListApprovals = %v, want only rep-pending", res)
	}
	if _, leaked := items[0]["toolCallLog"]; leaked {
		t.Fatal("list view must not carry raw tool results")
	}

	detail, err := p.Approval.GetApproval(ctx, "rep-pending")
	if err != nil {
		t.Fatal(err)
	}
	if detail["summary"] != "ok" || detail["toolCallLog"] == nil {
		t.Fatalf("GetApproval detail = %v, want summary + tool call log", detail)
	}

	if _, err := p.Approval.GetApproval(ctx, "missing"); catalogCode(err) != ErrCodeNotFound {
		t.Fatalf("missing report err = %v, want NOT_FOUND", err)
	}

	if _, err := p.Approval.SubmitApprovalDecision(ctx, "officer", "rep-pending", map[string]any{"decision": "approve"}); catalogCode(err) != ErrCodeServiceUnavailable {
		t.Fatalf("approval without live signer returned %v", err)
	}
}

func TestEmbassyExecutionPortRuns(t *testing.T) {
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: newTestReportStore(t)})
	ctx := context.Background()

	all, err := p.Execution.ListRuns(ctx, "")
	if err != nil || all["total"] != 4 {
		t.Fatalf("ListRuns(all) = %v, %v; want 4 runs", all, err)
	}
	only7, err := p.Execution.ListRuns(ctx, "7")
	if err != nil || only7["total"] != 2 {
		t.Fatalf("ListRuns(7) = %v, %v; want 2 runs", only7, err)
	}
	if _, err := p.Execution.ListRuns(ctx, "abc"); catalogCode(err) != ErrCodeBadRequest {
		t.Fatalf("non-numeric assignment err = %v, want BAD_REQUEST", err)
	}
	run, err := p.Execution.GetRun(ctx, "rep-dead")
	if err != nil || run["lastError"] != "peer down" {
		t.Fatalf("GetRun = %v, %v", run, err)
	}
}

type recordingRunner struct{ ran chan embassy.Assignment }

func (r *recordingRunner) RunAssignment(_ context.Context, a embassy.Assignment) (embassy.Report, error) {
	r.ran <- a
	return embassy.Report{}, nil
}

func TestEmbassyExecutionPortTriggerRunsInBackground(t *testing.T) {
	runner := &recordingRunner{ran: make(chan embassy.Assignment, 1)}
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: newTestReportStore(t), Runner: runner})
	ctx := context.Background()

	if _, err := p.Execution.TriggerAssignment(ctx, "0xofficer", "7", map[string]any{"mode": "dry_run"}); catalogCode(err) != ErrCodeServiceUnavailable {
		t.Fatalf("a missing binder must never start a real run: %v", err)
	}
	res, err := p.Execution.TriggerAssignment(ctx, "0xofficer", "7", map[string]any{"mode": "manual"})
	if err != nil || res["status"] != "started" {
		t.Fatalf("TriggerAssignment = %v, %v", res, err)
	}
	select {
	case a := <-runner.ran:
		if a.ID != 7 {
			t.Fatalf("ran assignment %d, want 7", a.ID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runner was not invoked")
	}

	if _, err := p.Execution.TriggerAssignment(ctx, "x", "99", nil); catalogCode(err) != ErrCodeNotFound {
		t.Fatalf("unknown assignment err = %v, want NOT_FOUND", err)
	}

	noRunner := NewEmbassyPorts(EmbassyPortsConfig{Store: newTestReportStore(t)})
	if _, err := noRunner.Execution.TriggerAssignment(ctx, "x", "7", nil); catalogCode(err) != ErrCodeBadRequest {
		t.Fatalf("no runner err = %v, want BAD_REQUEST", err)
	}
}

func TestEmbassyDeliveryPortOutboxAndRetry(t *testing.T) {
	store := newTestReportStore(t)
	audit := NewMemoryAuditRecorder()
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: store, Audit: audit})
	ctx := context.Background()

	out, err := p.Delivery.ListOutbox(ctx)
	if err != nil || out["total"] != 2 {
		t.Fatalf("ListOutbox = %v, %v; want approved + dead", out, err)
	}

	res, err := p.Delivery.RetryOutbox(ctx, "0xop", "rep-dead")
	if err != nil || res["status"] != string(embassy.StateReportApproved) {
		t.Fatalf("RetryOutbox(dead) = %v, %v", res, err)
	}
	r, _, _ := store.LoadReport("rep-dead")
	if r.Attempts != 0 || r.LastError != "" || r.State != embassy.StateReportApproved {
		t.Fatalf("report after retry = %+v", r)
	}

	if _, err := p.Delivery.RetryOutbox(ctx, "0xop", "rep-approved"); catalogCode(err) != ErrCodeBadRequest {
		t.Fatalf("retry of non-dead err = %v, want BAD_REQUEST", err)
	}
	if _, err := p.Delivery.RetryOutbox(ctx, "0xop", "nope"); catalogCode(err) != ErrCodeNotFound {
		t.Fatalf("retry of missing err = %v, want NOT_FOUND", err)
	}
	events := audit.Events()
	if len(events) != 1 || events[0].EventType != embassy.AuditOutboxRetried || events[0].Actor != "0xop" || events[0].PayloadRefs["envelope_id"] != "rep-dead" {
		t.Fatalf("retry audit events = %+v", events)
	}
}

// F-DLV-08: retries are limited per Operator; another Operator is unaffected
// and the budget refills over time.
func TestEmbassyDeliveryPortRetryRateLimit(t *testing.T) {
	store := newTestReportStore(t)
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: store})
	port := p.Delivery.(*embassyDeliveryPort)
	now := time.Unix(1_800_000_000, 0)
	port.retryLimit.SetClock(func() time.Time { return now })
	ctx := context.Background()

	for i := 0; i < OutboxRetryBurst; i++ {
		if _, err := p.Delivery.RetryOutbox(ctx, "0xOp", "nope"); catalogCode(err) != ErrCodeNotFound {
			t.Fatalf("retry %d err = %v, want NOT_FOUND", i, err)
		}
	}
	if _, err := p.Delivery.RetryOutbox(ctx, "0xop", "rep-dead"); catalogCode(err) != ErrCodeRateLimited {
		t.Fatalf("retry over the burst err = %v, want RATE_LIMITED (actor case-insensitive)", err)
	}
	if r, _, _ := store.LoadReport("rep-dead"); r.State != embassy.StateReportDead {
		t.Fatalf("limited retry changed the envelope: %+v", r)
	}
	if _, err := p.Delivery.RetryOutbox(ctx, "0xother", "rep-dead"); err != nil {
		t.Fatalf("other operator retry err = %v", err)
	}
	now = now.Add(time.Duration(float64(time.Second) / OutboxRetryRatePerSecond))
	if _, err := p.Delivery.RetryOutbox(ctx, "0xop", "rep-approved"); catalogCode(err) != ErrCodeBadRequest {
		t.Fatalf("retry after refill err = %v, want BAD_REQUEST (not dead)", err)
	}
}

func TestRecorderAuditPortFilters(t *testing.T) {
	rec := NewMemoryAuditRecorder()
	ctx := context.Background()
	rec.RecordAudit(ctx, AuditEvent{Timestamp: 1000, EventType: "LOGIN", Actor: "0xA"})
	rec.RecordAudit(ctx, AuditEvent{Timestamp: 2000, EventType: "LOGIN", Actor: "0xB"})
	rec.RecordAudit(ctx, AuditEvent{Timestamp: 3000, EventType: "ACCESS_DENIED", Actor: "0xA", PayloadRefs: map[string]string{"agreement": "ag-1", "report_id": "rep-42"}})
	p := NewEmbassyPorts(EmbassyPortsConfig{Audit: rec})

	cases := []struct {
		name                            string
		typ, actor, agreement, from, to string
		want                            int
	}{
		{"all", "", "", "", "", "", 3},
		{"by type", "LOGIN", "", "", "", "", 2},
		{"by actor, case-insensitive", "", "0xa", "", "", "", 2},
		{"by agreement", "", "", "ag-1", "", "", 1},
		{"by object ref report_id", "", "", "REP-42", "", "", 1},
		{"time window ms", "", "", "", "1500", "2500", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := p.Audit.QueryEntries(ctx, tc.typ, tc.actor, tc.agreement, tc.from, tc.to)
			if err != nil {
				t.Fatal(err)
			}
			if res["total"] != tc.want {
				t.Fatalf("total = %v, want %d", res["total"], tc.want)
			}
			if res["integrity"] != "unverified" {
				t.Fatalf("integrity = %v; the in-memory log must not claim ok", res["integrity"])
			}
		})
	}
	if _, err := p.Audit.QueryEntries(ctx, "", "", "", "yesterday", ""); catalogCode(err) != ErrCodeBadRequest {
		t.Fatalf("bad from err = %v, want BAD_REQUEST", err)
	}
}

// F-UI-13: paginated pending approval queue (oldest-first) and Officer-only raw
// report content (GetRun omits summary/outputJson; GetApproval carries them).
func TestEmbassyApprovalPaginationAndOfficerRawContent(t *testing.T) {
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	for i, uid := range []string{"rep-c", "rep-a", "rep-b"} {
		_ = store.SaveReport(embassy.Report{
			UID:          uid,
			AssignmentID: 7,
			AgreementID:  "0xagr",
			Format:       "json",
			TemplateHash: "0xtpl",
			Status:       embassy.StatusSuccess,
			State:        embassy.StateReportPendingApproval,
			Summary:      `{"sku":"` + uid + `"}`,
			OutputJSON:   `{"sku":"` + uid + `"}`,
			StartedAt:    base.Add(time.Duration(i) * time.Minute),
			FinishedAt:   base.Add(time.Duration(3-i) * time.Minute), // rep-b oldest, rep-a middle, rep-c newest
		})
	}
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: store})
	ctx := context.Background()
	pager := p.Approval.(approvalPager)

	p1, err := pager.ListApprovalsPage(ctx, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	items1 := p1["items"].([]map[string]any)
	if p1["total"] != 3 || p1["page"] != 1 || p1["size"] != 2 || p1["hasMore"] != true {
		t.Fatalf("page 1 meta = %v", p1)
	}
	if len(items1) != 2 || items1[0]["reportId"] != "rep-b" || items1[1]["reportId"] != "rep-a" {
		t.Fatalf("page 1 order = %v, want oldest-first [rep-b, rep-a]", items1)
	}
	p2, err := pager.ListApprovalsPage(ctx, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	items2 := p2["items"].([]map[string]any)
	if p2["total"] != 3 || p2["hasMore"] != false || len(items2) != 1 || items2[0]["reportId"] != "rep-c" {
		t.Fatalf("page 2 = %v", p2)
	}

	// Non-Officer GET /runs/{id} must not carry raw report content.
	runView, err := p.Execution.GetRun(ctx, "rep-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, hasSummary := runView["summary"]; hasSummary {
		t.Fatalf("GetRun leaked raw summary: %v", runView)
	}
	if _, hasOutput := runView["outputJson"]; hasOutput {
		t.Fatalf("GetRun leaked raw outputJson: %v", runView)
	}
	if runView["format"] != "json" || runView["templateHash"] != "0xtpl" {
		t.Fatalf("GetRun metadata = %v", runView)
	}

	// Officer-only GET /approvals/{id} carries raw report content + format/templateHash.
	appView, err := p.Approval.GetApproval(ctx, "rep-a")
	if err != nil {
		t.Fatal(err)
	}
	if appView["summary"] != `{"sku":"rep-a"}` || appView["outputJson"] != `{"sku":"rep-a"}` || appView["format"] != "json" {
		t.Fatalf("GetApproval detail = %v", appView)
	}
}
