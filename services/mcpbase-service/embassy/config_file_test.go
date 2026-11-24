package embassy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "embassy.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// F-FND-03 Step 1: env > YAML > default.
func TestConfigFilePrecedence(t *testing.T) {
	p := writeYAML(t, "STATE_DIR: /from/yaml\nSYNC_INTERVAL: 2m\nEMBASSY_LLM_MODEL: phi3.5\nEMBASSY_OFFICER_WALLETS:\n  - 0xaaa\n  - 0xbbb\n")
	t.Setenv("EMBASSY_CONFIG", p)
	t.Setenv("SYNC_INTERVAL", "7m") // env wins
	for _, k := range []string{"STATE_DIR", "EMBASSY_LLM_MODEL", "EMBASSY_OFFICER_WALLETS", "SCHEDULE_TICK"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}

	applied, err := ApplyConfigFile()
	if err != nil {
		t.Fatalf("ApplyConfigFile: %v", err)
	}
	if strings.Join(applied, ",") != "EMBASSY_LLM_MODEL,EMBASSY_OFFICER_WALLETS,STATE_DIR" {
		t.Fatalf("applied = %v (SYNC_INTERVAL is set in env and must not be overwritten)", applied)
	}
	c := ConfigFromEnv()
	if c.StateDir != "/from/yaml" {
		t.Errorf("StateDir = %q, want the YAML value", c.StateDir)
	}
	if c.SyncInterval.String() != "7m0s" {
		t.Errorf("SyncInterval = %v, want the env value 7m", c.SyncInterval)
	}
	if c.ScheduleTick != DefaultScheduleTick {
		t.Errorf("ScheduleTick = %v, want the default", c.ScheduleTick)
	}
	if os.Getenv("EMBASSY_OFFICER_WALLETS") != "0xaaa,0xbbb" {
		t.Errorf("YAML list = %q, want the comma form", os.Getenv("EMBASSY_OFFICER_WALLETS"))
	}
}

func TestNoConfigFileIsFine(t *testing.T) {
	t.Setenv("EMBASSY_CONFIG", "")
	if applied, err := ApplyConfigFile(); err != nil || applied != nil {
		t.Fatalf("got %v, %v", applied, err)
	}
}

// F-FND-03 Step 2: a secret in the file refuses startup.
func TestConfigFileRejectsSecretsAndUnknownKeys(t *testing.T) {
	for name, body := range map[string]string{
		"token":          "MCP_TOKEN: abc\n",
		"admin token":    "MCP_ADMIN_TOKEN: abc\n",
		"api key":        "PLATFORM_API_KEY: agst_x\n",
		"jwt secret":     "EMBASSY_JWT_SECRET: kkkk\n",
		"fcm server key": "EMBASSY_FCM_SERVER_KEY: k\n",
		"llm api key":    "EMBASSY_LLM_API_KEY: sk\n",
		"passphrase":     "EMBASSY_PASSPHRASE: p\n",
		"encryption key": "EMBASSY_KEY_ENCRYPTION_KEY: x\n",
		"unknown":        "STAET_DIR: /typo\n",
		"lowercase":      "state_dir: /x\n",
		"nested":         "EMBASSY_LISTEN_API:\n  port: 1\n",
		"bad yaml":       "a: [\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := LoadConfigFile(writeYAML(t, body))
			if !errors.Is(err, ErrConfigInvalid) {
				t.Fatalf("err = %v, want CONFIG_INVALID", err)
			}
		})
	}
}

func TestConfigFileAllowsSecretFilePaths(t *testing.T) {
	kv, err := LoadConfigFile(writeYAML(t, "EMBASSY_TLS_KEY: /certs/node-b-key.pem\nEMBASSY_PASSPHRASE_FILE: /run/secrets/pass\nEMBASSY_FCM_CREDENTIALS_FILE: /run/fcm.json\nPATHFINDER_DOCKER: true\nMAX_TOOL_TURNS: 5\n"))
	if err != nil {
		t.Fatalf("paths to secrets must be allowed: %v", err)
	}
	if kv["PATHFINDER_DOCKER"] != "true" || kv["MAX_TOOL_TURNS"] != "5" {
		t.Fatalf("scalar conversion: %v", kv)
	}
}

func TestValidateEnv(t *testing.T) {
	clear := func() {
		for _, k := range []string{"SYNC_INTERVAL", "SCHEDULE_TICK", "MAX_TOOL_TURNS", "RUNNER_MAX_CONCURRENT", "PORT", "RUNNER_AUTO_APPROVE", "LLM_CLOUD_ENABLED", "EMBASSY_LLM_CLOUD_ENABLED", "EMBASSY_DEV_KEYS", "PLATFORM_BASE_URL", "PLATFORM_API_KEY", "PLATFORM_BASE_ID"} {
			t.Setenv(k, "")
		}
	}
	clear()
	if err := ValidateEnv(); err != nil {
		t.Fatalf("empty env: %v", err)
	}
	for _, tc := range []struct{ k, v string }{
		{"SYNC_INTERVAL", "5"}, {"SCHEDULE_TICK", "-1s"}, {"MAX_TOOL_TURNS", "many"},
		{"PORT", "0"}, {"RUNNER_AUTO_APPROVE", "yes"}, {"EMBASSY_LLM_CLOUD_ENABLED", "maybe"},
		{"PLATFORM_BASE_URL", "https://p"},
	} {
		t.Run(tc.k+"="+tc.v, func(t *testing.T) {
			clear()
			t.Setenv(tc.k, tc.v)
			err := ValidateEnv()
			if !errors.Is(err, ErrConfigInvalid) {
				t.Fatalf("err = %v, want CONFIG_INVALID", err)
			}
		})
	}
	clear()
	t.Setenv("PLATFORM_BASE_URL", "https://p")
	t.Setenv("PLATFORM_API_KEY", "agst_x")
	t.Setenv("PLATFORM_BASE_ID", "7")
	t.Setenv("SYNC_INTERVAL", "90s")
	t.Setenv("RUNNER_AUTO_APPROVE", "false")
	if err := ValidateEnv(); err != nil {
		t.Fatalf("valid env rejected: %v", err)
	}
}

// The example file shipped with the repo must load as-is.
func TestExampleConfigFileLoads(t *testing.T) {
	p := filepath.Join("..", "..", "..", "dev", "embassy", "embassy.example.yaml")
	if _, err := LoadConfigFile(p); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
}

// YAML would read an unquoted 0x… wallet as a hex integer; the loader keeps
// every scalar exactly as written.
func TestConfigFileKeepsScalarsVerbatim(t *testing.T) {
	kv, err := LoadConfigFile(writeYAML(t, "EMBASSY_OWNER_WALLET: 0x1111111111111111111111111111111111111111\nEMBASSY_OFFICER_WALLETS: [0x2222222222222222222222222222222222222222, 0x0a]\nSYNC_INTERVAL: 5m\nPORT: 08090\nEMBASSY_NODE_ADDR: ~\n"))
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"EMBASSY_OWNER_WALLET":    "0x1111111111111111111111111111111111111111",
		"EMBASSY_OFFICER_WALLETS": "0x2222222222222222222222222222222222222222,0x0a",
		"SYNC_INTERVAL":           "5m",
		"PORT":                    "08090",
		"EMBASSY_NODE_ADDR":       "",
	} {
		if kv[k] != want {
			t.Errorf("%s = %q, want %q", k, kv[k], want)
		}
	}
	if _, err := LoadConfigFile(writeYAML(t, "PORT: 1\nPORT: 2\n")); !errors.Is(err, ErrConfigInvalid) {
		t.Errorf("duplicate key err = %v", err)
	}
	if _, err := LoadConfigFile(writeYAML(t, "- a\n- b\n")); !errors.Is(err, ErrConfigInvalid) {
		t.Errorf("top-level list err = %v", err)
	}
}
