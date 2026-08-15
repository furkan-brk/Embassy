package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// openAITimeout is generous because a local model on CPU can take minutes.
	openAITimeout = 120 * time.Second
	// openAIMaxBody caps the response we will read into memory.
	openAIMaxBody = 4 << 20 // 4 MiB
	// openAIErrSnippet is how much of an error body we quote back.
	openAIErrSnippet = 500
)

// openAICompatProvider talks to any OpenAI-compatible /chat/completions
// endpoint (Ollama, vLLM, LM Studio, OpenAI itself). stdlib only, by design:
// the repo forbids bare `go mod tidy`, so no new dependency may be introduced.
type openAICompatProvider struct {
	baseURL string
	model   string
	apiKey  string
	http    *http.Client
}

// ErrNoBaseURL is returned when an OpenAI-compatible provider is requested
// without an endpoint.
var ErrNoBaseURL = errors.New("llm: openai-compatible provider needs a base URL")

// NewOpenAICompat builds a provider for baseURL (with or without a trailing
// slash; "/chat/completions" is appended). apiKey may be empty — local runtimes
// such as Ollama reject or ignore an Authorization header, so it is only sent
// when non-empty.
func NewOpenAICompat(baseURL, model, apiKey string) (Provider, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, ErrNoBaseURL
	}
	return &openAICompatProvider{
		baseURL: baseURL,
		model:   model,
		apiKey:  strings.TrimSpace(apiKey),
		http:    &http.Client{Timeout: openAITimeout},
	}, nil
}

func (p *openAICompatProvider) Name() string  { return "openai-compat" }
func (p *openAICompatProvider) Model() string { return p.model }

func (p *openAICompatProvider) Complete(ctx context.Context, system, prompt string) (string, error) {
	var msgs []Message
	if system != "" {
		msgs = append(msgs, TextMessage("system", system))
	}
	msgs = append(msgs, TextMessage("user", prompt))

	resp, err := p.call(ctx, msgs, nil)
	if err != nil {
		return "", err
	}
	return resp.Text(), nil
}

func (p *openAICompatProvider) CompleteWithTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*Response, error) {
	all := make([]Message, 0, len(msgs)+1)
	if system != "" {
		all = append(all, TextMessage("system", system))
	}
	all = append(all, msgs...)
	return p.call(ctx, all, tools)
}

// --- wire types -------------------------------------------------------------

type oaFunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters"`
}

type oaToolDef struct {
	Type     string        `json:"type"`
	Function oaFunctionDef `json:"function"`
}

type oaToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name string `json:"name"`
		// Arguments is a JSON-encoded *string* in the OpenAI protocol,
		// unlike Anthropic's native object.
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type oaMessage struct {
	Role       string       `json:"role"`
	Content    *string      `json:"content"` // null on an assistant tool-call turn
	ToolCalls  []oaToolCall `json:"tool_calls,omitempty"`
	ToolCallID string       `json:"tool_call_id,omitempty"`
	Name       string       `json:"name,omitempty"`
}

type oaResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content   string       `json:"content"`
			ToolCalls []oaToolCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// --- request ----------------------------------------------------------------

func (p *openAICompatProvider) call(ctx context.Context, msgs []Message, tools []Tool) (*Response, error) {
	body := map[string]any{
		"model":    p.model,
		"messages": toOpenAIMessages(msgs),
	}
	if len(tools) > 0 {
		body["tools"] = toOpenAITools(tools)
		body["tool_choice"] = "auto"
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("llm: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("llm: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	httpResp, err := p.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm: %s request: %w", p.Name(), err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(httpResp.Body, openAIMaxBody))
	if err != nil {
		return nil, fmt.Errorf("llm: read response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode > 299 {
		return nil, fmt.Errorf("llm: %s API error %d: %s", p.Name(), httpResp.StatusCode, snippet(raw))
	}

	var parsed oaResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("llm: parse response: %w (body: %s)", err, snippet(raw))
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("llm: %s API error: %s", p.Name(), parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("llm: %s returned no choices", p.Name())
	}

	choice := parsed.Choices[0]
	out := &Response{StopReason: mapFinishReason(choice.FinishReason)}
	if choice.Message.Content != "" {
		out.Content = append(out.Content, ContentBlock{Type: "text", Text: choice.Message.Content})
	}
	for _, tc := range choice.Message.ToolCalls {
		out.Content = append(out.Content, ContentBlock{
			Type:  "tool_use",
			ID:    tc.ID,
			Name:  tc.Function.Name,
			Input: rawJSONOrEmptyObject(tc.Function.Arguments),
		})
	}
	// Some runtimes report finish_reason "stop" while still emitting
	// tool_calls; trust the payload over the label.
	if out.StopReason != "tool_use" && len(choice.Message.ToolCalls) > 0 {
		out.StopReason = "tool_use"
	}
	return out, nil
}

// mapFinishReason translates the OpenAI finish_reason vocabulary into the
// Anthropic stop_reason vocabulary that Response uses:
//
//	tool_calls | function_call -> tool_use
//	stop                       -> end_turn
//	length                     -> max_tokens
//	content_filter             -> content_filter (no Anthropic equivalent)
//
// An unknown or empty value falls back to end_turn, which stops the caller's
// agentic loop rather than spinning it.
func mapFinishReason(r string) string {
	switch r {
	case "tool_calls", "function_call":
		return "tool_use"
	case "length":
		return "max_tokens"
	case "content_filter":
		return "content_filter"
	default:
		return "end_turn"
	}
}

func toOpenAITools(tools []Tool) []oaToolDef {
	out := make([]oaToolDef, 0, len(tools))
	for _, t := range tools {
		out = append(out, oaToolDef{
			Type: "function",
			Function: oaFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  rawJSONOrEmptyObject(string(t.InputSchema)),
			},
		})
	}
	return out
}

// toOpenAIMessages flattens the Anthropic-shaped history into OpenAI's. One
// input turn can fan out into several output messages: a user turn carrying
// tool_result blocks becomes one {"role":"tool"} message per result.
func toOpenAIMessages(msgs []Message) []oaMessage {
	out := make([]oaMessage, 0, len(msgs))
	for _, m := range msgs {
		blocks := blocksOf(m.Content)

		var text strings.Builder
		var calls []oaToolCall
		var results []oaMessage

		for _, b := range blocks {
			switch b.Type {
			case "tool_use":
				tc := oaToolCall{ID: b.ID, Type: "function"}
				tc.Function.Name = b.Name
				tc.Function.Arguments = string(rawJSONOrEmptyObject(string(b.Input)))
				calls = append(calls, tc)
			case "tool_result":
				content := b.Content
				// OpenAI's tool message has no is_error field, so the
				// failure has to travel inside the text or the model will
				// treat a stack trace as a successful result.
				if b.IsError {
					content = "ERROR: " + content
				}
				c := content
				results = append(results, oaMessage{Role: "tool", Content: &c, ToolCallID: b.ToolUseID, Name: b.Name})
			default:
				text.WriteString(b.Text)
			}
		}

		if len(calls) > 0 {
			// An assistant turn that calls tools carries content:null unless
			// the model also produced prose alongside the call.
			msg := oaMessage{Role: "assistant", ToolCalls: calls}
			if s := text.String(); s != "" {
				msg.Content = &s
			}
			out = append(out, msg)
		} else if s := text.String(); s != "" || len(results) == 0 {
			out = append(out, oaMessage{Role: m.Role, Content: &s})
		}
		out = append(out, results...)
	}
	return out
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > openAIErrSnippet {
		return s[:openAIErrSnippet] + "…"
	}
	return s
}
