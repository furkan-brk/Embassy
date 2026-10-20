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
		topK := 5
		if v, ok := args["top_k"]; ok {
			switch n := v.(type) {
			case float64:
				topK = int(n)
			case int:
				topK = n
			}
		}
		out, err := e.lore.Search(ctx, wallet, slug, query, topK)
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
		chunkID := uint64(0)
		if v, ok := args["chunk_id"]; ok {
			switch n := v.(type) {
			case float64:
				chunkID = uint64(n)
			case int:
				chunkID = uint64(n)
			}
		}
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

	default:
		return nil, 0, fmt.Errorf("unknown lore tool %q", def.Name)
	}
}

// KindLore is a ToolSet whose upstream is an agent-memory Lore (E8). Its tools
// (search_lore, list_documents) are served by the Lore service through the
// LoreBridge wired into the Executor — there is no external HTTP endpoint, so
// BaseURL holds a "lore://<slug>" marker and no credential is stored.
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
)

// ImportLore registers a Lore as an MCP toolset owned by ownerWallet. The
// toolset exposes tools; calls are dispatched to the LoreBridge, quota and
// the spend gate apply exactly as for any other Kind (they run before the Kind
// branch in Executor.Call).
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
