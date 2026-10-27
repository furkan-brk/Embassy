package embassy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForeignCredentials_StoredEncryptedAndListedMasked(t *testing.T) {
	svc, _ := newTestService(t)
	require.NoError(t, svc.PutForeignCredential("0xAlice", "my-openai", "sk-live-abcdef123456"))

	var row models.ForeignCredential
	require.NoError(t, database.DB.Where("name = ?", "my-openai").First(&row).Error)
	assert.NotContains(t, row.ValueEnc, "sk-live-abcdef123456", "the value must not be stored in the clear")
	assert.Equal(t, "0xalice", row.Wallet, "wallets are stored lowercase")

	list, err := svc.ListForeignCredentials("0xALICE")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "my-openai", list[0].Name)
	assert.Equal(t, "sk-…56", list[0].Masked)
	raw, _ := json.Marshal(list)
	assert.NotContains(t, string(raw), "abcdef123456", "a list never carries the value")

	// Replacing keeps one row and refreshes the mask.
	require.NoError(t, svc.PutForeignCredential("0xalice", "my-openai", "sk-live-zzzzzz999999"))
	list, _ = svc.ListForeignCredentials("0xalice")
	require.Len(t, list, 1)
	assert.Equal(t, "sk-…99", list[0].Masked)
}

func TestForeignCredentials_ResolveIsPerWalletAndNeverCrossesWallets(t *testing.T) {
	svc, _ := newTestService(t)
	require.NoError(t, svc.PutForeignCredential("0xalice", "shared-name", "alice-secret-value"))
	require.NoError(t, svc.PutForeignCredential("0xbob", "shared-name", "bob-secret-value"))
	require.NoError(t, svc.PutForeignCredential("0xalice", "only-alice", "alice-only-secret"))

	// The same name resolves to each wallet's OWN value: a forked workflow that
	// names "shared-name" gets the forker's secret, not the author's.
	a, missing, err := svc.ResolveForeignCredentials("0xalice", []string{"shared-name", "only-alice"})
	require.NoError(t, err)
	assert.Empty(t, missing)
	assert.Equal(t, map[string]string{"shared-name": "alice-secret-value", "only-alice": "alice-only-secret"}, a)

	b, missing, err := svc.ResolveForeignCredentials("0xBOB", []string{"shared-name", "only-alice"})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"shared-name": "bob-secret-value"}, b, "bob must not receive alice's credential")
	assert.Equal(t, []string{"only-alice"}, missing)

	// Nothing asked, nothing returned.
	none, missing, err := svc.ResolveForeignCredentials("0xalice", nil)
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.Empty(t, missing)
}

func TestForeignCredentials_Validation(t *testing.T) {
	svc, _ := newTestService(t)
	for name, tc := range map[string]struct{ wallet, name, value string }{
		"no wallet":              {"", "ok", "v"},
		"empty name":             {"0xa", "", "v"},
		"name with a space":      {"0xa", "my key", "v"},
		"name leads with a dash": {"0xa", "-key", "v"},
		"name too long":          {"0xa", strings.Repeat("a", 64), "v"},
		"empty value":            {"0xa", "ok", "   "},
		"value too big":          {"0xa", "ok", strings.Repeat("x", maxForeignCredentialValueBytes+1)},
	} {
		assert.ErrorIs(t, svc.PutForeignCredential(tc.wallet, tc.name, tc.value), ErrInvalidCredential, name)
	}

	for i := 0; i < maxForeignCredentialsPerWallet; i++ {
		require.NoError(t, svc.PutForeignCredential("0xa", "k"+strings.Repeat("x", i%5)+string(rune('a'+i%26))+string(rune('a'+i/26)), "value-"+string(rune('a'+i%26))))
	}
	assert.ErrorIs(t, svc.PutForeignCredential("0xa", "one-too-many", "v"), ErrInvalidCredential)
	// Replacing an existing one at the cap is still fine.
	list, _ := svc.ListForeignCredentials("0xa")
	require.Len(t, list, maxForeignCredentialsPerWallet)
	assert.NoError(t, svc.PutForeignCredential("0xa", list[0].Name, "replaced-value"))
}

func TestForeignCredentials_Delete(t *testing.T) {
	svc, _ := newTestService(t)
	require.NoError(t, svc.PutForeignCredential("0xalice", "k", "secret-value-1"))
	assert.ErrorIs(t, svc.DeleteForeignCredential("0xbob", "k"), ErrCredentialNotFound, "bob cannot delete alice's credential")
	require.NoError(t, svc.DeleteForeignCredential("0xALICE", "k"))
	assert.ErrorIs(t, svc.DeleteForeignCredential("0xalice", "k"), ErrCredentialNotFound)
}

// ── HTTP ─────────────────────────────────────────────────────────────────────

func credEngine(t *testing.T, svc *Service, wallet string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := &Handler{svc: svc}
	r := gin.New()
	asWallet := func(c *gin.Context) { c.Set("wallet", wallet) }
	v1 := r.Group("/api/v1")
	v1.GET("/foreign-credentials", asWallet, h.ListForeignCredentials)
	v1.PUT("/foreign-credentials/:name", asWallet, h.PutForeignCredential)
	v1.DELETE("/foreign-credentials/:name", asWallet, h.DeleteForeignCredential)
	RegisterInternalRoutes(r.Group("/internal", middleware.InternalServiceAuth("tok")), h)
	return r
}

func do(r http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Internal-Service-Token", token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestForeignCredentials_HTTPRoundTrip(t *testing.T) {
	svc, _ := newTestService(t)
	r := credEngine(t, svc, "0xalice")

	assert.Equal(t, http.StatusOK, do(r, http.MethodPut, "/api/v1/foreign-credentials/openai", "", map[string]string{"value": "sk-very-secret-key"}).Code)
	w := do(r, http.MethodGet, "/api/v1/foreign-credentials", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"name":"openai"`)
	assert.NotContains(t, w.Body.String(), "very-secret", "the value never comes back over REST")

	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPut, "/api/v1/foreign-credentials/bad%20name", "", map[string]string{"value": "v"}).Code)
	assert.Equal(t, http.StatusNotFound, do(r, http.MethodDelete, "/api/v1/foreign-credentials/nope", "", nil).Code)
	assert.Equal(t, http.StatusOK, do(r, http.MethodDelete, "/api/v1/foreign-credentials/openai", "", nil).Code)
}

func TestForeignCredentials_InternalResolveNeedsTheServiceToken(t *testing.T) {
	svc, _ := newTestService(t)
	require.NoError(t, svc.PutForeignCredential("0xalice", "openai", "sk-very-secret-key"))
	r := credEngine(t, svc, "0xalice")
	body := map[string]any{"wallet": "0xalice", "names": []string{"openai", "gone"}}

	assert.Equal(t, http.StatusUnauthorized, do(r, http.MethodPost, "/internal/foreign-credentials/resolve", "", body).Code)
	assert.Equal(t, http.StatusUnauthorized, do(r, http.MethodPost, "/internal/foreign-credentials/resolve", "wrong", body).Code)

	w := do(r, http.MethodPost, "/internal/foreign-credentials/resolve", "tok", body)
	require.Equal(t, http.StatusOK, w.Code)
	var out struct {
		Values  map[string]string `json:"values"`
		Missing []string          `json:"missing"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.Equal(t, "sk-very-secret-key", out.Values["openai"])
	assert.Equal(t, []string{"gone"}, out.Missing)

	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPost, "/internal/foreign-credentials/resolve", "tok", map[string]any{"names": []string{"a"}}).Code, "a wallet is required")
}
