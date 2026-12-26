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

// A node caller's JSON schema reaches the model, and a runtime that refuses it
// still answers without one.
func TestLocalTextSendsResponseFormat(t *testing.T) {
	refuse := false
	var formats []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		formats = append(formats, body["response_format"])
		if refuse && body["response_format"] != nil {
			http.Error(w, `{"error":{"message":"unsupported"}}`, http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{}"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()
	model, err := NewNodeLocalText(srv.URL+"/v1", "qwen3.5:4b", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithJSONSchema(context.Background(), "x", json.RawMessage(`{"type":"object"}`), true)
	for _, c := range []struct {
		ctx    context.Context
		refuse bool
		want   []bool
	}{
		{context.Background(), false, []bool{false}},
		{ctx, false, []bool{true}},
		{ctx, true, []bool{true, false}},
	} {
		formats, refuse = nil, c.refuse
		if _, err := model.Complete(c.ctx, "s", "p"); err != nil {
			t.Fatal(err)
		}
		if len(formats) != len(c.want) {
			t.Fatalf("calls = %v, want %v", formats, c.want)
		}
		for i, sent := range c.want {
			if (formats[i] != nil) != sent {
				t.Fatalf("calls = %v, want %v", formats, c.want)
			}
		}
	}
}
