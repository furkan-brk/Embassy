// Merges the endpoints of several projects into one proposed toolset.

package mcpbase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Case 2 contract: merge endpoint lists from N projects and identify MCP
// toolset opportunities. Each merged endpoint carries the names of every
// project that exposes it ("sources").
const (
	Case2InputFormat = `{"projects":[{"name":"string","base_url":"string",` +
		`"endpoints":[{"method":"GET","path":"/v1/...","auth":"bearer"}]}]}`

	Case2OutputFormat = `{"Case":2,"merged_endpoints":[{"method":"string","path":"string","auth":"string","sources":["string"]}],` +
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
	Projects []projectInput `json:"projects"`
}

// MergedEndpoint is a single deduplicated endpoint annotated with the names of
// the projects that expose it.
type MergedEndpoint struct {
	Method  string   `json:"method"`
	Path    string   `json:"path"`
	Auth    string   `json:"auth"`
	Sources []string `json:"sources"`
}

// MCPOpportunity is a semantically grouped toolset suggestion from the LLM.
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
	ai ClaudeClient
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

// mergeEndpoints parses the case2Input JSON, normalises endpoints, and
// deduplicates by (method, path). Result order follows first appearance across
// the projects; each entry lists every source project by name.
func mergeEndpoints(inputJSON string) ([]MergedEndpoint, error) {
	var inp case2Input
	if err := json.Unmarshal([]byte(inputJSON), &inp); err != nil {
		return nil, fmt.Errorf("invalid case2 input: %w", err)
	}
	if len(inp.Projects) < 2 {
		return nil, fmt.Errorf("case2 input needs at least two projects")
	}

	type key struct{ method, path string }
	index := map[key]int{} // key → position in result
	var result []MergedEndpoint

	for _, proj := range inp.Projects {
		seenInProj := map[key]bool{}
		for _, ep := range proj.Endpoints {
			k := key{method: normalizeMethod(ep.Method), path: normalizePath(ep.Path)}
			if seenInProj[k] {
				continue // duplicate within one project
			}
			seenInProj[k] = true
			if pos, ok := index[k]; ok {
				result[pos].Sources = append(result[pos].Sources, proj.Name)
				continue
			}
			index[k] = len(result)
			result = append(result, MergedEndpoint{
				Method:  k.method,
				Path:    k.path,
				Auth:    strings.TrimSpace(ep.Auth),
				Sources: []string{proj.Name},
			})
		}
	}
	return result, nil
}

func normalizeMethod(m string) string { return strings.ToUpper(strings.TrimSpace(m)) }
func normalizePath(p string) string   { return strings.ToLower(strings.TrimSpace(p)) }

// generateOpportunities asks the LLM to group merged endpoints into MCP toolsets.
func (e *Case2Executor) generateOpportunities(ctx context.Context, merged []MergedEndpoint) ([]MCPOpportunity, error) {
	mergedJSON, _ := json.MarshalIndent(merged, "", "  ")
	prompt := buildCase2Prompt(string(mergedJSON))
	out, err := e.ai.Complete(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Opportunities []MCPOpportunity `json:"opportunities"`
	}
	if err := json.Unmarshal([]byte(out), &wrapper); err != nil {
		// The LLM may return the array directly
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
Sana birden fazla projeden birleştirilmiş endpoint'lerin listesi verilecek.
Bu endpoint'leri semantik gruplara ayır ve her grup için bir MCP toolset önerisi üret.

Yanıtı SADECE geçerli JSON olarak döndür (açıklama ekleme):
{"opportunities": [
  {"name": "User Management", "description": "CRUD user operations", "covers": ["GET /v1/users", "POST /v1/users"], "est_tools": 2}
]}

Birleştirilmiş endpoint listesi:
` + mergedJSON
}
