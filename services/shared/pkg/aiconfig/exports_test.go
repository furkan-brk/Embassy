package aiconfig

import (
	"context"
	"net/http"
	"testing"

	"github.com/agenttale/shared/testutil"
)

func TestChatProviderSpecs_ExcludesDisabledAndIsACopy(t *testing.T) {
	specs := ChatProviderSpecs()
	if len(specs) != 3 {
		t.Fatalf("got %d specs, want 3: %+v", len(specs), specs)
	}
	for _, s := range specs {
		if s.ID == "disabled" {
			t.Fatal("ChatProviderSpecs leaked the admin-only \"disabled\" provider")
		}
	}
	specs[0].ID = "mutated"
	if chatProviderSpecs[0].ID == "mutated" {
		t.Fatal("ChatProviderSpecs returned the catalog itself, not a copy")
	}
	if _, ok := FindChatProviderSpec("openai_compat"); !ok {
		t.Fatal("openai_compat not found")
	}
	if _, ok := FindChatProviderSpec("disabled"); ok {
		t.Fatal("disabled must not be findable as a user chat provider")
	}
}

func TestPingProvider_OpenAICompat(t *testing.T) {
	var gotAuth string
	srv := testutil.NewLocalHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	if err := PingProvider(context.Background(), "openai_compat", "sk-x", srv.URL+"/v1"); err != nil {
		t.Fatalf("PingProvider: %v", err)
	}
	if gotAuth != "Bearer sk-x" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if err := PingProvider(context.Background(), "openai_compat", "sk-x", srv.URL+"/nope"); err == nil {
		t.Fatal("a 404 endpoint must fail the ping")
	}
}

func TestBuildChatProvider(t *testing.T) {
	p, err := BuildChatProvider("openai_compat", "https://example.invalid/v1", "k", "my-model")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "openai-compat" || p.Model() != "my-model" {
		t.Fatalf("got %s/%s", p.Name(), p.Model())
	}
	if _, err := BuildChatProvider("anthropic", "", "", "x"); err == nil {
		t.Fatal("anthropic without a key must fail")
	}
	if _, err := BuildChatProvider("nope", "", "k", "x"); err == nil {
		t.Fatal("unknown provider must fail")
	}
}

func TestMaskKey(t *testing.T) {
	cases := map[string]string{
		"":                         "",
		"short":                    "********",
		"sk-test-1234567890abcdef": "sk-t…cdef",
	}
	for in, want := range cases {
		if got := MaskKey(in); got != want {
			t.Errorf("MaskKey(%q) = %q, want %q", in, got, want)
		}
	}
}
