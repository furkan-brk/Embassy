package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestLocalTextHasNoCloudOrRedirectFallback(t *testing.T) {
	t.Setenv("PARTY_LLM_MODEL", "test")
	t.Setenv("LLM_CLOUD_ENABLED", "true")
	for _, u := range []string{"https://models.example/v1", "http://169.254.169.254", "http://1.1.1.1", "http://a@127.0.0.1", "http://localhost/?q=x", "http://[::ffff:8.8.8.8]"} {
		t.Setenv("PARTY_LLM_BASE_URL", u)
		if _, err := LocalTextFromEnv(); err == nil {
			t.Fatalf("accepted %s", u)
		}
	}
	var redirected atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected.Store(true) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, 307) }))
	defer srv.Close()
	t.Setenv("PARTY_LLM_BASE_URL", srv.URL)
	model, err := LocalTextFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Complete(context.Background(), "private", "private"); err == nil || redirected.Load() {
		t.Fatal("redirect followed")
	}
}
