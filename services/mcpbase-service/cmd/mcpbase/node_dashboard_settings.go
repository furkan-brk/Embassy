package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/llm"
)

const settingsFile = "dashboard-settings.json"
const toolClassEnv = "EMBASSY_DEFAULT_DATA_CLASS"
const pushEnabledEnv = "EMBASSY_PUSH_ENABLED"

type modelSettings struct {
	Provider *string `json:"provider,omitempty"`
	BaseURL  *string `json:"baseUrl,omitempty"`
	Model    *string `json:"model,omitempty"`
}

type dashboardSettings struct {
	LLM              modelSettings `json:"llm"`
	DefaultDataClass *string       `json:"defaultDataClass,omitempty"`
	Notifications    struct {
		PushEnabled *bool `json:"pushEnabled,omitempty"`
	} `json:"notifications"`
	CIDRs *[]string `json:"cidrs,omitempty"`
}

func decodeDashboardSettings(raw []byte, s *dashboardSettings) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(s); err != nil {
		return gateway.NewPublicCatalogError(gateway.ErrCodeBadRequest, "invalid dashboard settings")
	}
	bad := func(msg string) error { return gateway.NewPublicCatalogError(gateway.ErrCodeBadRequest, msg) }
	// A saved URL or provider cannot redirect a deployment-managed credential.
	if (s.LLM.Provider != nil || s.LLM.BaseURL != nil) && llmCredentialConfigured() {
		return bad("LLM provider and endpoint are deployment settings when a deployment credential is configured")
	}
	if v := s.LLM.Provider; v != nil {
		switch *v {
		case "openai", "openai-compat", "ollama", "foundry", "foundry-local", "anthropic", "stub":
		default:
			return bad("unknown LLM provider")
		}
		if *v == "anthropic" && !cloudOptIn() {
			return bad("cloud LLM is disabled by deployment policy")
		}
	}
	if v := s.LLM.BaseURL; v != nil {
		u, err := url.Parse(*v)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
			u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return bad("LLM endpoint must be an HTTP(S) URL without credentials, query, or fragment")
		}
		if llm.IsCloudLLMEndpoint(*v) && !cloudOptIn() {
			return bad("cloud LLM is disabled by deployment policy")
		}
	}
	if v := s.LLM.Model; v != nil && (strings.TrimSpace(*v) == "" || len(*v) > 200) {
		return bad("invalid LLM model ID")
	}
	if v := s.DefaultDataClass; v != nil && *v != "auto" && !toolgate.DataClass(*v).Valid() {
		return bad("invalid default data class")
	}
	if s.CIDRs != nil {
		for _, v := range *s.CIDRs {
			if _, err := netip.ParsePrefix(v); err != nil {
				return bad("cidrs must contain valid IP prefixes")
			}
		}
	}
	return nil
}

func llmCredentialConfigured() bool {
	for _, key := range []string{"LLM_API_KEY", "EMBASSY_LLM_API_KEY", "CLAUDE_API_KEY", "ANTHROPIC_API_KEY"} {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return true
		}
	}
	return false
}

func readDashboardSettings(dir string) (dashboardSettings, error) {
	var s dashboardSettings
	raw, err := os.ReadFile(filepath.Join(dir, settingsFile))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = decodeDashboardSettings(raw, &s)
	return s, err
}

func loadDashboardOverrides() error {
	s, err := readDashboardSettings(embassy.ConfigFromEnv().StateDir)
	if err != nil {
		return err
	}
	overrides := map[string]*string{
		"LLM_PROVIDER": s.LLM.Provider, "LLM_BASE_URL": s.LLM.BaseURL, "LLM_MODEL": s.LLM.Model,
		toolClassEnv: s.DefaultDataClass,
	}
	if s.CIDRs != nil {
		value := strings.Join(*s.CIDRs, ",")
		overrides["ALLOWED_TOOL_CIDRS"] = &value
	}
	if s.Notifications.PushEnabled != nil {
		value := strconv.FormatBool(*s.Notifications.PushEnabled)
		overrides[pushEnabledEnv] = &value
	}
	for key, value := range overrides {
		if value != nil {
			if err := os.Setenv(key, *value); err != nil {
				return err
			}
		}
	}
	return nil
}

func safeEndpoint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	u.User, u.RawQuery, u.Fragment, u.ForceQuery = nil, "", "", false
	return u.String()
}

func (p *dashboardNodePort) settingsView(s dashboardSettings) map[string]any {
	dataClass := os.Getenv(toolClassEnv)
	if dataClass == "" {
		dataClass = "auto"
	}
	return map[string]any{
		"llm":              map[string]any{"provider": p.config.LLMProvider, "baseUrl": safeEndpoint(p.config.LLMBaseURL), "model": p.config.LLMModel},
		"notifications":    map[string]any{"pushEnabled": dashboardPushEnabled()},
		"defaultDataClass": dataClass, "cidrs": splitList(os.Getenv("ALLOWED_TOOL_CIDRS")),
		"savedOverrides": s,
	}
}

func (p *dashboardNodePort) GetSettings(context.Context) (map[string]any, error) {
	if p.node.stateDir == "" {
		return nil, gateway.ErrServiceUnavailable
	}
	s, err := readDashboardSettings(p.node.stateDir)
	if err != nil {
		return nil, err
	}
	return p.settingsView(s), nil
}

func (p *dashboardNodePort) UpdateSettings(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	if p.node.stateDir == "" {
		return nil, gateway.ErrServiceUnavailable
	}
	if len(body) == 0 {
		return nil, gateway.ErrBadRequest
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, gateway.ErrBadRequest
	}
	p.node.settingsMu.Lock()
	defer p.node.settingsMu.Unlock()
	s, err := readDashboardSettings(p.node.stateDir)
	if err != nil {
		return nil, err
	}
	if err := decodeDashboardSettings(raw, &s); err != nil {
		return nil, err
	}
	raw, err = json.Marshal(s)
	if err != nil {
		return nil, err
	}
	if err := atomicfs.WriteFile(filepath.Join(p.node.stateDir, settingsFile), raw, 0o600); err != nil {
		return nil, err
	}
	p.node.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "NODE_SETTINGS_UPDATED", Actor: actor})
	view := p.settingsView(s)
	view["restartRequired"] = true
	return view, nil
}

func dashboardPushEnabled() bool {
	v := os.Getenv(pushEnabledEnv)
	return v == "" || envTrue(pushEnabledEnv)
}
