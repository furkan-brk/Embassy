package mcpbridge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/testutil"
)

type fakeInference struct{ err error }

func (f *fakeInference) Complete(ctx context.Context, system, user string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "fallback response", nil
}

func TestResolvedInference_NilResolverReturnsFallbackUnchanged(t *testing.T) {
	fb := &fakeInference{}
	if got := ResolvedInference(nil, fb); got != InferenceClient(fb) {
		t.Fatal("nil resolver must return fallback unchanged")
	}
}

func TestResolvedInference_UsesOverrideInsteadOfFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"from override"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()

	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	if _, err := res.Save(context.Background(), "0xadmin", aiconfig.SaveInput{
		Slot: "mcpbridge.infer", Provider: "openai_compat", BaseURL: server.URL,
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	fb := &fakeInference{err: errors.New("fallback must not be called")}
	out, err := ResolvedInference(res, fb).Complete(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "from override" {
		t.Fatalf("Complete = %q, want the override's response", out)
	}
}

func TestResolvedInference_NoOverrideUsesFallback(t *testing.T) {
	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	fb := &fakeInference{}
	out, err := ResolvedInference(res, fb).Complete(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "fallback response" {
		t.Fatalf("Complete = %q, want the fallback's response", out)
	}
}

func TestResolvedInference_DisabledErrorsRatherThanFallingBack(t *testing.T) {
	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	if _, err := res.Save(context.Background(), "0xadmin", aiconfig.SaveInput{
		Slot: "mcpbridge.infer", Provider: "disabled",
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	fb := &fakeInference{err: errors.New("fallback must not be called")}
	if _, err := ResolvedInference(res, fb).Complete(context.Background(), "sys", "user"); err == nil {
		t.Fatal("want an error when mcpbridge.infer is disabled")
	}
}
