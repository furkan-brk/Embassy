package mcpbridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/cache"
	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

// fakeTokenEndpoint is a minimal RFC 6749 token endpoint. calls counts POSTs so
// tests can assert a cached token skipped the network and that concurrent
// callers collapsed into one refresh.
type fakeTokenEndpoint struct {
	calls int32
	// rotate makes each response hand back a fresh refresh_token, as providers
	// with rotating refresh tokens do.
	rotate bool
	// status, when >= 400, makes the endpoint reject the grant.
	status int
	// lastForm records the parsed request body of the last call.
	lastForm map[string]string
	mu       sync.Mutex
	// delay stalls each response so parallel callers actually overlap.
	delay time.Duration
}

func newFakeTokenEndpoint(t *testing.T, f *fakeTokenEndpoint) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&f.calls, 1)
		_ = r.ParseForm()
		f.mu.Lock()
		f.lastForm = map[string]string{}
		for k := range r.Form {
			f.lastForm[k] = r.Form.Get(k)
		}
		f.mu.Unlock()
		if f.delay > 0 {
			time.Sleep(f.delay)
		}
		if f.status >= 400 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(f.status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
			return
		}
		body := map[string]any{
			"access_token": "access-" + string(rune('a'+int(n)%26)),
			"token_type":   "Bearer",
			"expires_in":   3600,
		}
		if f.rotate {
			body["refresh_token"] = "rotated-refresh"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (f *fakeTokenEndpoint) form(t *testing.T) map[string]string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastForm
}

// newOAuthToolSet persists a native_mcp toolset wired for the refresh flow.
func newOAuthToolSet(t *testing.T, svc *Service, db *gorm.DB, tokenEndpoint string) *models.ToolSet {
	t.Helper()
	enc := func(v string) string {
		out, err := pkgcrypto.Encrypt(v, svc.encKey)
		if err != nil {
			t.Fatalf("encrypt: %v", err)
		}
		return out
	}
	ts := &models.ToolSet{
		Slug:            "oauth-set",
		Name:            "OAuth Set",
		OwnerWallet:     "0xowner",
		BaseURL:         "https://upstream.invalid",
		Kind:            KindNativeMCP,
		McpURL:          "https://upstream.invalid",
		AuthType:        AuthTypeOAuthRefresh,
		AuthLocation:    "header",
		AuthParamName:   defaultAuthHeader,
		TokenEndpoint:   tokenEndpoint,
		ClientIDEnc:     enc("client-id"),
		ClientSecretEnc: enc("client-secret"),
		RefreshTokenEnc: enc("refresh-0"),
		Visibility:      "private",
		SpendCost:       1,
		Status:          "active",
		RevisionID:      1,
	}
	if err := db.Create(ts).Error; err != nil {
		t.Fatalf("create toolset: %v", err)
	}
	return ts
}

// TestEnsureAccessTokenUsesCachedToken: a token still comfortably inside its
// lifetime is decrypted locally — no HTTP request to the token endpoint.
func TestEnsureAccessTokenUsesCachedToken(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeTokenEndpoint{}
	srv := newFakeTokenEndpoint(t, fake)

	ts := newOAuthToolSet(t, svc, db, srv.URL)
	cached, err := pkgcrypto.Encrypt("cached-token", svc.encKey)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	exp := time.Now().Add(30 * time.Minute)
	ts.AccessTokenEnc = cached
	ts.AccessTokenExpiresAt = &exp

	got, err := svc.ensureAccessToken(context.Background(), ts)
	if err != nil {
		t.Fatalf("ensureAccessToken: %v", err)
	}
	if got != "cached-token" {
		t.Errorf("token = %q, want cached-token", got)
	}
	if n := atomic.LoadInt32(&fake.calls); n != 0 {
		t.Errorf("token endpoint called %d times, want 0 for a valid cached token", n)
	}
}

// TestEnsureAccessTokenRefreshesExpired: an expired (or within-skew) token
// triggers a real refresh_token grant and the new token is persisted.
func TestEnsureAccessTokenRefreshesExpired(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeTokenEndpoint{}
	srv := newFakeTokenEndpoint(t, fake)

	ts := newOAuthToolSet(t, svc, db, srv.URL)
	stale, _ := pkgcrypto.Encrypt("stale-token", svc.encKey)
	// Inside the 60s skew window: still "valid" by the clock, refreshed anyway.
	exp := time.Now().Add(10 * time.Second)
	ts.AccessTokenEnc = stale
	ts.AccessTokenExpiresAt = &exp

	got, err := svc.ensureAccessToken(context.Background(), ts)
	if err != nil {
		t.Fatalf("ensureAccessToken: %v", err)
	}
	if got == "stale-token" || got == "" {
		t.Fatalf("token = %q, want a freshly minted token", got)
	}
	if n := atomic.LoadInt32(&fake.calls); n != 1 {
		t.Errorf("token endpoint called %d times, want 1", n)
	}
	form := fake.form(t)
	if form["grant_type"] != "refresh_token" || form["refresh_token"] != "refresh-0" ||
		form["client_id"] != "client-id" || form["client_secret"] != "client-secret" {
		t.Errorf("token request form = %v, want the RFC 6749 refresh_token grant", form)
	}

	var stored models.ToolSet
	if err := db.First(&stored, ts.ID).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	plain, err := pkgcrypto.Decrypt(stored.AccessTokenEnc, svc.encKey)
	if err != nil {
		t.Fatalf("decrypt stored access token: %v", err)
	}
	if plain != got {
		t.Errorf("stored access token = %q, want %q", plain, got)
	}
	if stored.AccessTokenExpiresAt == nil || !stored.AccessTokenExpiresAt.After(time.Now().Add(50*time.Minute)) {
		t.Errorf("stored expiry = %v, want ~1h out from expires_in", stored.AccessTokenExpiresAt)
	}
}

// TestEnsureAccessTokenSingleflight: N concurrent callers for one toolset must
// perform exactly one refresh — a rotating provider would invalidate the loser's
// refresh token otherwise.
func TestEnsureAccessTokenSingleflight(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeTokenEndpoint{delay: 50 * time.Millisecond}
	srv := newFakeTokenEndpoint(t, fake)
	ts := newOAuthToolSet(t, svc, db, srv.URL)

	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	toks := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Each goroutine gets its own copy, as separate requests would.
			local := *ts
			toks[i], errs[i] = svc.ensureAccessToken(context.Background(), &local)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d: %v", i, err)
		}
		if toks[i] == "" {
			t.Fatalf("goroutine %d got an empty token", i)
		}
	}
	if got := atomic.LoadInt32(&fake.calls); got != 1 {
		t.Errorf("token endpoint called %d times, want exactly 1 (singleflight)", got)
	}
}

// TestEnsureAccessTokenPersistsRotatedRefreshToken: a provider that rotates the
// refresh token must have the new one stored, or the next refresh dies.
func TestEnsureAccessTokenPersistsRotatedRefreshToken(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeTokenEndpoint{rotate: true}
	srv := newFakeTokenEndpoint(t, fake)
	ts := newOAuthToolSet(t, svc, db, srv.URL)

	if _, err := svc.ensureAccessToken(context.Background(), ts); err != nil {
		t.Fatalf("ensureAccessToken: %v", err)
	}
	var stored models.ToolSet
	if err := db.First(&stored, ts.ID).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	plain, err := pkgcrypto.Decrypt(stored.RefreshTokenEnc, svc.encKey)
	if err != nil {
		t.Fatalf("decrypt stored refresh token: %v", err)
	}
	if plain != "rotated-refresh" {
		t.Errorf("stored refresh token = %q, want rotated-refresh", plain)
	}
}

// TestEnsureAccessTokenInvalidGrantDegrades: a rejected grant must surface a
// clear error AND leave the toolset in a state the owner can see.
func TestEnsureAccessTokenInvalidGrantDegrades(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeTokenEndpoint{status: http.StatusBadRequest}
	srv := newFakeTokenEndpoint(t, fake)
	ts := newOAuthToolSet(t, svc, db, srv.URL)

	_, err := svc.ensureAccessToken(context.Background(), ts)
	if err == nil {
		t.Fatal("ensureAccessToken succeeded, want a refresh failure")
	}
	if !strings.Contains(err.Error(), "needs reconnection") {
		t.Errorf("error = %v, want an explicit reconnection message", err)
	}
	if strings.Contains(err.Error(), "client-secret") || strings.Contains(err.Error(), "refresh-0") {
		t.Errorf("error leaked credential material: %v", err)
	}
	var stored models.ToolSet
	if err := db.First(&stored, ts.ID).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.Status != "degraded" {
		t.Errorf("status = %q, want degraded", stored.Status)
	}
}

// TestEnsureAccessTokenSSRFGuard: the token endpoint is an outbound call like
// any other and must be refused when it resolves to a blocked address.
func TestEnsureAccessTokenSSRFGuard(t *testing.T) {
	db := testutil.NewTestDB(t)
	// No CIDR allow-list: private/link-local ranges stay blocked, as in prod.
	svc := NewService(cache.NewStore(), "unit-test-master-key", nil)
	ts := newOAuthToolSet(t, svc, db, "http://169.254.169.254/token")

	if _, err := svc.ensureAccessToken(context.Background(), ts); err == nil {
		t.Fatal("ensureAccessToken reached a link-local token endpoint, want an SSRF rejection")
	} else if !strings.Contains(err.Error(), "rejected") && !strings.Contains(err.Error(), "ssrf") {
		t.Errorf("error = %v, want an SSRF rejection", err)
	}
}
