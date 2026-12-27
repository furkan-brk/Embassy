// Provider list and test call for a user's own model key.

package aiconfig

// exports.go — additive public surface for callers outside the admin
// override flow (agent-service's per-user "bring your own key" provider).
// Each is a thin wrapper over the unexported helper the admin path already
// uses, so both paths validate, ping and build providers identically.

import (
	"context"

	"github.com/agenttale/shared/pkg/llm"
)

// ChatProviderSpecs returns the selectable chat providers (anthropic, gemini,
// openai_compat) WITHOUT the admin-only "disabled" pseudo-provider. The slice
// is a copy; callers may not mutate the catalog through it.
func ChatProviderSpecs() []ProviderSpec {
	out := make([]ProviderSpec, 0, len(chatProviderSpecs))
	for _, s := range chatProviderSpecs {
		if s.ID == "disabled" {
			continue
		}
		out = append(out, s)
	}
	return out
}

// FindChatProviderSpec looks a provider id up in ChatProviderSpecs.
func FindChatProviderSpec(id string) (ProviderSpec, bool) {
	return findSpec(ChatProviderSpecs(), id)
}

// PingProvider live-checks a provider endpoint (the admin "Test" button's
// probe). The caller owns any SSRF policy for a user-supplied baseURL.
func PingProvider(ctx context.Context, provider, apiKey, baseURL string) error {
	return pingProvider(ctx, provider, apiKey, baseURL)
}

// BuildChatProvider builds an llm.Provider for a chat provider id, exactly as
// an admin chat-slot override is built.
func BuildChatProvider(provider, baseURL, apiKey, model string) (llm.Provider, error) {
	return buildChatProvider(provider, baseURL, apiKey, model)
}

// MaskKey renders the masked preview stored next to an encrypted key.
func MaskKey(k string) string { return maskKey(k) }
