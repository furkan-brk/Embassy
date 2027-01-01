package gateway

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

const testOfficeSecret = "0123456789abcdef0123456789abcdef"

func testOffice(t *testing.T) *OfficeViewer {
	t.Helper()
	o, err := NewOfficeViewer(OfficeConfig{URL: "https://office.test/", Secret: testOfficeSecret, NodeURL: "https://embassy-node-b:8443"})
	require.NoError(t, err)
	return o
}

type workbookPorts struct {
	*MockPorts
	hash string
}

func (workbookPorts) content() string {
	return `{"gun":"2026-12-18","kalemler":[{"sku":"SKU-1","adet":5}]}`
}
func (p workbookPorts) GetApproval(_ context.Context, id string) (map[string]any, error) {
	return map[string]any{"reportId": id, "format": "json", "summary": p.content(), "contentHash": p.hash}, nil
}

func officeRouter(t *testing.T, o *OfficeViewer, hash string) func(method, path, wallet string, role Role) *httptest.ResponseRecorder {
	t.Helper()
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{Auth: auth, Resolver: resolver, Audit: audit, Office: o,
		Ports: Ports{Approval: workbookPorts{hash: hash}}})
	return func(method, path, wallet string, role Role) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Accept-Language", "tr")
		if wallet != "" {
			req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: wallet, Role: string(role), NodeAddr: testNodeOperatorWallet}))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
}

func contentHash(t *testing.T) string {
	t.Helper()
	h, err := canon.ReportContentHash("json", []byte(workbookPorts{}.content()))
	require.NoError(t, err)
	return h
}

func TestWorkbookDownload(t *testing.T) {
	do := officeRouter(t, nil, contentHash(t))
	rec := do(http.MethodGet, "/api/v1/approvals/0xabc/xlsx", testOfficerWallet, RoleOfficer)
	require.Equal(t, 200, rec.Code, rec.Body)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var out struct{ Filename, Content string }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, "embassy-report-abc.xlsx", out.Filename)
	raw, err := base64.StdEncoding.DecodeString(out.Content)
	require.NoError(t, err)
	f, err := excelize.OpenReader(bytes.NewReader(raw))
	require.NoError(t, err)
	require.Equal(t, []string{"Rapor", "kalemler", "Doğrulama"}, f.GetSheetList())

	for _, path := range []string{"/api/v1/approvals/r/xlsx", "/api/v1/inbound/r/xlsx"} {
		require.Equal(t, 403, do(http.MethodGet, path, testAdminWallet, RoleOperator).Code, path)
		require.Equal(t, 403, do(http.MethodGet, path, testAuditorWallet, RoleAuditor).Code, path)
		require.Equal(t, 401, do(http.MethodGet, path, "", "").Code, path)
	}
	// Without a server the report says nothing about a viewer and refuses one.
	require.NotContains(t, do(http.MethodGet, "/api/v1/approvals/r", testOfficerWallet, RoleOfficer).Body.String(), "officeViewer")
	require.Equal(t, 503, do(http.MethodPost, "/api/v1/approvals/r/xlsx/view", testOfficerWallet, RoleOfficer).Code)
}

func TestWorkbookRefusesChangedReport(t *testing.T) {
	do := officeRouter(t, testOffice(t), "0x"+strings.Repeat("0", 64))
	for method, path := range map[string]string{http.MethodGet: "/api/v1/approvals/r/xlsx", http.MethodPost: "/api/v1/approvals/r/xlsx/view"} {
		rec := do(method, path, testOfficerWallet, RoleOfficer)
		require.Contains(t, rec.Body.String(), ErrCodeTamperDetected)
	}
}

func TestOfficeTicket(t *testing.T) {
	o := testOffice(t)
	now := time.Now()
	o.now = func() time.Time { return now }
	do := officeRouter(t, o, contentHash(t))
	require.Contains(t, do(http.MethodGet, "/api/v1/approvals/r", testOfficerWallet, RoleOfficer).Body.String(), `"officeViewer":true`)
	require.Equal(t, 403, do(http.MethodPost, "/api/v1/approvals/r/xlsx/view", testAdminWallet, RoleOperator).Code)

	rec := do(http.MethodPost, "/api/v1/approvals/r/xlsx/view", testOfficerWallet, RoleOfficer)
	require.Equal(t, 200, rec.Code, rec.Body)
	var out struct{ URL string }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))

	page := do(http.MethodGet, out.URL, "", "")
	require.Equal(t, 200, page.Code)
	csp := page.Header().Get("Content-Security-Policy")
	require.Contains(t, csp, "frame-src https://office.test")
	require.Contains(t, csp, "frame-ancestors 'none'")
	require.Contains(t, page.Body.String(), "Salt okunur kopya")
	require.Contains(t, page.Body.String(), `src="https://office.test/web-apps/apps/api/documents/api.js"`)

	file := do(http.MethodGet, out.URL+"/file", "", "")
	require.Equal(t, 200, file.Code)
	require.Equal(t, xlsxMIME, file.Header().Get("Content-Type"))

	require.Equal(t, 410, do(http.MethodGet, "/office/unknown", "", "").Code)
	now = now.Add(officeTicketTTL)
	require.Equal(t, 410, do(http.MethodGet, out.URL, "", "").Code)
	require.Equal(t, 404, do(http.MethodGet, out.URL+"/file", "", "").Code)
}

func TestOfficeConfigIsSignedAndReadOnly(t *testing.T) {
	o := testOffice(t)
	id := strings.TrimPrefix(o.issue("a.xlsx", nil, true), "/office/")
	ticket, ok := o.ticket(id)
	require.True(t, ok)
	cfg, err := o.config(id, ticket, false)
	require.NoError(t, err)
	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(cfg["token"].(string), claims, func(*jwt.Token) (any, error) { return []byte(testOfficeSecret), nil })
	require.NoError(t, err)
	require.Equal(t, "view", claims["editorConfig"].(map[string]any)["mode"])
	doc := claims["document"].(map[string]any)
	require.Equal(t, false, doc["permissions"].(map[string]any)["edit"])
	require.Equal(t, "https://embassy-node-b:8443/office/"+id+"/file", doc["url"])
}

func TestOfficeTicketsAreBounded(t *testing.T) {
	o := testOffice(t)
	now := time.Now()
	o.now = func() time.Time { now = now.Add(time.Millisecond); return now }
	first := strings.TrimPrefix(o.issue("a", nil, false), "/office/")
	for range officeMaxTickets {
		o.issue("b", nil, false)
	}
	_, ok := o.ticket(first)
	require.False(t, ok)
	require.Len(t, o.tickets, officeMaxTickets)
}

func TestNewOfficeViewerConfig(t *testing.T) {
	o, err := NewOfficeViewer(OfficeConfig{})
	require.NoError(t, err)
	require.Nil(t, o)
	for _, bad := range []OfficeConfig{
		{URL: "https://office.test", NodeURL: "https://node", Secret: "short"},
		{URL: "https://office.test", Secret: testOfficeSecret},
		{URL: "https://office.test/path", NodeURL: "https://node", Secret: testOfficeSecret},
		{URL: "https://*.test; script-src *", NodeURL: "https://node", Secret: testOfficeSecret},
	} {
		_, err := NewOfficeViewer(bad)
		require.Error(t, err, bad.URL)
	}
}
