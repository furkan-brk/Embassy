package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A production node (RequireChain) without a chain registrar must refuse
// /setup/register instead of recording the mock "registered" state with a
// fake transaction hash.
func TestHandleRegisterRequireChainWithoutRegistrar(t *testing.T) {
	w, err := NewSetupWizard(SetupWizardConfig{StateDir: t.TempDir(), RequireChain: true})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/setup/register", strings.NewReader(`{}`))
	w.HandleRegister(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("register without a chain answered 200: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), string(ErrCodeChainWritesDisabled)) {
		t.Fatalf("want %s, got %d %s", ErrCodeChainWritesDisabled, rec.Code, rec.Body.String())
	}
	if st := w.Status(); st.Registered {
		t.Fatal("wizard reports registered without a chain")
	}
}
