package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
)

func TestDashboardSettingsLoadAfterRestart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("STATE_DIR", dir)
	t.Setenv("LLM_MODEL", "old")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("LLM_BASE_URL", "")
	t.Setenv("LLM_CLOUD_ENABLED", "")
	t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "")
	t.Setenv("ALLOWED_TOOL_CIDRS", "10.0.0.0/8")
	t.Setenv(toolClassEnv, "")
	ctx := context.Background()
	audit := gateway.NewMemoryAuditRecorder()
	port := &dashboardNodePort{
		node:   &nodeAPI{stateDir: dir, audit: audit},
		config: embassy.Config{LLMModel: "old", LLMBaseURL: "https://user:secret@host.example/v1?token=private"},
	}
	got, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"model": "next"}, "cidrs": []string{"192.0.2.0/24"},
		"defaultDataClass": "internal",
	})
	if err != nil || got["restartRequired"] != true {
		t.Fatalf("save settings: %+v, %v", got, err)
	}
	model := got["llm"].(map[string]any)
	if model["model"] != "old" || model["baseUrl"] != "https://host.example/v1" {
		t.Fatalf("running config changed or exposed credentials: %+v", got)
	}
	if model["cloudEnabled"] != false || model["credentialLocked"] != false {
		t.Fatalf("expected cloudEnabled=false and credentialLocked=false, got %+v", model)
	}
	if events := audit.Events(); len(events) != 1 || events[0].EventType != gateway.AuditEventNodeSettingsUpdated ||
		events[0].PayloadRefs["default_data_class"] != "internal" {
		t.Fatalf("unexpected audit events: %+v", events)
	}
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{"cidrs": []string{"invalid"}}); err == nil {
		t.Fatal("invalid CIDR was accepted")
	}
	t.Setenv("EMBASSY_LLM_API_KEY", "deployment-secret")
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"baseUrl": "https://different.example/v1"},
	}); err == nil {
		t.Fatal("settings endpoint accepted a redirect of deployment-managed LLM credentials")
	}
	if err := loadDashboardOverrides(); err != nil {
		t.Fatal(err)
	}
	if embassy.ConfigFromEnv().LLMModel != "next" ||
		os.Getenv("ALLOWED_TOOL_CIDRS") != "192.0.2.0/24" || os.Getenv(toolClassEnv) != "internal" {
		t.Fatal("saved settings did not take effect on reload")
	}
}

// A node that saved its settings before v3.310 must still start.
func TestDashboardSettingsIgnoreOldNotificationsSection(t *testing.T) {
	// A node that saved its settings before v3.310 must still start.
	dir := t.TempDir()
	raw := `{"llm":{"model":"next"},"notifications":{"pushEnabled":false}}`
	if err := os.WriteFile(filepath.Join(dir, settingsFile), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := readDashboardSettings(dir)
	if err != nil || s.LLM.Model == nil || *s.LLM.Model != "next" {
		t.Fatalf("old settings file: %+v, %v", s, err)
	}
}

// FR-W5: supported in-panel notification preferences save cleanly without
// requiring a restart, report unsupported channels explicitly, and take effect live.
func TestDashboardSettingsPanelNotifications(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	audit := gateway.NewMemoryAuditRecorder()
	node := &nodeAPI{stateDir: dir, audit: audit}
	port := &dashboardNodePort{node: node, config: embassy.Config{LLMProvider: "ollama", LLMModel: "phi-3.5-mini"}}

	// Default settings enable panel notifications and list unsupported channels.
	view, err := port.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	notif := view["notifications"].(map[string]any)
	if notif["panelEnabled"] != true || notif["approvalReminders"] != true {
		t.Fatalf("default notifications = %+v", notif)
	}
	if !node.activeNotificationSettings().PanelEnabled {
		t.Fatal("expected activeNotificationSettings PanelEnabled=true by default")
	}

	// Updating only notifications applies live (restartRequired=false).
	got, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"notifications": map[string]any{
			"panelEnabled":      true,
			"approvals":         true,
			"approvalReminders": false,
			"deliveries":        false,
			"agreements":        true,
			"health":            true,
		},
	})
	if err != nil {
		t.Fatalf("update notifications: %v", err)
	}
	if got["restartRequired"] != false {
		t.Fatalf("expected restartRequired=false for notification-only update, got %v", got["restartRequired"])
	}
	active := node.activeNotificationSettings()
	if !active.PanelEnabled || active.ApprovalReminders || active.Deliveries || !active.Health {
		t.Fatalf("active settings mismatch: %+v", active)
	}

	// Unsupported channel keys (e.g. emailEnabled) are rejected on write.
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"notifications": map[string]any{"emailEnabled": true},
	}); err == nil {
		t.Fatal("unsupported channel key emailEnabled was accepted")
	}
}

func TestDashboardSettingsCloudOptInAndReload(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("STATE_DIR", dir)
	t.Setenv("LLM_CLOUD_ENABLED", "")
	t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "")
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("EMBASSY_LLM_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")

	ctx := context.Background()
	audit := gateway.NewMemoryAuditRecorder()
	port := &dashboardNodePort{
		node:   &nodeAPI{stateDir: dir, audit: audit},
		config: embassy.Config{LLMProvider: "ollama", LLMBaseURL: "http://ollama:11434/v1", LLMModel: "phi-3.5-mini"},
	}

	// Cloud provider without explicit opt-in is refused.
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"provider": "anthropic", "model": "sonnet"},
	}); err == nil {
		t.Fatal("cloud provider accepted without cloudEnabled opt-in")
	}

	// Cloud provider WITH explicit cloudEnabled=true persists and records audit ref.
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"provider": "anthropic", "model": "sonnet", "cloudEnabled": true},
	}); err != nil {
		t.Fatalf("expected cloud opt-in save to succeed, got %v", err)
	}
	events := audit.Events()
	if len(events) == 0 || events[len(events)-1].PayloadRefs["cloud_llm_enabled"] != "true" {
		t.Fatalf("expected cloud_llm_enabled=true audit ref, got %+v", events)
	}

	// Disabling cloudEnabled without leaving anthropic is rejected so restart stays valid.
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"cloudEnabled": false},
	}); err == nil {
		t.Fatal("expected disabling cloudEnabled while provider=anthropic to fail")
	}

	// Reload applies EMBASSY_LLM_CLOUD_ENABLED=true.
	if err := loadDashboardOverrides(); err != nil {
		t.Fatalf("loadDashboardOverrides: %v", err)
	}
	if !cloudOptIn() {
		t.Fatal("expected cloudOptIn()=true after reload")
	}

	// Switching back to local provider + cloudEnabled=false succeeds cleanly.
	if _, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"provider": "ollama", "baseUrl": "http://ollama:11434/v1", "cloudEnabled": false},
	}); err != nil {
		t.Fatalf("expected reverting to local ollama to succeed, got %v", err)
	}
}

func TestDashboardSettingsTestLLM(t *testing.T) {
	t.Setenv("LLM_CLOUD_ENABLED", "")
	t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "")
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("EMBASSY_LLM_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")

	var status int
	var payload string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	ctx := context.Background()
	port := &dashboardNodePort{
		node:   &nodeAPI{stateDir: t.TempDir(), audit: gateway.NewMemoryAuditRecorder()},
		config: embassy.Config{LLMProvider: "ollama", LLMBaseURL: srv.URL + "/v1", LLMModel: "phi-3.5-mini"},
	}

	// 1. Healthy OpenAI-compatible /models response with matching model.
	status = http.StatusOK
	payload = `{"data":[{"id":"phi-3.5-mini"},{"id":"llama3.1:8b"}]}`
	res, err := port.TestLLM(ctx, "operator", map[string]any{
		"provider": "ollama",
		"baseUrl":  srv.URL + "/v1",
		"model":    "phi-3.5-mini",
	})
	if err != nil {
		t.Fatalf("TestLLM ok: %v", err)
	}
	if res["ok"] != true || res["modelFound"] != true {
		t.Fatalf("expected ok=true, modelFound=true, got %+v", res)
	}

	// 1b. Ollama lists an untagged model as ":latest"; other tags stay distinct.
	for _, tc := range []struct {
		listed, model string
		want          bool
	}{
		{"phi-3.5-mini:latest", "phi-3.5-mini", true},
		{"phi-3.5-mini", "phi-3.5-mini:latest", true},
		{"llama3.1:8b", "llama3.1", false},
	} {
		payload = `{"data":[{"id":"` + tc.listed + `"}]}`
		res, err = port.TestLLM(ctx, "operator", map[string]any{
			"provider": "ollama", "baseUrl": srv.URL + "/v1", "model": tc.model,
		})
		if err != nil || res["modelFound"] != tc.want {
			t.Fatalf("listed %q, asked %q: got %+v err=%v, want modelFound=%v", tc.listed, tc.model, res, err, tc.want)
		}
	}

	// 2. Reachable endpoint, model not listed.
	res, err = port.TestLLM(ctx, "operator", map[string]any{
		"provider": "ollama",
		"baseUrl":  srv.URL + "/v1",
		"model":    "missing-model",
	})
	if err != nil || res["ok"] != true || res["modelFound"] != false {
		t.Fatalf("expected ok=true modelFound=false, got %+v err=%v", res, err)
	}

	// 3. Stub mode succeeds locally without network.
	res, err = port.TestLLM(ctx, "operator", map[string]any{
		"provider": "stub",
		"model":    "stub-model",
	})
	if err != nil || res["ok"] != true || res["provider"] != "stub" {
		t.Fatalf("stub TestLLM = %+v, %v", res, err)
	}

	// 4. 401 returns degraded AUTH_FAILED result.
	status = http.StatusUnauthorized
	payload = `{"error":"unauthorized"}`
	res, err = port.TestLLM(ctx, "operator", map[string]any{
		"provider": "openai-compat",
		"baseUrl":  srv.URL + "/v1",
	})
	if err != nil || res["ok"] != false || res["code"] != gateway.ErrCodeAuthFailed {
		t.Fatalf("401 TestLLM = %+v, %v", res, err)
	}

	// 5. 500 maps to catalogue LLM_UNREACHABLE.
	status = http.StatusInternalServerError
	payload = `boom`
	if _, err := port.TestLLM(ctx, "operator", map[string]any{
		"provider": "ollama",
		"baseUrl":  srv.URL + "/v1",
	}); !errors.Is(err, gateway.ErrLLMUnreachable) {
		t.Fatalf("500 TestLLM err = %v, want ErrLLMUnreachable", err)
	}

	// 6. Cloud endpoint refused without opt-in.
	if _, err := port.TestLLM(ctx, "operator", map[string]any{
		"provider": "openai",
		"baseUrl":  "https://api.openai.com/v1",
	}); err == nil {
		t.Fatal("expected cloud TestLLM without opt-in to be refused")
	}

	// 7. Link-local metadata IP blocked as SSRF_BLOCKED.
	if _, err := port.TestLLM(ctx, "operator", map[string]any{
		"provider": "openai-compat",
		"baseUrl":  "http://169.254.169.254/latest",
	}); !errors.Is(err, gateway.ErrSSRFBlocked) {
		t.Fatalf("metadata IP TestLLM err = %v, want ErrSSRFBlocked", err)
	}

	// 8. Deployment credential lock blocks probing a redirected baseUrl.
	t.Setenv("EMBASSY_LLM_API_KEY", "secret-key")
	if _, err := port.TestLLM(ctx, "operator", map[string]any{
		"baseUrl": "http://127.0.0.1:1/v1",
	}); err == nil {
		t.Fatal("expected TestLLM to refuse baseUrl redirect when deployment credential is configured")
	}
}
