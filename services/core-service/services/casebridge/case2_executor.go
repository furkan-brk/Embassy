package casebridge

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/backend/pkg/models"
	"gorm.io/gorm"
)

// Case 2 contract: merge endpoint lists from two projects and identify MCP toolset opportunities.
const (
	Case2InputFormat = `{"project_a":{"name":"string","base_url":"string","endpoints":[{"method":"GET","path":"/v1/...","auth":"bearer"}]},` +
		`"project_b":{"name":"string","base_url":"string","endpoints":[{"method":"GET","path":"/v1/...","auth":"bearer"}]}}`

	Case2OutputFormat = `{"Case":2,"merged_endpoints":[{"method":"string","path":"string","auth":"string","source":"A|B|both"}],` +
		`"mcp_opportunities":[{"name":"string","description":"string","covers":["string"],"est_tools":4}]}`
)

type endpointInput struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Auth   string `json:"auth"`
}

type projectInput struct {
	Name      string          `json:"name"`
	BaseURL   string          `json:"base_url"`
	Endpoints []endpointInput `json:"endpoints"`
}

type case2Input struct {
	ProjectA projectInput `json:"project_a"`
	ProjectB projectInput `json:"project_b"`
}

// MergedEndpoint is a single deduplicated endpoint with source annotation.
type MergedEndpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Auth   string `json:"auth"`
	Source string `json:"source"` // "A", "B", or "both"
}

// MCPOpportunity is a semantically grouped toolset suggestion from Claude.
type MCPOpportunity struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Covers      []string `json:"covers"`
	EstTools    int      `json:"est_tools"`
}

type case2Output struct {
	Case             int              `json:"Case"`
	MergedEndpoints  []MergedEndpoint `json:"merged_endpoints"`
	MCPOpportunities []MCPOpportunity `json:"mcp_opportunities"`
}

// Case2Executor runs the Case 2 endpoint-merge analysis.
type Case2Executor struct {
	claude ClaudeClient
}

// Run drives one CaseRun to completion. Intended to run in a goroutine.
func (e *Case2Executor) Run(ctx context.Context, db *gorm.DB, run *models.CaseRun, inputJSON string) {
	db.Model(run).Update("status", "running")

	merged, err := mergeEndpoints(inputJSON)
	if err != nil {
		db.Model(run).Updates(map[string]any{
			"status":      "failed",
			"output_json": fmt.Sprintf(`{"error":%q}`, err.Error()),
		})
		return
	}

	opportunities, err := e.generateOpportunities(ctx, merged)
	if err != nil {
		db.Model(run).Updates(map[string]any{
			"status":      "failed",
			"output_json": fmt.Sprintf(`{"error":%q}`, err.Error()),
		})
		return
	}

	out, _ := json.Marshal(case2Output{
		Case:             2,
		MergedEndpoints:  merged,
		MCPOpportunities: opportunities,
	})
	db.Model(run).Updates(map[string]any{
		"status":      "success",
		"output_json": string(out),
	})
}

// mergeEndpoints parses the case2Input JSON, normalises endpoints, and deduplicates
// by (method, path). Entries present in both A and B are tagged source="both".
func mergeEndpoints(inputJSON string) ([]MergedEndpoint, error) {
	var inp case2Input
	if err := json.Unmarshal([]byte(inputJSON), &inp); err != nil {
		return nil, fmt.Errorf("invalid case2 input: %w", err)
	}

	type key struct{ method, path string }
	seen := map[key]string{} // key → source

	for _, ep := range inp.ProjectA.Endpoints {
		k := key{method: normalizeMethod(ep.Method), path: normalizePath(ep.Path)}
		seen[k] = "A"
	}
	for _, ep := range inp.ProjectB.Endpoints {
		k := key{method: normalizeMethod(ep.Method), path: normalizePath(ep.Path)}
		if _, exists := seen[k]; exists {
			seen[k] = "both"
		} else {
			seen[k] = "B"
		}
	}

	// Build result maintaining order: A first, then B-only.
	result := make([]MergedEndpoint, 0, len(seen))
	added := map[key]bool{}

	for _, ep := range inp.ProjectA.Endpoints {
		k := key{method: normalizeMethod(ep.Method), path: normalizePath(ep.Path)}
		if !added[k] {
			added[k] = true
			result = append(result, MergedEndpoint{
				Method: k.method, Path: k.path,
				Auth:   strings.TrimSpace(ep.Auth),
				Source: seen[k],
			})
		}
	}
	for _, ep := range inp.ProjectB.Endpoints {
		k := key{method: normalizeMethod(ep.Method), path: normalizePath(ep.Path)}
		if !added[k] {
			added[k] = true
			result = append(result, MergedEndpoint{
				Method: k.method, Path: k.path,
				Auth:   strings.TrimSpace(ep.Auth),
				Source: seen[k],
			})
		}
	}
	return result, nil
}

func normalizeMethod(m string) string { return strings.ToUpper(strings.TrimSpace(m)) }
func normalizePath(p string) string   { return strings.ToLower(strings.TrimSpace(p)) }

// generateOpportunities asks Claude to group merged endpoints into MCP toolsets.
func (e *Case2Executor) generateOpportunities(ctx context.Context, merged []MergedEndpoint) ([]MCPOpportunity, error) {
	mergedJSON, _ := json.MarshalIndent(merged, "", "  ")
	prompt := buildCase2Prompt(string(mergedJSON))
	out, err := e.claude.Complete(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Opportunities []MCPOpportunity `json:"opportunities"`
	}
	if err := json.Unmarshal([]byte(out), &wrapper); err != nil {
		// Claude may return the array directly
		var direct []MCPOpportunity
		if err2 := json.Unmarshal([]byte(out), &direct); err2 != nil {
			return nil, fmt.Errorf("case2: parse opportunities: %w", err)
		}
		return direct, nil
	}
	return wrapper.Opportunities, nil
}

func buildCase2Prompt(mergedJSON string) string {
	return `Sen bir API mimarı ve MCP (Model Context Protocol) uzmanısın.
Sana iki farklı projeden birleştirilmiş REST endpoint'lerin listesi verilecek.
Bu endpoint'leri semantik gruplara ayır ve her grup için bir MCP toolset önerisi üret.

Yanıtı SADECE geçerli JSON olarak döndür (açıklama ekleme):
{"opportunities": [
  {"name": "User Management", "description": "CRUD user operations", "covers": ["GET /v1/users", "POST /v1/users"], "est_tools": 2}
]}

Birleştirilmiş endpoint listesi:
` + mergedJSON
}
