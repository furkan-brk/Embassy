// Provider for OpenAI-compatible servers such as Ollama and vLLM.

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
	maxTokens int
	baseURL   string
	model     string
	apiKey    string
	http      *http.Client
	// reasoningEffort is sent as "reasoning_effort" when set. Only local
	// models get it (EMBASSY_LLM_REASONING_EFFORT); "none" turns off the
	// thinking pass of models such as Qwen 3.5 on Ollama.
	reasoningEffort string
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
	effectiveMsgs := msgs
	if len(tools) > 0 && isPhiModel(p.model) {
		effectiveMsgs = injectPhiToolPrompt(msgs, tools)
	}
	rf, hasRF := ResponseFormatFromContext(ctx)
	if hasRF && len(tools) == 0 {
		effectiveMsgs = injectStructuredSchemaPrompt(effectiveMsgs, rf)
	}
	var rfPtr *ResponseFormat
	if hasRF && len(tools) == 0 {
		rfPtr = &rf
	}

	resp, status, raw, err := p.doCall(ctx, p.model, effectiveMsgs, tools, rfPtr)
	if err != nil && (status == http.StatusBadRequest || status == http.StatusNotFound) {
		// If the runtime rejects `structured_outputs` or `json_schema` (HTTP 400),
		// fall back to `response_format: {"type": "json_object"}` and then to
		// prompt-enforced JSON so all OpenAI-compatible runtimes work seamlessly.
		if rfPtr != nil && status == http.StatusBadRequest {
			fallbackRF := &ResponseFormat{Type: ResponseFormatJSONObject}
			if retryResp, _, _, retryErr := p.doCall(ctx, p.model, effectiveMsgs, tools, fallbackRF); retryErr == nil {
				return retryResp, nil
			}
			if retryResp, _, _, retryErr := p.doCall(ctx, p.model, effectiveMsgs, tools, nil); retryErr == nil {
				return retryResp, nil
			}
		}
		// If the runtime rejects native OpenAI `tools` (e.g. Ollama vanilla phi3.5
		// returning 400 "does not support tools"), retry with prompt-injected tools
		// and no native tools (doPromptTools).
		if len(tools) > 0 && status == http.StatusBadRequest {
			if retryResp, _, _, retryErr := p.doPromptTools(ctx, p.model, msgs, tools); retryErr == nil {
				return retryResp, nil
			}
		}
		if resolved := p.resolveModelAlias(ctx, p.model); resolved != "" && resolved != p.model {
			if retryResp, _, _, retryErr := p.doCall(ctx, resolved, effectiveMsgs, tools, rfPtr); retryErr == nil {
				return retryResp, nil
			}
			if rfPtr != nil {
				if retryResp, _, _, retryErr := p.doCall(ctx, resolved, effectiveMsgs, tools, nil); retryErr == nil {
					return retryResp, nil
				}
			}
			if len(tools) > 0 {
				if retryResp, _, _, retryErr := p.doPromptTools(ctx, resolved, msgs, tools); retryErr == nil {
					return retryResp, nil
				}
			}
		}
		_ = raw
	}
	return resp, err
}

// doPromptTools runs a round whose tools are described in the system prompt
// only: no native `tools` field, and the call is read back from the text.
func (p *openAICompatProvider) doPromptTools(ctx context.Context, model string, msgs []Message, tools []Tool) (*Response, int, []byte, error) {
	resp, status, raw, err := p.doCall(ctx, model, injectPhiToolPrompt(msgs, tools), nil, nil)
	if err != nil {
		return resp, status, raw, err
	}
	calls, _ := extractEmbeddedToolCalls(resp.Text(), tools)
	if len(calls) > 0 {
		resp.Content = nil
		resp.StopReason = "tool_use"
		for _, tc := range calls {
			resp.Content = append(resp.Content, toolUseBlock(tc))
		}
	}
	return resp, status, raw, nil
}

func toolUseBlock(tc oaToolCall) ContentBlock {
	return ContentBlock{
		Type:  "tool_use",
		ID:    tc.ID,
		Name:  tc.Function.Name,
		Input: rawJSONOrEmptyObject(tc.Function.Arguments),
	}
}

func (p *openAICompatProvider) doCall(ctx context.Context, model string, msgs []Message, tools []Tool, rf *ResponseFormat) (*Response, int, []byte, error) {
	body := map[string]any{
		"model":    model,
		"messages": toOpenAIMessages(msgs),
	}
	if p.maxTokens > 0 {
		body["max_tokens"] = p.maxTokens
	}
	if t, ok := ctx.Value(temperatureKey{}).(float64); ok {
		body["temperature"] = t
	}
	if p.reasoningEffort != "" {
		body["reasoning_effort"] = p.reasoningEffort
	}
	thinking, stream := ctx.Value(thinkingKey{}).(thinkingOption)
	if stream = stream && len(tools) == 0; stream {
		body["stream"] = true
		if thinking.effort != "" {
			body["reasoning_effort"] = thinking.effort
		}
	}
	if len(tools) > 0 {
		body["tools"] = toOpenAITools(tools)
		body["tool_choice"] = "auto"
	}
	if rf != nil {
		if wireRF := rf.WireResponseFormat(); wireRF != nil {
			body["response_format"] = wireRF
		}
		if !rf.StructuredOutputs.IsEmpty() {
			body["structured_outputs"] = rf.StructuredOutputs
		}
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("llm: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("llm: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	httpResp, err := p.http.Do(req)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("llm: %s request: %w", p.Name(), err)
	}
	defer httpResp.Body.Close()

	var parsed oaResponse
	var raw []byte
	// A runtime without streaming, or an error, still answers in one piece.
	if stream && httpResp.StatusCode == http.StatusOK && strings.HasPrefix(httpResp.Header.Get("Content-Type"), "text/event-stream") {
		if parsed, err = readThinkingStream(io.LimitReader(httpResp.Body, openAIMaxBody), thinking.on); err != nil {
			return nil, httpResp.StatusCode, nil, fmt.Errorf("llm: read stream: %w", err)
		}
	} else {
		raw, err = io.ReadAll(io.LimitReader(httpResp.Body, openAIMaxBody))
		if err != nil {
			return nil, httpResp.StatusCode, nil, fmt.Errorf("llm: read response: %w", err)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode > 299 {
			return nil, httpResp.StatusCode, raw, fmt.Errorf("llm: %s API error %d: %s", p.Name(), httpResp.StatusCode, snippet(raw))
		}

		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, httpResp.StatusCode, raw, fmt.Errorf("llm: parse response: %w (body: %s)", err, snippet(raw))
		}
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, httpResp.StatusCode, raw, fmt.Errorf("llm: %s API error: %s", p.Name(), parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return nil, httpResp.StatusCode, raw, fmt.Errorf("llm: %s returned no choices", p.Name())
	}

	choice := parsed.Choices[0]
	out := &Response{StopReason: mapFinishReason(choice.FinishReason)}
	toolCalls := choice.Message.ToolCalls
	contentText := choice.Message.Content

	// R17: Small local models (e.g. Microsoft Foundry Local phi-3.5-mini or
	// Ollama phi3.5/llama3.1) sometimes emit tool calls as JSON inside
	// message.content instead of populating message.tool_calls.
	if len(toolCalls) == 0 && len(tools) > 0 && contentText != "" {
		if extracted, remaining := extractEmbeddedToolCalls(contentText, tools); len(extracted) > 0 {
			toolCalls = extracted
			contentText = remaining
		}
	}

	// When structured JSON output was requested, strip any markdown fences or
	// trailing commas so the caller receives canonical JSON text.
	if rf != nil && len(toolCalls) == 0 && contentText != "" {
		if extracted, ok := ExtractJSONBytes(contentText); ok {
			contentText = string(extracted)
		}
	}

	if contentText != "" {
		out.Content = append(out.Content, ContentBlock{Type: "text", Text: contentText})
	}
	for _, tc := range toolCalls {
		out.Content = append(out.Content, toolUseBlock(tc))
	}
	// Some runtimes report finish_reason "stop" while still emitting
	// tool_calls; trust the payload over the label.
	if out.StopReason != "tool_use" && len(toolCalls) > 0 {
		out.StopReason = "tool_use"
	}
	return out, httpResp.StatusCode, raw, nil
}

func injectStructuredSchemaPrompt(msgs []Message, rf ResponseFormat) []Message {
	supp := BuildSchemaSystemSupplement(rf)
	if supp == "" {
		return msgs
	}
	out := make([]Message, 0, len(msgs)+1)
	injected := false
	for _, m := range msgs {
		if m.Role == "system" && !injected {
			s, _ := m.Content.(string)
			if !strings.Contains(s, "CRITICAL OUTPUT REQUIREMENT:") {
				m = TextMessage("system", strings.TrimSpace(s)+"\n\n"+supp)
			}
			injected = true
		}
		out = append(out, m)
	}
	if !injected {
		out = append([]Message{TextMessage("system", supp)}, out...)
	}
	return out
}

// isPhiModel reports whether model identifies a Microsoft Phi family model
// (e.g. "phi-3.5-mini", "phi3.5", "phi-3.5-mini-instruct-trtrtx-gpu").
func isPhiModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(m, "phi") || strings.Contains(m, "/phi")
}

// injectPhiToolPrompt appends a compact JSON tool-calling instruction to the
// system message for Phi models running on runtimes (such as Microsoft Foundry
// Local ONNX Runtime GenAI) whose chat template ignores the OpenAI `tools`
// field unless tool schemas are also present in the system prompt.
func injectPhiToolPrompt(msgs []Message, tools []Tool) []Message {
	type compactTool struct {
		Name        string          `json:"name"`
		Description string          `json:"description,omitempty"`
		Parameters  json.RawMessage `json:"parameters"`
	}
	list := make([]compactTool, 0, len(tools))
	for _, t := range tools {
		list = append(list, compactTool{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  rawJSONOrEmptyObject(string(t.InputSchema)),
		})
	}
	schemaBytes, err := json.Marshal(list)
	if err != nil {
		return msgs
	}
	hint := "\n\nAvailable tools JSON: " + string(schemaBytes) +
		"\nTo invoke a tool, respond ONLY with JSON: {\"tool_calls\":[{\"name\":\"<tool_name>\",\"arguments\":{...}}]}"

	out := make([]Message, len(msgs))
	copy(out, msgs)
	if len(out) > 0 && out[0].Role == "system" {
		if s, ok := out[0].Content.(string); ok {
			out[0] = TextMessage("system", s+hint)
			return out
		}
	}
	return append([]Message{TextMessage("system", strings.TrimSpace(hint))}, out...)
}

// extractEmbeddedToolCalls inspects assistant text for JSON tool call blocks
// (`{"tool_calls":[{"name":"...","arguments":{...}}]}` or `{"name":"...","arguments":{...}}`)
// matching one of the offered tools.
func extractEmbeddedToolCalls(content string, offered []Tool) ([]oaToolCall, string) {
	allowed := make(map[string]bool, len(offered))
	for _, t := range offered {
		allowed[t.Name] = true
	}

	repaired := repairJSONObject(content)
	if repaired == "" {
		return nil, content
	}

	var raw struct {
		ToolCalls []struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Function  *struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal([]byte(repaired), &raw); err != nil {
		return nil, content
	}

	var out []oaToolCall
	for i, tc := range raw.ToolCalls {
		name := tc.Name
		args := tc.Arguments
		if tc.Function != nil && tc.Function.Name != "" {
			name = tc.Function.Name
			args = tc.Function.Arguments
		}
		if !allowed[name] {
			continue
		}
		id := tc.ID
		if id == "" {
			id = fmt.Sprintf("call_local_%d", i+1)
		}
		var call oaToolCall
		call.ID = id
		call.Type = "function"
		call.Function.Name = name
		call.Function.Arguments = normalizeRawArgs(args)
		out = append(out, call)
	}
	if len(out) == 0 && raw.Name != "" && allowed[raw.Name] {
		var call oaToolCall
		call.ID = "call_local_1"
		call.Type = "function"
		call.Function.Name = raw.Name
		call.Function.Arguments = normalizeRawArgs(raw.Arguments)
		out = append(out, call)
	}
	if len(out) == 0 {
		return nil, content
	}
	return out, ""
}

func normalizeRawArgs(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "{}"
	}
	// If arguments was already a JSON string (OpenAI style), unquote it first.
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		return string(rawJSONOrEmptyObject(asString))
	}
	return string(rawJSONOrEmptyObject(string(raw)))
}

// resolveModelAlias queries GET {baseURL}/models to resolve a friendly alias
// (such as "phi-3.5-mini" or "phi3.5") to the runtime's concrete model ID
// (such as Foundry Local's "phi-3.5-mini-instruct-trtrtx-gpu").
func (p *openAICompatProvider) resolveModelAlias(ctx context.Context, wanted string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return ""
	}
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ""
	}
	var list struct {
		Data []struct {
			ID     string `json:"id"`
			Parent string `json:"parent"`
		} `json:"data"`
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, openAIMaxBody))
	if err != nil || json.Unmarshal(body, &list) != nil {
		return ""
	}
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, "phi3.5", "phi-3.5")
		return s
	}
	w := norm(wanted)
	for _, m := range list.Data {
		if strings.EqualFold(m.ID, wanted) || strings.EqualFold(m.Parent, wanted) {
			return m.ID
		}
		if w != "" && (strings.HasPrefix(norm(m.ID), w) || strings.HasPrefix(norm(m.Parent), w)) {
			return m.ID
		}
	}
	return ""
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
