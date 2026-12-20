package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/testutil"
)

func TestEmbassyPlatformInferenceAndCasesUseLocalModel(t *testing.T) {
	var localCalls, hostedCalls atomic.Int32
	local := testutil.NewLocalHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		localCalls.Add(1)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"{}"},"finish_reason":"stop"}]}`)
	}))
	hosted := testutil.NewLocalHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hostedCalls.Add(1)
		http.Error(w, "unexpected hosted model", 500)
	}))
	t.Setenv("MANAGED_MODEL_CATALOG_JSON", fmt.Sprintf(`[
		{"id":"hosted","provider":"openai_compat","model":"hosted","version":"1","location":"cloud","capabilities":["chat"],"endpoint":%q},
		{"id":"local","provider":"openai_compat","model":"local","version":"1","location":"local","capabilities":["chat"],
		 "product":"embassy","purposes":["schema-inference","case"],"endpoint":%q}
	]`, hosted.URL, local.URL))
	ctx := context.Background()
	if reply, err := (localSchemaInference{}).Complete(ctx, "infer", "sample"); err != nil || reply != "{}" {
		t.Fatalf("local inference: %q, %v", reply, err)
	}
	if reply, err := (localCaseModel{}).Complete(ctx, "case data"); err != nil || reply != "{}" {
		t.Fatalf("local case: %q, %v", reply, err)
	}
	t.Setenv("MANAGED_MODEL_CATALOG_JSON", "[]")
	if _, err := (localCaseModel{}).Complete(ctx, "case data"); err == nil {
		t.Fatal("case execution accepted an empty catalog")
	}
	if localCalls.Load() != 2 || hostedCalls.Load() != 0 {
		t.Fatalf("local=%d hosted=%d", localCalls.Load(), hostedCalls.Load())
	}
}
