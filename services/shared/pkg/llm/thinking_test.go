package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalTextStreamsThinking(t *testing.T) {
	var body map[string]any
	reply := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body = nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.HasPrefix(reply, "data:") {
			w.Header().Set("Content-Type", "text/event-stream")
		}
		_, _ = w.Write([]byte(reply))
	}))
	defer srv.Close()
	model, err := NewNodeLocalText(srv.URL+"/v1", "qwen3.5:9b", "")
	if err != nil {
		t.Fatal(err)
	}
	line := func(delta string) string { return `data: {"choices":[{"delta":{` + delta + `}}]}` + "\n\n" }
	stop := `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}` + "\n\n"
	for _, tc := range []struct{ name, reply, text, thought string }{
		{"thinks", line(`"reasoning":"önce "`) + line(`"reasoning":"stok"`) + line(`"content":"ta"`) + line(`"content":"mam"`) + stop + "data: [DONE]\n\n", "tamam", "önce stok|"},
		{"vllm field", line(`"reasoning_content":"a"`) + line(`"content":"b"`) + stop, "b", "a|"},
		{"no thinking", line(`"content":"b"`) + stop, "b", ""},
		{"stream ignored", `{"choices":[{"message":{"content":"b"},"finish_reason":"stop"}]}`, "b", ""},
		{"cut", line(`"content":"b"`), "", ""},
		{"error", `data: {"error":{"message":"x"}}` + "\n\n", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply = tc.reply
			thought := ""
			ctx := WithThinking(WithTemperature(context.Background(), 0.2), "low", func(d string) {
				if d == "" {
					d = "|"
				}
				thought += d
			})
			text, err := model.Complete(ctx, "s", "p")
			if text != tc.text || (err != nil) != (tc.text == "") || thought != tc.thought {
				t.Fatalf("%q %v %q", text, err, thought)
			}
			if body["temperature"] != 0.2 || body["stream"] != true || body["reasoning_effort"] != "low" {
				t.Fatal(body)
			}
		})
	}
}
