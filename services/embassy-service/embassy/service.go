// Package embassy turns external HTTP APIs into MCP toolsets: import an
// OpenAPI spec (or, in later phases, discover/infer one), persist the parsed
// operations as ToolDefs, and serve them over /mcp/:slug (JSON-RPC 2.0) and to
// Legend agent nodes. See docs/mimari/genel/ARCHITECTURE.md and the v3.15+ sprint entries.
package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/cachex"
	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

const cachePrefix = "toolsets|"

// specFetchLimit caps how many bytes of a remote OpenAPI document we read.
const specFetchLimit = 4 << 20 // 4 MiB

// ErrNotFound / ErrForbidden let the handler map service failures to 404/403
// without string matching.
var (
	ErrNotFound  = errors.New("embassy: toolset not found")
	ErrForbidden = errors.New("embassy: not the owner")
	// ErrToolNotEnabled marks a call to a tool the toolset's EnabledTools
	// allow-list excludes. Surfaced as an IsError tool result (like every other
	// protocol-level refusal here), never charged.
	ErrToolNotEnabled = errors.New("embassy: tool not enabled on this toolset")
)

// Service owns ToolSet/ToolDef persistence and spec imports.
type Service struct {
	cache  *cache.Store
	cachex *cachex.Cache
	encKey string
	guard  *netguard.Guard
	http   *http.Client
	// mcpc talks JSON-RPC to native MCP upstreams (Kind=="native_mcp"), behind
	// the same SSRF guard as every other outbound call.
	mcpc *mcp.Client
	// agentOwner resolves an agent's owner wallet without importing
	// agent-service. Optional: nil falls back to a toolset-owner-only rule in
	// agent_grants.go. Wired post-construction via SetAgentOwnerLookup so
	// NewService's signature stays stable (same pattern as SetToolRunner).
	agentOwner AgentOwnerLookup
	// stdio reaches cmd/stdiorunner, the isolated binary that actually runs
	// Kind=="stdio_mcp" MCP servers as sandboxed containers. nil in
	// deployments without the runner: stdio toolsets then report that clearly
	// instead of half-working. Wired via SetStdioRunner (stdio_bridge.go).
	stdio StdioRunner
	// refreshGroup collapses concurrent OAuth token refreshes for the same
	// toolset slug into one upstream exchange (oauth.go). Zero value is ready
	// to use, so NewService's signature stays unchanged.
	refreshGroup singleflight.Group
}

// NewService wires the toolset registry. encryptionKey is the AES-GCM master
// key for stored credentials (empty disables credential storage, not the
// bridge itself). allowedCIDRs re-permits otherwise-blocked private ranges for
// every outbound URL (spec fetches here, tool calls in the executor).
func NewService(cacheStore *cache.Store, encryptionKey string, allowedCIDRs []string) *Service {
	guard := netguard.New(allowedCIDRs)
	if cacheStore == nil {
		cacheStore = cache.NewStore()
	}
	return &Service{
		cache:  cacheStore,
		cachex: cachex.New(cacheStore, nil),
		encKey: encryptionKey,
		guard:  guard,
		http:   &http.Client{Timeout: 20 * time.Second},
		mcpc:   mcp.NewClient(guard),
	}
}

// SetCacheX wires the shared L1/L2 cache. Only anonymous public metadata uses
// it; owner-specific and secret-bearing reads remain uncached.
func (s *Service) SetCacheX(c *cachex.Cache) {
	if c != nil {
		s.cachex = c
	}
}

func (s *Service) bustToolsetCaches() {
	if err := s.cachex.Bust(context.Background(), "mcpbridge-toolsets"); err != nil {
		log.Printf("[cachex] toolset invalidation failed (TTL remains stale bound): %v", err)
	}
}

// ImportRequest is the POST /api/v1/toolsets payload.
type ImportRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	BaseURL       string `json:"base_url" binding:"required"`
	SpecURL       string `json:"spec_url"`
	SpecJSON      string `json:"spec_json"` // inline spec (JSON or YAML) — alternative to SpecURL
	AuthType      string `json:"auth_type"`
	AuthLocation  string `json:"auth_location"`
	AuthParamName string `json:"auth_param_name"`
	Credential    string `json:"credential"` // plaintext, encrypted at rest
	SpendCost     *int64 `json:"spend_cost"`
	// Per-period credit budget caps (0/nil = unlimited). See ToolSet.
	DailyCreditQuota   *int64 `json:"daily_credit_quota"`
	MonthlyCreditQuota *int64 `json:"monthly_credit_quota"`
}

var slugCleanRE = regexp.MustCompile(`[^a-z0-9]+`)

// slugify turns a display name into a lower-kebab slug capped at 60 chars
// (leaving room for a uniqueness suffix within the 80-char column).
func slugify(name string) string {
	s := slugCleanRE.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")
	s = strings.Trim(s, "-")
	if len(s) > 60 {
		s = strings.Trim(s[:60], "-")
	}
	if s == "" {
		s = "toolset"
	}
	return s
}

// ImportFromSpec creates a ToolSet plus its ToolDefs from an OpenAPI document.
// Provide SpecURL or SpecJSON (not both); with neither, the well-known spec
// locations under BaseURL are probed (v3.18 discovery). The whole write is one
// transaction — a half-imported toolset never exists.
//
// The third return value carries non-fatal import warnings (currently: tools
// whose required header/cookie parameters the translator drops by design, so
// the user learns the tool cannot succeed instead of discovering it at call
// time). An empty slice means a clean import.
func (s *Service) ImportFromSpec(ownerWallet string, req ImportRequest) (*models.ToolSet, []models.ToolDef, []string, error) {
	if req.SpecURL != "" && req.SpecJSON != "" {
		return nil, nil, nil, fmt.Errorf("provide spec_url or spec_json, not both")
	}
	if err := s.guard.Check(req.BaseURL); err != nil {
		return nil, nil, nil, fmt.Errorf("base_url rejected: %w", err)
	}

	specBytes := []byte(req.SpecJSON)
	switch {
	case req.SpecURL != "":
		var err error
		specBytes, err = s.fetchSpec(req.SpecURL)
		if err != nil {
			return nil, nil, nil, err
		}
	case req.SpecJSON == "":
		var err error
		specBytes, req.SpecURL, err = s.DiscoverSpec(req.BaseURL)
		if err != nil {
			return nil, nil, nil, err
		}
	}

	doc, err := openapi.Parse(specBytes)
	if err != nil {
		return nil, nil, nil, err
	}

	authType := req.AuthType
	if authType == "" {
		authType = "none"
	}
	switch authType {
	case "none", "bearer", "api_key", "basic":
	default:
		return nil, nil, nil, fmt.Errorf("auth_type must be none|bearer|api_key|basic")
	}
	authLocation := req.AuthLocation
	if authLocation == "" {
		authLocation = "header"
	}

	credentialEnc := ""
	if req.Credential != "" {
		credentialEnc, err = pkgcrypto.Encrypt(req.Credential, s.encKey)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("credential encryption unavailable: %w", err)
		}
	}

	spendCost := int64(1)
	if req.SpendCost != nil && *req.SpendCost >= 0 {
		spendCost = *req.SpendCost
	}

	var dailyQuota, monthlyQuota int64
	if req.DailyCreditQuota != nil && *req.DailyCreditQuota >= 0 {
		dailyQuota = *req.DailyCreditQuota
	}
	if req.MonthlyCreditQuota != nil && *req.MonthlyCreditQuota >= 0 {
		monthlyQuota = *req.MonthlyCreditQuota
	}

	description := req.Description
	if description == "" {
		description = doc.Description
	}

	// Required header/cookie parameters are dropped by design (parse.go), which
	// leaves a tool that can never satisfy its upstream contract. Report it.
	var warnings []string
	if doc.HasUnsupportedRequiredParams {
		for _, t := range doc.Tools {
			if len(t.UnsupportedRequiredParams) > 0 {
				warnings = append(warnings, fmt.Sprintf(
					"tool %q requires unsupported parameter(s) %s — header/cookie parameters are not forwarded, so this tool will fail upstream",
					t.Name, strings.Join(t.UnsupportedRequiredParams, ", ")))
			}
		}
	}

	ts := &models.ToolSet{
		Name:               req.Name,
		Description:        description,
		OwnerWallet:        ownerWallet,
		BaseURL:            strings.TrimRight(req.BaseURL, "/"),
		SpecURL:            req.SpecURL,
		SpecJSON:           string(specBytes),
		AuthType:           authType,
		AuthLocation:       authLocation,
		AuthParamName:      req.AuthParamName,
		CredentialEnc:      credentialEnc,
		Visibility:         "private",
		SpendCost:          spendCost,
		DailyCreditQuota:   dailyQuota,
		MonthlyCreditQuota: monthlyQuota,
		Status:             "active",
		RevisionID:         1,
	}

	var defs []models.ToolDef
	err = database.DB.Transaction(func(tx *gorm.DB) error {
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
		defs = make([]models.ToolDef, 0, len(doc.Tools))
		for _, t := range doc.Tools {
			schema, err := openapi.MarshalSchema(t.InputSchema)
			if err != nil {
				return err
			}
			defs = append(defs, models.ToolDef{
				ToolSetID:    ts.ID,
				Name:         t.Name,
				Description:  t.Description,
				HTTPMethod:   t.HTTPMethod,
				PathTemplate: t.PathTemplate,
				InputSchema:  schema,
				Status:       "active",
			})
		}
		return tx.Create(&defs).Error
	})
	if err != nil {
		return nil, nil, nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, defs, warnings, nil
}

// fetchSpec downloads a spec document, SSRF-guarded and size-capped.
func (s *Service) fetchSpec(specURL string) ([]byte, error) {
	body, err := s.guard.Fetch(s.http, specURL, specFetchLimit)
	if err != nil {
		return nil, fmt.Errorf("fetch spec: %w", err)
	}
	return body, nil
}

// ListToolSets returns published toolsets plus the caller's own (wallet may be
// empty for anonymous browsing). Thin wrapper over VisibleToolSets, which owns
// the visibility rule (authority.go); kept for backward compatibility.
func (s *Service) ListToolSets(wallet string) ([]models.ToolSet, error) {
	if wallet == "" {
		data, err := s.cachex.GetOrLoad(context.Background(), "mcpbridge-toolsets", "visibility=published", 60*time.Second, func(context.Context) ([]byte, bool, error) {
			sets, err := s.VisibleToolSets("")
			if err != nil {
				return nil, false, err
			}
			encoded, err := json.Marshal(sets)
			return encoded, err == nil, err
		})
		if err != nil {
			return nil, err
		}
		var sets []models.ToolSet
		if err := json.Unmarshal(data, &sets); err != nil {
			return nil, err
		}
		return sets, nil
	}
	return s.VisibleToolSets(wallet)
}

// GetBySlug loads a toolset and its tool definitions. Private toolsets are
// visible only to their owner (or admin via the handler).
func (s *Service) GetBySlug(slug string) (*models.ToolSet, []models.ToolDef, error) {
	var ts models.ToolSet
	if err := database.DB.Where("slug = ?", slug).First(&ts).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	var defs []models.ToolDef
	if err := database.DB.Where("tool_set_id = ?", ts.ID).Order("id").Find(&defs).Error; err != nil {
		return nil, nil, err
	}
	return &ts, defs, nil
}

// Publish flips a toolset to published. Only the owner (or admin — checked by
// the handler) may publish.
func (s *Service) Publish(wallet, slug string, isAdmin bool) (*models.ToolSet, error) {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	if ts.OwnerWallet != wallet && !isAdmin {
		return nil, ErrForbidden
	}
	if err := database.DB.Model(ts).Update("visibility", "published").Error; err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, nil
}

// UpdateCredential re-encrypts and stores a new upstream credential (and
// optionally new auth metadata). Owner-only — even admins can't read or
// replace someone else's secret.
func (s *Service) UpdateCredential(wallet, slug, credential, authType, authLocation, authParamName string) error {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return err
	}
	if ts.OwnerWallet != wallet {
		return ErrForbidden
	}
	updates := map[string]any{}
	if credential != "" {
		enc, err := pkgcrypto.Encrypt(credential, s.encKey)
		if err != nil {
			return fmt.Errorf("credential encryption unavailable: %w", err)
		}
		updates["credential_enc"] = enc
	}
	if authType != "" {
		updates["auth_type"] = authType
	}
	if authLocation != "" {
		updates["auth_location"] = authLocation
	}
	if authParamName != "" {
		updates["auth_param_name"] = authParamName
	}
	if len(updates) == 0 {
		return nil
	}
	if err := database.DB.Model(ts).Updates(updates).Error; err != nil {
		return err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return nil
}

// UpdateQuota sets the per-period credit budget caps (owner or admin). A nil
// pointer leaves that cap unchanged; 0 means unlimited. Returns the updated
// toolset. Uses a column map so the BeforeUpdate revision bump still fires.
func (s *Service) UpdateQuota(wallet, slug string, daily, monthly *int64, isAdmin bool) (*models.ToolSet, error) {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	if ts.OwnerWallet != wallet && !isAdmin {
		return nil, ErrForbidden
	}
	updates := map[string]any{}
	if daily != nil && *daily >= 0 {
		updates["daily_credit_quota"] = *daily
	}
	if monthly != nil && *monthly >= 0 {
		updates["monthly_credit_quota"] = *monthly
	}
	if len(updates) == 0 {
		return ts, nil
	}
	if err := database.DB.Model(ts).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, nil
}

// SetDefault marks or unmarks a toolset as a platform default (admin-only —
// the caller passing isAdmin=false always fails, regardless of ownership,
// unlike UpdateQuota/DeleteToolSet's owner-or-admin rule). Marking a toolset
// default also force-publishes it: a default that's invisible to everyone
// else would be meaningless, and authority.go's resolver only grants
// implicit access through canSeeToolSet's existing published/owner check.
func (s *Service) SetDefault(wallet, slug string, isDefault bool, isAdmin bool) (*models.ToolSet, error) {
	if !isAdmin {
		return nil, ErrForbidden
	}
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{"is_default": isDefault}
	if isDefault && ts.Visibility != "published" {
		updates["visibility"] = "published"
	}
	if err := database.DB.Model(ts).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, nil
}

// DeleteToolSet removes a toolset and its tool defs (owner or admin).
func (s *Service) DeleteToolSet(wallet, slug string, isAdmin bool) error {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return err
	}
	if ts.OwnerWallet != wallet && !isAdmin {
		return ErrForbidden
	}
	// An embassy toolset lives and dies with its McpBase (embassy_toolset.go);
	// deleting it here would only be recreated by the next sync.
	if ts.McpBaseID != nil {
		return ErrManagedByBase
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tool_set_id = ?", ts.ID).Delete(&models.ToolDef{}).Error; err != nil {
			return err
		}
		return tx.Delete(ts).Error
	})
	if err != nil {
		return err
	}
	// A stdio toolset owns a live sandbox container; tear it down now rather
	// than leaving it to the runner's idle sweep.
	s.DropStdioSession(context.Background(), ts)
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return nil
}
