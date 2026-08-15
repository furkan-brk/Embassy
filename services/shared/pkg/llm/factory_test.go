package llm

import (
	"context"
	"errors"
	"testing"
)

// clearLLMEnv isolates each case from the developer's real environment.
func clearLLMEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"LLM_PROVIDER", "LLM_BASE_URL", "LLM_MODEL", "LLM_API_KEY", "CLAUDE_API_KEY", "ANTHROPIC_API_KEY"} {
		t.Setenv(k, "")
	}
}

func TestFromEnvBaseURLWinsWhenProviderUnset(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("LLM_BASE_URL", "http://localhost:11434/v1")
	t.Setenv("LLM_MODEL", "qwen2.5:14b")
	t.Setenv("CLAUDE_API_KEY", "sk-anthropic")

	p, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if p.Name() != "openai-compat" {
		t.Fatalf("Name = %q, want openai-compat", p.Name())
	}
	if p.Model() != "qwen2.5:14b" {
		t.Fatalf("Model = %q", p.Model())
	}
}

func TestFromEnvAnthropicWhenOnlyKeyPresent(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("CLAUDE_API_KEY", "sk-anthropic")

	p, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if p.Name() != "anthropic" || p.Model() != "sonnet" {
		t.Fatalf("got %s/%s, want anthropic/sonnet", p.Name(), p.Model())
	}
}

func TestFromEnvAnthropicKeyFallbackChain(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-fallback")

	p, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if p.Name() != "anthropic" {
		t.Fatalf("Name = %q, want anthropic", p.Name())
	}
}

func TestFromEnvExplicitProviderOverridesInference(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "anthropic")
	t.Setenv("LLM_BASE_URL", "http://localhost:11434/v1")
	t.Setenv("LLM_API_KEY", "sk-explicit")

	p, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if p.Name() != "anthropic" {
		t.Fatalf("Name = %q — an explicit LLM_PROVIDER must win over LLM_BASE_URL", p.Name())
	}
}

func TestFromEnvOpenAIWithoutBaseURLIsAnError(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "openai")

	if _, err := FromEnv(); !errors.Is(err, ErrNoBaseURL) {
		t.Fatalf("err = %v, want ErrNoBaseURL", err)
	}
}

func TestFromEnvAnthropicWithoutKeyIsAnError(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "anthropic")

	if _, err := FromEnv(); !errors.Is(err, ErrNoAnthropicClient) {
		t.Fatalf("err = %v, want ErrNoAnthropicClient", err)
	}
}

func TestFromEnvNothingConfigured(t *testing.T) {
	clearLLMEnv(t)

	if _, err := FromEnv(); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v, want ErrNotConfigured", err)
	}
}

func TestFromEnvUnknownProvider(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("LLM_PROVIDER", "llamafile")

	if _, err := FromEnv(); err == nil {
		t.Fatal("expected an error for an unknown LLM_PROVIDER")
	}
}

// --- adapters ---------------------------------------------------------------

type recordingProvider struct {
	system, prompt string
}

func (r *recordingProvider) Name() string  { return "fake" }
func (r *recordingProvider) Model() string { return "fake" }
func (r *recordingProvider) Complete(_ context.Context, system, prompt string) (string, error) {
	r.system, r.prompt = system, prompt
	return "ok", nil
}
func (r *recordingProvider) CompleteWithTools(context.Context, string, []Message, []Tool) (*Response, error) {
	return &Response{StopReason: "end_turn"}, nil
}

func TestAsCompleterSendsPromptWithEmptySystem(t *testing.T) {
	rec := &recordingProvider{}
	c := AsCompleter(rec)
	out, err := c.Complete(context.Background(), "do the thing")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "ok" {
		t.Fatalf("out = %q", out)
	}
	if rec.system != "" || rec.prompt != "do the thing" {
		t.Fatalf("system=%q prompt=%q", rec.system, rec.prompt)
	}
}

func TestAsInferencePassesSystemThrough(t *testing.T) {
	rec := &recordingProvider{}
	i := AsInference(rec)
	if _, err := i.Complete(context.Background(), "sys", "user"); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if rec.system != "sys" || rec.prompt != "user" {
		t.Fatalf("system=%q prompt=%q", rec.system, rec.prompt)
	}
}

func TestAdaptersReturnNilForNilProvider(t *testing.T) {
	if AsCompleter(nil) != nil {
		t.Error("AsCompleter(nil) should be nil so callers keep their disabled checks")
	}
	if AsInference(nil) != nil {
		t.Error("AsInference(nil) should be nil")
	}
}
