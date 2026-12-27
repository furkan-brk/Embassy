// Picks the provider from the environment.

package llm

import (
	"errors"
	"os"
	"strings"

	"github.com/agenttale/shared/pkg/claude"
)

// ErrNotConfigured means no provider could be resolved from the environment.
var ErrNotConfigured = errors.New("llm: no provider configured — set LLM_BASE_URL (+LLM_MODEL) for a local OpenAI-compatible model, or CLAUDE_API_KEY for Anthropic")

// ErrCloudDisabled is returned when a cloud provider (Anthropic/Claude) is
// selected while cloud use is not allowed: on the platform (FromEnv) when
// LLM_CLOUD_ENABLED / EMBASSY_LLM_CLOUD_ENABLED is explicitly "false"; on an
// Embassy node (FromNodeEnv) unless it is explicitly "true" (FR-E3 / F-EXE-01).
var ErrCloudDisabled = errors.New("llm: cloud provider is disabled (set EMBASSY_LLM_CLOUD_ENABLED=true to allow it)")

// Default endpoints and model for local AI runtimes (Ollama & Microsoft Foundry Local).
const (
	DefaultOllamaBaseURL  = "http://ollama:11434/v1"
	DefaultFoundryBaseURL = "http://host.docker.internal:5272/v1"
	DefaultLocalModel     = "phi-3.5-mini"
)

// FromEnv resolves a Provider from the process environment.
//
//	LLM_PROVIDER / EMBASSY_LLM_PROVIDER
//	               "openai" | "openai-compat" | "ollama" | "foundry" |
//	               "foundry-local" | "anthropic" | "stub" (empty = infer)
//	LLM_MODE / EMBASSY_LLM_MODE
//	               "stub" forces the deterministic StubProvider (CI / e2e)
//	LLM_BASE_URL / EMBASSY_LLM_BASE_URL
//	               OpenAI-compatible endpoint root, e.g. http://ollama:11434/v1
//	               or http://host.docker.internal:5272/v1 (Foundry Local)
//	LLM_MODEL / EMBASSY_LLM_MODEL
//	               model id ("phi-3.5-mini", "phi3.5", "llama3.1:8b"); for
//	               anthropic a short name (haiku|sonnet|opus), default sonnet
//	LLM_API_KEY / EMBASSY_LLM_API_KEY
//	               key for either provider; falls back to CLAUDE_API_KEY then
//	               ANTHROPIC_API_KEY (CLAUDE_API_KEY is what pkg/config reads)
//	LLM_CLOUD_ENABLED / EMBASSY_LLM_CLOUD_ENABLED
//	               when explicitly "false", cloud providers are rejected
//
// When LLM_PROVIDER is set it decides. When it is empty, a non-empty
// LLM_BASE_URL wins (a deployment that pointed at a local model meant it);
// otherwise an Anthropic key selects Anthropic.
//
// FromEnv is the platform resolver (cloud allowed unless switched off). An
// on-prem Embassy node uses FromNodeEnv instead.
func FromEnv() (Provider, error) { return fromEnv(false) }

// FromNodeEnv resolves a Provider for an on-prem Embassy node (F-EXE-01,
// FR-E3, NFR-E4). It reads the same variables as FromEnv with node defaults:
//
//   - Cloud providers (Anthropic) are rejected unless LLM_CLOUD_ENABLED /
//     EMBASSY_LLM_CLOUD_ENABLED is explicitly "true" or "1". A stray
//     CLAUDE_API_KEY in the node's environment never selects the cloud.
//   - "openai_compat" / "openai" without LLM_BASE_URL, and an empty
//     LLM_PROVIDER with no LLM_BASE_URL, fall back to the local Ollama
//     endpoint (DefaultOllamaBaseURL, DefaultLocalModel).
func FromNodeEnv() (Provider, error) { return fromEnv(true) }

func fromEnv(node bool) (Provider, error) {
	var (
		mode     = strings.ToLower(firstEnv("LLM_MODE", "EMBASSY_LLM_MODE"))
		provider = strings.ToLower(firstEnv("LLM_PROVIDER", "EMBASSY_LLM_PROVIDER"))
		baseURL  = firstEnv("LLM_BASE_URL", "EMBASSY_LLM_BASE_URL")
		model    = firstEnv("LLM_MODEL", "EMBASSY_LLM_MODEL")
		apiKey   = firstEnv("LLM_API_KEY", "EMBASSY_LLM_API_KEY")
		cloudEnv = strings.ToLower(firstEnv("LLM_CLOUD_ENABLED", "EMBASSY_LLM_CLOUD_ENABLED"))
	)

	if mode == "stub" || provider == "stub" {
		return NewStub(model), nil
	}

	cloudDisabled := cloudEnv == "false" || cloudEnv == "0"
	if node {
		cloudDisabled = cloudEnv != "true" && cloudEnv != "1"
		// An "OpenAI-compatible" endpoint can itself be a cloud API: pointing
		// LLM_BASE_URL at one must not bypass the cloud opt-in.
		if cloudDisabled && baseURL != "" && IsCloudLLMEndpoint(baseURL) {
			return nil, ErrCloudDisabled
		}
	}

	anthropicKey := apiKey
	if anthropicKey == "" {
		anthropicKey = strings.TrimSpace(os.Getenv("CLAUDE_API_KEY"))
	}
	if anthropicKey == "" {
		anthropicKey = strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	}

	switch provider {
	case "openai", "openai-compat", "openai_compat", "openai_compatible":
		if baseURL == "" {
			if !node {
				return nil, ErrNoBaseURL
			}
			return newNodeLocalDefault(model, apiKey)
		}
		return NewOpenAICompat(baseURL, model, apiKey)
	case "ollama":
		if baseURL == "" {
			baseURL = DefaultOllamaBaseURL
		}
		if model == "" {
			model = DefaultLocalModel
		}
		return NewOpenAICompat(baseURL, model, apiKey)
	case "foundry", "foundry-local", "foundry_local":
		if baseURL == "" {
			baseURL = DefaultFoundryBaseURL
		}
		if model == "" {
			model = DefaultLocalModel
		}
		return NewOpenAICompat(baseURL, model, apiKey)
	case "anthropic", "claude":
		if cloudDisabled {
			return nil, ErrCloudDisabled
		}
		if anthropicKey == "" {
			return nil, ErrNoAnthropicClient
		}
		return NewAnthropic(claude.NewClient(anthropicKey), model)
	case "":
		if baseURL != "" {
			return NewOpenAICompat(baseURL, model, apiKey)
		}
		if node {
			// A node never infers the cloud from a stray key: only an
			// explicit opt-in plus a key selects Anthropic; otherwise Ollama.
			if !cloudDisabled && anthropicKey != "" {
				return NewAnthropic(claude.NewClient(anthropicKey), model)
			}
			return newNodeLocalDefault(model, apiKey)
		}
		if anthropicKey != "" {
			if cloudDisabled {
				return nil, ErrCloudDisabled
			}
			return NewAnthropic(claude.NewClient(anthropicKey), model)
		}
		return nil, ErrNotConfigured
	default:
		return nil, errors.New("llm: unknown LLM_PROVIDER " + provider)
	}
}

// newNodeLocalDefault is the Embassy node's default provider: the local
// Ollama OpenAI-compatible endpoint (F-EXE-01 target defaults).
func newNodeLocalDefault(model, apiKey string) (Provider, error) {
	if model == "" {
		model = DefaultLocalModel
	}
	return NewOpenAICompat(DefaultOllamaBaseURL, model, apiKey)
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}
