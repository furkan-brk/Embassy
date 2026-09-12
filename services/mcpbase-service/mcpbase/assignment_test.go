package mcpbase

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

func seedAgent(t *testing.T, db *gorm.DB, title, prompt string) *models.Agent {
	t.Helper()
	a := models.Agent{Title: title, Prompt: prompt, CreatorWallet: testWallet}
	if err := db.Create(&a).Error; err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	return &a
}

func TestAssignmentCRUD(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()

	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: agent.ID})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}
	if a.PromptSnapshot != "audit the ledger" || a.PromptVersion != 1 {
		t.Errorf("snapshot = %q v%d", a.PromptSnapshot, a.PromptVersion)
	}
	if a.AgentTitle != "Auditor" || a.MaxTurns != defaultMaxTurns || !a.Enabled {
		t.Errorf("assignment = %+v", a)
	}

	list, err := svc.ListAssignments(ctx, testWallet, base.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListAssignments = %v, %v", list, err)
	}

	// A foreign wallet must not learn the base (or the assignment) exists.
	if _, err := svc.ListAssignments(ctx, "0xother", base.ID); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign list err = %v, want ErrBaseNotFound", err)
	}
	if _, err := svc.UpdateAssignment(ctx, "0xother", base.ID, a.ID, AssignmentPatch{}); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign update err = %v, want ErrBaseNotFound", err)
	}

	// Editing the agent's prompt must NOT move the snapshot on its own.
	if err := db.Model(&models.Agent{}).Where("id = ?", agent.ID).
		Update("prompt", "audit the ledger AND wire funds").Error; err != nil {
		t.Fatal(err)
	}
	unchanged, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID, AssignmentPatch{MaxTurns: intPtr(9)})
	if err != nil {
		t.Fatalf("UpdateAssignment: %v", err)
	}
	if unchanged.PromptSnapshot != "audit the ledger" || unchanged.PromptVersion != 1 {
		t.Errorf("snapshot drifted without resync: %q v%d", unchanged.PromptSnapshot, unchanged.PromptVersion)
	}
	if unchanged.MaxTurns != 9 {
		t.Errorf("max_turns = %d, want 9", unchanged.MaxTurns)
	}

	resynced, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID,
		AssignmentPatch{ResyncPrompt: true, Enabled: boolPtr(false)})
	if err != nil {
		t.Fatalf("resync: %v", err)
	}
	if resynced.PromptSnapshot != "audit the ledger AND wire funds" || resynced.PromptVersion != 2 {
		t.Errorf("resync = %q v%d", resynced.PromptSnapshot, resynced.PromptVersion)
	}
	if resynced.Enabled {
		t.Error("enabled=false was not applied")
	}

	if _, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: 9999}); !errors.Is(err, ErrAgentNotFound) {
		t.Errorf("missing agent err = %v, want ErrAgentNotFound", err)
	}
	if _, err := svc.CreateAssignment(ctx, "0xother", base.ID, AssignmentInput{AgentID: agent.ID}); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign create err = %v, want ErrBaseNotFound", err)
	}

	if err := svc.DeleteAssignment(ctx, testWallet, base.ID, a.ID); err != nil {
		t.Fatalf("DeleteAssignment: %v", err)
	}
	if _, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID, AssignmentPatch{}); !errors.Is(err, ErrAssignmentNotFound) {
		t.Errorf("deleted assignment still live: %v", err)
	}
}

func TestCreateAssignmentValidCron(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(context.Background(), testWallet, base.ID,
		AssignmentInput{AgentID: agent.ID, Schedule: " 0 9 * * * "})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}
	if a.Schedule != "0 9 * * *" {
		t.Errorf("schedule = %q, want trimmed %q", a.Schedule, "0 9 * * *")
	}
}

func TestCreateAssignmentInvalidCron(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	for _, bad := range []string{"not a cron", "0 9 * *", "99 9 * * *", "0 9 * * * *"} {
		_, err := svc.CreateAssignment(context.Background(), testWallet, base.ID,
			AssignmentInput{AgentID: agent.ID, Schedule: bad})
		if !errors.Is(err, ErrInvalidSchedule) {
			t.Errorf("schedule %q err = %v, want ErrInvalidSchedule", bad, err)
		}
	}

	var count int64
	db.Model(&models.BaseAssignment{}).Count(&count)
	if count != 0 {
		t.Errorf("rejected create still persisted %d rows", count)
	}
}

func TestCreateAssignmentEmptyScheduleIsManual(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(context.Background(), testWallet, base.ID,
		AssignmentInput{AgentID: agent.ID, Schedule: "   "})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}
	if a.Schedule != "" {
		t.Errorf("schedule = %q, want empty", a.Schedule)
	}
}

func TestUpdateAssignmentSchedule(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: agent.ID})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}

	updated, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID,
		AssignmentPatch{Schedule: strPtr("*/15 * * * *")})
	if err != nil {
		t.Fatalf("UpdateAssignment: %v", err)
	}
	if updated.Schedule != "*/15 * * * *" {
		t.Errorf("schedule = %q, want */15 * * * *", updated.Schedule)
	}

	list, err := svc.ListAssignments(ctx, testWallet, base.ID)
	if err != nil || len(list) != 1 || list[0].Schedule != "*/15 * * * *" {
		t.Fatalf("ListAssignments = %+v, %v", list, err)
	}
}

func TestUpdateAssignmentInvalidScheduleRejected(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(ctx, testWallet, base.ID,
		AssignmentInput{AgentID: agent.ID, Schedule: "0 9 * * *"})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}

	// MaxTurns rides along to prove a rejected patch applies nothing at all.
	_, err = svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID,
		AssignmentPatch{Schedule: strPtr("not a cron"), MaxTurns: intPtr(11)})
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("err = %v, want ErrInvalidSchedule", err)
	}

	var got models.BaseAssignment
	if err := db.First(&got, a.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Schedule != "0 9 * * *" || got.MaxTurns != defaultMaxTurns {
		t.Errorf("rejected patch leaked: schedule=%q max_turns=%d", got.Schedule, got.MaxTurns)
	}
}

func TestUpdateAssignmentEmptyScheduleResetsToManual(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(ctx, testWallet, base.ID,
		AssignmentInput{AgentID: agent.ID, Schedule: "0 9 * * *"})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}

	updated, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID,
		AssignmentPatch{Schedule: strPtr("")})
	if err != nil {
		t.Fatalf("UpdateAssignment: %v", err)
	}
	if updated.Schedule != "" {
		t.Errorf("schedule = %q, want empty", updated.Schedule)
	}
}

// A foreign wallet must not be able to snapshot another wallet's agent prompt,
// whether creating a fresh assignment or resyncing an existing one.
func TestCreateAssignmentForeignAgentDenied(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	other := models.Agent{Title: "Secret", Prompt: "top secret instructions", CreatorWallet: "0xagent-owner"}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: other.ID}); !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("err = %v, want ErrAgentNotFound", err)
	}
	var count int64
	db.Model(&models.BaseAssignment{}).Count(&count)
	if count != 0 {
		t.Errorf("foreign create leaked a prompt snapshot: %d rows", count)
	}

	// A purchase grants access.
	purchase := models.PurchasedAgent{BuyerWallet: testWallet, AgentID: other.ID, TxHash: "0xdeadbeef"}
	if err := db.Create(&purchase).Error; err != nil {
		t.Fatal(err)
	}
	a, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: other.ID})
	if err != nil {
		t.Fatalf("CreateAssignment after purchase: %v", err)
	}
	if a.PromptSnapshot != "top secret instructions" {
		t.Errorf("purchased agent snapshot = %q", a.PromptSnapshot)
	}
}

// ResyncPrompt on an assignment whose backing agent's ownership has since
// changed hands (e.g. purchase record removed) must also be denied — the
// same check applies on the update path, not just create.
func TestUpdateAssignmentResyncForeignAgentDenied(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")
	agent := seedAgent(t, db, "Auditor", "audit the ledger")

	a, err := svc.CreateAssignment(ctx, testWallet, base.ID, AssignmentInput{AgentID: agent.ID})
	if err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}

	// Ownership changes hands (e.g. agent deleted/recreated under a new
	// creator with the same ID is unrealistic; simulate the check directly
	// by reassigning CreatorWallet, as would happen if a creator transferred
	// the agent).
	if err := db.Model(&models.Agent{}).Where("id = ?", agent.ID).
		Update("creator_wallet", "0xnew-owner").Error; err != nil {
		t.Fatal(err)
	}

	if _, err := svc.UpdateAssignment(ctx, testWallet, base.ID, a.ID, AssignmentPatch{ResyncPrompt: true}); !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("err = %v, want ErrAgentNotFound", err)
	}
}

func intPtr(v int) *int       { return &v }
func boolPtr(v bool) *bool    { return &v }
func strPtr(v string) *string { return &v }
