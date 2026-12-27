// Reads the node's settings from a YAML file and rejects unknown or secret
// keys.

package embassy

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Node configuration file (F-FND-03, NFR-S1).
//
// EMBASSY_CONFIG names a YAML file whose top-level keys are the same names as
// the environment variables (STATE_DIR, EMBASSY_LISTEN_API, ...). At startup
// ApplyConfigFile copies every key that is not already set in the
// environment into it, so precedence is env > YAML > built-in default and
// every reader in the binary (runner, gateway, LLM factory) sees one
// configuration without a second loader.
//
// Secrets are never accepted from the file: tokens, keys, passwords and
// passphrases come from the environment (or the keyring) only. Paths to
// secret files (*_FILE, EMBASSY_TLS_KEY) are fine.

// ConfigErrorCode is the error catalogue code for an invalid node
// configuration (gateway.ErrCodeConfigInvalid).
const ConfigErrorCode = "CONFIG_INVALID"

// ConfigError reports one invalid setting; the node refuses to start.
type ConfigError struct {
	Key string
	Msg string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("%s: %s: %s", ConfigErrorCode, e.Key, e.Msg)
}

// ErrConfigInvalid matches any *ConfigError with errors.Is.
var ErrConfigInvalid = errors.New(ConfigErrorCode)

func (e *ConfigError) Is(target error) bool { return target == ErrConfigInvalid }

// knownConfigKeys are the settings the node reads that do not carry one of
// the knownConfigPrefixes. Keep in step with dev/embassy/.env.example.
var knownConfigKeys = map[string]bool{
	"PORT": true, "PROJECT_NAME": true, "UPSTREAM_BASE_URL": true, "SPEC_URL": true, "SPEC_FILE": true,
	"STATE_DIR": true, "SYNC_INTERVAL": true, "SCHEDULE_TICK": true, "MAX_TOOL_TURNS": true,
	"PLATFORM_BASE_URL": true, "PLATFORM_BASE_ID": true,
	"RUNNER_AUTO_APPROVE": true, "RUNNER_MAX_CONCURRENT": true,
	"LLM_PROVIDER": true, "LLM_BASE_URL": true, "LLM_MODEL": true, "LLM_MODE": true, "LLM_CLOUD_ENABLED": true,
	"ADMIN_WALLETS": true, "APP_ENV": true, "MCP_ENV": true,
}

var knownConfigPrefixes = []string{"EMBASSY_", "PATHFINDER_", "DISCOVER_"}

var configKeyPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// isSecretConfigKey reports whether key names a secret value.
func isSecretConfigKey(key string) bool {
	if strings.HasSuffix(key, "_FILE") || strings.HasSuffix(key, "_PUBLIC_KEY") || key == "EMBASSY_TLS_KEY" {
		return false
	}
	for _, w := range []string{"TOKEN", "SECRET", "PASSWORD", "PASSPHRASE", "API_KEY", "PRIVATE_KEY", "CREDENTIAL"} {
		if strings.Contains(key, w) {
			return true
		}
	}
	return strings.HasSuffix(key, "_KEY")
}

func isKnownConfigKey(key string) bool {
	if knownConfigKeys[key] {
		return true
	}
	for _, p := range knownConfigPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

// LoadConfigFile parses the YAML file at path into env-style key/value pairs.
// Unknown keys, nested values and secret keys are errors.
func LoadConfigFile(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, &ConfigError{Key: "EMBASSY_CONFIG", Msg: err.Error()}
	}
	// Decode to nodes, not typed values: scalars are kept as written, so an
	// unquoted wallet "0xabc…" is not read as a hex integer and "08" keeps
	// its zero. Env values are strings anyway.
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, &ConfigError{Key: "EMBASSY_CONFIG", Msg: "not valid YAML: " + err.Error()}
	}
	out := map[string]string{}
	if len(doc.Content) == 0 {
		return out, nil // empty file
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, &ConfigError{Key: "EMBASSY_CONFIG", Msg: "the file must be a mapping of KEY: value"}
	}
	type pair struct {
		key string
		val *yaml.Node
	}
	pairs := make([]pair, 0, len(root.Content)/2)
	for i := 0; i+1 < len(root.Content); i += 2 {
		pairs = append(pairs, pair{root.Content[i].Value, root.Content[i+1]})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].key < pairs[j].key }) // deterministic first error
	for _, p := range pairs {
		k, v := p.key, p.val
		switch {
		case !configKeyPattern.MatchString(k):
			return nil, &ConfigError{Key: k, Msg: "keys are environment variable names (A-Z, 0-9, _)"}
		case isSecretConfigKey(k):
			return nil, &ConfigError{Key: k, Msg: "secrets are not accepted in the config file; set it in the environment or the keyring"}
		case !isKnownConfigKey(k):
			return nil, &ConfigError{Key: k, Msg: "unknown setting (typo?)"}
		case hasKey(out, k):
			return nil, &ConfigError{Key: k, Msg: "set twice"}
		}
		switch v.Kind {
		case yaml.ScalarNode:
			if v.Tag == "!!null" {
				out[k] = ""
			} else {
				out[k] = v.Value
			}
		case yaml.SequenceNode:
			parts := make([]string, 0, len(v.Content))
			for _, e := range v.Content {
				if e.Kind != yaml.ScalarNode {
					return nil, &ConfigError{Key: k, Msg: "lists may only hold plain values"}
				}
				parts = append(parts, e.Value)
			}
			out[k] = strings.Join(parts, ",") // same as the comma-separated env form
		default:
			return nil, &ConfigError{Key: k, Msg: "nested values are not supported"}
		}
	}
	return out, nil
}

// ApplyConfigFile loads EMBASSY_CONFIG (if set) and copies every key that is
// not already present in the environment into it. It returns the keys taken
// from the file.
func ApplyConfigFile() ([]string, error) {
	path := strings.TrimSpace(os.Getenv("EMBASSY_CONFIG"))
	if path == "" {
		return nil, nil
	}
	kv, err := LoadConfigFile(path)
	if err != nil {
		return nil, err
	}
	var applied []string
	for k, v := range kv {
		if _, set := os.LookupEnv(k); set {
			continue // env wins
		}
		if err := os.Setenv(k, v); err != nil {
			return nil, &ConfigError{Key: k, Msg: err.Error()}
		}
		applied = append(applied, k)
	}
	sort.Strings(applied)
	return applied, nil
}

// ValidateEnv checks the settings that would otherwise fall back to a
// default silently, so a typo stops the node with a clear message.
func ValidateEnv() error {
	for _, k := range []string{"SYNC_INTERVAL", "SCHEDULE_TICK"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if d, err := time.ParseDuration(v); err != nil || d <= 0 {
				return &ConfigError{Key: k, Msg: fmt.Sprintf("%q is not a positive duration (e.g. 5m, 30s)", v)}
			}
		}
	}
	for _, k := range []string{"MAX_TOOL_TURNS", "RUNNER_MAX_CONCURRENT", "PORT"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if n, err := strconv.Atoi(v); err != nil || n <= 0 {
				return &ConfigError{Key: k, Msg: fmt.Sprintf("%q is not a positive integer", v)}
			}
		}
	}
	for _, k := range []string{"RUNNER_AUTO_APPROVE", "LLM_CLOUD_ENABLED", "EMBASSY_LLM_CLOUD_ENABLED", "EMBASSY_DEV_KEYS"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if _, err := strconv.ParseBool(v); err != nil {
				return &ConfigError{Key: k, Msg: fmt.Sprintf("%q is not true/false", v)}
			}
		}
	}
	// The runner needs all three platform values or none of them.
	set := 0
	for _, k := range []string{"PLATFORM_BASE_URL", "PLATFORM_API_KEY", "PLATFORM_BASE_ID"} {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			set++
		}
	}
	if set != 0 && set != 3 {
		return &ConfigError{Key: "PLATFORM_*", Msg: "set PLATFORM_BASE_URL, PLATFORM_API_KEY and PLATFORM_BASE_ID together, or none of them"}
	}
	return nil
}

func hasKey(m map[string]string, k string) bool { _, ok := m[k]; return ok }
