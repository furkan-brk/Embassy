// Finds the model to use for a slot: admin setting first, then the default.

package aiconfig

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/claude"
	"github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/embed"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// cacheTTL mirrors Lore's original 30s TTL (v3.77 referans sistem Resolver pattern).
const cacheTTL = 30 * time.Second

// Resolver reads AIConfig rows for a set of slots and resolves them into
// live clients, with a short TTL read cache so a Save takes effect with no
// restart. Safe for concurrent use; one Resolver instance is shared
// process-wide (constructed once at boot, same *gorm.DB every other model
// uses).
type Resolver struct {
	db     *gorm.DB
	encKey string

	mu       sync.RWMutex
	cache    map[string]resolved
	cachedAt map[string]time.Time
}

// NewResolver wires a Resolver against a GORM handle. Passing nil defers to
// database.DB at call time (same async-connect pattern as lore.NewService(nil)
// — a service can construct its Resolver before the DB finishes connecting).
// encKey seals/unseals stored API keys (shared/pkg/crypto envelope) — empty
// disables Save (Resolve/ChatProvider/Embedder still work, they just never
// find a usable encrypted key).
func NewResolver(db *gorm.DB, encKey string) *Resolver {
	return &Resolver{db: db, encKey: encKey, cache: map[string]resolved{}, cachedAt: map[string]time.Time{}}
}

// conn resolves the GORM handle to use for this call — the Resolver's own db
// if one was given at construction, else the process-wide database.DB.
// Returns nil when no handle exists at all — a standalone/DB-less binary can
// construct a Resolver and never get a database; callers must treat nil as
// "no override" rather than dereferencing it.
func (r *Resolver) conn(ctx context.Context) *gorm.DB {
	if r.db != nil {
		return r.db.WithContext(ctx)
	}
	if database.DB == nil {
		return nil
	}
	return database.DB.WithContext(ctx)
}

// errNoDB is returned by activeRow when there is no database to read from.
var errNoDB = errors.New("aiconfig: no database handle")

// resolved is the decrypted, ready-to-use view of one slot's active override.
type resolved struct {
	active   bool // an active DB row exists for this slot
	disabled bool // active row's Provider == "disabled" (chat only)
	provider string
	baseURL  string
	apiKey   string
	model    string
}

func (r *Resolver) activeRow(ctx context.Context, slot string) (models.AIConfig, error) {
	var row models.AIConfig
	db := r.conn(ctx)
	if db == nil {
		return row, errNoDB
	}
	err := db.Where("slot = ? AND is_active = ?", slot, true).
		Order("id desc").First(&row).Error
	return row, err
}

func (r *Resolver) resolve(ctx context.Context, slot string) resolved {
	r.mu.RLock()
	if c, ok := r.cache[slot]; ok && time.Since(r.cachedAt[slot]) < cacheTTL {
		r.mu.RUnlock()
		return c
	}
	r.mu.RUnlock()

	c := r.build(ctx, slot)
	r.mu.Lock()
	r.cache[slot], r.cachedAt[slot] = c, time.Now()
	r.mu.Unlock()
	return c
}

func (r *Resolver) build(ctx context.Context, slot string) resolved {
	row, err := r.activeRow(ctx, slot)
	if err != nil {
		return resolved{} // no row -> caller falls back to its native default
	}
	if row.Provider == "disabled" {
		return resolved{active: true, disabled: true}
	}
	if row.Provider == "" {
		return resolved{} // explicit "use native" row (kept for history/UI clarity)
	}
	key := ""
	if row.EncKey != "" && r.encKey != "" {
		key, _ = crypto.Decrypt(row.EncKey, r.encKey)
	}
	return resolved{
		active: true, provider: row.Provider, baseURL: row.BaseURL,
		apiKey: key, model: row.Model,
	}
}

// bustCache invalidates one slot's cached resolution (called after Save).
func (r *Resolver) bustCache(slot string) {
	r.mu.Lock()
	delete(r.cache, slot)
	delete(r.cachedAt, slot)
	r.mu.Unlock()
}

// ChatProvider resolves a chat-capability slot. The tri-state return mirrors
// the v3.77 Lore currentDistiller contract:
//
//	active==false            no admin override — caller uses its native default
//	active==true, p==nil     admin explicitly disabled this slot — caller
//	                         should skip AI (its own heuristic, if any) rather
//	                         than fall back to native
//	active==true, p!=nil     use p
func (r *Resolver) ChatProvider(ctx context.Context, slot string) (p llm.Provider, active bool) {
	res := r.resolve(ctx, slot)
	if !res.active {
		return nil, false
	}
	if res.disabled {
		return nil, true
	}
	p, err := buildChatProvider(res.provider, res.baseURL, res.apiKey, res.model)
	if err != nil {
		return nil, false // malformed override must never break the caller
	}
	return p, true
}

// Embedder resolves an embed-capability slot. active==false means "no
// override, use native"; active==true always yields a non-nil Embedder
// (embed capability has no "disabled" state — "local" is its own zero-config
// off-ramp, same as Lore's original design).
func (r *Resolver) Embedder(ctx context.Context, slot string) (e embed.Embedder, active bool) {
	res := r.resolve(ctx, slot)
	if !res.active {
		return nil, false
	}
	e, err := embed.FromSpec(res.provider, res.model, res.baseURL, res.apiKey)
	if err != nil {
		return nil, false
	}
	return e, true
}

// ResolveRaw exposes the raw override fields for a slot, for a caller that
// needs to overlay them onto its own defaults rather than use an
// already-built client — e.g. Lore's per-Lore EmbedModel takes priority over
// the admin config's default model, so lore-service overlays ResolveRaw's
// fields itself instead of calling Embedder(). active==false means no
// override; the caller should ignore the other return values entirely.
func (r *Resolver) ResolveRaw(ctx context.Context, slot string) (provider, baseURL, apiKey, model string, active bool) {
	res := r.resolve(ctx, slot)
	return res.provider, res.baseURL, res.apiKey, res.model, res.active
}

func buildChatProvider(provider, baseURL, apiKey, model string) (llm.Provider, error) {
	switch provider {
	case "anthropic":
		if apiKey == "" {
			return nil, errors.New("aiconfig: anthropic provider needs an api key")
		}
		return llm.NewAnthropic(claude.NewClientWithBaseURL(apiKey, baseURL), shortClaudeModel(model))
	case "gemini":
		if apiKey == "" {
			return nil, errors.New("aiconfig: gemini provider needs an api key")
		}
		return newGeminiChatProvider(apiKey, baseURL, model), nil
	case "openai_compat":
		return llm.NewOpenAICompat(baseURL, model, apiKey)
	default:
		return nil, errors.New("aiconfig: unknown chat provider " + provider)
	}
}

// shortClaudeModel passes an already-short alias (haiku/sonnet/opus) through,
// and otherwise lets pkg/claude's own verbatim-model-id passthrough handle a
// full model id — llm.NewAnthropic forwards model as-is to pkg/claude.
func shortClaudeModel(model string) string {
	if strings.TrimSpace(model) == "" {
		return "haiku"
	}
	return model
}
