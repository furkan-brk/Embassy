// Messages with tools: definitions, tool-use blocks and results.

package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Tool is the Anthropic Messages API tool definition (the MCP inputSchema
// maps 1:1 onto input_schema).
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

	// tool_use (assistant → us)
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	// tool_result (us → assistant)
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

// ToolMessage is a conversation turn whose content may be plain text or a
// block array (required once tool_use/tool_result blocks enter the history).
type ToolMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"` // string | []ContentBlock
}

// ToolResponse is the decoded Messages API response for a tool-enabled call.
type ToolResponse struct {
	StopReason string
	Content    []ContentBlock
}

// Text concatenates all text blocks in the response.
func (r *ToolResponse) Text() string {
	var sb strings.Builder
	for _, b := range r.Content {
		if b.Type == "text" {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

// ToolUses returns the tool_use blocks (empty when StopReason != "tool_use").
func (r *ToolResponse) ToolUses() []ContentBlock {
	var uses []ContentBlock
	for _, b := range r.Content {
		if b.Type == "tool_use" {
			uses = append(uses, b)
		}
	}
	return uses
}

// SendMessageWithTools sends a tool-enabled message round. The caller owns the
// agentic loop: when StopReason is "tool_use", execute the requested tools,
// append the assistant content + a user tool_result message, and call again.
// SendMessage (plain text) is unchanged and remains the default path.
func (c *Client) SendMessageWithTools(ctx context.Context, model, systemPrompt string, messages []ToolMessage, tools []Tool) (*ToolResponse, error) {
	fullModel, ok := modelMapping[model]
	if !ok {
		fullModel = modelMapping["sonnet"]
	}

	reqBody := map[string]any{
		"model":      fullModel,
		"max_tokens": 4096,
		"system":     systemPrompt,
		"messages":   messages,
	}
	if len(tools) > 0 {
		reqBody["tools"] = tools
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Bug fix (v3.80): this used to hardcode the public Anthropic URL,
	// ignoring c.baseURL entirely — SendMessage (client.go) already respected
	// a NewClientWithBaseURL override, but every tool-use caller (assistant
	// chat, Legend agent nodes) silently kept hitting api.anthropic.com no
	// matter what base URL was configured.
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/messages", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("claude API error %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		StopReason string         `json:"stop_reason"`
		Content    []ContentBlock `json:"content"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &ToolResponse{StopReason: result.StopReason, Content: result.Content}, nil
}
