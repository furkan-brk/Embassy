package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/testutil"
)

func TestEmbassyNodeLocalModelWorksWithoutCloud(t *testing.T) {
	var completion, probe, external atomic.Int32
	hosted := testutil.NewLocalHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		external.Add(1)
		http.Error(w, "unexpected outbound request", 500)
	}))
	local := testutil.NewLocalHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			probe.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		completion.Add(1)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"local report"},"finish_reason":"stop"}]}`)
	}))
	t.Setenv("LLM_CLOUD_ENABLED", "true")
	t.Setenv("LLM_BASE_URL", hosted.URL)
	t.Setenv("MANAGED_MODEL_CATALOG_JSON", fmt.Sprintf(`[
		{"id":"hosted","provider":"openai_compat","model":"hosted","version":"1","location":"cloud","capabilities":["tools"],"endpoint":%q},
		{"id":"embassy","provider":"openai_compat","model":"local","version":"1","location":"local","capabilities":["tools"],
		 "product":"embassy","purposes":["node-run"],"endpoint":%q}
	]`, hosted.URL, local.URL))
	p, err := nodeLocalModel(embassy.Config{LLMBaseURL: hosted.URL})
	if err != nil {
		t.Fatal(err)
	}
	if got := nodeHealthProbes(p).LLM(context.Background()); got != gateway.HealthStatusOK {
		t.Fatalf("local probe status: %s", got)
	}
	reply, err := p.Complete(context.Background(), "Return the report.", "context")
	if err != nil || reply != "local report" {
		t.Fatalf("local completion: %q, %v", reply, err)
	}
	t.Setenv("MANAGED_MODEL_CATALOG_JSON", "[]")
	if _, err := nodeLocalModel(embassy.Config{}); err == nil {
		t.Fatal("empty catalog fell back to legacy configuration")
	}
	t.Setenv("MANAGED_MODEL_CATALOG_JSON", "")
	t.Setenv("LLM_PROVIDER", "anthropic")
	if _, err := nodeLocalModel(embassy.Config{LLMProvider: "anthropic"}); err == nil {
		t.Fatal("cloud opt-in enabled a production node model")
	}
	if completion.Load() != 1 || probe.Load() != 1 || external.Load() != 0 {
		t.Fatalf("completion=%d probe=%d external=%d", completion.Load(), probe.Load(), external.Load())
	}
}
