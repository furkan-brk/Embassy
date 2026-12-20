package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A local model with a thinking pass (Qwen 3.5 on Ollama) spends its whole
// token budget on reasoning unless the node asks it not to.
func TestLocalTextSendsReasoningEffortOnlyWhenSet(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = nil
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"tamam"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()

	cases := []struct {
		env, want string
	}{
		{"none", "none"},
		{"LOW", "low"},
		{"", ""},
		{"off", ""},
	}
	for _, tc := range cases {
		t.Run("env="+tc.env, func(t *testing.T) {
			t.Setenv("EMBASSY_LLM_REASONING_EFFORT", tc.env)
			model, err := NewNodeLocalText(srv.URL+"/v1", "qwen3.5:9b", "")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := model.Complete(context.Background(), "sistem", "merhaba"); err != nil {
				t.Fatal(err)
			}
			checkReasoningField(t, "Complete", got, tc.want)
			if _, err := model.CompleteManaged(context.Background(), "sistem", []Message{TextMessage("user", "merhaba")}, nil, 64); err != nil {
				t.Fatal(err)
			}
			checkReasoningField(t, "CompleteManaged", got, tc.want)
		})
	}
}

func checkReasoningField(t *testing.T, call string, body map[string]any, want string) {
	t.Helper()
	v, ok := body["reasoning_effort"]
	if want == "" {
		if ok {
			t.Fatalf("%s sent reasoning_effort=%v, want none sent", call, v)
		}
		return
	}
	if v != want {
		t.Fatalf("%s sent reasoning_effort=%v, want %q", call, v, want)
	}
}
