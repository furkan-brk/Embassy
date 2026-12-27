// Asks a model to draft a toolset from sample endpoints when there is no
// OpenAPI spec.

package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/claude"
	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// InferenceClient abstracts the LLM used for schema inference so tests can
// stub it. claude.Client satisfies it via the claudeInferAdapter below.
type InferenceClient interface {
	Complete(ctx context.Context, system, user string) (string, error)
}

// claudeInferAdapter adapts pkg/claude to InferenceClient.
type claudeInferAdapter struct{ c *claude.Client }

func (a claudeInferAdapter) Complete(ctx context.Context, system, user string) (string, error) {
	return a.c.SendMessage(ctx, "sonnet", system, []claude.Message{{Role: "user", Content: user}})
}

// NewClaudeInference wraps a configured claude client; returns nil (inference
// disabled) when the client is missing or keyless.
func NewClaudeInference(c *claude.Client) InferenceClient {
	if c == nil || !c.IsConfigured() {
		return nil
	}
	return claudeInferAdapter{c}
}

// ResolvedInference wraps fallback with the admin AI provider config (v3.80,
// shared/pkg/aiconfig, slot "mcpbridge.infer"): an active override is used
// INSTEAD of fallback, not alongside it. fallback (typically NewClaudeInference's
// result) may be nil — inference then stays disabled unless an override is
// active. Passing a nil res returns fallback unchanged.
func ResolvedInference(res *aiconfig.Resolver, fallback InferenceClient) InferenceClient {
	if res == nil {
		return fallback
	}
	return &resolvedInference{res: res, fallback: fallback}
}

type resolvedInference struct {
	res      *aiconfig.Resolver
	fallback InferenceClient
}

func (r *resolvedInference) Complete(ctx context.Context, system, user string) (string, error) {
	if p, active := r.res.ChatProvider(ctx, "mcpbridge.infer"); active {
		if p == nil {
			return "", errors.New("toolset inference is disabled by the administrator")
		}
		return p.Complete(ctx, system, user)
	}
	if r.fallback == nil {
		return "", errors.New("toolset inference is not configured")
	}
	return r.fallback.Complete(ctx, system, user)
}

// EndpointSample is one admin-provided example of a spec-less API endpoint.
type EndpointSample struct {
	Method          string `json:"method" binding:"required"`
	Path            string `json:"path" binding:"required"`
	Description     string `json:"description"`
	ExampleRequest  string `json:"example_request"`  // raw body / query example
	ExampleResponse string `json:"example_response"` // raw response example
}

// InferRequest is the POST /api/v1/toolsets/infer payload — used for upstream
// APIs that publish no OpenAPI document.
type InferRequest struct {
	Name          string           `json:"name" binding:"required"`
	Description   string           `json:"description"`
	BaseURL       string           `json:"base_url" binding:"required"`
	Samples       []EndpointSample `json:"samples" binding:"required"`
	AuthType      string           `json:"auth_type"`
	AuthLocation  string           `json:"auth_location"`
	AuthParamName string           `json:"auth_param_name"`
	Credential    string           `json:"credential"`
	SpendCost     *int64           `json:"spend_cost"`
}

const inferSystemPrompt = `You convert HTTP endpoint examples into MCP tool definitions.
Respond with ONLY a JSON array, no prose, no markdown fences. Each element:
{
  "name": "<snake_case tool name, max 60 chars>",
  "description": "<one sentence: what the tool does>",
  "http_method": "<GET|POST|PUT|PATCH|DELETE>",
  "path_template": "</path/with/{params}>",
  "input_schema": {
    "type": "object",
    "properties": {
      "<path param>": {"type": "...", "x-location": "path"},
      "<query param>": {"type": "...", "x-location": "query"},
      "body": {"type": "object", "x-location": "body", "properties": {...}}
    },
    "required": [...]
  }
}
Rules: path parameters appear in path_template as {name} and in properties with
x-location "path". Request bodies go under a single "body" property with
x-location "body". Never invent endpoints not present in the samples.`

// InferToolSet asks the LLM to derive tool definitions from endpoint samples
// and stores them as status "pending" — nothing is callable until an admin
// approves each tool (human-in-the-loop; an LLM guess must never silently
// become a live credential-bearing HTTP call).
func (s *Service) InferToolSet(ctx context.Context, ownerWallet string, req InferRequest, ai InferenceClient) (*models.ToolSet, []models.ToolDef, error) {
	if ai == nil {
		return nil, nil, fmt.Errorf("schema inference unavailable: no AI client configured")
	}
	if err := s.guard.Check(req.BaseURL); err != nil {
		return nil, nil, fmt.Errorf("base_url rejected: %w", err)
	}
	if len(req.Samples) == 0 || len(req.Samples) > 20 {
		return nil, nil, fmt.Errorf("provide 1-20 endpoint samples")
	}

	userPrompt, err := json.Marshal(map[string]any{
		"api_name": req.Name,
		"base_url": req.BaseURL,
		"samples":  req.Samples,
	})
	if err != nil {
		return nil, nil, err
	}
	raw, err := ai.Complete(ctx, inferSystemPrompt, string(userPrompt))
	if err != nil {
		return nil, nil, fmt.Errorf("inference failed: %w", err)
	}

	inferred, err := parseInferredTools(raw)
	if err != nil {
		return nil, nil, err
	}

	// Reuse the import pipeline's toolset construction via a synthetic spec-
	// less request, then attach the inferred (pending) tools.
	ts, _, err := s.createToolSetRow(ownerWallet, ImportRequest{
		Name: req.Name, Description: req.Description, BaseURL: req.BaseURL,
		AuthType: req.AuthType, AuthLocation: req.AuthLocation,
		AuthParamName: req.AuthParamName, Credential: req.Credential,
		SpendCost: req.SpendCost,
	}, inferred)
	if err != nil {
		return nil, nil, err
	}
	var defs []models.ToolDef
	if err := database.DB.Where("tool_set_id = ?", ts.ID).Find(&defs).Error; err != nil {
		return nil, nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, defs, nil
}

// inferredTool is the LLM output element.
type inferredTool struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	HTTPMethod   string          `json:"http_method"`
	PathTemplate string          `json:"path_template"`
	InputSchema  json.RawMessage `json:"input_schema"`
}

// parseInferredTools decodes and sanity-checks the model output.
func parseInferredTools(raw string) ([]inferredTool, error) {
	cleaned := strings.TrimSpace(raw)
	// Tolerate accidental markdown fencing despite the prompt.
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var tools []inferredTool
	if err := json.Unmarshal([]byte(cleaned), &tools); err != nil {
		return nil, fmt.Errorf("inference returned unparseable output: %w", err)
	}
	if len(tools) == 0 {
		return nil, fmt.Errorf("inference returned no tools")
	}
	for i, t := range tools {
		switch strings.ToUpper(t.HTTPMethod) {
		case "GET", "POST", "PUT", "PATCH", "DELETE":
			tools[i].HTTPMethod = strings.ToUpper(t.HTTPMethod)
		default:
			return nil, fmt.Errorf("tool %q: bad http_method %q", t.Name, t.HTTPMethod)
		}
		if t.Name == "" || !strings.HasPrefix(t.PathTemplate, "/") {
			return nil, fmt.Errorf("tool %d: missing name or bad path_template", i)
		}
		if len(t.InputSchema) == 0 {
			tools[i].InputSchema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
	}
	return tools, nil
}

// createToolSetRow persists a ToolSet plus pending ToolDefs in one transaction.
// Shared by InferToolSet; the OpenAPI import keeps its own path because its
// defs are born active.
func (s *Service) createToolSetRow(ownerWallet string, req ImportRequest, inferred []inferredTool) (*models.ToolSet, []models.ToolDef, error) {
	authType := req.AuthType
	if authType == "" {
		authType = "none"
	}
	credentialEnc := ""
	if req.Credential != "" {
		var err error
		credentialEnc, err = pkgcrypto.Encrypt(req.Credential, s.encKey)
		if err != nil {
			return nil, nil, fmt.Errorf("credential encryption unavailable: %w", err)
		}
	}
	spendCost := int64(1)
	if req.SpendCost != nil && *req.SpendCost >= 0 {
		spendCost = *req.SpendCost
	}
	authLocation := req.AuthLocation
	if authLocation == "" {
		authLocation = "header"
	}

	ts := &models.ToolSet{
		Name:          req.Name,
		Description:   req.Description,
		OwnerWallet:   ownerWallet,
		BaseURL:       strings.TrimRight(req.BaseURL, "/"),
		AuthType:      authType,
		AuthLocation:  authLocation,
		AuthParamName: req.AuthParamName,
		CredentialEnc: credentialEnc,
		Visibility:    "private",
		SpendCost:     spendCost,
		Status:        "active",
		RevisionID:    1,
	}
	var defs []models.ToolDef
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		base := slugify(req.Name)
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
		defs = make([]models.ToolDef, 0, len(inferred))
		for _, t := range inferred {
			defs = append(defs, models.ToolDef{
				ToolSetID:    ts.ID,
				Name:         t.Name,
				Description:  t.Description,
				HTTPMethod:   t.HTTPMethod,
				PathTemplate: t.PathTemplate,
				InputSchema:  string(t.InputSchema),
				Status:       "pending", // requires admin approval
			})
		}
		return tx.Create(&defs).Error
	})
	if err != nil {
		return nil, nil, err
	}
	return ts, defs, nil
}

// ApproveTool flips a pending (or broken) tool back to active. Owner or admin.
func (s *Service) ApproveTool(wallet, slug string, toolID uint, isAdmin bool) (*models.ToolDef, error) {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	if ts.OwnerWallet != wallet && !isAdmin {
		return nil, ErrForbidden
	}
	var def models.ToolDef
	if err := database.DB.Where("id = ? AND tool_set_id = ?", toolID, ts.ID).First(&def).Error; err != nil {
		return nil, ErrNotFound
	}
	if err := database.DB.Model(&def).Update("status", "active").Error; err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	def.Status = "active"
	return &def, nil
}
