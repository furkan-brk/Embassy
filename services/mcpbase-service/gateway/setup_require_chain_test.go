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

// A node that stopped in "registering" before its transaction was sent (no
// tx hash on disk) resumes at keys_ready, so the owner can sign again instead
// of the panel waiting forever for a registration that never left.
func TestSetupRecoveryRegisteringWithoutTxResumesAtKeysReady(t *testing.T) {
	dir := t.TempDir()
	w, err := NewSetupWizard(SetupWizardConfig{StateDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/setup/init", w.HandleInit)
	mux.HandleFunc("/setup/keys", w.HandleKeys)
	for _, step := range []struct{ path, body string }{
		{"/setup/init", `{"passphrase":"correct-horse-battery-staple-2026"}`},
		{"/setup/keys", `{}`},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, step.path, strings.NewReader(step.body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", step.path, rec.Code, rec.Body.String())
		}
	}
	w.mu.Lock()
	w.state = SetupStateRegistering
	w.txHash = ""
	if err := w.persistDiskLocked(); err != nil {
		w.mu.Unlock()
		t.Fatal(err)
	}
	w.mu.Unlock()

	again, err := NewSetupWizard(SetupWizardConfig{StateDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if st := again.Status(); st.State != SetupStateKeysReady {
		t.Fatalf("recovered state = %q, want %q", st.State, SetupStateKeysReady)
	}

	// With a tx on disk the wait is real and the state is kept.
	again.mu.Lock()
	again.state = SetupStateRegistering
	again.txHash = "0x" + strings.Repeat("b", 64)
	_ = again.persistDiskLocked()
	again.mu.Unlock()
	third, err := NewSetupWizard(SetupWizardConfig{StateDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if st := third.Status(); st.State != SetupStateRegistering {
		t.Fatalf("with a tx hash, recovered state = %q, want registering", st.State)
	}
}
