// Tool links between nodes, with policies, audit and rate buckets.

package models

import "time"

// Embassy link management, inbound policy, audit and abuse limits
// (E9 #18/#19, docs/mimari/rfc/zincir-federasyonu.md §3.2/§4/§8). None of these
// tables ever holds tool arguments or results.

// EmbassyLink mirrors EmbassyJobs.links(from, to) for a link that involves
// this node, rebuilt from FINALIZED link events by the chain listener
// (chaintq.RecordLinkEvents). Hashes are 32-byte hex without 0x; "" = zero.
type EmbassyLink struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	FromNode string `gorm:"size:42;not null;uniqueIndex:uq_embassy_link,priority:1" json:"from"`
	ToNode   string `gorm:"size:42;not null;uniqueIndex:uq_embassy_link,priority:2" json:"to"`
	// State is chain.LinkState.String(): none | active | revoked.
	State string `gorm:"size:16;not null" json:"state"`
	// Pending is chain.Pending.String(): none | proposed | countered.
	Pending          string `gorm:"size:16;not null" json:"pending"`
	Version          uint32 `json:"version"`
	PendingScopeHash string `gorm:"size:64" json:"pending_scope_hash,omitempty"`
	AgreedScopeHash  string `gorm:"size:64" json:"agreed_scope_hash,omitempty"`
	GrantScopeHash   string `gorm:"size:64" json:"grant_scope_hash,omitempty"`
	// RevokedAtVersion mirrors EmbassyJobs.revokedAtVersion: jobs created
	// under an older version can no longer be accepted.
	RevokedAtVersion uint32 `json:"revoked_at_version"`
	// LastBlock / LastTx: the newest finalized event applied (idempotency).
	LastBlock uint64 `json:"last_block"`
	LastTx    string `gorm:"size:66" json:"last_tx,omitempty"`
	LastLog   uint   `json:"-"`
	// RowVersion is the optimistic-concurrency counter (F-STO-03, embassydb
	// migration 0004); Version above is the on-chain link version.
	RowVersion int64     `gorm:"column:row_version;not null;default:1" json:"-"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// EmbassyScopeList is this node's dictionary of plain scope lists by hash for
// one link direction (ADR §4: the chain only holds the hash). A row is
// written BEFORE this node sends a link write carrying that hash (its own
// proposal / counter / grant) or after the operator entered a counterparty's
// list whose hash matched the on-chain one. The listener copies the matching
// list into EmbassyLinkScope when a version activates.
type EmbassyScopeList struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	FromNode  string    `gorm:"size:42;not null;uniqueIndex:uq_embassy_scope_list,priority:1" json:"from"`
	ToNode    string    `gorm:"size:42;not null;uniqueIndex:uq_embassy_scope_list,priority:2" json:"to"`
	ScopeHash string    `gorm:"size:64;not null;uniqueIndex:uq_embassy_scope_list,priority:3" json:"scope_hash"`
	ToolsJSON string    `gorm:"type:text;not null" json:"tools_json"`
	CreatedAt time.Time `json:"created_at"`
}

// Inbound tool policy modes (ADR §8 local layer).
const (
	EmbassyPolicyAuto    = "auto"    // run without an operator
	EmbassyPolicyApprove = "approve" // park for an operator (the default)
	EmbassyPolicyDeny    = "deny"    // reject(1) without an operator
)

// EmbassyPolicyWildcard matches every peer / every tool.
const EmbassyPolicyWildcard = "*"

// EmbassyToolPolicy is one local rule for inbound jobs. The link's effective
// scope is checked first; a rule can only narrow it (deny / ask), never widen.
type EmbassyToolPolicy struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`
	// Peer is a checksummed node address or "*".
	Peer string `gorm:"size:42;not null;uniqueIndex:uq_embassy_tool_policy,priority:1" json:"peer"`
	// Tool is "<toolsetSlug>/<toolName>" or "*".
	Tool      string    `gorm:"size:255;not null;uniqueIndex:uq_embassy_tool_policy,priority:2" json:"tool"`
	Mode      string    `gorm:"size:8;not null" json:"mode"`
	UpdatedBy string    `gorm:"size:42" json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EmbassyAudit is the append-only local audit trail (ADR §8): who did what to
// which job/link and with what outcome. Never payload content — Detail holds
// reason codes, scope hashes, tool names and the operator's own note.
type EmbassyAudit struct {
	ID     uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	At     time.Time `gorm:"not null;index" json:"at"`
	Actor  string    `gorm:"size:42;not null" json:"actor"` // operator wallet, "policy" or "system"
	Action string    `gorm:"size:32;not null;index" json:"action"`
	JobRow uint      `json:"job_row,omitempty"`
	JobID  string    `gorm:"size:80;index" json:"job_id,omitempty"`
	Peer   string    `gorm:"size:42;index" json:"peer,omitempty"`
	Result string    `gorm:"size:64;not null" json:"result"`
	Detail string    `gorm:"size:600" json:"detail,omitempty"`
}

// EmbassyBlobSigUsed is the shared (multi-replica) replay guard of the blob
// endpoint: one row per consumed BlobFetch signature hash until it expires.
type EmbassyBlobSigUsed struct {
	SigHash   string    `gorm:"primaryKey;size:64" json:"sig_hash"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
}

// EmbassyRateBucket is a shared fixed-window counter (blob endpoint per-wallet
// limit when EMBASSY_BLOB_GUARD=db).
type EmbassyRateBucket struct {
	Key       string    `gorm:"primaryKey;size:120" json:"key"`
	Count     int       `gorm:"not null" json:"count"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
}
