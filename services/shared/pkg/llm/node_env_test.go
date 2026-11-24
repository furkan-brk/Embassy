package llm

import (
	"errors"
	"testing"
)

// F-EXE-01 / FR-E3: on an Embassy node the cloud provider is opt-in and the
// local Ollama endpoint is the default.

func TestFromNodeEnvCloudIsOffByDefault(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"explicit anthropic, flag unset", map[string]string{"EMBASSY_LLM_PROVIDER": "anthropic", "CLAUDE_API_KEY": "sk-ant"}},
		{"explicit claude, flag false", map[string]string{"LLM_PROVIDER": "claude", "LLM_API_KEY": "sk-ant", "LLM_CLOUD_ENABLED": "false"}},
		{"explicit anthropic, flag garbage", map[string]string{"LLM_PROVIDER": "anthropic", "LLM_API_KEY": "sk-ant", "LLM_CLOUD_ENABLED": "yes"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearAllLLMEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if _, err := FromNodeEnv(); !errors.Is(err, ErrCloudDisabled) {
				t.Fatalf("err = %v, want ErrCloudDisabled", err)
			}
		})
	}
}

func TestFromNodeEnvStrayKeyNeverSelectsCloud(t *testing.T) {
	clearAllLLMEnv(t)
	t.Setenv("CLAUDE_API_KEY", "sk-ant")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-2")

	p, err := FromNodeEnv()
	if err != nil {
		t.Fatalf("FromNodeEnv: %v", err)
	}
	if p.Name() != "openai-compat" || p.Model() != DefaultLocalModel {
		t.Fatalf("got %s/%s, want openai-compat/%s (local default)", p.Name(), p.Model(), DefaultLocalModel)
	}
}

func TestFromNodeEnvCloudAllowedWithExplicitOptIn(t *testing.T) {
	for _, flag := range []string{"true", "1", "TRUE"} {
		t.Run(flag, func(t *testing.T) {
			clearAllLLMEnv(t)
			t.Setenv("EMBASSY_LLM_PROVIDER", "anthropic")
			t.Setenv("CLAUDE_API_KEY", "sk-ant")
			t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", flag)

			p, err := FromNodeEnv()
			if err != nil {
				t.Fatalf("FromNodeEnv: %v", err)
			}
			if p.Name() != "anthropic" {
				t.Fatalf("Name = %q, want anthropic", p.Name())
			}
		})
	}
}

func TestFromNodeEnvOpenAICompatDefaultsToOllama(t *testing.T) {
	for _, name := range []string{"openai_compat", "openai-compat", "openai"} {
		t.Run(name, func(t *testing.T) {
			clearAllLLMEnv(t)
			t.Setenv("LLM_PROVIDER", name)
			t.Setenv("LLM_MODEL", "llama3.1:8b")

			p, err := FromNodeEnv()
			if err != nil {
				t.Fatalf("FromNodeEnv: %v", err)
			}
			if p.Name() != "openai-compat" || p.Model() != "llama3.1:8b" {
				t.Fatalf("got %s/%s", p.Name(), p.Model())
			}
		})
	}
}

func TestFromNodeEnvExplicitBaseURLWins(t *testing.T) {
	clearAllLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "openai_compat")
	t.Setenv("LLM_BASE_URL", "http://vllm:8000/v1")
	t.Setenv("LLM_MODEL", "qwen2.5:14b")

	p, err := FromNodeEnv()
	if err != nil {
		t.Fatalf("FromNodeEnv: %v", err)
	}
	if p.Model() != "qwen2.5:14b" {
		t.Fatalf("Model = %q", p.Model())
	}
}

// The platform resolver keeps its behaviour: cloud stays allowed by default
// and openai_compat without a base URL is still a configuration error.
func TestFromEnvPlatformBehaviourUnchanged(t *testing.T) {
	clearAllLLMEnv(t)
	t.Setenv("CLAUDE_API_KEY", "sk-ant")
	p, err := FromEnv()
	if err != nil || p.Name() != "anthropic" {
		t.Fatalf("FromEnv = %v, %v; want anthropic", p, err)
	}

	clearAllLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "openai_compat")
	if _, err := FromEnv(); !errors.Is(err, ErrNoBaseURL) {
		t.Fatalf("err = %v, want ErrNoBaseURL", err)
	}
}
