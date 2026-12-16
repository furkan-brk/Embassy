package llm

import (
	"context"
	"errors"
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
	base := strings.TrimRight(firstEnv("PARTY_LLM_BASE_URL", "LLM_BASE_URL"), "/")
	model := firstEnv("PARTY_LLM_MODEL", "LLM_MODEL")
	u, err := url.Parse(base)
	if err != nil || model == "" || len(model) > 160 || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errLocalText
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || ip.Zone() != "" || !(ip.Unmap().IsPrivate() || ip.Unmap().IsLoopback()) {
		return nil, errLocalText
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	target := net.JoinHostPort(ip.String(), port)
	tr := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, target)
		},
	}
	client := &http.Client{Timeout: openAITimeout, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &LocalText{p: &openAICompatProvider{baseURL: base, model: model, apiKey: firstEnv("PARTY_LLM_API_KEY"), http: client}}, nil
}

func (m *LocalText) Model() string    { return m.p.model }
func (m *LocalText) Endpoint() string { return m.p.baseURL }

func (m *LocalText) Complete(ctx context.Context, system, prompt string) (string, error) {
	return m.CompleteConversation(ctx, system, []Message{TextMessage("user", prompt)})
}

// CompleteConversation accepts text turns at the same fixed local endpoint.
func (m *LocalText) CompleteConversation(ctx context.Context, system string, turns []Message) (string, error) {
	messages := append([]Message{TextMessage("system", system)}, turns...)
	result, _, _, err := m.p.doCall(ctx, m.p.model, messages, nil, nil)
	if err != nil || result == nil || len(result.ToolUses()) != 0 || strings.TrimSpace(result.Text()) == "" {
		return "", errLocalText
	}
	return result.Text(), nil
}

// CompleteManaged performs one bounded call at the fixed local endpoint. The
// caller owns tool authorization and accounts for each invocation.
func (m *LocalText) CompleteManaged(ctx context.Context, system string, turns []Message, tools []Tool, maxTokens int) (*Response, error) {
	provider := openAICompatProvider{baseURL: m.p.baseURL, model: m.p.model, apiKey: m.p.apiKey, http: m.p.http, maxTokens: maxTokens}
	messages := append([]Message{TextMessage("system", system)}, turns...)
	result, _, _, err := provider.doCall(ctx, provider.model, messages, tools, nil)
	if err != nil || result == nil || (len(tools) == 0 && len(result.ToolUses()) > 0) ||
		(len(result.ToolUses()) == 0 && strings.TrimSpace(result.Text()) == "") {
		return nil, errLocalText
	}
	return result, nil
}
