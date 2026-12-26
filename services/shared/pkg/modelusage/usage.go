// Package modelusage records model work independently of credit consumption.
package modelusage

import (
	"context"
	"log"
	"time"

	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

func Record(ctx context.Context, db *gorm.DB, scope aiconfig.ModelRequest, businessID uint, model aiconfig.ModelRegistration, started time.Time, callErr error) {
	if db == nil {
		return
	}
	finished := time.Now()
	row := models.ModelUsage{
		WorkspaceID: scope.Workspace, Product: scope.Product, BusinessID: businessID,
		Purpose: scope.Purpose, Capability: scope.Capability, Provider: model.Provider, Model: model.Model,
		ModelCatalogID: model.ID, ModelVersion: model.Version, Outcome: "succeeded",
		DurationMillis: finished.Sub(started).Milliseconds(), RecordedAt: finished.UTC(),
	}
	if callErr != nil {
		row.Outcome = "failed"
	}
	if model.Location == aiconfig.ModelLocal {
		row.SelectionReason = "local"
		row.LocalResourceMillis = &row.DurationMillis
	} else {
		row.SelectionReason = "provider"
		if callErr == nil && model.ProviderMicrosPerRequest != nil {
			row.ProviderCostMicros = model.ProviderMicrosPerRequest
			row.Currency, row.CostEstimated = model.ProviderCurrency, true
		}
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := db.WithContext(writeCtx).Create(&row).Error; err != nil {
		log.Printf("model usage recording failed for %s/%s: %v", scope.Product, scope.Purpose, err)
	}
}

// CompleteLocal records the elapsed time of a guarded local text completion.
func CompleteLocal(ctx context.Context, db *gorm.DB, scope aiconfig.ModelRequest, model aiconfig.ModelRegistration, client *llm.LocalText, system, prompt string) (string, error) {
	started := time.Now()
	result, err := client.Complete(ctx, system, prompt)
	Record(ctx, db, scope, 0, model, started, err)
	return result, err
}
