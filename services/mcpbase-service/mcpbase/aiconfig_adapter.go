// Uses the model an admin configured, or the default one.

package mcpbase

import (
	"context"
	"errors"

	"github.com/agenttale/shared/pkg/aiconfig"
)

// ResolvedClaudeClient wraps fallback with the admin AI provider config
// (v3.80, shared/pkg/aiconfig, slot "mcpbase.case"): an active override is
// used INSTEAD of fallback, not alongside it. fallback (typically
// NewClaudeAdapter's or the Gemini adapter's result) may be nil — case
// execution then stays disabled unless an override is active. Passing a nil
// res returns fallback unchanged.
func ResolvedClaudeClient(res *aiconfig.Resolver, fallback ClaudeClient) ClaudeClient {
	if res == nil {
		return fallback
	}
	return &resolvedClaudeClient{res: res, fallback: fallback}
}

type resolvedClaudeClient struct {
	res      *aiconfig.Resolver
	fallback ClaudeClient
}

func (r *resolvedClaudeClient) Complete(ctx context.Context, prompt string) (string, error) {
	if p, active := r.res.ChatProvider(ctx, "mcpbase.case"); active {
		if p == nil {
			return "", errors.New("case execution is disabled by the administrator")
		}
		return p.Complete(ctx, "", prompt) // ClaudeClient has no separate system prompt
	}
	if r.fallback == nil {
		return "", errors.New("case execution model is not configured")
	}
	return r.fallback.Complete(ctx, prompt)
}
