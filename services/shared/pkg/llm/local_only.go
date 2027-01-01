// Model client that only talks to a local address.

package llm

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// LocalText does not implement Provider: there is deliberately no tool,
// model discovery, fallback or alternate destination on this interface.
type LocalText struct{ p *openAICompatProvider }

var errLocalText = errors.New("local text model unavailable")

// LocalTextFromEnv uses an operator-configured endpoint. No user URL or
// personal provider key is involved. DNS and HTTP redirects are disabled.
func LocalTextFromEnv() (*LocalText, error) {
	return NewLocalText(
		firstEnv("PARTY_LLM_BASE_URL", "LLM_BASE_URL"),
		firstEnv("PARTY_LLM_MODEL", "LLM_MODEL"),
		firstEnv("PARTY_LLM_API_KEY"),
	)
}

// NewLocalText binds the same local-only transport to a catalog entry.
func NewLocalText(endpoint, model, apiKey string) (*LocalText, error) {
	return newLocalText(endpoint, model, apiKey, false)
}

// NodeLocalTextFromEnv preserves the node's local runtime defaults. Only the
// documented Docker aliases may resolve by name, and dialing stays private.
func NodeLocalTextFromEnv() (*LocalText, error) {
	mode := strings.ToLower(firstEnv("LLM_PROVIDER", "EMBASSY_LLM_PROVIDER"))
	endpoint := firstEnv("LLM_BASE_URL", "EMBASSY_LLM_BASE_URL")
	model := firstEnv("LLM_MODEL", "EMBASSY_LLM_MODEL")
	switch mode {
	case "", "openai", "openai-compat", "openai_compat", "openai_compatible", "ollama":
		if endpoint == "" {
			endpoint = DefaultOllamaBaseURL
		}
	case "foundry", "foundry-local", "foundry_local":
		if endpoint == "" {
			endpoint = DefaultFoundryBaseURL
		}
	default:
		return nil, errLocalText
	}
	if model == "" {
		model = DefaultLocalModel
	}
	return NewNodeLocalText(endpoint, model, firstEnv("LLM_API_KEY", "EMBASSY_LLM_API_KEY"))
}

// NewNodeLocalText also permits the Embassy Docker model aliases.
func NewNodeLocalText(endpoint, model, apiKey string) (*LocalText, error) {
	return newLocalText(endpoint, model, apiKey, true)
}

func newLocalText(endpoint, model, apiKey string, dockerAliases bool) (*LocalText, error) {
	base := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	model = strings.TrimSpace(model)
	u, err := url.Parse(base)
	if err != nil || model == "" || len(model) > 160 || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errLocalText
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}
	ip, ipErr := netip.ParseAddr(host)
	alias := dockerAliases && (host == "ollama" || host == "host.docker.internal")
	if !alias && (ipErr != nil || !localModelIP(ip)) {
		return nil, errLocalText
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	tr := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			target := ip
			if alias {
				addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
				if err != nil || len(addrs) == 0 {
					return nil, errLocalText
				}
				for _, addr := range addrs {
					if !localModelIP(addr) {
						return nil, errLocalText
					}
				}
				target = addrs[0]
			}
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(target.String(), port))
		},
	}
	client := &http.Client{Timeout: openAITimeout, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &LocalText{p: &openAICompatProvider{baseURL: base, model: model, apiKey: strings.TrimSpace(apiKey), http: client, reasoningEffort: localReasoningEffort()}}, nil
}

// localReasoningEffort reads EMBASSY_LLM_REASONING_EFFORT (or
// LLM_REASONING_EFFORT). Unset or unknown values send nothing, so models
// keep their own default.
func localReasoningEffort() string {
	return ReasoningEffort(firstEnv("LLM_REASONING_EFFORT", "EMBASSY_LLM_REASONING_EFFORT"))
}

// ReasoningEffort returns a known effort level in lower case, else "".
func ReasoningEffort(v string) string {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "none", "minimal", "low", "medium", "high":
		return v
	default:
		return ""
	}
}

func localModelIP(ip netip.Addr) bool {
	return ip.Zone() == "" && (ip.Unmap().IsPrivate() || ip.Unmap().IsLoopback())
}

// ToolProvider is for callers that already authorize the tools they supply.
// It keeps the local transport, including for structured completions.
func (m *LocalText) ToolProvider() Provider { return localToolProvider{m.p} }

type localToolProvider struct{ *openAICompatProvider }

// ProbeLocal asks the model server for its model list and returns the HTTP
// status.
func (p localToolProvider) ProbeLocal(ctx context.Context) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return 0, err
	}
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

func (m *LocalText) Model() string { return m.p.model }

// Endpoint returns the address of the model.
func (m *LocalText) Endpoint() string { return m.p.baseURL }

func (m *LocalText) Complete(ctx context.Context, system, prompt string) (string, error) {
	return m.CompleteConversation(ctx, system, []Message{TextMessage("user", prompt)})
}

// CompleteConversation accepts text turns at the same fixed local endpoint. A
// response format on ctx (WithJSONSchema) is sent along; a runtime that refuses
// it with 400 is asked again without one.
func (m *LocalText) CompleteConversation(ctx context.Context, system string, turns []Message) (string, error) {
	messages := append([]Message{TextMessage("system", system)}, turns...)
	var format *ResponseFormat
	if rf, ok := ResponseFormatFromContext(ctx); ok {
		format = &rf
	}
	result, status, _, err := m.p.doCall(ctx, m.p.model, messages, nil, format)
	if err != nil && format != nil && status == http.StatusBadRequest {
		result, _, _, err = m.p.doCall(ctx, m.p.model, messages, nil, nil)
	}
	if err != nil || result == nil || len(result.ToolUses()) != 0 || strings.TrimSpace(result.Text()) == "" {
		return "", errLocalText
	}
	return result.Text(), nil
}

// CompleteManaged performs one bounded call at the fixed local endpoint. The
// caller owns tool authorization and accounts for each invocation.
func (m *LocalText) CompleteManaged(ctx context.Context, system string, turns []Message, tools []Tool, maxTokens int) (*Response, error) {
	provider := openAICompatProvider{baseURL: m.p.baseURL, model: m.p.model, apiKey: m.p.apiKey, http: m.p.http, maxTokens: maxTokens, reasoningEffort: m.p.reasoningEffort}
	messages := append([]Message{TextMessage("system", system)}, turns...)
	result, _, _, err := provider.doCall(ctx, provider.model, messages, tools, nil)
	if err != nil || result == nil || (len(tools) == 0 && len(result.ToolUses()) > 0) ||
		(len(result.ToolUses()) == 0 && strings.TrimSpace(result.Text()) == "") {
		return nil, errLocalText
	}
	return result, nil
}

// PostModelJSON runs a typed adapter on the same guarded transport as chat.
func (m *LocalText) PostModelJSON(ctx context.Context, route string, body []byte) ([]byte, error) {
	switch route {
	case "/embeddings", "/rerank", "/predict", "/images/generations", "/chat/completions":
	default:
		return nil, errLocalText
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.p.baseURL+route, bytes.NewReader(body))
	if err != nil {
		return nil, errLocalText
	}
	req.Header.Set("Content-Type", "application/json")
	if m.p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+m.p.apiKey)
	}
	resp, err := m.p.http.Do(req)
	if err != nil {
		return nil, errLocalText
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, errLocalText
	}
	const limit = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(raw) > limit {
		return nil, errLocalText
	}
	return raw, nil
}
