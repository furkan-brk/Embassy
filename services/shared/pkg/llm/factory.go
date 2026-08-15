package llm

import (
	"errors"
	"os"
	"strings"

	"github.com/agenttale/shared/pkg/claude"
)

// ErrNotConfigured means no provider could be resolved from the environment.
var ErrNotConfigured = errors.New("llm: no provider configured — set LLM_BASE_URL (+LLM_MODEL) for a local OpenAI-compatible model, or CLAUDE_API_KEY for Anthropic")

// FromEnv resolves a Provider from the process environment.
//
//	LLM_PROVIDER   "anthropic" | "openai" (empty = infer)
//	LLM_BASE_URL   OpenAI-compatible endpoint root, e.g. http://localhost:11434/v1
//	LLM_MODEL      model id ("qwen2.5:14b"); for anthropic a short name
//	               (haiku|sonnet|opus), default sonnet
//	LLM_API_KEY    key for either provider; falls back to CLAUDE_API_KEY then
//	               ANTHROPIC_API_KEY (CLAUDE_API_KEY is what pkg/config reads)
//
// When LLM_PROVIDER is set it decides. When it is empty, a non-empty
// LLM_BASE_URL wins (a deployment that pointed at a local model meant it);
// otherwise an Anthropic key selects Anthropic.
func FromEnv() (Provider, error) {
	var (
		provider = strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER")))
		baseURL  = strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
		model    = strings.TrimSpace(os.Getenv("LLM_MODEL"))
		apiKey   = strings.TrimSpace(os.Getenv("LLM_API_KEY"))
	)

	anthropicKey := apiKey
	if anthropicKey == "" {
		anthropicKey = strings.TrimSpace(os.Getenv("CLAUDE_API_KEY"))
	}
	if anthropicKey == "" {
		anthropicKey = strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	}

	switch provider {
	case "openai", "openai-compat", "openai_compatible":
		if baseURL == "" {
			return nil, ErrNoBaseURL
		}
		return NewOpenAICompat(baseURL, model, apiKey)
	case "anthropic", "claude":
		if anthropicKey == "" {
			return nil, ErrNoAnthropicClient
		}
		return NewAnthropic(claude.NewClient(anthropicKey), model)
	case "":
		if baseURL != "" {
			return NewOpenAICompat(baseURL, model, apiKey)
		}
		if anthropicKey != "" {
			return NewAnthropic(claude.NewClient(anthropicKey), model)
		}
		return nil, ErrNotConfigured
	default:
		return nil, errors.New("llm: unknown LLM_PROVIDER " + provider)
	}
}
