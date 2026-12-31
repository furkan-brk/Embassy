// Package testutil provides shared fixtures for backend service tests.
//
// The DB helper opens an in-memory sqlite connection, runs the same
// AutoMigrate that production uses, and installs it on the global
// database.DB so existing service code (which reads database.DB
// directly) works unchanged.
package testutil

import (
	"testing"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewTestDB returns a fresh in-memory sqlite *gorm.DB with all production
// tables migrated. Each call gets an isolated database — perfect for
// parallel tests via t.Parallel().
//
// The returned DB is also installed on database.DB so any code reading the
// global works against the test instance. Tests should call t.Cleanup to
// reset database.DB back to nil.
func NewTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("testutil: open sqlite: %v", err)
	}

	// glebarez sqlite gives every pool connection its OWN ":memory:" database.
	// Cap the pool at one connection so concurrent access (e.g. an async case
	// executor goroutine racing a poll) can't land on a second, empty DB.
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.EmbassySignature{},
		&models.UserRole{},
		&models.UserRoleEvent{},
		&models.Agent{},
		&models.AgentVersion{},
		&models.AgentPublishedRevision{},
		&models.AgentInstance{},
		&models.InstanceModelBudget{},
		&models.InstanceModelCall{},
		&models.ModelUsage{},
		&models.ModelProviderBudget{},
		&models.LibraryEntry{},
		&models.PurchasedAgent{},
		&models.AgentRating{},
		&models.RatingHelpfulVote{},
		&models.AgentUseLog{},
		&models.TrialUse{},
		&models.TrialToken{},
		&models.CreditTransaction{},
		&models.CreditLedgerEntry{},
		&models.UserMission{},
		&models.UserLegendWorkflow{},
		&models.LegendWorkflowVersion{},
		&models.WorkflowExecution{},
		&models.RunEvent{},
		&models.PartyRun{},
		&models.OperationReceipt{},
		&models.LegendCheckpoint{},
		&models.Guild{},
		&models.GuildMember{},
		&models.GuildUserMembership{},
		&models.DungeonMasterProject{},
		&models.DungeonMasterSession{},
		&models.GuildInvite{},
		&models.UserFollow{},
		&models.UserActivity{},
		&models.NotificationPref{},
		&models.NotificationEvent{},
		&models.WebPushSubscription{},
		&models.APIKey{},
		// MCP OAuth authorization server (auth-service, docs/mimari/rfc/claude-mcp-oauth.md).
		&models.OAuthClient{},
		&models.OAuthAuthRequest{},
		&models.OAuthRefreshToken{},
		&models.RatingFlag{},
		&models.Achievement{},
		&models.GuildMemberEvent{},
		&models.LegendTemplateUsage{},
		&models.WeeklyLeaderReward{},
		&models.DungeonMasterReflection{},
		&models.MissionSchedule{},
		// MissionRun is used by services/workspace/scheduler.go (cron-driven
		// mission re-runs introduced in v3.11.4 T7) and ListMissionRuns in
		// services/workspace/legend_service.go — keep migrated for tests.
		&models.MissionRun{},
		// MCP bridge (v3.16): learned HTTP APIs surfaced as MCP toolsets.
		&models.ToolSet{},
		&models.ToolDef{},
		&models.ToolCallLog{},
		// Per-agent narrowing of a toolset's tool allow-list.
		&models.AgentToolSetGrant{},
		&models.StdioPackage{},
		// MCP base "elçilik" (v3.29): registered on-prem MCP servers + N-way
		// case runs (replaces the retired connector/bridge stack).
		&models.McpBase{},
		&models.CaseRun{},
		// v3.64: embassy-side local agent runs + approved report delivery.
		&models.BaseAssignment{},
		&models.BaseReport{},
		// v3.31: Tester Squad bug reports + runs, and the lightweight
		// connector registry.
		&models.TesterBugReport{},
		&models.TesterRun{},
		&models.Connector{},
		// E8 — Lore (agent memory): corpus/memory Lores + docs + chunks +
		// per-agent bindings, plus Track B (ChatSession, MemoryGenLog) and
		// Track C (LoreEntity, LoreRelation) below.
		&models.Lore{},
		&models.LoreDoc{},
		&models.LoreChunk{},
		&models.AgentLore{},
		&models.LoreACL{},
		&models.LoreSkill{},
		&models.LoreMemoryPrompt{},
		&models.LoreWikiPage{},
		&models.LoreEvidence{},
		&models.LoreProvenance{},
		&models.LoreRecordVersion{},
		&models.LoreBranchReport{},
		&models.ChatSession{},
		&models.MemoryGenLog{},
		&models.LoreEntity{},
		&models.LoreRelation{},
		&models.AIConfig{},
		&models.UserAIProvider{},
		&models.ForeignCredential{},
		// E9 #5: transactional outbox (shared/pkg/outbox).
		&models.OutboxEvent{},
		// E9 #9: chain log listener cursor + idempotency (shared/pkg/chaintq).
		&models.ChainCheckpoint{},
		&models.ChainEventSeen{},
		// E9 #17: embassy cross-node jobs (embassy-service/embassyjobs).
		&models.EmbassyJob{},
		&models.EmbassyJobEvent{},
		&models.EmbassyNodeKey{},
		&models.EmbassyNodeOp{}, // E9 #20 node registry op log
		&models.EmbassyLinkScope{},
		&models.EmbassyBlob{},
		// E9 #18/#19: link mirror, scope dictionary, policy, audit, shared guards.
		&models.EmbassyLink{},
		&models.EmbassyScopeList{},
		&models.EmbassyToolPolicy{},
		&models.EmbassyAudit{},
		&models.EmbassyBlobSigUsed{},
		&models.EmbassyRateBucket{},
	); err != nil {
		t.Fatalf("testutil: migrate: %v", err)
	}
	if err := db.AutoMigrate(models.FinterModels()...); err != nil {
		t.Fatalf("testutil: migrate finter: %v", err)
	}

	prev := database.DB
	database.SetForTest(db)
	t.Cleanup(func() { database.SetForTest(prev) })

	return db
}
