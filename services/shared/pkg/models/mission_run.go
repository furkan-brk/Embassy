// Mission runs.

package models

import "time"

// MissionRun records one cron-driven mission firing — capturing the
// expanded prompt so the user can audit what the schedule produced.
//
// v3.11.5 elevation of v3.11.4's UserActivity-marker approach: the activity
// row is still written for funnel counting, but a MissionRun row carries
// the full expanded prompt (after #slug resolution) and any error from
// ExpandMissionTags. FE surfaces these as a per-schedule history list.
// Since C1 (2026-12-07) a run also executes: the expanded prompt goes to the
// mission's agent and the reply lands in Output.
type MissionRun struct {
	InstanceWorkspaceID string `gorm:"not null;default:''" json:"-"`
	InstanceID          uint   `gorm:"not null;default:0" json:"instance_id,omitempty"`
	InstanceRevision    uint64 `gorm:"not null;default:0" json:"instance_revision,omitempty"`
	RunID               string `gorm:"-" json:"run_id,omitempty"`
	ID                  uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	MissionID           uint   `gorm:"column:mission_id;not null;index:idx_mission_run_mission_time,priority:1" json:"mission_id"`
	Wallet              string `gorm:"column:wallet;not null;size:64;index" json:"wallet"`
	Source              string `gorm:"column:source;not null;size:32" json:"source"` // "schedule" | "manual"
	ExpandedPrompt      string `gorm:"column:expanded_prompt;type:text" json:"expanded_prompt"`
	Error               string `gorm:"column:error;size:500" json:"error,omitempty"`
	// Execution (C1): the expanded prompt is sent to the mission's agent.
	// Status: running | succeeded | failed | recorded ("recorded" = prompt
	// stored, no agent runner wired in this process).
	Status     string     `gorm:"column:status;size:16;index" json:"status"`
	AgentID    *uint      `gorm:"column:agent_id" json:"agent_id,omitempty"`
	Output     string     `gorm:"column:output;type:text" json:"output,omitempty"`
	Model      string     `gorm:"column:model;size:128" json:"model,omitempty"`
	DurationMs int64      `gorm:"column:duration_ms" json:"duration_ms,omitempty"`
	FinishedAt *time.Time `gorm:"column:finished_at" json:"finished_at,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime;index:idx_mission_run_mission_time,priority:2" json:"created_at"`
}
