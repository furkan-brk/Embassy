package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var semVerRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$`)

// TestNodeVersion_MatchesCanonicalFile ensures gateway.NodeVersion stays locked
// to services/mcpbase-service/VERSION so the Embassy node binary, /health, and
// the signed Android Embassy Approver APK share the exact same versionName
// (EPIC 9, F-MOB-04).
func TestNodeVersion_MatchesCanonicalFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "VERSION"))
	if err != nil {
		t.Fatalf("read services/mcpbase-service/VERSION: %v", err)
	}
	want := strings.TrimSpace(string(raw))
	if !semVerRe.MatchString(want) {
		t.Fatalf("VERSION file %q is not valid SemVer", want)
	}
	if NodeVersion != want {
		t.Fatalf("gateway.NodeVersion = %q, want %q from services/mcpbase-service/VERSION", NodeVersion, want)
	}
}

// TestHealth_IncludesNodeVersion verifies GET /api/v1/health exposes the
// canonical Embassy node version so mobile clients and operators can verify
// node/APK version parity (F-MOB-04).
func TestHealth_IncludesNodeVersion(t *testing.T) {
	hm := NewHealthMonitor(HealthMonitorConfig{
		Probes: HealthProbes{
			DB:          func(context.Context) HealthStatus { return HealthStatusOK },
			RPC:         func(context.Context) HealthStatus { return HealthStatusOK },
			LLMDisabled: true,
			Peers:       func(context.Context) HealthStatus { return HealthStatusOK },
			ChainWorker: func(context.Context) HealthStatus { return HealthStatusOK },
			ListenerLag: func(context.Context) HealthStatus { return HealthStatusOK },
		},
	})
	hm.ProbeOnce(context.Background())

	router := NewDashboardRouter(RouterConfig{HealthMonitor: hm})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health status = %d, want 200", rec.Code)
	}

	var report NodeHealthReport
	if err := json.NewDecoder(rec.Body).Decode(&report); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if report.Version != NodeVersion {
		t.Fatalf("health report version = %q, want %q", report.Version, NodeVersion)
	}
	if got := report.ToMap()["version"]; got != NodeVersion {
		t.Fatalf("ToMap()[version] = %v, want %q", got, NodeVersion)
	}
}
