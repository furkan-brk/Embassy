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
	"github.com/agenttale/shared/pkg/mcp"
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

// mcpAuthHeader picks the header carrying the upstream token: the caller's
// choice, or Authorization when a token was given without a header name.
func mcpAuthHeader(authParamName, authToken string) string {
	h := strings.TrimSpace(authParamName)
	if h == "" && authToken != "" {
		h = defaultAuthHeader
	}
	return h
}

// IntrospectMCP runs the SSRF-guarded initialize + tools/list handshake against
// an upstream MCP server and returns its profile — including the transport that
// auto-detection actually resolved, which the caller persists so later calls
// skip the trial-and-error. Writes nothing: this is the shared read half of
// ImportFromMCP, ResyncMCP, and the import dry-run preview.
func (s *Service) IntrospectMCP(ctx context.Context, mcpURL, authParamName, authToken string) (*mcp.ServerProfile, error) {
	mcpURL = strings.TrimSpace(mcpURL)
	if mcpURL == "" {
		return nil, fmt.Errorf("mcp_url is required")
	}
	if err := s.guard.Check(mcpURL); err != nil {
		return nil, fmt.Errorf("mcp_url rejected: %w", err)
	}
	profile, err := s.mcpc.IntrospectWithTransport(ctx, mcpURL,
		mcpAuthHeader(authParamName, authToken), authToken, mcp.TransportAuto)
	if err != nil {
		return nil, fmt.Errorf("mcp introspect: %w", err)
	}
	if len(profile.Tools) == 0 {
		return nil, fmt.Errorf("upstream MCP server exposes no tools")
	}
	return profile, nil
}

// MCPOAuthConfig carries the hand-entered, NON-INTERACTIVE OAuth credentials
// for an import: the admin already holds a long-lived refresh token for the
// upstream (service-to-service provisioning). There is no authorization-code /
// consent flow — see oauth.go.
type MCPOAuthConfig struct {
	TokenEndpoint string
	ClientID      string
	ClientSecret  string
	RefreshToken  string
}

// filled reports whether the caller actually supplied OAuth credentials.
func (o *MCPOAuthConfig) filled() bool {
	return o != nil && (strings.TrimSpace(o.TokenEndpoint) != "" ||
		strings.TrimSpace(o.ClientID) != "" ||
		strings.TrimSpace(o.ClientSecret) != "" ||
		strings.TrimSpace(o.RefreshToken) != "")
}

// prepareOAuth encrypts the supplied OAuth secrets onto a scratch ToolSet and
// performs the first refresh, so an import fails loudly when the token endpoint
// is unreachable or the refresh token is already dead — before any row is
// written and before the tools/list handshake, which needs the access token.
func (s *Service) prepareOAuth(ctx context.Context, o *MCPOAuthConfig, slugHint string) (*models.ToolSet, string, error) {
	if strings.TrimSpace(o.TokenEndpoint) == "" {
		return nil, "", fmt.Errorf("token_endpoint is required for oauth toolsets")
	}
	if strings.TrimSpace(o.RefreshToken) == "" {
		return nil, "", fmt.Errorf("refresh_token is required for oauth toolsets")
	}
	scratch := &models.ToolSet{
		Slug:          "import:" + slugHint,
		TokenEndpoint: strings.TrimSpace(o.TokenEndpoint),
	}
	var err error
	if scratch.RefreshTokenEnc, err = pkgcrypto.Encrypt(strings.TrimSpace(o.RefreshToken), s.encKey); err != nil {
		return nil, "", fmt.Errorf("credential encryption unavailable: %w", err)
	}
	if v := strings.TrimSpace(o.ClientID); v != "" {
		if scratch.ClientIDEnc, err = pkgcrypto.Encrypt(v, s.encKey); err != nil {
			return nil, "", fmt.Errorf("credential encryption unavailable: %w", err)
		}
	}
	if v := strings.TrimSpace(o.ClientSecret); v != "" {
		if scratch.ClientSecretEnc, err = pkgcrypto.Encrypt(v, s.encKey); err != nil {
			return nil, "", fmt.Errorf("credential encryption unavailable: %w", err)
		}
	}
	token, err := s.ensureAccessToken(ctx, scratch)
	if err != nil {
		return nil, "", err
	}
	return scratch, token, nil
}

// ImportFromMCP creates a native_mcp ToolSet from an upstream MCP server: the
// initialize + tools/list handshake runs behind the SSRF guard, and every
// returned tool is persisted as a ToolDef with its schema verbatim. authToken is
// sent as the value of the authParamName header (defaulting to Authorization) on
// every upstream call — verbatim, so a bearer token must be passed as
// "Bearer <token>" — and is AES-GCM encrypted at rest. enabledTools, when
// non-empty, is stored as an allow-list; empty means every tool is callable.
//
// oauth, when supplied, replaces the static authToken with the non-interactive
// refresh-token flow (oauth.go): the secrets are encrypted, a first refresh is
// performed up front — so a bad token endpoint or dead refresh token fails the
// import rather than every later call — and the resulting access token carries
// the tools/list handshake.
func (s *Service) ImportFromMCP(ctx context.Context, ownerWallet, name, description, mcpURL, authParamName, authToken string, enabledTools []string, oauth *MCPOAuthConfig) (*models.ToolSet, error) {
	mcpURL = strings.TrimSpace(mcpURL)

	var (
		oauthTS *models.ToolSet
		err     error
	)
	if oauth.filled() {
		if strings.TrimSpace(authToken) != "" {
			return nil, fmt.Errorf("auth_token and oauth credentials are mutually exclusive")
		}
		var accessToken string
		oauthTS, accessToken, err = s.prepareOAuth(ctx, oauth, slugify(name))
		if err != nil {
			return nil, err
		}
		// The handshake goes out with the freshly minted access token.
		authParamName = defaultAuthHeader
		authToken = "Bearer " + accessToken
	}

	profile, err := s.IntrospectMCP(ctx, mcpURL, authParamName, authToken)
	if err != nil {
		return nil, err
	}

	authHeader := mcpAuthHeader(authParamName, authToken)

	authType := "none"
	credentialEnc := ""
	switch {
	case oauthTS != nil:
		authType = AuthTypeOAuthRefresh
	case authToken != "":
		credentialEnc, err = pkgcrypto.Encrypt(authToken, s.encKey)
		if err != nil {
			return nil, fmt.Errorf("credential encryption unavailable: %w", err)
		}
		authType = "api_key"
	}

	enabledJSON, err := marshalEnabledTools(enabledTools)
	if err != nil {
		return nil, err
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
		McpTransport:  profile.Transport,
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
	if oauthTS != nil {
		// Carry over the encrypted secrets and the access token minted above,
		// so the first tool call needs no second round-trip.
		ts.TokenEndpoint = oauthTS.TokenEndpoint
		ts.ClientIDEnc = oauthTS.ClientIDEnc
		ts.ClientSecretEnc = oauthTS.ClientSecretEnc
		ts.RefreshTokenEnc = oauthTS.RefreshTokenEnc
		ts.AccessTokenEnc = oauthTS.AccessTokenEnc
		ts.AccessTokenExpiresAt = oauthTS.AccessTokenExpiresAt
		ts.AuthParamName = defaultAuthHeader
		ts.CredentialEnc = ""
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
	s.bustToolsetCaches()
	return ts, nil
}

// ResyncMCP re-runs tools/list against a native_mcp toolset's upstream and
// reconciles the stored ToolDefs with it, in one transaction:
//
//   - a tool that appeared upstream is inserted as active;
//   - a tool that is still there has its description/schema refreshed;
//   - a tool that vanished upstream is marked Status="inactive" and is NEVER
//     deleted — call logs, grants and allow-lists reference it by name, and a
//     transient upstream outage must not destroy that history. It reactivates
//     on the next resync that sees it again.
//
// Owner-only, mirroring UpdateCredential: a resync speaks to the upstream with
// the owner's credential.
func (s *Service) ResyncMCP(wallet, slug string) (added, deactivated int, err error) {
	ts, defs, err := s.GetBySlug(slug)
	if err != nil {
		return 0, 0, err
	}
	if ts.OwnerWallet != wallet {
		return 0, 0, ErrForbidden
	}
	if ts.Kind != KindNativeMCP {
		return 0, 0, fmt.Errorf("resync applies to native_mcp toolsets only (kind=%q)", ts.Kind)
	}

	authToken := ""
	if ts.AuthType == AuthTypeOAuthRefresh {
		tok, oerr := s.ensureAccessToken(context.Background(), ts)
		if oerr != nil {
			return 0, 0, oerr
		}
		authToken = "Bearer " + tok
	} else if ts.AuthType != "" && ts.AuthType != "none" && ts.CredentialEnc != "" {
		cred, derr := pkgcrypto.Decrypt(ts.CredentialEnc, s.encKey)
		if derr != nil {
			return 0, 0, fmt.Errorf("credential decrypt failed (key changed?): %w", derr)
		}
		authToken = cred
	}

	endpoint := ts.McpURL
	if endpoint == "" {
		endpoint = ts.BaseURL
	}
	profile, err := s.IntrospectMCP(context.Background(), endpoint, ts.AuthParamName, authToken)
	if err != nil {
		return 0, 0, err
	}

	existing := make(map[string]models.ToolDef, len(defs))
	for _, d := range defs {
		existing[d.Name] = d
	}
	upstream := make(map[string]bool, len(profile.Tools))

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		for _, t := range profile.Tools {
			upstream[t.Name] = true
			schema := strings.TrimSpace(string(t.InputSchema))
			if schema == "" || schema == "null" {
				schema = emptyInputSchema
			}
			if cur, ok := existing[t.Name]; ok {
				if err := tx.Model(&models.ToolDef{}).Where("id = ?", cur.ID).
					Updates(map[string]any{
						"description":  t.Description,
						"input_schema": schema,
						"status":       "active",
					}).Error; err != nil {
					return err
				}
				continue
			}
			if err := tx.Create(&models.ToolDef{
				ToolSetID:   ts.ID,
				Name:        t.Name,
				Description: t.Description,
				InputSchema: schema,
				Status:      "active",
			}).Error; err != nil {
				return err
			}
			added++
		}
		for _, d := range defs {
			if upstream[d.Name] || d.Status == "inactive" {
				continue
			}
			if err := tx.Model(&models.ToolDef{}).Where("id = ?", d.ID).
				Update("status", "inactive").Error; err != nil {
				return err
			}
			deactivated++
		}
		// Pin whatever transport this handshake actually resolved.
		if profile.Transport != "" && profile.Transport != ts.McpTransport {
			if err := tx.Model(&models.ToolSet{}).Where("id = ?", ts.ID).
				Update("mcp_transport", profile.Transport).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return added, deactivated, nil
}

// UpdateEnabledTools replaces the toolset-level allow-list (owner only). An
// empty/nil list clears the restriction — every tool becomes callable again,
// matching the "absent means all" rule in toolEnabled.
func (s *Service) UpdateEnabledTools(wallet, slug string, tools []string) error {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return err
	}
	if ts.OwnerWallet != wallet {
		return ErrForbidden
	}
	var raw models.EnabledToolsJSON
	if len(tools) > 0 {
		b, merr := json.Marshal(tools)
		if merr != nil {
			return merr
		}
		raw = models.EnabledToolsJSON(b)
	}
	if err := database.DB.Model(ts).Updates(map[string]any{"enabled_tools": raw}).Error; err != nil {
		return err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return nil
}

// marshalEnabledTools renders an allow-list for storage. An empty list yields
// the zero value, which every reader treats as "all tools enabled".
func marshalEnabledTools(tools []string) (models.EnabledToolsJSON, error) {
	if len(tools) == 0 {
		return "", nil
	}
	b, err := json.Marshal(tools)
	if err != nil {
		return "", err
	}
	return models.EnabledToolsJSON(b), nil
}

// toolEnabled reports whether toolName may be called on ts. An empty/absent
// EnabledTools allow-list means every tool is enabled — the pre-existing
// behaviour for openapi toolsets, kept as the default here.
func toolEnabled(ts *models.ToolSet, toolName string) bool {
	if len(ts.EnabledTools) == 0 {
		return true
	}
	var names []string
	if err := json.Unmarshal([]byte(ts.EnabledTools), &names); err != nil || len(names) == 0 {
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
