package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func clearAllLLMEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"LLM_PROVIDER", "LLM_BASE_URL", "LLM_MODEL", "LLM_API_KEY", "LLM_MODE", "LLM_CLOUD_ENABLED",
		"EMBASSY_LLM_PROVIDER", "EMBASSY_LLM_BASE_URL", "EMBASSY_LLM_MODEL", "EMBASSY_LLM_API_KEY",
		"EMBASSY_LLM_MODE", "EMBASSY_LLM_CLOUD_ENABLED",
		"CLAUDE_API_KEY", "ANTHROPIC_API_KEY",
	} {
		t.Setenv(k, "")
	}
}

func TestFromEnvFoundryAndOllamaProviders(t *testing.T) {
	t.Run("foundry defaults to phi-3.5-mini and foundry host URL", func(t *testing.T) {
		clearAllLLMEnv(t)
		t.Setenv("EMBASSY_LLM_PROVIDER", "foundry")

		p, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if p.Name() != "openai-compat" {
			t.Fatalf("Name = %q, want openai-compat", p.Name())
		}
		if p.Model() != "phi-3.5-mini" {
			t.Fatalf("Model = %q, want phi-3.5-mini", p.Model())
		}
	})

	t.Run("ollama defaults to http://ollama:11434/v1 and phi-3.5-mini", func(t *testing.T) {
		clearAllLLMEnv(t)
		t.Setenv("EMBASSY_LLM_PROVIDER", "ollama")

		p, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if p.Name() != "openai-compat" || p.Model() != "phi-3.5-mini" {
			t.Fatalf("got %s/%s, want openai-compat/phi-3.5-mini", p.Name(), p.Model())
		}
	})

	t.Run("stub mode returns deterministic StubProvider", func(t *testing.T) {
		clearAllLLMEnv(t)
		t.Setenv("EMBASSY_LLM_MODE", "stub")
		t.Setenv("EMBASSY_LLM_MODEL", "phi-3.5-mini")

		p, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if p.Name() != "stub" || p.Model() != "phi-3.5-mini" {
			t.Fatalf("got %s/%s, want stub/phi-3.5-mini", p.Name(), p.Model())
		}
		resp, err := p.CompleteWithTools(context.Background(), "sys",
			[]Message{TextMessage("user", "go")},
			[]Tool{{Name: "get_stock", InputSchema: json.RawMessage(`{"type":"object"}`)}})
		if err != nil {
			t.Fatalf("CompleteWithTools: %v", err)
		}
		if resp.StopReason != "tool_use" || len(resp.ToolUses()) != 1 || resp.ToolUses()[0].Name != "get_stock" {
			t.Fatalf("unexpected stub tool_use response: %+v", resp)
		}
	})

	t.Run("cloud disabled blocks anthropic", func(t *testing.T) {
		clearAllLLMEnv(t)
		t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "false")
		t.Setenv("CLAUDE_API_KEY", "sk-ant-test")

		if _, err := FromEnv(); !errors.Is(err, ErrCloudDisabled) {
			t.Fatalf("err = %v, want ErrCloudDisabled", err)
		}
	})
}

func TestFoundryPhiEmbeddedToolCallExtractionAndJSONRepair(t *testing.T) {
	// Simulates Microsoft Foundry Local (phi-3.5-mini-instruct-trtrtx-gpu),
	// which returns tool calls inside markdown JSON in message.content with
	// a trailing comma rather than populating message.tool_calls (R17).
	const body = `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"Here is the tool call:\n` +
		"```json\\n{\\n  \\\"tool_calls\\\": [\\n    {\\n      \\\"name\\\": \\\"get_stock\\\",\\n      \\\"arguments\\\": {\\\"sku\\\": \\\"SKU-101\\\",}\\n    }\\n  ]\\n}\\n```" +
		`","tool_calls":[]}}]}`

	var cap capture
	srv := newFakeServer(t, 200, body, &cap)
	p, err := NewOpenAICompat(srv.URL+"/v1", "phi-3.5-mini", "")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}

	resp, err := p.CompleteWithTools(context.Background(), "check warehouse stock",
		[]Message{TextMessage("user", "Check SKU-101")},
		[]Tool{{Name: "get_stock", Description: "Get stock", InputSchema: json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"}}}`)}})
	if err != nil {
		t.Fatalf("CompleteWithTools: %v", err)
	}
	if resp.StopReason != "tool_use" {
		t.Fatalf("StopReason = %q, want tool_use", resp.StopReason)
	}
	uses := resp.ToolUses()
	if len(uses) != 1 || uses[0].Name != "get_stock" {
		t.Fatalf("ToolUses = %+v, want [get_stock]", uses)
	}
	var args struct {
		SKU string `json:"sku"`
	}
	if err := json.Unmarshal(uses[0].Input, &args); err != nil || args.SKU != "SKU-101" {
		t.Fatalf("repaired args = %q (err=%v), want SKU-101", string(uses[0].Input), err)
	}

	// Verify Phi system prompt received the compact tool hint.
	msgs, _ := cap.body["messages"].([]any)
	first, _ := msgs[0].(map[string]any)
	sysContent, _ := first["content"].(string)
	if !strings.Contains(sysContent, "Available tools JSON:") {
		t.Fatalf("expected Phi system prompt to contain tool schema hint, got %q", sysContent)
	}
}

func TestFoundryModelAliasResolutionOnRetry(t *testing.T) {
	var modelsQueried bool
	var modelsSeen []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			modelsQueried = true
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"phi-3.5-mini-instruct-trtrtx-gpu","parent":"phi-3.5-mini"}]}`))
		case "/v1/chat/completions":
			var req struct {
				Model string `json:"model"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			modelsSeen = append(modelsSeen, req.Model)
			if req.Model == "phi-3.5-mini" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"message":"unknown model alias phi-3.5-mini"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"resolved ok"}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	p, err := NewOpenAICompat(srv.URL+"/v1", "phi-3.5-mini", "")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}
	out, err := p.Complete(context.Background(), "", "hello")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "resolved ok" {
		t.Fatalf("out = %q, want resolved ok", out)
	}
	if !modelsQueried {
		t.Fatal("expected /v1/models to be queried on alias fallback")
	}
	if len(modelsSeen) != 2 || modelsSeen[1] != "phi-3.5-mini-instruct-trtrtx-gpu" {
		t.Fatalf("modelsSeen = %v, want [phi-3.5-mini phi-3.5-mini-instruct-trtrtx-gpu]", modelsSeen)
	}
}

// A runtime that rejects native tools gets them in the prompt instead, and the
// call the model writes as text must come back as a tool_use block.
func TestNativeToolsRejected_PromptRetryReturnsToolUse(t *testing.T) {
	var withTools []bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		_, native := req["tools"]
		withTools = append(withTools, native)
		if native {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"model does not support tools"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"tool_calls\":[{\"name\":\"get_stock\",\"arguments\":{\"sku\":\"SKU-101\"}}]}"}}]}`))
	}))
	defer srv.Close()

	p, err := NewOpenAICompat(srv.URL+"/v1", "local-model", "")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.CompleteWithTools(context.Background(), "sys",
		[]Message{TextMessage("user", "Check SKU-101")},
		[]Tool{{Name: "get_stock", InputSchema: json.RawMessage(`{"type":"object"}`)}})
	if err != nil {
		t.Fatal(err)
	}
	if uses := resp.ToolUses(); resp.StopReason != "tool_use" || len(uses) != 1 || uses[0].Name != "get_stock" {
		t.Fatalf("stop=%q uses=%+v, want one get_stock call", resp.StopReason, uses)
	}
	if len(withTools) != 2 || !withTools[0] || withTools[1] {
		t.Fatalf("native tools per request = %v, want [true false]", withTools)
	}
}
