// Origin and versions of Lore records, and branch reports.

package models

import "time"

// LoreProvenance records where one Lore record came from (06-lore §6.4):
// which project, plan version, run tree, Party branch, agent revision and
// Instance produced it, in which environment and with which outcome. One row
// per (lore, channel, record). Records without a row have no known origin.
type LoreProvenance struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID        uint      `gorm:"column:lore_id;not null;uniqueIndex:idx_lore_prov_record" json:"lore_id"`
	Channel       string    `gorm:"column:channel;size:16;not null;uniqueIndex:idx_lore_prov_record" json:"channel"`
	RecordID      uint64    `gorm:"column:record_id;not null;uniqueIndex:idx_lore_prov_record" json:"record_id"`
	ProjectID     *uint     `gorm:"column:project_id;index" json:"project_id,omitempty"`
	PlanVersion   string    `gorm:"column:plan_version;size:32" json:"plan_version,omitempty"`
	RootRunID     string    `gorm:"column:root_run_id;size:80;index" json:"root_run_id,omitempty"`
	ParentRunID   string    `gorm:"column:parent_run_id;size:80" json:"parent_run_id,omitempty"`
	BranchID      string    `gorm:"column:branch_id;size:80;index" json:"branch_id,omitempty"`
	Task          string    `gorm:"column:task;size:200" json:"task,omitempty"`
	AgentID       *uint     `gorm:"column:agent_id" json:"agent_id,omitempty"`
	AgentRevision uint64    `gorm:"column:agent_revision" json:"agent_revision,omitempty"`
	InstanceID    *uint     `gorm:"column:instance_id;index" json:"instance_id,omitempty"`
	Environment   string    `gorm:"column:environment;size:16;index" json:"environment,omitempty"` // test | staging | production
	Outcome       string    `gorm:"column:outcome;size:16" json:"outcome,omitempty"`               // succeeded | failed | partial
	Source        string    `gorm:"column:source;size:16" json:"source,omitempty"`                 // conversation | run | embassy | document | finter
	ObservedAt    time.Time `gorm:"column:observed_at" json:"observed_at"`
	CreatedBy     string    `gorm:"column:created_by;size:64" json:"-"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (LoreProvenance) TableName() string { return "lore_provenance" }

// LoreRecordVersion keeps every saved state of a Wiki page or Skill, so an
// edit, an automated rewrite or a review decision never loses the previous
// text. Kind: wiki | skill.
type LoreRecordVersion struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID         uint      `gorm:"column:lore_id;not null;index:idx_lore_version_record,priority:1" json:"lore_id"`
	Kind           string    `gorm:"column:kind;size:8;not null;index:idx_lore_version_record,priority:2" json:"kind"`
	RecordID       uint      `gorm:"column:record_id;not null;index:idx_lore_version_record,priority:3" json:"record_id"`
	Version        int       `gorm:"column:version;not null" json:"version"`
	Title          string    `gorm:"column:title;size:200" json:"title"`
	Body           string    `gorm:"column:body;type:text" json:"body"`
	ApprovalStatus string    `gorm:"column:approval_status;size:16" json:"approval_status"`
	SourceRefs     string    `gorm:"column:source_refs;type:text;default:'[]'" json:"source_refs"`
	Change         string    `gorm:"column:change;size:32" json:"change"` // created | edited | synthesized | approved | rejected | drafted
	AuthorWallet   string    `gorm:"column:author_wallet;size:64" json:"-"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (LoreRecordVersion) TableName() string { return "lore_record_versions" }

// LoreBranchReport is what one Party branch hands up to its parent run:
// a summary, the evidence it relied on and what is still missing. Raw branch
// conversations stay in the branch; siblings see only these reports.
type LoreBranchReport struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID       uint      `gorm:"column:lore_id;not null;index:idx_lore_branch_report,priority:1" json:"lore_id"`
	RootRunID    string    `gorm:"column:root_run_id;size:80;not null;index:idx_lore_branch_report,priority:2" json:"root_run_id"`
	ParentRunID  string    `gorm:"column:parent_run_id;size:80" json:"parent_run_id,omitempty"`
	BranchID     string    `gorm:"column:branch_id;size:80;not null" json:"branch_id"`
	Task         string    `gorm:"column:task;size:200" json:"task,omitempty"`
	Summary      string    `gorm:"column:summary;type:text;not null" json:"summary"`
	Evidence     string    `gorm:"column:evidence;type:text;default:'[]'" json:"evidence"` // JSON []{base, channel, id}
	Gaps         string    `gorm:"column:gaps;type:text;default:'[]'" json:"gaps"`         // JSON []string
	Conflicts    string    `gorm:"column:conflicts;type:text;default:'[]'" json:"conflicts"`
	AuthorWallet string    `gorm:"column:author_wallet;size:64;not null" json:"-"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (LoreBranchReport) TableName() string { return "lore_branch_reports" }
