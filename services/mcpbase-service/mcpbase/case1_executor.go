// Compares the APIs of several projects and groups what they share.

package mcpbase

import (
	"context"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Case 1 contract: compare the feature sets of N projects and classify each
// feature as common / compatible / incompatible / different. Per-project
// values are keyed by project name (no fixed A/B slots).
const (
	Case1InputFormat = `{"projects":[{"name":"string","features":["string"]}]}`

	Case1OutputFormat = `{"Case":1,"result":{` +
		`"common":[{"feature":"string","values":{"<project>":"string"}}],` +
		`"compatible":[{"feature":"string","values":{"<project>":"string"},"bridge":"string"}],` +
		`"incompatible":[{"feature":"string","values":{"<project>":"string"},"reason":"string"}],` +
		`"different":[{"feature":"string","owner":"<project>","value":"string"}]}}`
)

// Case1Executor runs the Case 1 feature-comparison analysis via the LLM and
// records the result on the CaseRun. It owns no DB handle — the caller passes
// the *gorm.DB so the executor stays trivially testable.
type Case1Executor struct {
	ai ClaudeClient
}

// Run drives one CaseRun to completion (success/failed). Intended to run in a
// goroutine; all state is persisted on the run row.
func (e *Case1Executor) Run(ctx context.Context, db *gorm.DB, run *models.CaseRun, inputJSON string) {
	db.Model(run).Update("status", "running")

	result, err := e.ai.Complete(ctx, buildCase1Prompt(inputJSON))
	if err != nil {
		db.Model(run).Updates(map[string]any{
			"status":      "failed",
			"output_json": err.Error(),
		})
		return
	}
	db.Model(run).Updates(map[string]any{
		"status":      "success",
		"output_json": result,
	})
}

func buildCase1Prompt(inputJSON string) string {
	return `Sen birden fazla projenin özelliklerini karşılaştıran bir analist asistanısın.
Verilen projelerin (2 veya daha fazla) feature listelerini analiz et ve şu JSON formatında döndür.
"values" alanı proje adından o projedeki karşılığa giden bir map'tir; "owner" tek bir proje adıdır:
{
  "Case": 1,
  "result": {
    "common": [{"feature":"...","values":{"<proje adı>":"..."}}],
    "compatible": [{"feature":"...","values":{"<proje adı>":"..."},"bridge":"..."}],
    "incompatible": [{"feature":"...","values":{"<proje adı>":"..."},"reason":"..."}],
    "different": [{"feature":"...","owner":"<proje adı>","value":"..."}]
  }
}

Input:
` + inputJSON + `

Sadece geçerli JSON döndür, açıklama ekleme.`
}
