// Toolsets backed by an organisation's own Embassy node.

package embassy

// embassy_toolset.go makes every registered McpBase ("elçilik" node) a
// first-class ToolSet of Kind=="embassy" (E9 #13). The node already speaks
// MCP, so execution is exactly the native_mcp path (callNativeMCP — same
// quota, spend gate, credential and audit tail); what differs is ownership:
// the row is created, updated and removed by the McpBase registration in
// mcpbase-service, through the ToolSetSync bridge interface that *Service
// satisfies structurally (mcpbase never imports this package; embassysvc
// wires it).
//
// ToolSet.CredentialEnc is the single source of truth for the node token.
// McpBase.AuthTokenEnc is legacy: it is only read here as the migration source
// (SyncBase with an empty token on a row that has no credential yet).

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// KindEmbassy is a ToolSet whose upstream is a registered on-prem embassy
// node's MCP endpoint (McpBase.McpURL). Executes like KindNativeMCP.
const KindEmbassy = "embassy"

// ErrManagedByBase refuses /toolsets operations that would desync an embassy
// toolset from the McpBase that owns it (delete the base instead).
var ErrManagedByBase = errors.New("embassy: this toolset is managed by its MCP base; change or delete the base instead")

// nodeAuthHeader is the header an embassy node's token travels in: the
// base's AuthHeader, or Authorization (what cmd/mcpbase checks) when unset.
// The token is sent verbatim, so a bearer node token is stored as given.
func nodeAuthHeader(h string) string {
	if h = strings.TrimSpace(h); h != "" {
		return h
	}
	return defaultAuthHeader
}

// isMCPKind reports whether ts is reached over MCP JSON-RPC (remote).
func isMCPKind(kind string) bool { return kind == KindNativeMCP || kind == KindEmbassy }

// EmbassyToolSet returns the toolset linked to an McpBase (nil when none).
func (s *Service) EmbassyToolSet(baseID uint) (*models.ToolSet, error) {
	var ts models.ToolSet
	err := database.DB.Where("mcp_base_id = ?", baseID).First(&ts).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ts, nil
}

// SyncBase creates or updates the Kind=="embassy" ToolSet for base. Phase 1
// (DB only) upserts the row and its credential, so the token is durable even
// when the node is unreachable. Phase 2 (introspect=true) runs tools/list and
// reconciles ToolDefs through the same path as ResyncMCP. A phase 2 failure
// is returned but leaves phase 1 committed — the caller logs it and the next
// /check or update retries.
//
// token semantics mirror McpBase updates: "" keeps the stored credential (and,
// on a row with none, migrates the legacy McpBase.AuthTokenEnc); a non-empty
// value replaces it. Idempotent: re-running with the same input writes nothing.
func (s *Service) SyncBase(ctx context.Context, base *models.McpBase, token string, introspect bool) error {
	if database.DB == nil {
		return errors.New("database not ready")
	}
	if base == nil || base.ID == 0 {
		return errors.New("sync: base has no id")
	}
	ts, err := s.upsertEmbassyToolSet(base, token)
	if err != nil {
		return fmt.Errorf("sync base %d: %w", base.ID, err)
	}
	if !introspect {
		return nil
	}
	if _, _, err := s.resyncMCPTools(ctx, ts); err != nil {
		return fmt.Errorf("sync base %d tools: %w", base.ID, err)
	}
	return nil
}

// upsertEmbassyToolSet is SyncBase's DB-only phase.
func (s *Service) upsertEmbassyToolSet(base *models.McpBase, token string) (*models.ToolSet, error) {
	mcpURL := strings.TrimSpace(base.McpURL)
	var out *models.ToolSet
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var ts models.ToolSet
		err := tx.Where("mcp_base_id = ?", base.ID).First(&ts).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Adopt a native_mcp toolset the owner already imported against the
			// same node, so the node is not listed twice in /toolsets. Its slug,
			// grants, allow-list and call history carry over.
			err = tx.Where("owner_wallet = ? AND kind = ? AND mcp_url = ? AND mcp_base_id IS NULL",
				base.OwnerWallet, KindNativeMCP, mcpURL).Order("id").First(&ts).Error
			if err == nil {
				log.Printf("[embassy] adopting native_mcp toolset %s for mcp base %d", ts.Slug, base.ID)
			}
		}
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			created, cerr := s.createEmbassyToolSet(tx, base, mcpURL, token)
			out = created
			return cerr
		case err != nil:
			return err
		}

		updates := map[string]any{}
		setIf := func(col string, cur, want any) {
			if cur != want {
				updates[col] = want
			}
		}
		baseID := base.ID
		if ts.McpBaseID == nil || *ts.McpBaseID != base.ID {
			updates["mcp_base_id"] = &baseID
		}
		setIf("kind", ts.Kind, KindEmbassy)
		setIf("name", ts.Name, strings.TrimSpace(base.Name))
		setIf("mcp_url", ts.McpURL, mcpURL)
		setIf("base_url", ts.BaseURL, mcpURL)
		if ts.McpURL != mcpURL {
			// A moved node may speak a different transport; re-detect.
			setIf("mcp_transport", ts.McpTransport, "")
		}
		if ts.AuthType != AuthTypeOAuthRefresh {
			cred, cerr := s.embassyCredential(&ts, base, token)
			if cerr != nil {
				return cerr
			}
			if cred != "" {
				updates["credential_enc"] = cred
			}
			hasCred := ts.CredentialEnc != "" || cred != ""
			if hasCred {
				setIf("auth_type", ts.AuthType, "api_key")
				setIf("auth_location", ts.AuthLocation, "header")
				setIf("auth_param_name", ts.AuthParamName, nodeAuthHeader(base.AuthHeader))
			}
		}
		if len(updates) > 0 {
			if err := tx.Model(&ts).Updates(updates).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", ts.ID).First(&ts).Error; err != nil {
				return err
			}
		}
		out = &ts
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return out, nil
}

// embassyCredential returns a NEW ciphertext to store, or "" to keep what the
// row has. An explicit token always wins; otherwise a row without a credential
// takes over the legacy McpBase.AuthTokenEnc, re-validated by decrypting it
// with the same key (both columns use the TOOLSET_ENCRYPTION_KEY envelope).
func (s *Service) embassyCredential(ts *models.ToolSet, base *models.McpBase, token string) (string, error) {
	if token != "" {
		enc, err := pkgcrypto.Encrypt(token, s.encKey)
		if err != nil {
			return "", fmt.Errorf("credential encryption unavailable: %w", err)
		}
		return enc, nil
	}
	if ts.CredentialEnc != "" || base.AuthTokenEnc == "" {
		return "", nil
	}
	if _, err := pkgcrypto.Decrypt(base.AuthTokenEnc, s.encKey); err != nil {
		// Never log the ciphertext or the plaintext — only the row id.
		return "", fmt.Errorf("legacy auth token of mcp base %d is undecryptable (key changed?)", base.ID)
	}
	// Same key, same envelope: the ciphertext moves as is.
	return base.AuthTokenEnc, nil
}

// createEmbassyToolSet inserts a fresh embassy toolset (private, owner = base
// owner, SpendCost 1 like a native_mcp import). Tools arrive in phase 2.
func (s *Service) createEmbassyToolSet(tx *gorm.DB, base *models.McpBase, mcpURL, token string) (*models.ToolSet, error) {
	baseID := base.ID
	ts := &models.ToolSet{
		Name:         strings.TrimSpace(base.Name),
		Description:  "Embassy node: " + strings.TrimSpace(base.Name),
		OwnerWallet:  base.OwnerWallet,
		BaseURL:      mcpURL,
		Kind:         KindEmbassy,
		McpURL:       mcpURL,
		McpBaseID:    &baseID,
		AuthType:     "none",
		AuthLocation: "header",
		Visibility:   "private",
		SpendCost:    1,
		Status:       "active",
		RevisionID:   1,
	}
	cred, err := s.embassyCredential(ts, base, token)
	if err != nil {
		return nil, err
	}
	if cred != "" {
		ts.CredentialEnc = cred
		ts.AuthType = "api_key"
		ts.AuthParamName = nodeAuthHeader(base.AuthHeader)
	}
	slug, err := uniqueSlug(tx, base.Name)
	if err != nil {
		return nil, err
	}
	ts.Slug = slug
	if err := tx.Create(ts).Error; err != nil {
		return nil, err
	}
	return ts, nil
}

// uniqueSlug derives a free lower-kebab slug from name ("-2", "-3", ...).
func uniqueSlug(tx *gorm.DB, name string) (string, error) {
	base := slugify(name)
	slug := base
	for i := 2; ; i++ {
		var count int64
		if err := tx.Model(&models.ToolSet{}).Where("slug = ?", slug).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

// RemoveBase deletes the embassy toolset of a removed McpBase (and its tool
// defs). Missing is success, so the call is idempotent.
func (s *Service) RemoveBase(ctx context.Context, baseID uint) error {
	if database.DB == nil {
		return errors.New("database not ready")
	}
	ts, err := s.EmbassyToolSet(baseID)
	if err != nil || ts == nil {
		return err
	}
	err = database.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tool_set_id = ?", ts.ID).Delete(&models.ToolDef{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tool_set_id = ?", ts.ID).Delete(&models.AgentToolSetGrant{}).Error; err != nil {
			return err
		}
		return tx.Delete(ts).Error
	})
	if err != nil {
		return err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return nil
}

// mcpCredential resolves the header + value an MCP-kind toolset presents to
// its upstream (static credential or refreshed OAuth token). Shared by the
// executor and resync so the two cannot disagree.
func (s *Service) mcpCredential(ctx context.Context, ts *models.ToolSet) (header, token string, err error) {
	if ts.AuthType == AuthTypeOAuthRefresh {
		tok, err := s.ensureAccessToken(ctx, ts)
		if err != nil {
			return "", "", err
		}
		return defaultAuthHeader, "Bearer " + tok, nil
	}
	if ts.AuthType == "" || ts.AuthType == "none" || ts.CredentialEnc == "" {
		return "", "", nil
	}
	cred, err := pkgcrypto.Decrypt(ts.CredentialEnc, s.encKey)
	if err != nil {
		return "", "", fmt.Errorf("credential decrypt failed (key changed?): %w", err)
	}
	header = ts.AuthParamName
	if header == "" {
		header = defaultAuthHeader
	}
	return header, cred, nil
}

// resyncMCPTools re-reads tools/list for an MCP-kind toolset and reconciles
// its ToolDefs (see ResyncMCP for the rules).
func (s *Service) resyncMCPTools(ctx context.Context, ts *models.ToolSet) (added, deactivated int, err error) {
	var defs []models.ToolDef
	if err := database.DB.Where("tool_set_id = ?", ts.ID).Order("id").Find(&defs).Error; err != nil {
		return 0, 0, err
	}
	header, token, err := s.mcpCredential(ctx, ts)
	if err != nil {
		return 0, 0, err
	}
	endpoint := ts.McpURL
	if endpoint == "" {
		endpoint = ts.BaseURL
	}
	profile, err := s.IntrospectMCP(ctx, endpoint, header, token)
	if err != nil {
		return 0, 0, err
	}
	added, deactivated, err = reconcileMCPTools(ts, defs, profile)
	if err != nil {
		return 0, 0, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return added, deactivated, nil
}

// reconcileMCPTools applies one tools/list snapshot to the stored ToolDefs in
// a single transaction.
func reconcileMCPTools(ts *models.ToolSet, defs []models.ToolDef, profile *mcp.ServerProfile) (added, deactivated int, err error) {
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
				if cur.Description == t.Description && cur.InputSchema == schema && cur.Status == "active" {
					continue
				}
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
	return added, deactivated, err
}
