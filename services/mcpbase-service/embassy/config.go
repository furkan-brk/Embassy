// Reads the runner's settings from the environment.

package embassy

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults for the optional runner env. They are exported so the wiring in
// cmd/mcpbase and the SERVICE.md env table stay in step.
const (
	DefaultStateDir      = "./mcpbase-state"
	DefaultSyncInterval  = 5 * time.Minute
	DefaultMaxToolTurns  = 5
	DefaultMaxConcurrent = 1
	// DefaultScheduleTick is much finer than DefaultSyncInterval: cron
	// expressions here have minute resolution, so the loop must look for due
	// assignments well inside a minute to fire them on the right minute.
	DefaultScheduleTick = 30 * time.Second
)

// Config is the runner's whole configuration surface, read from env exactly
// once at startup. Secrets live here and never on disk.
type Config struct {
	PlatformBaseURL string
	PlatformAPIKey  string
	PlatformBaseID  string

	StateDir     string
	SyncInterval time.Duration
	ScheduleTick time.Duration

	LLMProvider string
	LLMBaseURL  string
	LLMModel    string
	LLMAPIKey   string

	MaxToolTurns int

	MCPAdminToken string

	RunnerAutoApprove   bool
	RunnerMaxConcurrent int
}

// ConfigFromEnv reads the runner env, applying defaults for everything but the
// three platform identity values — those stay empty so Enabled() can tell a
// deliberately unconfigured embassy from a misconfigured one.
func ConfigFromEnv() Config {
	c := Config{
		PlatformBaseURL: strings.TrimRight(env("PLATFORM_BASE_URL"), "/"),
		PlatformAPIKey:  env("PLATFORM_API_KEY"),
		PlatformBaseID:  env("PLATFORM_BASE_ID"),

		StateDir:     env("STATE_DIR"),
		SyncInterval: envDuration("SYNC_INTERVAL", DefaultSyncInterval),
		ScheduleTick: envDuration("SCHEDULE_TICK", DefaultScheduleTick),

		LLMProvider: firstNonEmptyEnv("LLM_PROVIDER", "EMBASSY_LLM_PROVIDER"),
		LLMBaseURL:  strings.TrimRight(firstNonEmptyEnv("LLM_BASE_URL", "EMBASSY_LLM_BASE_URL"), "/"),
		LLMModel:    firstNonEmptyEnv("LLM_MODEL", "EMBASSY_LLM_MODEL"),
		LLMAPIKey:   firstNonEmptyEnv("LLM_API_KEY", "EMBASSY_LLM_API_KEY"),

		MaxToolTurns: envInt("MAX_TOOL_TURNS", DefaultMaxToolTurns),

		MCPAdminToken: env("MCP_ADMIN_TOKEN"),

		RunnerAutoApprove:   envBool("RUNNER_AUTO_APPROVE"),
		RunnerMaxConcurrent: envInt("RUNNER_MAX_CONCURRENT", DefaultMaxConcurrent),
	}
	if c.StateDir == "" {
		c.StateDir = DefaultStateDir
	}
	return c
}

// Enabled reports whether the runner may start. Without all three platform
// values the binary keeps its original DB-less, outbound-free behaviour.
func (c Config) Enabled() bool {
	return c.PlatformBaseURL != "" && c.PlatformAPIKey != "" && c.PlatformBaseID != ""
}

// AIEnabled reports whether an LLM provider is configured, either as part of
// the platform runner or standalone via LLM_* / EMBASSY_LLM_* environment variables.
func (c Config) AIEnabled() bool {
	return c.Enabled() ||
		c.LLMProvider != "" ||
		c.LLMBaseURL != "" ||
		c.LLMModel != "" ||
		firstNonEmptyEnv("LLM_MODE", "EMBASSY_LLM_MODE") != ""
}

// AdminEnabled reports whether the local approval surface may be mounted. No
// token means no admin route at all, rather than an unauthenticated one.
func (c Config) AdminEnabled() bool { return c.MCPAdminToken != "" }

// ErrAutoApproveInProduction: RUNNER_AUTO_APPROVE skips the Officer, so a
// production node refuses to start with it (F-DLV-01, K-14).
var ErrAutoApproveInProduction = errors.New("embassy: RUNNER_AUTO_APPROVE is not allowed in production")

// Validate checks settings that are never allowed in production.
func (c Config) Validate(production bool) error {
	if production && c.RunnerAutoApprove {
		return ErrAutoApproveInProduction
	}
	return nil
}

// MaskedAPIKey renders the platform key for /health and logs: prefix only.
func (c Config) MaskedAPIKey() string {
	k := c.PlatformAPIKey
	if k == "" {
		return ""
	}
	if len(k) <= 9 {
		return "…"
	}
	return k[:9] + "…"
}

func env(key string) string { return strings.TrimSpace(os.Getenv(key)) }

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := env(k); v != "" {
			return v
		}
	}
	return ""
}

func envInt(key string, def int) int {
	n, err := strconv.Atoi(env(key))
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func envBool(key string) bool {
	return strings.EqualFold(env(key), "true")
}

func envDuration(key string, def time.Duration) time.Duration {
	d, err := time.ParseDuration(env(key))
	if err != nil || d <= 0 {
		return def
	}
	return d
}
