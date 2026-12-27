// Model budget and calls of an agent instance.

package models

import "time"

// InstanceModelBudget is the tokens a workspace reserved for a product in
// one period.
type InstanceModelBudget struct {
	WorkspaceID    string `gorm:"primaryKey"`
	Product        string `gorm:"primaryKey"`
	BusinessID     uint   `gorm:"primaryKey;autoIncrement:false"`
	Period         string `gorm:"primaryKey"`
	ReservedTokens int64
}

// InstanceModelCall is one model call booked against that budget.
type InstanceModelCall struct {
	ID             uint `gorm:"primaryKey"`
	WorkspaceID    string
	Product        string
	BusinessID     uint
	InstanceID     uint
	Purpose        string
	Provider       string
	Model          string
	ModelCatalogID string
	ModelVersion   string
	ReservedTokens int64
	Status         string
	StartedAt      time.Time
	FinishedAt     *time.Time
}
