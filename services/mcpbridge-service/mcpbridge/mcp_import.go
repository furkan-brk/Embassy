package mcpbridge

// mcp_import.go adds the second way a ToolSet can come into existence: wrapping
// an upstream that already speaks MCP JSON-RPC 2.0 (Kind=="native_mcp") instead
// of translating an OpenAPI document (Kind=="openapi", service.go). The upstream's
// own tools/list response is canonical — its JSON Schemas are stored verbatim as
// ToolDefs, with no PathTemplate/HTTPMethod because Executor.Call forwards
// tools/call rather than building a REST request.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// ToolSet.Kind values.
const (
	KindOpenAPI   = "openapi"
	KindNativeMCP = "native_mcp"
)

// defaultAuthHeader is used when a token is supplied without a header name.
const defaultAuthHeader = "Authorization"

// emptyInputSchema is what a tool with no declared arguments gets.
const emptyInputSchema = `{"type":"object","properties":{}}`

// ImportFromMCP creates a native_mcp ToolSet from an upstream MCP server: the
// initialize + tools/list handshake runs behind the SSRF guard, and every
// returned tool is persisted as a ToolDef with its schema verbatim. authToken is
// sent as the value of the authParamName header (defaulting to Authorization) on
// every upstream call — verbatim, so a bearer token must be passed as
// "Bearer <token>" — and is AES-GCM encrypted at rest. enabledTools, when
// non-empty, is stored as an allow-list; empty means every tool is callable.
func (s *Service) ImportFromMCP(ctx context.Context, ownerWallet, name, description, mcpURL, authParamName, authToken string, enabledTools []string) (*models.ToolSet, error) {
	mcpURL = strings.TrimSpace(mcpURL)
	if mcpURL == "" {
		return nil, fmt.Errorf("mcp_url is required")
	}
	if err := s.guard.Check(mcpURL); err != nil {
		return nil, fmt.Errorf("mcp_url rejected: %w", err)
	}

	authHeader := strings.TrimSpace(authParamName)
	if authHeader == "" && authToken != "" {
		authHeader = defaultAuthHeader
	}

	profile, err := s.mcpc.Introspect(ctx, mcpURL, authHeader, authToken)
	if err != nil {
		return nil, fmt.Errorf("mcp introspect: %w", err)
	}
	if len(profile.Tools) == 0 {
		return nil, fmt.Errorf("upstream MCP server exposes no tools")
	}

	authType := "none"
	credentialEnc := ""
	if authToken != "" {
		credentialEnc, err = pkgcrypto.Encrypt(authToken, s.encKey)
		if err != nil {
			return nil, fmt.Errorf("credential encryption unavailable: %w", err)
		}
		authType = "api_key"
	}

	var enabledJSON json.RawMessage
	if len(enabledTools) > 0 {
		enabledJSON, err = json.Marshal(enabledTools)
		if err != nil {
			return nil, err
		}
	}

	if strings.TrimSpace(description) == "" {
		description = strings.TrimSpace(profile.Name)
	}

	ts := &models.ToolSet{
		Name:          name,
		Description:   description,
		OwnerWallet:   ownerWallet,
		BaseURL:       mcpURL,
		Kind:          KindNativeMCP,
		McpURL:        mcpURL,
		EnabledTools:  enabledJSON,
		AuthType:      authType,
		AuthLocation:  "header",
		AuthParamName: authHeader,
		CredentialEnc: credentialEnc,
		Visibility:    "private",
		SpendCost:     1,
		Status:        "active",
		RevisionID:    1,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		base := slugify(name)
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
		defs := make([]models.ToolDef, 0, len(profile.Tools))
		for _, t := range profile.Tools {
			schema := strings.TrimSpace(string(t.InputSchema))
			if schema == "" || schema == "null" {
				schema = emptyInputSchema
			}
			defs = append(defs, models.ToolDef{
				ToolSetID:   ts.ID,
				Name:        t.Name,
				Description: t.Description,
				InputSchema: schema,
				Status:      "active",
			})
		}
		return tx.Create(&defs).Error
	})
	if err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	return ts, nil
}

// toolEnabled reports whether toolName may be called on ts. An empty/absent
// EnabledTools allow-list means every tool is enabled — the pre-existing
// behaviour for openapi toolsets, kept as the default here.
func toolEnabled(ts *models.ToolSet, toolName string) bool {
	if len(ts.EnabledTools) == 0 {
		return true
	}
	var names []string
	if err := json.Unmarshal(ts.EnabledTools, &names); err != nil || len(names) == 0 {
		// A corrupt allow-list must not silently open the toolset up.
		return false
	}
	for _, n := range names {
		if n == toolName {
			return true
		}
	}
	return false
}
