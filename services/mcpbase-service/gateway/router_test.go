package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestPendingJobRoute(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{Auth: auth, Resolver: resolver, Audit: audit})
	for _, tc := range []struct {
		role          Role
		wallet, query string
		status        int
	}{
		{RoleOfficer, testOfficerWallet, "?summary=true", 200},
		{RoleOperator, testAdminWallet, "?before=100&limit=50", 200},
		{RoleAuditor, testAuditorWallet, "?summary=true", 403},
		{RoleOfficer, testOfficerWallet, "?summary=x", 400},
		{RoleOfficer, testOfficerWallet, "?limit=0", 400},
		{RoleOfficer, testOfficerWallet, "?before=-1", 400},
		{RoleOfficer, testOfficerWallet, "?limit=201", 400},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/approvals/pending"+tc.query, nil)
		req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{
			Wallet: tc.wallet, Role: string(tc.role), NodeAddr: testNodeOperatorWallet,
		}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s %s: status %d, want %d (%s)", tc.role, tc.query, rec.Code, tc.status, rec.Body)
		}
		if tc.status == 200 {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["pending_count"] != float64(0) {
				t.Fatalf("unexpected result %s", rec.Body)
			}
			if _, ok := body["jobs"]; ok == (tc.query == "?summary=true") {
				t.Fatalf("wrong page shape for %s: %s", tc.query, rec.Body)
			}
		}
	}
}

// TestRouter_AllDashboardEndpointsWorkWithContractFirstMocks exercises
// every single endpoint in DefaultRouteMatrix through DashboardRouter backed by
// the contract-first MockPorts (Plan §6.1, §8 F-GW-04 Step 1, §9).
func TestRouter_AllDashboardEndpointsWorkWithContractFirstMocks(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    audit,
	})

	for _, perm := range DefaultRouteMatrix {
		// Auth, stateful cold-start Setup mutations, and stateful mobile pairing
		// redeem/revoke endpoints have dedicated sequences in auth_test.go,
		// setup_test.go, and device_pairing_test.go.
		if strings.Contains(perm.Pattern, "/auth/") ||
			(strings.Contains(perm.Pattern, "/setup/") && !strings.HasSuffix(perm.Pattern, "/status")) ||
			perm.Pattern == "/api/v1/devices/pair/redeem" ||
			perm.Pattern == "/api/v1/devices/{id}/test-push" ||
			(perm.Method == http.MethodDelete && perm.Pattern == "/api/v1/devices/{id}") {
			continue
		}

		reqPath := materializePattern(perm.Pattern)
		if strings.HasPrefix(perm.Pattern, "/api/v1/jobs/") || strings.HasPrefix(perm.Pattern, "/api/v1/policies/") {
			reqPath = strings.ReplaceAll(perm.Pattern, "{id}", "1")
		}
		role := RoleOfficer
		wallet := testOfficerWallet
		if len(perm.AllowedRoles) > 0 {
			role = perm.AllowedRoles[0]
			switch role {
			case RoleOwner:
				wallet = testOwnerWallet
			case RoleOperator:
				wallet = testAdminWallet
			case RoleOfficer:
				wallet = testOfficerWallet
			case RoleAuditor:
				wallet = testAuditorWallet
			}
		}

		t.Run(perm.Method+"_"+perm.Pattern, func(t *testing.T) {
			payload := `{"name":"demo","decision":"accept","device_id":"demo-dev-01"}`
			if strings.HasPrefix(perm.Pattern, "/api/v1/links-v2") {
				payload = `{"tools":["erp/find"],"decision":"accept","terms":{"v":2,"callsPerHour":60,"validUntil":2000000000}}`
			}
			req := httptest.NewRequest(perm.Method, reqPath, strings.NewReader(payload))
			req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{
				Wallet:   wallet,
				Role:     string(role),
				NodeAddr: testNodeOperatorWallet,
			}))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s (as %s): status = %d, want 200; body=%s",
					perm.Method, reqPath, role, rec.Code, rec.Body.String())
			}
		})
	}

	// Verify that GET /api/v1/audit and POST /api/v1/audit/export emitted
	// AUDIT_VIEWED and EXPORT_CREATED audit events (Plan §16.2).
	var sawViewed, sawExport bool
	for _, ev := range audit.Events() {
		if ev.EventType == AuditEventAuditViewed {
			sawViewed = true
		}
		if ev.EventType == AuditEventExportCreated {
			sawExport = true
		}
	}
	if !sawViewed || !sawExport {
		t.Fatalf("expected AUDIT_VIEWED (%v) and EXPORT_CREATED (%v) audit events", sawViewed, sawExport)
	}

	// Verify transitional "error" field is included in ErrorBody alongside
	// {code, message, next_step, request_id} (F-GW-04 §4).
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/settings", nil)
	recBad := httptest.NewRecorder()
	router.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/settings status = %d, want 403", recBad.Code)
	}
	var errBody ErrorBody
	if err := json.NewDecoder(recBad.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode ErrorBody: %v", err)
	}
	if errBody.Error == "" || errBody.Error != errBody.Message {
		t.Fatalf("expected transitional Error field to mirror Message, got Error=%q Message=%q", errBody.Error, errBody.Message)
	}
}

type customNodePortStub struct {
	NodePort
}

func (c customNodePortStub) GetNode(_ context.Context) (map[string]any, error) {
	return map[string]any{"nodeId": "real-wired-subsystem-node"}, nil
}

// TestRouter_SingleLineRealPortOverride verifies F-GW-04 Step 2: wiring a
// real subsystem implementation into RouterConfig.Ports overrides only that
// port while leaving the remaining contract-first ports intact.
func TestRouter_SingleLineRealPortOverride(t *testing.T) {
	mock := NewMockPorts(nil)
	router := NewDashboardRouter(RouterConfig{
		Ports: Ports{
			Node: customNodePortStub{NodePort: mock.Node},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{
		Wallet:   testOfficerWallet,
		Role:     string(RoleOfficer),
		NodeAddr: testNodeOperatorWallet,
	}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/node status = %d, want 200", rec.Code)
	}
	var body map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if body["nodeId"] != "real-wired-subsystem-node" {
		t.Fatalf("expected overridden NodePort response, got %+v", body)
	}
}

// TestRouter_OpenAPISpecMatchesRouteMatrix parses
// docs/mimari/embassy/genel/api.yaml and verifies 1-to-1 parity between the OpenAPI spec and
// DefaultRouteMatrix (F-GW-04 Step 3).
func TestRouter_OpenAPISpecMatchesRouteMatrix(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "docs", "mimari", "embassy", "genel", "api.yaml")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read %s: %v", specPath, err)
	}

	var doc struct {
		OpenAPI string                    `yaml:"openapi"`
		Paths   map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse docs/mimari/embassy/genel/api.yaml: %v", err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.0") {
		t.Fatalf("openapi version = %q, want 3.0.x", doc.OpenAPI)
	}

	specRoutes := make(map[string]bool)
	validMethods := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	for pathKey, item := range doc.Paths {
		for m := range item {
			lower := strings.ToLower(m)
			if validMethods[lower] {
				specRoutes[strings.ToUpper(lower)+" "+pathKey] = true
			}
		}
	}

	matrixRoutes := make(map[string]bool, len(DefaultRouteMatrix))
	for _, perm := range DefaultRouteMatrix {
		key := perm.Method + " " + perm.Pattern
		matrixRoutes[key] = true
		if !specRoutes[key] {
			t.Errorf("route %q is in DefaultRouteMatrix but missing from docs/mimari/embassy/genel/api.yaml", key)
		}
	}

	for key := range specRoutes {
		if !matrixRoutes[key] {
			t.Errorf("route %q is in docs/mimari/embassy/genel/api.yaml but missing from DefaultRouteMatrix", key)
		}
	}
}
