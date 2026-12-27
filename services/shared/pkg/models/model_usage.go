// Model usage and provider budgets.

package models

import "time"

// ModelUsage is technical usage, independent of the platform credit ledger.
// A nil expense means that a provider invoice or tariff is unavailable.
type ModelUsage struct {
	ID                  uint `gorm:"primaryKey"`
	WorkspaceID         string
	Product             string
	BusinessID          uint
	Purpose             string
	Capability          string
	ModelCatalogID      string
	ModelVersion        string
	Provider            string
	Model               string
	SelectionReason     string
	Outcome             string
	DurationMillis      int64
	LocalResourceMillis *int64
	ProviderCostMicros  *int64
	Currency            string
	CostEstimated       bool
	RecordedAt          time.Time
}

// ModelProviderBudget is an admission counter for hosted model requests.
type ModelProviderBudget struct {
	WorkspaceID      string `gorm:"primaryKey"`
	Product          string `gorm:"primaryKey"`
	ModelCatalogID   string `gorm:"primaryKey"`
	Period           string `gorm:"primaryKey"`
	ReservedRequests int64
}
