// Keeps a node's toolset in embassy-service in step with the registry.

package mcpbase

// toolset_sync.go keeps every McpBase mirrored as a Kind=="embassy" ToolSet
// (E9 #13), so a registered node is callable through the platform's ordinary
// toolset path (/mcp/:slug, agent grants, quota, spend gate) without a
// second registration. The ToolSet side is owned by embassy-service and
// reached only through the ToolSetSync bridge interface: in-process
// (*embassy.Service satisfies it structurally, wired in cmd/embassysvc) or
// over HTTP (HTTPToolSetSync → POST /internal/embassy-sync) for a deployment
// that hosts this package without embassy-service in the same process.
//
// The node token's single source of truth is the linked ToolSet's
// CredentialEnc. McpBase.AuthTokenEnc is legacy: it is written only when no
// sync is wired or a sync failed before the credential was persisted (so the
// token is never lost), and read only as the migration source.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	appcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// syncTimeout bounds one sync (the tools/list half talks to the node).
const syncTimeout = 20 * time.Second

// ToolSetSync mirrors McpBase rows into embassy-service's toolset registry.
// SyncBase must be idempotent; token "" keeps the stored credential (and
// migrates the legacy AuthTokenEnc on a toolset that has none); introspect
// also refreshes the tool list from the node.
type ToolSetSync interface {
	SyncBase(ctx context.Context, base *models.McpBase, token string, introspect bool) error
	RemoveBase(ctx context.Context, baseID uint) error
}

// SetToolSetSync wires the toolset mirror. nil (the default) keeps the
// pre-E9 #13 behaviour: the token stays in McpBase.AuthTokenEnc.
func (s *Service) SetToolSetSync(t ToolSetSync) { s.toolsets = t }

// syncToolSet runs one sync and reports success. A failure never fails the
// caller's operation: it is logged (base id only — never the token) and the
// next /check or update retries.
func (s *Service) syncToolSet(ctx context.Context, base *models.McpBase, token string, introspect bool) bool {
	if s.toolsets == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	if err := s.toolsets.SyncBase(ctx, base, token, introspect); err != nil {
		log.Printf("[mcpbase] toolset sync for base %d failed (will retry on next check/update): %v", base.ID, err)
		return false
	}
	return true
}

// persistTokenFallback keeps a new token durable when no sync is wired or the
// sync failed before the linked toolset holds a credential.
func (s *Service) persistTokenFallback(ctx context.Context, base *models.McpBase, token string) error {
	if token == "" {
		return nil
	}
	if s.toolsets != nil {
		if ts, err := s.linkedToolSet(ctx, base.ID); err == nil && ts != nil && ts.CredentialEnc != "" {
			return nil
		}
	}
	enc, err := appcrypto.Encrypt(token, s.encKey)
	if err != nil {
		return fmt.Errorf("encrypt auth token: %w", err)
	}
	base.AuthTokenEnc = enc
	return s.gdb().WithContext(ctx).Model(&models.McpBase{}).Where("id = ?", base.ID).
		Update("auth_token_enc", enc).Error
}

// linkedToolSet loads the Kind=="embassy" toolset of a base (nil when none).
// Both modules share the DB through shared/pkg/models; this is a read only.
func (s *Service) linkedToolSet(ctx context.Context, baseID uint) (*models.ToolSet, error) {
	var ts models.ToolSet
	err := s.gdb().WithContext(ctx).Where("mcp_base_id = ?", baseID).First(&ts).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ts, nil
}

// nodeToken returns the decrypted node token for introspection / proxy calls:
// the linked toolset's credential, else (migration window: no toolset or one
// without a credential yet) the legacy McpBase.AuthTokenEnc.
func (s *Service) nodeToken(ctx context.Context, base *models.McpBase) (string, error) {
	ts, err := s.linkedToolSet(ctx, base.ID)
	if err != nil {
		return "", err
	}
	enc := ""
	switch {
	case ts != nil && ts.CredentialEnc != "":
		enc = ts.CredentialEnc
	default:
		enc = base.AuthTokenEnc
	}
	if enc == "" {
		return "", nil
	}
	dec, err := appcrypto.Decrypt(enc, s.encKey)
	if err != nil {
		return "", fmt.Errorf("decrypt auth token: %w", err)
	}
	return dec, nil
}

// annotateToolSets fills the response-only ToolSetSlug/ToolSetSynced fields.
// Synced means the linked toolset exists AND holds at least one active tool —
// ToolSet.Status is not used because the hourly health pass rewrites it.
func (s *Service) annotateToolSets(ctx context.Context, bases []models.McpBase) {
	if len(bases) == 0 {
		return
	}
	ids := make([]uint, 0, len(bases))
	for _, b := range bases {
		ids = append(ids, b.ID)
	}
	var sets []models.ToolSet
	if err := s.gdb().WithContext(ctx).Where("mcp_base_id IN ?", ids).Find(&sets).Error; err != nil {
		return
	}
	byBase := map[uint]models.ToolSet{}
	setIDs := make([]uint, 0, len(sets))
	for _, ts := range sets {
		if ts.McpBaseID != nil {
			byBase[*ts.McpBaseID] = ts
			setIDs = append(setIDs, ts.ID)
		}
	}
	active := map[uint]bool{}
	if len(setIDs) > 0 {
		var withTools []uint
		s.gdb().WithContext(ctx).Model(&models.ToolDef{}).
			Where("tool_set_id IN ? AND status = ?", setIDs, "active").
			Distinct("tool_set_id").Pluck("tool_set_id", &withTools)
		for _, id := range withTools {
			active[id] = true
		}
	}
	for i := range bases {
		if ts, ok := byBase[bases[i].ID]; ok {
			bases[i].ToolSetSlug = ts.Slug
			bases[i].ToolSetSynced = active[ts.ID]
		}
	}
}

// activeToolNames lists the linked toolset's active tool names in import
// order — the single tool list the API rebuilds profile.endpoints from.
func (s *Service) activeToolNames(ctx context.Context, baseID uint) ([]string, error) {
	ts, err := s.linkedToolSet(ctx, baseID)
	if err != nil || ts == nil {
		return nil, err
	}
	var names []string
	err = s.gdb().WithContext(ctx).Model(&models.ToolDef{}).
		Where("tool_set_id = ? AND status = ?", ts.ID, "active").
		Order("id").Pluck("name", &names).Error
	return names, err
}

// BackfillToolSets is the idempotent E9 #13 data migration, run once at
// startup after Migrate: every McpBase gets its Kind=="embassy" toolset and
// its legacy AuthTokenEnc moves into ToolSet.CredentialEnc (DB only — no node
// is contacted; tools arrive on the next /check). Toolsets whose base is gone
// are removed. Per-row failures are logged and skipped, never fatal. Running
// it twice changes nothing.
func (s *Service) BackfillToolSets(ctx context.Context) (synced, failed int) {
	if s.toolsets == nil || s.gdb() == nil {
		return 0, 0
	}
	var bases []models.McpBase
	if err := s.gdb().WithContext(ctx).Order("id").Find(&bases).Error; err != nil {
		log.Printf("[mcpbase] toolset backfill: list bases failed: %v", err)
		return 0, 0
	}
	for i := range bases {
		if err := s.toolsets.SyncBase(ctx, &bases[i], "", false); err != nil {
			failed++
			log.Printf("[mcpbase] toolset backfill: base %d skipped: %v", bases[i].ID, err)
			continue
		}
		synced++
	}

	var orphans []uint
	s.gdb().WithContext(ctx).Model(&models.ToolSet{}).
		Where("mcp_base_id IS NOT NULL AND mcp_base_id NOT IN (?)",
			s.gdb().Model(&models.McpBase{}).Select("id")).
		Pluck("mcp_base_id", &orphans)
	for _, id := range orphans {
		if err := s.toolsets.RemoveBase(ctx, id); err != nil {
			log.Printf("[mcpbase] toolset backfill: orphan toolset of base %d not removed: %v", id, err)
		}
	}
	if synced+failed > 0 {
		log.Printf("[mcpbase] toolset backfill: %d base(s) synced, %d failed, %d orphan(s)", synced, failed, len(orphans))
	}
	return synced, failed
}

// HTTPToolSetSync is the split-mode ToolSetSync over embassy-service's
// /internal/embassy-sync routes (shared internal service token).
type HTTPToolSetSync struct {
	client *httputil.ServiceClient
}

// NewHTTPToolSetSync builds the adapter against embassy-service's base URL.
func NewHTTPToolSetSync(embassyServiceURL string) *HTTPToolSetSync {
	return &HTTPToolSetSync{client: httputil.NewServiceClientWithTimeout(embassyServiceURL, syncTimeout)}
}

// embassySyncRequest mirrors embassy.EmbassySyncRequest (wire contract; this
// package must not import embassy-service's service package).
type embassySyncRequest struct {
	BaseID         uint   `json:"base_id"`
	OwnerWallet    string `json:"owner_wallet"`
	Name           string `json:"name"`
	McpURL         string `json:"mcp_url"`
	AuthHeader     string `json:"auth_header"`
	LegacyTokenEnc string `json:"legacy_token_enc,omitempty"`
	Token          string `json:"token,omitempty"`
	Introspect     bool   `json:"introspect"`
}

// SyncBase implements ToolSetSync.
func (h *HTTPToolSetSync) SyncBase(ctx context.Context, base *models.McpBase, token string, introspect bool) error {
	var resp struct {
		Synced bool `json:"synced"`
	}
	return h.client.Post(ctx, "/internal/embassy-sync", embassySyncRequest{
		BaseID:         base.ID,
		OwnerWallet:    base.OwnerWallet,
		Name:           base.Name,
		McpURL:         base.McpURL,
		AuthHeader:     base.AuthHeader,
		LegacyTokenEnc: base.AuthTokenEnc,
		Token:          token,
		Introspect:     introspect,
	}, &resp)
}

// RemoveBase implements ToolSetSync.
func (h *HTTPToolSetSync) RemoveBase(ctx context.Context, baseID uint) error {
	return h.client.Delete(ctx, fmt.Sprintf("/internal/embassy-sync/%d", baseID))
}
