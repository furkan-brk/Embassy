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

// A base URL that is itself a hosted API is a cloud provider on a node,
// whatever LLM_PROVIDER says.
func TestFromNodeEnvCloudBaseURLNeedsOptIn(t *testing.T) {
	for _, tc := range []struct{ provider, url string }{
		{"openai", "https://api.openai.com/v1"},
		{"openai_compat", "https://my-res.openai.azure.com/openai/v1"},
		{"", "https://openrouter.ai/api/v1"},
		{"ollama", "https://api.groq.com/openai/v1"},
	} {
		t.Run(tc.provider+" "+tc.url, func(t *testing.T) {
			clearAllLLMEnv(t)
			t.Setenv("LLM_PROVIDER", tc.provider)
			t.Setenv("LLM_BASE_URL", tc.url)
			t.Setenv("LLM_API_KEY", "sk-x")
			if _, err := FromNodeEnv(); !errors.Is(err, ErrCloudDisabled) {
				t.Fatalf("err = %v, want ErrCloudDisabled", err)
			}
			t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "true")
			if _, err := FromNodeEnv(); err != nil {
				t.Fatalf("with opt-in: %v", err)
			}
		})
	}
}

func TestIsCloudLLMEndpoint(t *testing.T) {
	for url, want := range map[string]bool{
		"https://api.openai.com/v1":         true,
		"https://eu.api.openai.com/v1":      true,
		"https://API.OpenAI.com./v1":        true,
		"http://ollama:11434/v1":            false,
		"http://vllm.internal:8000/v1":      false,
		"https://notapi.openai.com.evil/v1": false,
		"https://evilapi.openai.com/v1":     false,
		"::not a url":                       false,
	} {
		if got := IsCloudLLMEndpoint(url); got != want {
			t.Errorf("IsCloudLLMEndpoint(%q) = %v, want %v", url, got, want)
		}
	}
}

// The platform resolver does not apply the node host rule.
func TestFromEnvAllowsCloudBaseURLOnPlatform(t *testing.T) {
	clearAllLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "openai")
	t.Setenv("LLM_BASE_URL", "https://api.openai.com/v1")
	if _, err := FromEnv(); err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
}
