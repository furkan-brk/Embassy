// Package llm is the pluggable LLM surface shared by the platform services and
// the on-prem embassy binary. Two providers are supported: Anthropic (a thin
// wrapper over pkg/claude, which is left untouched) and any OpenAI-compatible
// /chat/completions endpoint (Ollama, vLLM, LM Studio).
//
// The wire types below are field-for-field identical to their pkg/claude
// counterparts (Tool, ContentBlock, ToolMessage, ToolResponse) so that an
// existing Anthropic tool-use loop can be moved onto Provider by changing only
// the call site, not the loop body.
package llm

import (
	"context"
	"encoding/json"
	"strings"
)

// Tool is a tool definition. InputSchema maps 1:1 onto the MCP inputSchema and
// onto Anthropic's input_schema; the OpenAI-compatible provider re-frames it as
// function.parameters.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// ContentBlock is one element of a message's content array. The same struct
// covers text, tool_use (assistant) and tool_result (user) blocks — unused
// fields stay empty and are omitted from JSON.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`

	// tool_use (model → us)
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	// tool_result (us → model)
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

// Message is a conversation turn whose content may be plain text or a block
// array (required once tool_use/tool_result blocks enter the history).
type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"` // string | []ContentBlock
}

// Response is a provider-independent completion result. StopReason uses the
// Anthropic vocabulary ("tool_use", "end_turn", "max_tokens", …); the
// OpenAI-compatible provider translates finish_reason into it.
type Response struct {
	StopReason string
	Content    []ContentBlock
}

// Text concatenates all text blocks in the response. (Concatenation, not
// first-block-only, matches claude.ToolResponse.Text so loop bodies port over
// unchanged; models routinely emit several text blocks around a tool call.)
func (r *Response) Text() string {
	var sb strings.Builder
	for _, b := range r.Content {
		if b.Type == "text" {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

// ToolUses returns the tool_use blocks (empty when StopReason != "tool_use").
func (r *Response) ToolUses() []ContentBlock {
	var uses []ContentBlock
	for _, b := range r.Content {
		if b.Type == "tool_use" {
			uses = append(uses, b)
		}
	}
	return uses
}

// Provider is one configured model behind one endpoint. Implementations are
// safe for concurrent use.
type Provider interface {
	// Name is the provider family: "anthropic" or "openai-compat".
	Name() string
	// Model is the model identifier this provider was configured with.
	Model() string
	// Complete runs a single-turn, tool-less completion.
	Complete(ctx context.Context, system, prompt string) (string, error)
	// CompleteWithTools runs one tool-enabled round. The caller owns the
	// agentic loop: when StopReason is "tool_use", execute the requested
	// tools, append the assistant blocks plus a user turn carrying
	// tool_result blocks, and call again.
	CompleteWithTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*Response, error)
}

// TextMessage is a convenience constructor for a plain-text turn.
func TextMessage(role, text string) Message {
	return Message{Role: role, Content: text}
}

// BlockMessage is a convenience constructor for a block-array turn.
func BlockMessage(role string, blocks []ContentBlock) Message {
	return Message{Role: role, Content: blocks}
}

// blocksOf normalises a Message.Content into a block slice. Plain strings
// become a single text block; an already-typed block slice passes through.
func blocksOf(content any) []ContentBlock {
	switch v := content.(type) {
	case string:
		if v == "" {
			return nil
		}
		return []ContentBlock{{Type: "text", Text: v}}
	case []ContentBlock:
		return v
	case nil:
		return nil
	default:
		// Unknown shapes are rendered as JSON rather than dropped, so a
		// caller mistake surfaces in the transcript instead of vanishing.
		b, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		return []ContentBlock{{Type: "text", Text: string(b)}}
	}
}

// rawJSONOrEmptyObject guards against invalid or empty tool arguments. OpenAI
// sends function.arguments as a JSON-encoded *string*, which may be empty for
// zero-argument tools; an empty or malformed value is not valid json.RawMessage
// and would break every downstream Unmarshal.
func rawJSONOrEmptyObject(s string) json.RawMessage {
	t := strings.TrimSpace(s)
	if t == "" || !json.Valid([]byte(t)) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(t)
}
