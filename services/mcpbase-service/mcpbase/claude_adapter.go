// Adapts the Claude client to this package's interface.

package mcpbase

import (
	"context"

	"github.com/agenttale/shared/pkg/claude"
)

// claudeAdapter adapts *claude.Client to the package-local ClaudeClient
// interface (Complete) so the service stays decoupled from the concrete client.
type claudeAdapter struct {
	c *claude.Client
}

// NewClaudeAdapter wraps a *claude.Client as a ClaudeClient. A single-turn
// "sonnet" completion with no system prompt.
func NewClaudeAdapter(c *claude.Client) ClaudeClient {
	return &claudeAdapter{c: c}
}

func (a *claudeAdapter) Complete(ctx context.Context, prompt string) (string, error) {
	return a.c.SendMessage(ctx, "sonnet", "", []claude.Message{{Role: "user", Content: prompt}})
}
