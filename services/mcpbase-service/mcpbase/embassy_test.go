package mcpbase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
)

func TestEmbassySync(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()

	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	on, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: agent.ID, MaxTurns: 3})
	if err != nil {
		t.Fatal(err)
	}
	off, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: agent.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateAssignment(ctx, testWallet, base.ID, off.ID, AssignmentPatch{Enabled: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.EmbassySync(ctx, "0xother", base.ID, "v1"); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign sync err = %v, want ErrBaseNotFound", err)
	}

	resp, err := svc.EmbassySync(ctx, testWallet, base.ID, "runner/1.2.3")
	if err != nil {
		t.Fatalf("EmbassySync: %v", err)
	}
	if resp.Base.ID != base.ID || resp.SyncIntervalSec != embassySyncIntervalSec {
		t.Errorf("resp = %+v", resp)
	}
	if len(resp.Assignments) != 1 || resp.Assignments[0].ID != on.ID {
		t.Fatalf("assignments = %+v, want only the enabled one", resp.Assignments)
	}
	if resp.Assignments[0].Prompt != "audit the ledger" || resp.Assignments[0].MaxTurns != 3 {
		t.Errorf("assignment dto = %+v", resp.Assignments[0])
	}

	var stored models.McpBase
	if err := db.First(&stored, base.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.LastSyncAt == nil {
		t.Error("LastSyncAt not stamped by sync")
	}
	if stored.RunnerVersion != "runner/1.2.3" {
		t.Errorf("RunnerVersion = %q", stored.RunnerVersion)
	}
}

func newReport(baseID uint, uid string) EmbassyReportRequest {
	finished := time.Now().Add(-time.Minute)
	return EmbassyReportRequest{
		BaseID:     baseID,
		ReportUID:  uid,
		Status:     "success",
		Summary:    "checked 12 invoices",
		OutputJSON: `{"ok":true}`,
		ToolCalls:  []EmbassyToolCall{{Name: "list_invoices", Args: []byte(`{"limit":10}`), Result: "12 rows"}},
		FinishedAt: &finished,
		Provider:   "openai-compat",
		Model:      "qwen2.5:14b",
		ApprovedBy: "officer@example.test",
		ApprovedAt: &finished,
	}
}

func TestEmbassySubmitReportIdempotent(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	id, deduped, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", newReport(base.ID, "uid-1"))
	if err != nil || deduped || id == 0 {
		t.Fatalf("first submit = %d, %v, %v", id, deduped, err)
	}

	// A retried delivery must resolve to the same row, not a duplicate or error.
	again, deduped, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", newReport(base.ID, "uid-1"))
	if err != nil || !deduped || again != id {
		t.Fatalf("replay = %d, %v, %v (want %d, true, nil)", again, deduped, err, id)
	}

	var count int64
	db.Model(&models.BaseReport{}).Where("base_id = ?", base.ID).Count(&count)
	if count != 1 {
		t.Errorf("rows = %d, want 1", count)
	}

	var stored models.BaseReport
	if err := db.First(&stored, id).Error; err != nil {
		t.Fatal(err)
	}
	if stored.ReceivedAt.IsZero() {
		t.Error("ReceivedAt not stamped by the server")
	}
	if !strings.Contains(stored.ToolCallsJSON, "list_invoices") {
		t.Errorf("tool calls = %s", stored.ToolCallsJSON)
	}
}

func TestEmbassySubmitReportRejections(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	if _, _, err := svc.EmbassySubmitReport(ctx, "0xother", "agst_aaaaaaaa", newReport(base.ID, "x")); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign submit err = %v, want ErrBaseNotFound", err)
	}

	future := newReport(base.ID, "future")
	ahead := time.Now().Add(time.Hour)
	future.FinishedAt = &ahead
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", future); !errors.Is(err, ErrReportTimestamp) {
		t.Errorf("future finished_at err = %v, want ErrReportTimestamp", err)
	}

	bad := newReport(base.ID, "bad-status")
	bad.Status = "pending"
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", bad); !errors.Is(err, ErrReportInvalid) {
		t.Errorf("bad status err = %v, want ErrReportInvalid", err)
	}

	big := newReport(base.ID, "big-summary")
	big.Summary = strings.Repeat("x", maxReportSummaryBytes+1)
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", big); !errors.Is(err, ErrReportTooLarge) {
		t.Errorf("oversize summary err = %v, want ErrReportTooLarge", err)
	}

	bigOut := newReport(base.ID, "big-output")
	bigOut.OutputJSON = strings.Repeat("x", maxReportOutputBytes+1)
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", bigOut); !errors.Is(err, ErrReportTooLarge) {
		t.Errorf("oversize output err = %v, want ErrReportTooLarge", err)
	}

	manyCalls := newReport(base.ID, "many-calls")
	manyCalls.ToolCalls = make([]EmbassyToolCall, maxReportToolCalls+1)
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", manyCalls); !errors.Is(err, ErrReportTooLarge) {
		t.Errorf("too many tool calls err = %v, want ErrReportTooLarge", err)
	}

	fatCall := newReport(base.ID, "fat-call")
	fatCall.ToolCalls = []EmbassyToolCall{{Name: "dump", Result: strings.Repeat("y", maxReportToolCallsBytes+1)}}
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", fatCall); !errors.Is(err, ErrReportTooLarge) {
		t.Errorf("oversize tool calls err = %v, want ErrReportTooLarge", err)
	}

	var count int64
	db.Model(&models.BaseReport{}).Count(&count)
	if count != 0 {
		t.Errorf("rejected reports were persisted: %d rows", count)
	}
}

func TestEmbassyRunnerKeyBinding(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_11111111", newReport(base.ID, "uid-1")); err != nil {
		t.Fatalf("first submit: %v", err)
	}

	var stored models.McpBase
	if err := db.First(&stored, base.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.RunnerKeyPrefix != "agst_11111111" {
		t.Fatalf("RunnerKeyPrefix = %q, want first-use binding", stored.RunnerKeyPrefix)
	}

	// A different key on the same wallet must not be able to speak for this base.
	_, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_22222222", newReport(base.ID, "uid-2"))
	if !errors.Is(err, ErrRunnerKeyMismatch) {
		t.Errorf("second key err = %v, want ErrRunnerKeyMismatch", err)
	}

	// The bound key still works.
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_11111111", newReport(base.ID, "uid-3")); err != nil {
		t.Errorf("bound key rejected: %v", err)
	}
}

func TestListAndGetReports(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	ok := newReport(base.ID, "ok-1")
	okID, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_11111111", ok)
	if err != nil {
		t.Fatal(err)
	}
	bad := newReport(base.ID, "fail-1")
	bad.Status = "failed"
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_11111111", bad); err != nil {
		t.Fatal(err)
	}

	all, total, err := svc.ListReports(ctx, testWallet, base.ID, "", 0, 0)
	if err != nil || total != 2 || len(all) != 2 {
		t.Fatalf("list all = %d rows / total %d, err %v", len(all), total, err)
	}
	if all[0].OutputJSON != "" {
		t.Error("list rows must not carry output_json")
	}

	failed, total, err := svc.ListReports(ctx, testWallet, base.ID, "failed", 0, 0)
	if err != nil || total != 1 || len(failed) != 1 || failed[0].Status != "failed" {
		t.Fatalf("failed filter = %+v / total %d, err %v", failed, total, err)
	}

	if _, _, err := svc.ListReports(ctx, "0xother", base.ID, "", 0, 0); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign list err = %v, want ErrBaseNotFound", err)
	}

	detail, err := svc.GetReport(ctx, testWallet, base.ID, okID)
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}
	if detail.OutputJSON != `{"ok":true}` || !strings.Contains(string(detail.ToolCalls), "list_invoices") {
		t.Errorf("detail = %+v", detail)
	}

	if _, err := svc.GetReport(ctx, "0xother", base.ID, okID); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign get err = %v, want ErrBaseNotFound", err)
	}
	if _, err := svc.GetReport(ctx, testWallet, base.ID, 9999); !errors.Is(err, ErrReportNotFound) {
		t.Errorf("missing report err = %v, want ErrReportNotFound", err)
	}
}
