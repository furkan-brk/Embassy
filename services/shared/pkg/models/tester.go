// Tester Squad runs and bug reports.

package models

import "time"

// TesterBugReport is a wallet-scoped record captured from the Tester Squad
// surface: a persona-driven test run that surfaced an issue against an agent.
// The row is a lightweight audit note ("Save as bug report") — it does not
// drive any execution engine.
type TesterBugReport struct {
	ID      uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet  string `gorm:"column:wallet;not null;index;size:64" json:"wallet"`
	AgentID uint   `gorm:"column:agent_id;not null;index:idx_bug_report_agent" json:"agent_id"`
	Persona string `gorm:"column:persona;size:100" json:"persona"`
	Input   string `gorm:"column:input;type:text" json:"input"`
	Issue   string `gorm:"column:issue;type:text" json:"issue"`
	// Severity is a free-form label (low/medium/high/critical); empty defaults
	// to "medium" at create time.
	Severity  string    `gorm:"column:severity;size:20" json:"severity"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TesterRun records a persona-based test run request against an agent. The
// v3.31 scope is registration only: a row is persisted with Status "queued"
// and no execution engine runs yet (deferred to a later sprint). PersonasCSV
// is a comma-separated list stored internally; the HTTP layer splits it into
// a JSON array via toTesterRunResponse.
type TesterRun struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet      string    `gorm:"column:wallet;not null;index;size:64" json:"wallet"`
	AgentID     uint      `gorm:"column:agent_id;not null;index:idx_tester_run_agent" json:"agent_id"`
	PersonasCSV string    `gorm:"column:personas;type:text" json:"-"`
	Target      string    `gorm:"column:target;size:200" json:"target"`
	Status      string    `gorm:"column:status;size:20" json:"status"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
