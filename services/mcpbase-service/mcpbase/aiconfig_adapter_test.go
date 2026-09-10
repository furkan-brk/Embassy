package mcpbase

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

type fakeClaudeClient struct{ err error }

func (f *fakeClaudeClient) Complete(ctx context.Context, prompt string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "fallback response", nil
}

func TestResolvedClaudeClient_NilResolverReturnsFallbackUnchanged(t *testing.T) {
	fb := &fakeClaudeClient{}
	if got := ResolvedClaudeClient(nil, fb); got != ClaudeClient(fb) {
		t.Fatal("nil resolver must return fallback unchanged")
	}
}

func TestResolvedClaudeClient_UsesOverrideInsteadOfFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"from override"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()

	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	if _, err := res.Save(context.Background(), "0xadmin", aiconfig.SaveInput{
		Slot: "mcpbase.case", Provider: "openai_compat", BaseURL: server.URL,
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	fb := &fakeClaudeClient{err: errors.New("fallback must not be called")}
	out, err := ResolvedClaudeClient(res, fb).Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "from override" {
		t.Fatalf("Complete = %q, want the override's response", out)
	}
}

func TestResolvedClaudeClient_NoOverrideUsesFallback(t *testing.T) {
	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	fb := &fakeClaudeClient{}
	out, err := ResolvedClaudeClient(res, fb).Complete(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != "fallback response" {
		t.Fatalf("Complete = %q, want the fallback's response", out)
	}
}

func TestResolvedClaudeClient_DisabledErrorsRatherThanFallingBack(t *testing.T) {
	db := testutil.NewTestDB(t)
	res := aiconfig.NewResolver(db, "test-key")
	if _, err := res.Save(context.Background(), "0xadmin", aiconfig.SaveInput{
		Slot: "mcpbase.case", Provider: "disabled",
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	fb := &fakeClaudeClient{err: errors.New("fallback must not be called")}
	if _, err := ResolvedClaudeClient(res, fb).Complete(context.Background(), "prompt"); err == nil {
		t.Fatal("want an error when mcpbase.case is disabled")
	}
}
