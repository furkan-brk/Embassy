// Admin side of model settings: view, save and test one slot.

package aiconfig

// admin.go — the read/write/test side of the admin AI configuration surface.
// Ported and generalized from lore-service's v3.77 ai_config.go: same
// retain-key-on-empty-and-same-provider save semantics, same tx-deactivate-
// then-insert history model, same masked-preview response shape, same live
// connectivity ping — now parameterized over the slot registry (catalog.go)
// instead of Lore's two hardcoded Distill/Embed columns.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// ErrValidation is returned for a malformed save/test request.
var ErrValidation = errors.New("aiconfig: validation")

// ErrUnknownSlot is returned for a slot not in the registry.
var ErrUnknownSlot = errors.New("aiconfig: unknown slot")

// SlotView is one row of GET /ai-config — the slot's registry metadata plus
// its masked active config (or the "no override" default view).
type SlotView struct {
	Slot            string         `json:"slot"`
	Capability      string         `json:"capability"`
	Group           string         `json:"group"`
	Label           string         `json:"label"`
	Description     string         `json:"description"`
	Provider        string         `json:"provider"`
	BaseURL         string         `json:"base_url"`
	Model           string         `json:"model"`
	KeyMasked       string         `json:"key_masked"`
	KeySet          bool           `json:"key_set"`
	AvailableModels []string       `json:"available_models"`
	IsActive        bool           `json:"is_active"`
	UpdatedBy       string         `json:"updated_by"`
	UpdatedAt       string         `json:"updated_at,omitempty"`
	ProviderSpecs   []ProviderSpec `json:"provider_specs"`
}

// SaveInput is the POST /ai-config payload for one slot. An empty APIKey on
// an update to the SAME provider keeps the stored key; a non-empty value (or
// a provider change) replaces it.
type SaveInput struct {
	Slot            string   `json:"slot"`
	Provider        string   `json:"provider"`
	APIKey          string   `json:"api_key"`
	BaseURL         string   `json:"base_url"`
	Model           string   `json:"model"`
	AvailableModels []string `json:"available_models"`
}

// TestInput asks Resolver to live-ping a provider endpoint without saving it.
type TestInput struct {
	Slot     string `json:"slot"`
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
}

// TestResult reports connectivity.
type TestResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	LatencyMs int64  `json:"latency_ms"`
}

// View returns every registered slot with its masked active config (or a
// placeholder "no override yet" view for a slot with no saved row).
func (r *Resolver) View(ctx context.Context) ([]SlotView, error) {
	out := make([]SlotView, 0, len(Slots))
	for _, def := range Slots {
		row, err := r.activeRow(ctx, def.Slot)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			out = append(out, SlotView{
				Slot: def.Slot, Capability: def.Capability, Group: def.Group,
				Label: def.Label, Description: def.Description,
				AvailableModels: []string{}, ProviderSpecs: specsFor(def.Capability),
			})
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, slotView(def, row))
	}
	return out, nil
}

func slotView(def SlotDef, row models.AIConfig) SlotView {
	var avail []string
	_ = json.Unmarshal([]byte(orDefault(row.AvailableModels, "[]")), &avail)
	if avail == nil {
		avail = []string{}
	}
	return SlotView{
		Slot: def.Slot, Capability: def.Capability, Group: def.Group,
		Label: def.Label, Description: def.Description,
		Provider: row.Provider, BaseURL: row.BaseURL, Model: row.Model,
		KeyMasked: row.KeyMasked, KeySet: row.EncKey != "",
		AvailableModels: avail, IsActive: row.IsActive, UpdatedBy: row.UpdatedBy,
		UpdatedAt:     row.UpdatedAt.Format(time.RFC3339),
		ProviderSpecs: specsFor(def.Capability),
	}
}

// Save validates and persists a new active row for one slot, keeping the
// prior row for history. Busts that slot's resolve cache on success.
func (r *Resolver) Save(ctx context.Context, updatedBy string, in SaveInput) (SlotView, error) {
	def, ok := slotDef(strings.TrimSpace(in.Slot))
	if !ok {
		return SlotView{}, fmt.Errorf("%w: %q", ErrUnknownSlot, in.Slot)
	}
	provider := strings.ToLower(strings.TrimSpace(in.Provider))
	if provider != "" {
		spec, ok := findSpec(specsFor(def.Capability), provider)
		if !ok {
			return SlotView{}, fmt.Errorf("%w: unknown %s provider %q for slot %q", ErrValidation, def.Capability, provider, def.Slot)
		}
		if spec.RequiresBaseURL && strings.TrimSpace(in.BaseURL) == "" {
			return SlotView{}, fmt.Errorf("%w: provider %q needs a base_url", ErrValidation, provider)
		}
	}
	if r.encKey == "" {
		return SlotView{}, fmt.Errorf("%w: encryption key not configured (set TOOLSET_ENCRYPTION_KEY)", ErrValidation)
	}

	existing, hasExisting := models.AIConfig{}, false
	if row, err := r.activeRow(ctx, def.Slot); err == nil {
		existing, hasExisting = row, true
	}

	row := models.AIConfig{
		Slot: def.Slot, Capability: def.Capability,
		Provider: provider, BaseURL: strings.TrimSpace(in.BaseURL),
		Model: strings.TrimSpace(in.Model), IsActive: true, UpdatedBy: updatedBy,
	}
	if k := strings.TrimSpace(in.APIKey); k != "" {
		enc, err := crypto.Encrypt(k, r.encKey)
		if err != nil {
			return SlotView{}, err
		}
		row.EncKey, row.KeyMasked = enc, maskKey(k)
	} else if hasExisting && existing.Provider == provider {
		row.EncKey, row.KeyMasked = existing.EncKey, existing.KeyMasked
	}

	if row.Provider != "" && row.Provider != "disabled" && row.Provider != "local" && row.Model == "" {
		if spec, ok := findSpec(specsFor(def.Capability), row.Provider); ok {
			row.Model = spec.DefaultModel
		}
	}

	avail := in.AvailableModels
	if len(avail) == 0 && row.Model != "" {
		avail = []string{row.Model}
	}
	b, _ := json.Marshal(avail)
	row.AvailableModels = string(b)

	db := r.conn(ctx)
	if db == nil {
		return SlotView{}, errNoDB
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.AIConfig{}).Where("slot = ? AND is_active = ?", def.Slot, true).
			Update("is_active", false).Error; err != nil {
			return err
		}
		return tx.Create(&row).Error
	}); err != nil {
		return SlotView{}, err
	}

	r.bustCache(def.Slot)
	return slotView(def, row), nil
}

// Test pings a provider endpoint live. Falling back to the stored key when
// APIKey is omitted lets the UI's "Test" button work against an
// already-saved-but-masked key.
func (r *Resolver) Test(ctx context.Context, in TestInput) TestResult {
	provider := strings.ToLower(strings.TrimSpace(in.Provider))
	if provider == "" {
		return TestResult{Message: "provider is required"}
	}
	apiKey := strings.TrimSpace(in.APIKey)
	baseURL := strings.TrimSpace(in.BaseURL)

	if apiKey == "" && r.encKey != "" {
		if row, err := r.activeRow(ctx, strings.TrimSpace(in.Slot)); err == nil && row.Provider == provider && row.EncKey != "" {
			apiKey, _ = crypto.Decrypt(row.EncKey, r.encKey)
			baseURL = orDefault(baseURL, row.BaseURL)
		}
	}

	started := time.Now()
	err := pingProvider(ctx, provider, apiKey, baseURL)
	lat := time.Since(started).Milliseconds()
	if err != nil {
		return TestResult{Message: err.Error(), LatencyMs: lat}
	}
	return TestResult{Success: true, Message: fmt.Sprintf("Connected to %s in %d ms", provider, lat), LatencyMs: lat}
}

func pingProvider(ctx context.Context, provider, apiKey, baseURL string) error {
	hc := &http.Client{Timeout: 15 * time.Second}
	switch provider {
	case "disabled", "local":
		return nil
	case "anthropic":
		if apiKey == "" {
			return errors.New("api key is required")
		}
		base := strings.TrimRight(orDefault(baseURL, "https://api.anthropic.com"), "/")
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/models", nil)
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		return pingDo(hc, req, provider)
	case "gemini":
		if apiKey == "" {
			return errors.New("api key is required")
		}
		base := strings.TrimRight(orDefault(baseURL, geminiDefaultBase), "/")
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models?key="+apiKey, nil)
		return pingDo(hc, req, provider)
	case "openai_compat":
		if baseURL == "" {
			return errors.New("base_url is required")
		}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/models", nil)
		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}
		return pingDo(hc, req, provider)
	default:
		return fmt.Errorf("unknown provider %q", provider)
	}
}

func pingDo(hc *http.Client, req *http.Request, provider string) error {
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s returned HTTP %d", provider, resp.StatusCode)
	}
	return nil
}

func maskKey(k string) string {
	k = strings.TrimSpace(k)
	switch {
	case k == "":
		return ""
	case len(k) <= 8:
		return "********"
	case len(k) <= 12:
		return k[:2] + "…" + k[len(k)-2:]
	default:
		return k[:4] + "…" + k[len(k)-4:]
	}
}
