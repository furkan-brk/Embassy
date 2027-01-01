package gateway

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/templatefile"
	"github.com/stretchr/testify/require"
)

func postTemplateFile(t *testing.T, wallet string, role Role, name string, data []byte) (*httptest.ResponseRecorder, *MemoryAuditRecorder) {
	t.Helper()
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{Auth: auth, Resolver: resolver, Audit: audit})
	body, err := json.Marshal(map[string]any{"filename": name, "content": base64.StdEncoding.EncodeToString(data)})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, templateFileRoute, strings.NewReader(string(body)))
	req.Header.Set("Accept-Language", "tr")
	req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: wallet, Role: string(role), NodeAddr: testNodeOperatorWallet}))
	rec := httptest.NewRecorder()
	NewEdgeReverseProxy(router, EdgeConfig{Surface: SurfaceDashboard}).ServeHTTP(rec, req)
	return rec, audit
}

func TestTemplateFromFile(t *testing.T) {
	rec, audit := postTemplateFile(t, testOfficerWallet, RoleOfficer, "stok.csv", []byte("sku;adet\nA-1;5\n"))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var d templatefile.Draft
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &d))
	require.Equal(t, "stok", d.TemplateID)
	require.Equal(t, ";", d.Delimiter)
	require.Len(t, d.Columns, 2)
	for _, e := range audit.Events() {
		require.NotContains(t, e.EventType, "TEMPLATE")
	}

	rec, _ = postTemplateFile(t, testAdminWallet, RoleOperator, "stok.csv", []byte("a\n1\n"))
	require.Equal(t, http.StatusForbidden, rec.Code)

	// Larger than the 2 MiB every other route allows.
	rec, _ = postTemplateFile(t, testOfficerWallet, RoleOfficer, "a.csv", []byte("a\n"+strings.Repeat(strings.Repeat("x", 99)+"\n", 30_000)))
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestTemplateFileErrorsAreExplained(t *testing.T) {
	for _, known := range templateFileErrors {
		require.NotEmpty(t, detailCatalog[known.key].EN, known.key)
		require.NotEmpty(t, detailCatalog[known.key].TR, known.key)
	}
	rec, _ := postTemplateFile(t, testOfficerWallet, RoleOfficer, "a.xlsm", []byte("PK"))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	var body ErrorBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, "file_macros", body.DetailCode)
	require.Equal(t, detailCatalog["file_macros"].TR, body.Detail)
}
