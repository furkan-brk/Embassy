// Toolsets that expose a Lore knowledge base as tools.

package embassy

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

func argInt(args map[string]any, key string, def int) int {
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		}
	}
	return def
}

// callLore dispatches one KindLore tool call to the LoreBridge and flattens the
// result into the (body, statusCode) shape the other branches return. A missing
// bridge or an unknown tool is a Go error (free); a bridge error surfaces as
// HTTP 400 (served — charged like a REST 4xx).
func (e *Executor) callLore(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, wallet string, args map[string]any) ([]byte, int, error) {
	if e.lore == nil {
		return nil, 0, fmt.Errorf("lore bridge not available on this deployment")
	}
	slug := loreSlugOf(ts)

	switch def.Name {
	case "search_lore":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return []byte("query is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.Search(ctx, wallet, slug, query, argInt(args, "top_k", 5))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "list_documents":
		out, err := e.lore.ListDocuments(ctx, wallet, slug)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "read_lore":
		chunkID := uint64(argInt(args, "chunk_id", 0))
		layer, _ := args["layer"].(string)
		out, err := e.lore.ReadLore(ctx, wallet, slug, layer, chunkID)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "propose_memory":
		content, _ := args["content"].(string)
		if strings.TrimSpace(content) == "" {
			return []byte("content is required"), http.StatusBadRequest, nil
		}
		sessionID, _ := args["session_id"].(string)
		out, err := e.lore.ProposeMemory(ctx, wallet, slug, content, sessionID)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "search_memory":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return []byte("query is required"), http.StatusBadRequest, nil
		}
		layer, _ := args["layer"].(string)
		out, err := e.lore.SearchMemory(ctx, wallet, slug, query, layer, argInt(args, "top_k", 5))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "graph_neighbors":
		entity, _ := args["entity"].(string)
		if strings.TrimSpace(entity) == "" {
			return []byte("entity is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.GraphNeighbors(ctx, wallet, slug, entity)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "search_skills":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return []byte("query is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.SearchSkills(ctx, wallet, slug, query, argInt(args, "top_k", 5))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "get_skill":
		skillSlug, _ := args["skill_slug"].(string)
		if strings.TrimSpace(skillSlug) == "" {
			return []byte("skill_slug is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.GetSkill(ctx, wallet, slug, skillSlug)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "wiki_search":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return []byte("query is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.WikiSearch(ctx, wallet, slug, query, argInt(args, "top_k", 5))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "wiki_read":
		pageSlug, _ := args["page_slug"].(string)
		if strings.TrimSpace(pageSlug) == "" {
			return []byte("page_slug is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.WikiRead(ctx, wallet, slug, pageSlug, argInt(args, "hops", 1))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "code_search":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return []byte("query is required"), http.StatusBadRequest, nil
		}
		kind, _ := args["kind"].(string)
		out, err := e.lore.CodeSearch(ctx, wallet, slug, query, kind, argInt(args, "top_k", 10))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "code_callers":
		symbol, _ := args["symbol"].(string)
		if strings.TrimSpace(symbol) == "" {
			return []byte("symbol is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.CodeCallers(ctx, wallet, slug, symbol)
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	case "code_impact":
		symbol, _ := args["symbol"].(string)
		if strings.TrimSpace(symbol) == "" {
			return []byte("symbol is required"), http.StatusBadRequest, nil
		}
		out, err := e.lore.CodeImpact(ctx, wallet, slug, symbol, argInt(args, "depth", 3))
		if err != nil {
			return []byte(err.Error()), http.StatusBadRequest, nil
		}
		return []byte(out), http.StatusOK, nil

	default:
		return nil, 0, fmt.Errorf("unknown lore tool %q", def.Name)
	}
}

// KindLore is a ToolSet whose upstream is an agent-memory Lore (E8 / E8b #25).
const KindLore = "lore"

// loreScheme prefixes the Lore slug stored in ToolSet.BaseURL.
const loreScheme = "lore://"

// loreSlugOf extracts the Lore slug from a KindLore toolset's BaseURL.
func loreSlugOf(ts *models.ToolSet) string {
	return strings.TrimPrefix(ts.BaseURL, loreScheme)
}

const (
	loreSearchSchema = `{"type":"object","properties":{` +
		`"query":{"type":"string","description":"what to search for"},` +
		`"top_k":{"type":"integer","description":"max hits (default 5)"}},` +
		`"required":["query"]}`
	loreListSchema = `{"type":"object","properties":{}}`
	loreReadSchema = `{"type":"object","properties":{` +
		`"chunk_id":{"type":"integer","description":"chunk id to read"},` +
		`"layer":{"type":"string","description":"layer to read (l1|l2|l3)"}}}`
	loreProposeSchema = `{"type":"object","properties":{` +
		`"content":{"type":"string","description":"memory statement or fact to propose"},` +
		`"session_id":{"type":"string","description":"optional session context"}},` +
		`"required":["content"]}`
	loreSearchMemorySchema = `{"type":"object","properties":{` +
		`"query":{"type":"string","description":"memory search query"},` +
		`"layer":{"type":"string","description":"optional layer filter (l1|l2|l3)"},` +
		`"top_k":{"type":"integer","description":"max hits (default 5)"}},` +
		`"required":["query"]}`
	loreGraphNeighborsSchema = `{"type":"object","properties":{` +
		`"entity":{"type":"string","description":"entity name to inspect"}},` +
		`"required":["entity"]}`
	loreSearchSkillsSchema = `{"type":"object","properties":{` +
		`"query":{"type":"string","description":"skill search query"},` +
		`"top_k":{"type":"integer","description":"max hits (default 5)"}},` +
		`"required":["query"]}`
	loreGetSkillSchema = `{"type":"object","properties":{` +
		`"skill_slug":{"type":"string","description":"slug of the skill package"}},` +
		`"required":["skill_slug"]}`
	loreWikiSearchSchema = `{"type":"object","properties":{` +
		`"query":{"type":"string","description":"wiki search query"},` +
		`"top_k":{"type":"integer","description":"max hits (default 5)"}},` +
		`"required":["query"]}`
	loreWikiReadSchema = `{"type":"object","properties":{` +
		`"page_slug":{"type":"string","description":"wiki page slug"},` +
		`"hops":{"type":"integer","description":"[[wikilink]] expansion depth (0..2, default 1)"}},` +
		`"required":["page_slug"]}`
	loreCodeSearchSchema = `{"type":"object","properties":{` +
		`"query":{"type":"string","description":"code symbol search query"},` +
		`"kind":{"type":"string","description":"optional kind filter (function|type|module|contract)"},` +
		`"top_k":{"type":"integer","description":"max results (default 10)"}},` +
		`"required":["query"]}`
	loreCodeCallersSchema = `{"type":"object","properties":{` +
		`"symbol":{"type":"string","description":"symbol name to find callers for"}},` +
		`"required":["symbol"]}`
	loreCodeImpactSchema = `{"type":"object","properties":{` +
		`"symbol":{"type":"string","description":"symbol name to analyze blast radius"},` +
		`"depth":{"type":"integer","description":"max caller depth (1..6, default 3)"}},` +
		`"required":["symbol"]}`
)

// ImportLore registers a Lore as an MCP toolset owned by ownerWallet (E8b #25).
func (s *Service) ImportLore(ctx context.Context, ownerWallet, loreSlug, name string) (*models.ToolSet, error) {
	loreSlug = strings.TrimSpace(loreSlug)
	if loreSlug == "" {
		return nil, fmt.Errorf("lore slug is required")
	}
	if strings.TrimSpace(name) == "" {
		name = "Lore: " + loreSlug
	}

	ts := &models.ToolSet{
		Name:        name,
		Description: "Agent-memory Lore exposed as an MCP toolset.",
		OwnerWallet: ownerWallet,
		BaseURL:     loreScheme + loreSlug,
		Kind:        KindLore,
		AuthType:    "none",
		Visibility:  "private",
		SpendCost:   1,
		Status:      "active",
		RevisionID:  1,
	}

	err := database.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		base := slugify("lore-" + loreSlug)
		ts.Slug = base
		for i := 2; ; i++ {
			var count int64
			if err := tx.Model(&models.ToolSet{}).Where("slug = ?", ts.Slug).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
			ts.Slug = fmt.Sprintf("%s-%d", base, i)
		}
		if err := tx.Create(ts).Error; err != nil {
			return err
		}
		defs := []models.ToolDef{
			{ToolSetID: ts.ID, Name: "search_lore", Description: "Semantic search over this Lore.", InputSchema: loreSearchSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "list_documents", Description: "List the documents in this Lore.", InputSchema: loreListSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "read_lore", Description: "Read a specific chunk or layer from this Lore.", InputSchema: loreReadSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "propose_memory", Description: "Propose a new memory item for approval.", InputSchema: loreProposeSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "search_memory", Description: "Search layered memory (L1/L2/L3) in this Lore.", InputSchema: loreSearchMemorySchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "graph_neighbors", Description: "Inspect 1-hop entity graph neighbors and evidence.", InputSchema: loreGraphNeighborsSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "search_skills", Description: "Hybrid BM25+vector search over reusable SKILL.md packages.", InputSchema: loreSearchSkillsSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "get_skill", Description: "Read the full SKILL.md and templates of a skill.", InputSchema: loreGetSkillSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "wiki_search", Description: "Hybrid search over synthesized Wiki pages.", InputSchema: loreWikiSearchSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "wiki_read", Description: "Read a Wiki page with multi-hop [[wikilink]] expansion.", InputSchema: loreWikiReadSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "code_search", Description: "Search CodeGraph symbols by name, signature, or doc.", InputSchema: loreCodeSearchSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "code_callers", Description: "Find direct callers/importers of a CodeGraph symbol.", InputSchema: loreCodeCallersSchema, Status: "active"},
			{ToolSetID: ts.ID, Name: "code_impact", Description: "Compute transitive blast-radius impact of changing a symbol.", InputSchema: loreCodeImpactSchema, Status: "active"},
		}
		return tx.Create(&defs).Error
	})
	if err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, nil
}
