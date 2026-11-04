package embassy

import (
	"testing"
	"time"
)

// runnerEnv is every variable ConfigFromEnv reads, so each test starts clean.
var runnerEnv = []string{
	"PLATFORM_BASE_URL", "PLATFORM_API_KEY", "PLATFORM_BASE_ID",
	"STATE_DIR", "SYNC_INTERVAL",
	"LLM_PROVIDER", "LLM_BASE_URL", "LLM_MODEL", "LLM_API_KEY",
	"EMBASSY_LLM_PROVIDER", "EMBASSY_LLM_BASE_URL", "EMBASSY_LLM_MODEL", "EMBASSY_LLM_API_KEY",
	"MAX_TOOL_TURNS", "MCP_ADMIN_TOKEN",
	"RUNNER_AUTO_APPROVE", "RUNNER_MAX_CONCURRENT",
}

func clearRunnerEnv(t *testing.T) {
	t.Helper()
	for _, k := range runnerEnv {
		t.Setenv(k, "")
	}
}

func TestConfigDefaults(t *testing.T) {
	clearRunnerEnv(t)
	c := ConfigFromEnv()

	if c.StateDir != DefaultStateDir {
		t.Errorf("StateDir = %q, want %q", c.StateDir, DefaultStateDir)
	}
	if c.SyncInterval != DefaultSyncInterval {
		t.Errorf("SyncInterval = %v, want %v", c.SyncInterval, DefaultSyncInterval)
	}
	if c.MaxToolTurns != DefaultMaxToolTurns {
		t.Errorf("MaxToolTurns = %d, want %d", c.MaxToolTurns, DefaultMaxToolTurns)
	}
	if c.RunnerMaxConcurrent != DefaultMaxConcurrent {
		t.Errorf("RunnerMaxConcurrent = %d, want %d", c.RunnerMaxConcurrent, DefaultMaxConcurrent)
	}
	if c.RunnerAutoApprove {
		t.Error("RunnerAutoApprove must default to false — approval is the safety gate")
	}
	if c.Enabled() {
		t.Error("a zero-config embassy must not enable the runner")
	}
	if c.AdminEnabled() {
		t.Error("no MCP_ADMIN_TOKEN must mean no admin surface")
	}
}

func TestConfigFromEnvReadsValues(t *testing.T) {
	clearRunnerEnv(t)
	t.Setenv("PLATFORM_BASE_URL", " https://api.example.com/ ")
	t.Setenv("PLATFORM_API_KEY", "agst_1234567890abcdef")
	t.Setenv("PLATFORM_BASE_ID", "17")
	t.Setenv("STATE_DIR", "/var/lib/mcpbase")
	t.Setenv("SYNC_INTERVAL", "90s")
	t.Setenv("LLM_PROVIDER", "openai-compat")
	t.Setenv("LLM_BASE_URL", "http://localhost:11434/v1/")
	t.Setenv("LLM_MODEL", "qwen2.5:14b")
	t.Setenv("MAX_TOOL_TURNS", "9")
	t.Setenv("MCP_ADMIN_TOKEN", "s3cret")
	t.Setenv("RUNNER_AUTO_APPROVE", "TRUE")
	t.Setenv("RUNNER_MAX_CONCURRENT", "4")

	c := ConfigFromEnv()

	if c.PlatformBaseURL != "https://api.example.com" {
		t.Errorf("PlatformBaseURL = %q (want trimmed, no trailing slash)", c.PlatformBaseURL)
	}
	if c.LLMBaseURL != "http://localhost:11434/v1" {
		t.Errorf("LLMBaseURL = %q", c.LLMBaseURL)
	}
	if c.SyncInterval != 90*time.Second {
		t.Errorf("SyncInterval = %v", c.SyncInterval)
	}
	if c.MaxToolTurns != 9 || c.RunnerMaxConcurrent != 4 {
		t.Errorf("int env not read: turns=%d concurrent=%d", c.MaxToolTurns, c.RunnerMaxConcurrent)
	}
	if !c.RunnerAutoApprove {
		t.Error("RUNNER_AUTO_APPROVE=TRUE should parse case-insensitively")
	}
	if !c.Enabled() || !c.AdminEnabled() {
		t.Errorf("fully configured embassy: Enabled=%v AdminEnabled=%v", c.Enabled(), c.AdminEnabled())
	}
	if c.MaskedAPIKey() != "agst_1234…" {
		t.Errorf("MaskedAPIKey = %q, want %q", c.MaskedAPIKey(), "agst_1234…")
	}
}

func TestEnabledNeedsAllThreePlatformValues(t *testing.T) {
	full := map[string]string{
		"PLATFORM_BASE_URL": "https://api.example.com",
		"PLATFORM_API_KEY":  "agst_key",
		"PLATFORM_BASE_ID":  "17",
	}
	for missing := range full {
		t.Run("missing_"+missing, func(t *testing.T) {
			clearRunnerEnv(t)
			for k, v := range full {
				if k == missing {
					continue
				}
				t.Setenv(k, v)
			}
			if ConfigFromEnv().Enabled() {
				t.Errorf("Enabled() must be false without %s", missing)
			}
		})
	}

	clearRunnerEnv(t)
	for k, v := range full {
		t.Setenv(k, v)
	}
	if !ConfigFromEnv().Enabled() {
		t.Error("Enabled() must be true when all three are set")
	}
}

func TestInvalidNumericEnvFallsBackToDefault(t *testing.T) {
	clearRunnerEnv(t)
	t.Setenv("MAX_TOOL_TURNS", "not-a-number")
	t.Setenv("RUNNER_MAX_CONCURRENT", "0")
	t.Setenv("SYNC_INTERVAL", "-5m")

	c := ConfigFromEnv()
	if c.MaxToolTurns != DefaultMaxToolTurns {
		t.Errorf("MaxToolTurns = %d, want default", c.MaxToolTurns)
	}
	if c.RunnerMaxConcurrent != DefaultMaxConcurrent {
		t.Errorf("RunnerMaxConcurrent = %d, want default", c.RunnerMaxConcurrent)
	}
	if c.SyncInterval != DefaultSyncInterval {
		t.Errorf("SyncInterval = %v, want default", c.SyncInterval)
	}
}

func TestMaskedAPIKeyNeverLeaksShortKeys(t *testing.T) {
	if got := (Config{}).MaskedAPIKey(); got != "" {
		t.Errorf("empty key masked to %q", got)
	}
	if got := (Config{PlatformAPIKey: "short"}).MaskedAPIKey(); got != "…" {
		t.Errorf("short key masked to %q, want …", got)
	}
}
