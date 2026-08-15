package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// capture records what the fake endpoint saw.
type capture struct {
	authHeader string
	body       map[string]any
}

func newFakeServer(t *testing.T, status int, respBody string, cap *capture) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		cap.authHeader = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &cap.body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, respBody)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newProvider(t *testing.T, srv *httptest.Server, apiKey string) Provider {
	t.Helper()
	p, err := NewOpenAICompat(srv.URL+"/v1", "qwen2.5:14b", apiKey)
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}
	return p
}

func TestToolCallsNormalizedToToolUseBlocks(t *testing.T) {
	const body = `{"choices":[{"finish_reason":"tool_calls","message":{"content":"",
		"tool_calls":[{"id":"call_1","type":"function","function":{"name":"list_files","arguments":"{\"path\":\"/etc\"}"}}]}}]}`

	var cap capture
	srv := newFakeServer(t, 200, body, &cap)
	p := newProvider(t, srv, "sk-test")

	resp, err := p.CompleteWithTools(context.Background(), "be terse",
		[]Message{TextMessage("user", "list /etc")},
		[]Tool{{Name: "list_files", InputSchema: json.RawMessage(`{"type":"object"}`)}})
	if err != nil {
		t.Fatalf("CompleteWithTools: %v", err)
	}

	if resp.StopReason != "tool_use" {
		t.Fatalf("StopReason = %q, want tool_use", resp.StopReason)
	}
	uses := resp.ToolUses()
	if len(uses) != 1 {
		t.Fatalf("ToolUses len = %d, want 1", len(uses))
	}
	if uses[0].ID != "call_1" || uses[0].Name != "list_files" {
		t.Fatalf("tool_use block = %+v", uses[0])
	}
	// The OpenAI-side string must arrive as usable raw JSON, not a quoted string.
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(uses[0].Input, &args); err != nil {
		t.Fatalf("Input is not valid JSON (%q): %v", string(uses[0].Input), err)
	}
	if args.Path != "/etc" {
		t.Fatalf("args.Path = %q, want /etc", args.Path)
	}

	// The system prompt must be sent as a leading system message, and the
	// tool definition re-framed as an OpenAI function.
	msgs, _ := cap.body["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("sent %d messages, want 2", len(msgs))
	}
	first, _ := msgs[0].(map[string]any)
	if first["role"] != "system" || first["content"] != "be terse" {
		t.Fatalf("first message = %+v", first)
	}
	if cap.body["tool_choice"] != "auto" {
		t.Fatalf("tool_choice = %v, want auto", cap.body["tool_choice"])
	}
	tools, _ := cap.body["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("sent %d tools, want 1", len(tools))
	}
	fn, _ := tools[0].(map[string]any)["function"].(map[string]any)
	if fn["name"] != "list_files" {
		t.Fatalf("function = %+v", fn)
	}
	if _, ok := fn["parameters"].(map[string]any); !ok {
		t.Fatalf("parameters not carried through as an object: %+v", fn)
	}
}

func TestEmptyArgumentsFallsBackToEmptyObject(t *testing.T) {
	const body = `{"choices":[{"finish_reason":"tool_calls","message":{"content":null,
		"tool_calls":[{"id":"c1","function":{"name":"now","arguments":""}},
		              {"id":"c2","function":{"name":"now2","arguments":"not json"}}]}}]}`

	var cap capture
	srv := newFakeServer(t, 200, body, &cap)
	p := newProvider(t, srv, "k")

	resp, err := p.CompleteWithTools(context.Background(), "", []Message{TextMessage("user", "hi")}, nil)
	if err != nil {
		t.Fatalf("CompleteWithTools: %v", err)
	}
	uses := resp.ToolUses()
	if len(uses) != 2 {
		t.Fatalf("ToolUses len = %d, want 2", len(uses))
	}
	for _, u := range uses {
		if string(u.Input) != "{}" {
			t.Fatalf("%s Input = %q, want {}", u.Name, string(u.Input))
		}
		if !json.Valid(u.Input) {
			t.Fatalf("%s Input is not valid JSON", u.Name)
		}
	}
}

func TestFinishReasonMapping(t *testing.T) {
	cases := map[string]string{
		"stop":           "end_turn",
		"length":         "max_tokens",
		"tool_calls":     "tool_use",
		"function_call":  "tool_use",
		"content_filter": "content_filter",
		"":               "end_turn",
		"weird":          "end_turn",
	}
	for in, want := range cases {
		if got := mapFinishReason(in); got != want {
			t.Errorf("mapFinishReason(%q) = %q, want %q", in, got, want)
		}
	}

	// End-to-end for the plain-text path.
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[{"finish_reason":"stop","message":{"content":"pong"}}]}`, &cap)
	p := newProvider(t, srv, "k")
	out, err := p.Complete(context.Background(), "", "ping")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "pong" {
		t.Fatalf("Complete = %q, want pong", out)
	}
}

func TestNoAuthorizationHeaderWhenAPIKeyEmpty(t *testing.T) {
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[{"finish_reason":"stop","message":{"content":"ok"}}]}`, &cap)
	p := newProvider(t, srv, "")

	if _, err := p.Complete(context.Background(), "", "hi"); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if cap.authHeader != "" {
		t.Fatalf("Authorization header sent with empty key: %q", cap.authHeader)
	}
}

func TestAuthorizationHeaderSentWhenAPIKeySet(t *testing.T) {
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[{"finish_reason":"stop","message":{"content":"ok"}}]}`, &cap)
	p := newProvider(t, srv, "sk-abc")

	if _, err := p.Complete(context.Background(), "", "hi"); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if cap.authHeader != "Bearer sk-abc" {
		t.Fatalf("Authorization = %q, want Bearer sk-abc", cap.authHeader)
	}
}

func TestHTTPErrorsCarryStatusAndBody(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"client error", 401, `{"error":{"message":"invalid api key"}}`},
		{"server error", 503, `upstream model not loaded`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cap capture
			srv := newFakeServer(t, tc.status, tc.body, &cap)
			p := newProvider(t, srv, "k")

			_, err := p.Complete(context.Background(), "", "hi")
			if err == nil {
				t.Fatal("expected an error")
			}
			msg := err.Error()
			if !strings.Contains(msg, "openai-compat") {
				t.Errorf("error does not name the provider: %s", msg)
			}
			if !strings.Contains(msg, tc.body[:10]) {
				t.Errorf("error does not quote the body: %s", msg)
			}
		})
	}
}

func TestNoChoicesIsAnError(t *testing.T) {
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[]}`, &cap)
	p := newProvider(t, srv, "k")

	if _, err := p.Complete(context.Background(), "", "hi"); err == nil {
		t.Fatal("expected an error for an empty choices array")
	}
}

func TestToolResultTurnBecomesToolMessages(t *testing.T) {
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[{"finish_reason":"stop","message":{"content":"done"}}]}`, &cap)
	p := newProvider(t, srv, "k")

	history := []Message{
		TextMessage("user", "run it"),
		BlockMessage("assistant", []ContentBlock{
			{Type: "tool_use", ID: "call_1", Name: "run", Input: json.RawMessage(`{"x":1}`)},
		}),
		BlockMessage("user", []ContentBlock{
			{Type: "tool_result", ToolUseID: "call_1", Content: "boom", IsError: true},
		}),
	}
	if _, err := p.CompleteWithTools(context.Background(), "", history, nil); err != nil {
		t.Fatalf("CompleteWithTools: %v", err)
	}

	msgs, _ := cap.body["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("sent %d messages, want 3: %+v", len(msgs), msgs)
	}

	assistant, _ := msgs[1].(map[string]any)
	if assistant["role"] != "assistant" {
		t.Fatalf("second message role = %v", assistant["role"])
	}
	if assistant["content"] != nil {
		t.Fatalf("tool-calling assistant turn must have content null, got %v", assistant["content"])
	}
	calls, _ := assistant["tool_calls"].([]any)
	if len(calls) != 1 {
		t.Fatalf("tool_calls len = %d, want 1", len(calls))
	}
	call, _ := calls[0].(map[string]any)
	fn, _ := call["function"].(map[string]any)
	// Arguments must go back out as a JSON-encoded string, not an object.
	if _, ok := fn["arguments"].(string); !ok {
		t.Fatalf("arguments must be a string on the wire, got %T", fn["arguments"])
	}

	toolMsg, _ := msgs[2].(map[string]any)
	if toolMsg["role"] != "tool" {
		t.Fatalf("third message role = %v, want tool", toolMsg["role"])
	}
	if toolMsg["tool_call_id"] != "call_1" {
		t.Fatalf("tool_call_id = %v, want call_1", toolMsg["tool_call_id"])
	}
	// OpenAI has no is_error field, so the failure must be inline.
	if got, _ := toolMsg["content"].(string); !strings.HasPrefix(got, "ERROR: ") {
		t.Fatalf("errored tool result content = %q, want an ERROR: prefix", got)
	}
}

func TestToolCallsWithoutToolCallsFinishReasonStillReportToolUse(t *testing.T) {
	const body = `{"choices":[{"finish_reason":"stop","message":{"content":"thinking",
		"tool_calls":[{"id":"c1","function":{"name":"t","arguments":"{}"}}]}}]}`
	var cap capture
	srv := newFakeServer(t, 200, body, &cap)
	p := newProvider(t, srv, "k")

	resp, err := p.CompleteWithTools(context.Background(), "", []Message{TextMessage("user", "x")}, nil)
	if err != nil {
		t.Fatalf("CompleteWithTools: %v", err)
	}
	if resp.StopReason != "tool_use" {
		t.Fatalf("StopReason = %q, want tool_use", resp.StopReason)
	}
	if resp.Text() != "thinking" {
		t.Fatalf("Text() = %q, want thinking", resp.Text())
	}
}

func TestNewOpenAICompatRejectsEmptyBaseURL(t *testing.T) {
	if _, err := NewOpenAICompat("  ", "m", ""); err == nil {
		t.Fatal("expected an error for an empty base URL")
	}
}

func TestBaseURLTrailingSlashTolerated(t *testing.T) {
	var cap capture
	srv := newFakeServer(t, 200, `{"choices":[{"finish_reason":"stop","message":{"content":"ok"}}]}`, &cap)
	p, err := NewOpenAICompat(srv.URL+"/v1/", "m", "")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}
	if _, err := p.Complete(context.Background(), "", "hi"); err != nil {
		t.Fatalf("Complete: %v", err)
	}
}
