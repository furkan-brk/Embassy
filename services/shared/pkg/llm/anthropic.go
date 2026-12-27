// Claude as a provider.

package llm

import (
	"context"
	"errors"

	"github.com/agenttale/shared/pkg/claude"
)

// anthropicProvider adapts *claude.Client to Provider. pkg/claude is left
// untouched: this is a pure translation layer over its existing methods.
type anthropicProvider struct {
	c     *claude.Client
	model string // short name understood by pkg/claude: haiku | sonnet | opus
}

// ErrNoAnthropicClient is returned by NewAnthropic when the client is missing
// or has no API key configured.
var ErrNoAnthropicClient = errors.New("llm: anthropic client is nil or unconfigured")

// NewAnthropic wraps a configured claude client. model accepts the short names
// pkg/claude understands ("haiku", "sonnet", "opus"); an empty or unknown value
// falls through to pkg/claude's own default (sonnet).
func NewAnthropic(c *claude.Client, model string) (Provider, error) {
	if c == nil || !c.IsConfigured() {
		return nil, ErrNoAnthropicClient
	}
	if model == "" {
		model = "sonnet"
	}
	return &anthropicProvider{c: c, model: model}, nil
}

func (p *anthropicProvider) Name() string  { return "anthropic" }
func (p *anthropicProvider) Model() string { return p.model }

func (p *anthropicProvider) Complete(ctx context.Context, system, prompt string) (string, error) {
	return p.c.SendMessage(ctx, p.model, system, []claude.Message{{Role: "user", Content: prompt}})
}

func (p *anthropicProvider) CompleteWithTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*Response, error) {
	resp, err := p.c.SendMessageWithTools(ctx, p.model, system, toClaudeMessages(msgs), toClaudeTools(tools))
	if err != nil {
		return nil, err
	}
	return &Response{StopReason: resp.StopReason, Content: fromClaudeBlocks(resp.Content)}, nil
}

func toClaudeTools(tools []Tool) []claude.Tool {
	if len(tools) == 0 {
		return nil
	}
	out := make([]claude.Tool, 0, len(tools))
	for _, t := range tools {
		out = append(out, claude.Tool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: rawJSONOrEmptyObject(string(t.InputSchema)),
		})
	}
	return out
}

func toClaudeMessages(msgs []Message) []claude.ToolMessage {
	out := make([]claude.ToolMessage, 0, len(msgs))
	for _, m := range msgs {
		// A plain string stays a plain string on the wire — Anthropic accepts
		// both and the string form keeps simple transcripts readable.
		if s, ok := m.Content.(string); ok {
			out = append(out, claude.ToolMessage{Role: m.Role, Content: s})
			continue
		}
		out = append(out, claude.ToolMessage{Role: m.Role, Content: toClaudeBlocks(blocksOf(m.Content))})
	}
	return out
}

func toClaudeBlocks(blocks []ContentBlock) []claude.ContentBlock {
	out := make([]claude.ContentBlock, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, claude.ContentBlock{
			Type:      b.Type,
			Text:      b.Text,
			ID:        b.ID,
			Name:      b.Name,
			Input:     b.Input,
			ToolUseID: b.ToolUseID,
			Content:   b.Content,
			IsError:   b.IsError,
		})
	}
	return out
}

func fromClaudeBlocks(blocks []claude.ContentBlock) []ContentBlock {
	out := make([]ContentBlock, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, ContentBlock{
			Type:      b.Type,
			Text:      b.Text,
			ID:        b.ID,
			Name:      b.Name,
			Input:     b.Input,
			ToolUseID: b.ToolUseID,
			Content:   b.Content,
			IsError:   b.IsError,
		})
	}
	return out
}
