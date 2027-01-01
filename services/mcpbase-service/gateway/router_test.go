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

func TestInboundPreviewRoute(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{Auth: auth, Resolver: resolver, Audit: audit})
	for _, tc := range []struct {
		role   Role
		wallet string
		status int
	}{
		{RoleOfficer, testOfficerWallet, 200},
		{RoleOperator, testAdminWallet, 403},
		{RoleAuditor, testAuditorWallet, 403},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/inbound/r-1/preview", nil)
		req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{
			Wallet: tc.wallet, Role: string(tc.role), NodeAddr: testNodeOperatorWallet,
		}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status || (rec.Code == 200 && rec.Header().Get("Cache-Control") != "no-store") {
			t.Fatalf("preview %s: %d %v %s", tc.role, rec.Code, rec.Header(), rec.Body)
		}
	}
}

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
		Assistant: chatStub(func(string, string) string { return `{"reply":"ok"}` }),
		Auth:      auth,
		Resolver:  resolver,
		Audit:     audit,
		Office:    testOffice(t),
	})

	for _, perm := range DefaultRouteMatrix {
		// Auth, stateful cold-start Setup mutations have dedicated
		// sequences in auth_test.go and setup_test.go.
		if strings.Contains(perm.Pattern, "/auth/") ||
			perm.Pattern == externalPanel || // external_test.go, requires live device storage
			(strings.Contains(perm.Pattern, "/setup/") && !strings.HasSuffix(perm.Pattern, "/status")) ||
			strings.HasPrefix(perm.Pattern, "/office/") || // office_test.go
			strings.HasPrefix(perm.Pattern, "/api/v1/notifications/{id}") || // notifications_test.go
			(perm.Pattern == "/api/v1/notifications" && perm.Method == http.MethodDelete) || // notifications_test.go
			strings.HasPrefix(perm.Pattern, pushPath+"/") || // push_test.go
			strings.HasPrefix(perm.Pattern, dungeonMasterPrefix) { // dungeonmaster_test.go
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
			payload := `{"name":"demo","decision":"accept"}`
			if perm.Pattern == chatPath {
				payload = `{"message":"Hello"}`
			}
			if perm.Pattern == templateFileRoute {
				payload = `{"filename":"a.csv","content":"c2t1CkEK"}`
			}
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

	// Verify that POST /api/v1/audit/view emits AUDIT_VIEWED exactly once
	// (GET /api/v1/audit itself stays read-only) and POST /api/v1/audit/export
	// still emits EXPORT_CREATED (FR-U1, Plan §16.2).
	var viewedCount int
	var sawExport bool
	for _, ev := range audit.Events() {
		if ev.EventType == AuditEventAuditViewed {
			viewedCount++
		}
		if ev.EventType == AuditEventExportCreated {
			sawExport = true
		}
	}
	if viewedCount != 1 {
		t.Fatalf("expected exactly 1 AUDIT_VIEWED audit event (from POST /api/v1/audit/view), got %d", viewedCount)
	}
	if !sawExport {
		t.Fatalf("expected EXPORT_CREATED audit event")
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

func TestRouter_AuditGetDoesNotWriteAuditLog(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	router := NewDashboardRouter(RouterConfig{
		Auth:     auth,
		Resolver: resolver,
		Ports:    NewEmbassyPorts(EmbassyPortsConfig{Audit: audit}),
		Audit:    audit,
	})

	audit.RecordAudit(context.Background(), AuditEvent{
		EventType: AuditEventLogin,
		Actor:     testAdminWallet,
	})
	if got := len(audit.Events()); got != 1 {
		t.Fatalf("seed event count = %d, want 1", got)
	}

	call := func(method, target, payload string) map[string]any {
		t.Helper()
		var body *strings.Reader
		if payload != "" {
			body = strings.NewReader(payload)
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(method, target, body)
		req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{
			Wallet:   testAdminWallet,
			Role:     string(RoleOperator),
			NodeAddr: testNodeOperatorWallet,
		}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s: status = %d, want 200; body=%s", method, target, rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: decode JSON: %v", method, target, err)
		}
		return out
	}

	for i := 0; i < 5; i++ {
		call(http.MethodGet, "/api/v1/health", "")
		call(http.MethodGet, "/api/v1/setup/status", "")
		call(http.MethodGet, "/api/v1/node/overview", "")
		descPage := call(http.MethodGet, "/api/v1/audit?order=desc&limit=10", "")
		call(http.MethodGet, "/api/v1/audit?limit=50", "")
		call(http.MethodGet, "/api/v1/audit?type=LOGIN", "")

		events := audit.Events()
		if len(events) != 1 {
			t.Fatalf("refresh %d: audit event count = %d, want 1", i+1, len(events))
		}
		for _, ev := range events {
			if ev.EventType == AuditEventAuditViewed {
				t.Fatalf("refresh %d: unexpected AUDIT_VIEWED event recorded", i+1)
			}
		}
		if descPage["total"] != float64(1) {
			t.Fatalf("refresh %d: total = %v, want 1", i+1, descPage["total"])
		}
		entries, ok := descPage["entries"].([]any)
		if !ok || len(entries) != 1 {
			t.Fatalf("refresh %d: entries = %+v, want 1 entry", i+1, descPage["entries"])
		}
		top := entries[0].(map[string]any)
		if top["idx"] != float64(1) {
			t.Fatalf("refresh %d: top idx = %v, want 1", i+1, top["idx"])
		}
	}

	call(http.MethodPut, "/api/v1/policies", `{"name":"demo"}`)
	events := audit.Events()
	if len(events) != 2 {
		t.Fatalf("after PUT /api/v1/policies: audit event count = %d, want 2", len(events))
	}
	if events[1].EventType != "POLICY_UPDATED" {
		t.Fatalf("latest event = %q, want POLICY_UPDATED", events[1].EventType)
	}

	for i := 0; i < 2; i++ {
		descPage := call(http.MethodGet, "/api/v1/audit?order=desc&limit=10", "")
		if len(audit.Events()) != 2 {
			t.Fatalf("post-mutation refresh %d: audit event count = %d, want 2", i+1, len(audit.Events()))
		}
		if descPage["total"] != float64(2) {
			t.Fatalf("post-mutation refresh %d: total = %v, want 2", i+1, descPage["total"])
		}
		entries := descPage["entries"].([]any)
		top := entries[0].(map[string]any)
		if top["idx"] != float64(2) || top["event_type"] != "POLICY_UPDATED" {
			t.Fatalf("post-mutation refresh %d: top entry = %+v, want idx=2 POLICY_UPDATED", i+1, top)
		}
	}

	// FR-U1: explicit POST /api/v1/audit/view records AUDIT_VIEWED once;
	// subsequent automatic GET /api/v1/audit refreshes do not record new entries.
	viewResp := call(http.MethodPost, "/api/v1/audit/view", `{}`)
	if viewResp["recorded"] != true {
		t.Fatalf("POST /api/v1/audit/view = %+v, want recorded=true", viewResp)
	}
	if len(audit.Events()) != 3 || audit.Events()[2].EventType != AuditEventAuditViewed {
		t.Fatalf("expected 1 AUDIT_VIEWED after POST /api/v1/audit/view, got %+v", audit.Events())
	}
	for i := 0; i < 3; i++ {
		call(http.MethodGet, "/api/v1/audit?order=desc&limit=10", "")
	}
	if len(audit.Events()) != 3 {
		t.Fatalf("refreshes after view mutated audit trail: count=%d, want 3", len(audit.Events()))
	}
}
