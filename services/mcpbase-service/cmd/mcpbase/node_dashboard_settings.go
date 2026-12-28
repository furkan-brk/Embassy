// Settings page of the panel: read, validate, test and save the model and
// network settings.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/llm"
)

const settingsFile = "dashboard-settings.json"
const toolClassEnv = "EMBASSY_DEFAULT_DATA_CLASS"
const llmTestTimeout = 3 * time.Second
const maxLLMProbeBody = 64 << 10
const maxLLMProbeModels = 50

type modelSettings struct {
	Provider     *string `json:"provider,omitempty"`
	BaseURL      *string `json:"baseUrl,omitempty"`
	Model        *string `json:"model,omitempty"`
	CloudEnabled *bool   `json:"cloudEnabled,omitempty"`
}

// notificationSettings stores genuinely supported in-panel notification
// preferences (FR-W5). External channels (email, Slack, webhook, mobile push)
// are out of scope in this release.
type notificationSettings struct {
	PanelEnabled      *bool `json:"panelEnabled,omitempty"`
	Approvals         *bool `json:"approvals,omitempty"`
	ApprovalReminders *bool `json:"approvalReminders,omitempty"`
	Deliveries        *bool `json:"deliveries,omitempty"`
	Agreements        *bool `json:"agreements,omitempty"`
	Health            *bool `json:"health,omitempty"`
}

func (n notificationSettings) resolved() gateway.NotificationSettings {
	out := gateway.DefaultNotificationSettings()
	if n.PanelEnabled != nil {
		out.PanelEnabled = *n.PanelEnabled
	}
	if n.Approvals != nil {
		out.Approvals = *n.Approvals
	}
	if n.ApprovalReminders != nil {
		out.ApprovalReminders = *n.ApprovalReminders
	}
	if n.Deliveries != nil {
		out.Deliveries = *n.Deliveries
	}
	if n.Agreements != nil {
		out.Agreements = *n.Agreements
	}
	if n.Health != nil {
		out.Health = *n.Health
	}
	return out
}

type dashboardSettings struct {
	LLM              modelSettings         `json:"llm"`
	DefaultDataClass *string               `json:"defaultDataClass,omitempty"`
	CIDRs            *[]string             `json:"cidrs,omitempty"`
	Notifications    *notificationSettings `json:"notifications,omitempty"`
}

func validateLLMProvider(provider string) bool {
	switch provider {
	case "openai", "openai-compat", "ollama", "foundry", "foundry-local", "anthropic", "stub":
		return true
	default:
		return false
	}
}

func validateLLMEndpoint(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return gateway.NewValidationError(gateway.ErrCodeBadRequest, "endpoint_format")
	}
	return nil
}

func decodeDashboardSettings(raw []byte, s *dashboardSettings) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(s); err != nil {
		return gateway.NewValidationError(gateway.ErrCodeBadRequest, "settings")
	}
	bad := func(msg string) error { return gateway.NewValidationError(gateway.ErrCodeBadRequest, msg) }
	// A saved URL or provider cannot redirect a deployment-managed credential.
	if (s.LLM.Provider != nil || s.LLM.BaseURL != nil) && llmCredentialConfigured() {
		return bad("provider_locked")
	}
	allowCloud := cloudOptIn()
	if s.LLM.CloudEnabled != nil {
		allowCloud = *s.LLM.CloudEnabled
	}
	if v := s.LLM.Provider; v != nil {
		if !validateLLMProvider(*v) {
			return bad("provider_unknown")
		}
		if *v == "anthropic" && !allowCloud {
			return bad("cloud_disabled")
		}
	}
	if v := s.LLM.BaseURL; v != nil {
		if err := validateLLMEndpoint(*v); err != nil {
			return err
		}
		if llm.IsCloudLLMEndpoint(*v) && !allowCloud {
			return bad("cloud_disabled")
		}
	}
	if v := s.LLM.Model; v != nil && (strings.TrimSpace(*v) == "" || len(*v) > 200) {
		return bad("model_id")
	}
	if v := s.DefaultDataClass; v != nil && *v != "auto" && !toolgate.DataClass(*v).Valid() {
		return bad("data_class")
	}
	if s.CIDRs != nil {
		for _, v := range *s.CIDRs {
			if _, err := netip.ParsePrefix(v); err != nil {
				return bad("cidr")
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
	// Files saved by older releases may carry deprecated keys inside
	// "notifications" (e.g. pushEnabled); prune unknown keys so the node still starts.
	var saved map[string]json.RawMessage
	if json.Unmarshal(raw, &saved) == nil {
		if rawNotif, has := saved["notifications"]; has {
			var notifMap map[string]json.RawMessage
			if json.Unmarshal(rawNotif, &notifMap) == nil {
				allowed := map[string]bool{
					"panelEnabled":      true,
					"approvals":         true,
					"approvalReminders": true,
					"deliveries":        true,
					"agreements":        true,
					"health":            true,
				}
				for k := range notifMap {
					if !allowed[k] {
						delete(notifMap, k)
					}
				}
				if len(notifMap) == 0 {
					delete(saved, "notifications")
				} else if cleaned, merr := json.Marshal(notifMap); merr == nil {
					saved["notifications"] = cleaned
				}
				if raw, err = json.Marshal(saved); err != nil {
					return s, err
				}
			}
		}
	}
	err = decodeDashboardSettings(raw, &s)
	return s, err
}

func (n *nodeAPI) activeNotificationSettings() gateway.NotificationSettings {
	if n == nil || n.stateDir == "" {
		return gateway.DefaultNotificationSettings()
	}
	n.settingsMu.Lock()
	defer n.settingsMu.Unlock()
	s, err := readDashboardSettings(n.stateDir)
	if err != nil || s.Notifications == nil {
		return gateway.DefaultNotificationSettings()
	}
	return s.Notifications.resolved()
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
	if s.LLM.CloudEnabled != nil {
		value := strconv.FormatBool(*s.LLM.CloudEnabled)
		overrides["EMBASSY_LLM_CLOUD_ENABLED"] = &value
		overrides["LLM_CLOUD_ENABLED"] = &value
	}
	if s.CIDRs != nil {
		value := strings.Join(*s.CIDRs, ",")
		overrides["ALLOWED_TOOL_CIDRS"] = &value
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
	notif := gateway.DefaultNotificationSettings()
	if s.Notifications != nil {
		notif = s.Notifications.resolved()
	}
	return map[string]any{
		"llm": map[string]any{
			"provider":         p.config.LLMProvider,
			"baseUrl":          safeEndpoint(p.config.LLMBaseURL),
			"model":            p.config.LLMModel,
			"cloudEnabled":     cloudOptIn(),
			"credentialLocked": llmCredentialConfigured(),
		},
		"defaultDataClass": dataClass, "cidrs": splitList(os.Getenv("ALLOWED_TOOL_CIDRS")),
		"notifications": map[string]any{
			"panelEnabled":        notif.PanelEnabled,
			"approvals":           notif.Approvals,
			"approvalReminders":   notif.ApprovalReminders,
			"deliveries":          notif.Deliveries,
			"agreements":          notif.Agreements,
			"health":              notif.Health,
			"supportedChannels":   []string{"panel"},
			"unsupportedChannels": []string{"email", "slack", "webhook", "mobile_push"},
		},
		"savedOverrides": s,
	}
}

// GetSettings returns the settings in use and the saved ones.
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

// UpdateSettings checks and saves the settings of one section.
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
	refs := map[string]string{}
	if s.DefaultDataClass != nil {
		refs["default_data_class"] = *s.DefaultDataClass
	}
	if s.LLM.CloudEnabled != nil {
		refs["cloud_llm_enabled"] = strconv.FormatBool(*s.LLM.CloudEnabled)
	}
	if _, hasNotif := body["notifications"]; hasNotif && s.Notifications != nil {
		resolved := s.Notifications.resolved()
		refs["notifications_panel"] = strconv.FormatBool(resolved.PanelEnabled)
	}
	p.node.audit.RecordAudit(ctx, gateway.AuditEvent{
		EventType:   gateway.AuditEventNodeSettingsUpdated,
		Actor:       actor,
		PayloadRefs: refs,
	})
	// Notification preferences apply live without restarting the node;
	// LLM / data-class / CIDR overrides take effect after restart.
	_, hasLLM := body["llm"]
	_, hasClass := body["defaultDataClass"]
	_, hasCIDRs := body["cidrs"]
	view := p.settingsView(s)
	view["restartRequired"] = hasLLM || hasClass || hasCIDRs
	return view, nil
}

// TestLLM probes the candidate (or currently running) LLM endpoint's /models
// path without persisting settings or forwarding deployment credentials to an
// untrusted host (F-UI-17).
func (p *dashboardNodePort) TestLLM(ctx context.Context, _ string, body map[string]any) (map[string]any, error) {
	bad := func(msg string) error { return gateway.NewValidationError(gateway.ErrCodeBadRequest, msg) }
	var req modelSettings
	if len(body) > 0 {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, gateway.ErrBadRequest
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			return nil, bad("model_test")
		}
	}

	provider := strings.ToLower(strings.TrimSpace(p.config.LLMProvider))
	if req.Provider != nil {
		provider = strings.ToLower(strings.TrimSpace(*req.Provider))
	}
	baseURL := strings.TrimRight(safeEndpoint(p.config.LLMBaseURL), "/")
	if req.BaseURL != nil {
		baseURL = strings.TrimRight(strings.TrimSpace(*req.BaseURL), "/")
	}
	model := strings.TrimSpace(p.config.LLMModel)
	if req.Model != nil {
		model = strings.TrimSpace(*req.Model)
	}
	if len(model) > 200 {
		return nil, bad("model_id")
	}

	if llmCredentialConfigured() {
		runningProvider := strings.ToLower(strings.TrimSpace(p.config.LLMProvider))
		runningBase := strings.TrimRight(safeEndpoint(p.config.LLMBaseURL), "/")
		if (req.Provider != nil && provider != runningProvider) || (req.BaseURL != nil && baseURL != runningBase) {
			return nil, bad("provider_locked")
		}
	}

	if provider != "" && !validateLLMProvider(provider) {
		return nil, bad("provider_unknown")
	}
	allowCloud := cloudOptIn()
	if req.CloudEnabled != nil {
		allowCloud = *req.CloudEnabled
	}
	if provider == "stub" {
		models := []string{}
		if model != "" {
			models = []string{model}
		}
		return map[string]any{
			"ok":         true,
			"status":     "ok",
			"httpStatus": http.StatusOK,
			"latencyMs":  int64(0),
			"provider":   "stub",
			"endpoint":   "",
			"model":      model,
			"models":     models,
			"modelFound": model == "" || len(models) > 0,
		}, nil
	}
	if provider == "anthropic" {
		if !allowCloud {
			return nil, bad("cloud_disabled")
		}
		if baseURL == "" {
			baseURL = "https://api.anthropic.com/v1"
		}
	} else if baseURL == "" {
		if provider == "foundry" || provider == "foundry-local" {
			baseURL = llm.DefaultFoundryBaseURL
		} else {
			baseURL = llm.DefaultOllamaBaseURL
		}
	}
	if err := validateLLMEndpoint(baseURL); err != nil {
		return nil, err
	}
	if llm.IsCloudLLMEndpoint(baseURL) && !allowCloud {
		return nil, bad("cloud_disabled")
	}

	probeCtx, cancel := context.WithTimeout(ctx, llmTestTimeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(probeCtx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/models", nil)
	if err != nil {
		return nil, bad("model_endpoint")
	}
	httpReq.Header.Set("Accept", "application/json")
	client := llmProbeHTTPClient()
	start := time.Now()
	resp, err := client.Do(httpReq)
	latencyMs := time.Since(start).Milliseconds()
	if err != nil {
		if errors.Is(err, errProbeBlockedIP) {
			return nil, gateway.ErrSSRFBlocked
		}
		return nil, gateway.ErrLLMUnreachable
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, gateway.ErrLLMUnreachable
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return map[string]any{
			"ok":         false,
			"status":     "degraded",
			"httpStatus": resp.StatusCode,
			"latencyMs":  latencyMs,
			"provider":   provider,
			"endpoint":   safeEndpoint(baseURL),
			"model":      model,
			"models":     []string{},
			"modelFound": false,
			"code":       gateway.ErrCodeAuthFailed,
		}, nil
	}
	if resp.StatusCode >= 400 {
		return nil, gateway.ErrLLMUnreachable
	}

	rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxLLMProbeBody))
	models := extractProbeModelIDs(rawBody)
	modelFound := model == ""
	for _, id := range models {
		if sameModelID(id, model) {
			modelFound = true
			break
		}
	}
	return map[string]any{
		"ok":         true,
		"status":     "ok",
		"httpStatus": resp.StatusCode,
		"latencyMs":  latencyMs,
		"provider":   provider,
		"endpoint":   safeEndpoint(baseURL),
		"model":      model,
		"models":     models,
		"modelFound": modelFound,
	}, nil
}

// sameModelID compares model names the way Ollama does: a name without a tag
// means ":latest", which is how /models lists it.
func sameModelID(a, b string) bool {
	return strings.TrimSuffix(a, ":latest") == strings.TrimSuffix(b, ":latest")
}

var errProbeBlockedIP = errors.New("probe target IP is blocked")

func llmProbeHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: llmTestTimeout}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				ip, ok := netip.AddrFromSlice(ipAddr.IP)
				if !ok {
					continue
				}
				ip = ip.Unmap()
				if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
					return nil, errProbeBlockedIP
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
		},
	}
	return &http.Client{
		Timeout:   llmTestTimeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func extractProbeModelIDs(raw []byte) []string {
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return []string{}
	}
	seen := make(map[string]struct{})
	out := make([]string, 0)
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" || len(out) >= maxLLMProbeModels {
			return
		}
		if _, dup := seen[id]; dup {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, item := range payload.Data {
		add(item.ID)
	}
	for _, item := range payload.Models {
		if item.ID != "" {
			add(item.ID)
		} else {
			add(item.Name)
		}
	}
	return out
}
