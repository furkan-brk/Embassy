// Lets any provider stand in for the Claude client.

package llm

import (
	"context"

	"github.com/agenttale/shared/pkg/claude"
)

// ClaudeToolSender is the *claude.Client-shaped tool-use method every
// existing Claude-only loop (assistant-service's ChatService, workspace-
// service's LegendService) already depends on — narrowed to the one method
// each of them actually calls through an interface for testability.
type ClaudeToolSender interface {
	SendMessageWithTools(ctx context.Context, model, systemPrompt string, messages []claude.ToolMessage, tools []claude.Tool) (*claude.ToolResponse, error)
}

// AsClaudeToolSender adapts any Provider to the claude.Client shape, so an
// existing Claude-only tool-use loop can pick up an admin-configured
// override (v3.80 shared/pkg/aiconfig — anthropic-with-custom-base,
// openai_compat, or gemini) without rewriting its loop body's message/tool
// types. The wire types are field-for-field identical by construction (see
// this package's doc comment), so the translation here is pure reshaping,
// never lossy.
func AsClaudeToolSender(p Provider) ClaudeToolSender { return claudeShaped{p} }

type claudeShaped struct{ p Provider }

func (c claudeShaped) SendMessageWithTools(ctx context.Context, model, systemPrompt string, messages []claude.ToolMessage, tools []claude.Tool) (*claude.ToolResponse, error) {
	resp, err := c.p.CompleteWithTools(ctx, systemPrompt, fromClaudeMessages(messages), fromClaudeTools(tools))
	if err != nil {
		return nil, err
	}
	return &claude.ToolResponse{StopReason: resp.StopReason, Content: toClaudeBlocksPublic(resp.Content)}, nil
}

func fromClaudeTools(tools []claude.Tool) []Tool {
	if len(tools) == 0 {
		return nil
	}
	out := make([]Tool, 0, len(tools))
	for _, t := range tools {
		out = append(out, Tool{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema})
	}
	return out
}

func fromClaudeMessages(msgs []claude.ToolMessage) []Message {
	out := make([]Message, 0, len(msgs))
	for _, m := range msgs {
		if s, ok := m.Content.(string); ok {
			out = append(out, Message{Role: m.Role, Content: s})
			continue
		}
		if blocks, ok := m.Content.([]claude.ContentBlock); ok {
			out = append(out, Message{Role: m.Role, Content: fromClaudeBlocksPublic(blocks)})
			continue
		}
		// Unknown shape (e.g. already-decoded JSON): pass through as-is,
		// blocksOf's default branch re-encodes it rather than dropping it.
		out = append(out, Message{Role: m.Role, Content: m.Content})
	}
	return out
}

func fromClaudeBlocksPublic(blocks []claude.ContentBlock) []ContentBlock {
	out := make([]ContentBlock, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, ContentBlock{
			Type: b.Type, Text: b.Text, ID: b.ID, Name: b.Name, Input: b.Input,
			ToolUseID: b.ToolUseID, Content: b.Content, IsError: b.IsError,
		})
	}
	return out
}

func toClaudeBlocksPublic(blocks []ContentBlock) []claude.ContentBlock {
	out := make([]claude.ContentBlock, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, claude.ContentBlock{
			Type: b.Type, Text: b.Text, ID: b.ID, Name: b.Name, Input: b.Input,
			ToolUseID: b.ToolUseID, Content: b.Content, IsError: b.IsError,
		})
	}
	return out
}
