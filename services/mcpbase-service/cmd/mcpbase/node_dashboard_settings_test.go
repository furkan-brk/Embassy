package main

import (
	"context"
	"os"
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
	t.Setenv("ALLOWED_TOOL_CIDRS", "10.0.0.0/8")
	t.Setenv(toolClassEnv, "")
	t.Setenv(pushEnabledEnv, "")
	ctx := context.Background()
	port := &dashboardNodePort{
		node:   &nodeAPI{stateDir: dir, audit: gateway.NewMemoryAuditRecorder()},
		config: embassy.Config{LLMModel: "old", LLMBaseURL: "https://user:secret@host.example/v1?token=private"},
	}
	got, err := port.UpdateSettings(ctx, "operator", map[string]any{
		"llm": map[string]any{"model": "next"}, "cidrs": []string{"192.0.2.0/24"},
		"notifications": map[string]any{"pushEnabled": false}, "defaultDataClass": "internal",
	})
	if err != nil || got["restartRequired"] != true {
		t.Fatalf("save settings: %+v, %v", got, err)
	}
	model := got["llm"].(map[string]any)
	if model["model"] != "old" || model["baseUrl"] != "https://host.example/v1" || !dashboardPushEnabled() {
		t.Fatalf("running config changed or exposed credentials: %+v", got)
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
	if embassy.ConfigFromEnv().LLMModel != "next" || dashboardPushEnabled() ||
		os.Getenv("ALLOWED_TOOL_CIDRS") != "192.0.2.0/24" || os.Getenv(toolClassEnv) != "internal" {
		t.Fatal("saved settings did not take effect on reload")
	}
}
