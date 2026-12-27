// Registered MCP servers, assignments, reports and case runs.

package models

import "time"

// McpBase is a registered on-prem MCP server ("elçilik") representing one
// project. The platform introspects it over plain HTTP JSON-RPC (initialize +
// tools/list); no tunnel or registration handshake exists — the /check
// endpoint is the liveness probe.
type McpBase struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerWallet string `gorm:"size:64;not null;index" json:"owner_wallet"`
	Name        string `gorm:"not null" json:"name"`
	// McpURL is the MCP JSON-RPC endpoint (e.g. http://host:8090/mcp).
	McpURL string `gorm:"type:text;not null" json:"mcp_url"`
	// AuthHeader names the header the node token travels in. The token itself
	// lives in the linked Kind=="embassy" ToolSet's CredentialEnc (E9 #13) —
	// the single source of truth. AuthTokenEnc is LEGACY: no longer written on
	// a successful sync and no longer read except as the one-time migration
	// source; the column stays for rollback.
	AuthHeader   string `gorm:"size:64" json:"auth_header"`
	AuthTokenEnc string `gorm:"type:text" json:"-"`
	// BaseURL is an optional plain-HTTP fallback: when the MCP endpoint is
	// unreachable the introspector probes BaseURL's well-known OpenAPI paths.
	BaseURL string `gorm:"type:text" json:"base_url"`

	LastStatus    string     `gorm:"size:16;default:'unknown'" json:"last_status"` // online/offline/unknown
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	// ProfileJSON caches the last introspected ProjectProfile (name, features,
	// spec URL — case-input derivation). For an MCP-sourced profile the tool
	// list is NOT cached here: the linked toolset's ToolDefs are the source and
	// the API response rebuilds profile.endpoints from them.
	ProfileJSON string `gorm:"type:text" json:"-"`

	// ToolSetSlug / ToolSetSynced are response-only (not persisted): the slug of
	// the linked Kind=="embassy" ToolSet and whether its tools are imported.
	// false means the last sync failed; the next /check or update retries.
	ToolSetSlug   string `gorm:"-" json:"toolset_slug,omitempty"`
	ToolSetSynced bool   `gorm:"-" json:"toolset_synced"`

	// LastSyncAt/RunnerVersion are reported by the on-prem runner when it polls
	// /api/v1/embassy/sync; RunnerKeyPrefix pins the base to the first API key
	// that ever used it (first-use binding) and must never leave the server.
	LastSyncAt      *time.Time `json:"last_sync_at,omitempty"`
	RunnerVersion   string     `gorm:"size:32" json:"runner_version,omitempty"`
	RunnerKeyPrefix string     `gorm:"size:16" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CaseRun is one execution of a case over N (>=2) MCP bases. Attest* fields
// are the optional on-chain attestation of the run's output hash — a badge,
// never a gate.
type CaseRun struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerWallet string `gorm:"size:64;not null;index" json:"owner_wallet"`
	// BaseIDs is a JSON array of the McpBase IDs this run spans.
	BaseIDs      string `gorm:"type:text;not null" json:"base_ids"`
	CaseNo       int    `gorm:"not null" json:"case_no"`
	Status       string `gorm:"size:32;default:'pending'" json:"status"` // pending/running/success/failed
	InputJSON    string `gorm:"type:text" json:"input_json"`
	OutputJSON   string `gorm:"type:text" json:"output_json"`
	CreditsSpent int    `gorm:"default:0" json:"credits_spent"`

	AttestHash string     `gorm:"size:64" json:"attest_hash"`
	AttestTx   string     `gorm:"size:80" json:"attest_tx"`
	AttestedAt *time.Time `json:"attested_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BaseAssignment is an agent bound to one McpBase with its prompt snapshotted at
// assignment time. The on-prem runner pulls these over /api/v1/embassy/sync.
//
// Deliberately not CaseRun: that model is N-base, CaseNo-keyed and credit-metered,
// and its Status="pending" means "not started" — here pending means "awaiting
// approval", so the two would collide on the same word.
type BaseAssignment struct {
	ID             uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerWallet    string     `gorm:"size:64;not null;index" json:"owner_wallet"`
	BaseID         uint       `gorm:"not null;index" json:"base_id"`
	AgentID        uint       `gorm:"not null;index" json:"agent_id"`
	AgentTitle     string     `gorm:"size:255" json:"agent_title"`
	PromptSnapshot string     `gorm:"type:text;not null" json:"prompt"`
	PromptVersion  int        `gorm:"default:1" json:"prompt_version"`
	MaxTurns       int        `gorm:"default:5" json:"max_turns"`
	Schedule       string     `gorm:"size:64" json:"schedule"` // "" = manual trigger; otherwise a 5-field cron expression. Validated in mcpbase-service, not here.
	Enabled        bool       `gorm:"default:true" json:"enabled"`
	LastSyncedAt   *time.Time `json:"last_synced_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// BaseReport is a run produced on the embassy, approved on-prem, and delivered
// back to the platform. (BaseID, ReportUID) is UNIQUE so redelivering the same
// report_uid dedupes instead of erroring — the runner may retry a delivery.
type BaseReport struct {
	ID            uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerWallet   string     `gorm:"size:64;not null;index" json:"owner_wallet"`
	BaseID        uint       `gorm:"not null;index:idx_base_report_uid,unique" json:"base_id"`
	ReportUID     string     `gorm:"size:64;not null;index:idx_base_report_uid,unique" json:"report_id"`
	AssignmentID  uint       `gorm:"index" json:"assignment_id"`
	AgentID       uint       `json:"agent_id"`
	PromptVersion int        `json:"prompt_version"`
	Status        string     `gorm:"size:16" json:"status"` // success|failed
	Summary       string     `gorm:"type:text" json:"summary"`
	OutputJSON    string     `gorm:"type:text" json:"output_json"`
	ToolCallsJSON string     `gorm:"type:text" json:"tool_calls"`
	Provider      string     `gorm:"size:32" json:"provider"`
	Model         string     `gorm:"size:64" json:"model"`
	ApprovedBy    string     `gorm:"size:128" json:"approved_by"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
	// ReceivedAt is stamped by the server; a client-supplied value is not trusted.
	ReceivedAt time.Time `json:"received_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
