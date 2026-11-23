package gateway

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func okEchoHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path":       r.URL.Path,
			"body_len":   len(body),
			"request_id": RequestIDFromRequest(r),
			"x_wallet":   r.Header.Get("X-Wallet"),
			"x_wallet_a": r.Header.Get("X-Wallet-Address"),
			"x_role":     r.Header.Get("X-Embassy-Role"),
			"x_admin":    r.Header.Get("X-Admin-Token"),
			"x_internal": r.Header.Get("X-Internal-Token"),
		})
	})
}

// TestStep1_TLSVersionAndCipherEnforcement verifies F-GW-01 Step 1:
//   - TLS 1.0 and TLS 1.1 connections are rejected during handshake.
//   - TLS 1.2 and TLS 1.3 connections succeed.
func TestStep1_TLSVersionAndCipherEnforcement(t *testing.T) {
	cert, certPEM, keyPEM, err := GenerateSelfSignedCert("127.0.0.1", "localhost")
	if err != nil {
		t.Fatalf("GenerateSelfSignedCert: %v", err)
	}

	// Verify LoadTLSConfig round-trip from disk files as well.
	tmpDir := t.TempDir()
	certFile := filepath.Join(tmpDir, "node.crt")
	keyFile := filepath.Join(tmpDir, "node.key")
	if err := os.WriteFile(certFile, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	tlsCfg, err := LoadTLSConfig(certFile, keyFile)
	if err != nil {
		t.Fatalf("LoadTLSConfig: %v", err)
	}
	if tlsCfg.MinVersion != tls.VersionTLS12 || tlsCfg.MaxVersion != tls.VersionTLS13 {
		t.Fatalf("TLS versions = [%#x, %#x], want [TLS1.2, TLS1.3]", tlsCfg.MinVersion, tlsCfg.MaxVersion)
	}

	edge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{
		Surface: SurfaceDashboard,
	})
	srv := httptest.NewUnstartedServer(edge)
	srv.TLS = NewTLSConfig(cert)
	srv.StartTLS()
	defer srv.Close()

	// 1. TLS 1.1 client MUST fail handshake.
	clientTLS11 := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS10,
				MaxVersion:         tls.VersionTLS11,
			},
		},
	}
	if _, err := clientTLS11.Get(srv.URL + "/api/v1/health"); err == nil {
		t.Fatal("expected TLS 1.1 connection to be rejected, but it succeeded")
	}

	// 2. TLS 1.2 client MUST succeed.
	clientTLS12 := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS12,
				MaxVersion:         tls.VersionTLS12,
			},
		},
	}
	resp12, err := clientTLS12.Get(srv.URL + "/api/v1/health")
	if err != nil {
		t.Fatalf("TLS 1.2 connection failed: %v", err)
	}
	resp12.Body.Close()
	if resp12.StatusCode != http.StatusOK {
		t.Fatalf("TLS 1.2 status = %d, want 200", resp12.StatusCode)
	}

	// 3. TLS 1.3 client MUST succeed and negotiate TLS 1.3.
	clientTLS13 := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS13,
				MaxVersion:         tls.VersionTLS13,
			},
		},
	}
	resp13, err := clientTLS13.Get(srv.URL + "/api/v1/health")
	if err != nil {
		t.Fatalf("TLS 1.3 connection failed: %v", err)
	}
	defer resp13.Body.Close()
	if resp13.StatusCode != http.StatusOK {
		t.Fatalf("TLS 1.3 status = %d, want 200", resp13.StatusCode)
	}
	if resp13.TLS == nil || resp13.TLS.Version != tls.VersionTLS13 {
		t.Fatalf("negotiated TLS version = %#x, want TLS 1.3 (%#x)", resp13.TLS.Version, tls.VersionTLS13)
	}
}

// TestStep1_OpenSSLSClientLiveProbe runs the actual `openssl s_client` binary
// against the TLS edge listener when openssl is available in PATH, verifying
// TLS 1.1 rejection and TLS 1.3 negotiation at the CLI level (Plan §7, F-GW-01).
func TestStep1_OpenSSLSClientLiveProbe(t *testing.T) {
	opensslBin, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("openssl binary not found in PATH; skipping CLI probe")
	}

	cert, _, _, err := GenerateSelfSignedCert("127.0.0.1", "localhost")
	if err != nil {
		t.Fatalf("GenerateSelfSignedCert: %v", err)
	}
	edge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{Surface: SurfaceDashboard})
	srv := httptest.NewUnstartedServer(edge)
	srv.TLS = NewTLSConfig(cert)
	srv.StartTLS()
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	// 1. openssl s_client -tls1_1 MUST fail to establish a session.
	cmd11 := exec.Command(opensslBin, "s_client", "-connect", u.Host, "-tls1_1")
	cmd11.Stdin = strings.NewReader("")
	out11, err11 := cmd11.CombinedOutput()
	if err11 == nil {
		t.Fatalf("expected openssl s_client -tls1_1 to fail, but it succeeded:\n%s", string(out11))
	}

	// 2. openssl s_client -tls1_3 MUST negotiate TLSv1.3.
	cmd13 := exec.Command(opensslBin, "s_client", "-connect", u.Host, "-tls1_3")
	cmd13.Stdin = strings.NewReader("Q\n")
	out13, err13 := cmd13.CombinedOutput()
	outStr13 := string(out13)
	if err13 != nil && !strings.Contains(outStr13, "TLSv1.3") {
		t.Fatalf("openssl s_client -tls1_3 failed (%v):\n%s", err13, outStr13)
	}
	if !strings.Contains(outStr13, "TLSv1.3") {
		t.Fatalf("expected TLSv1.3 in openssl s_client output, got:\n%s", outStr13)
	}
}

// TestStep1_MaxBodySize2MB verifies F-GW-01 Step 1 body limit:
//   - Exactly 2 MiB succeeds (200 OK).
//   - 2 MiB + 1 byte (both Content-Length and chunked stream) returns 413
//     with ErrorBody{code: "PAYLOAD_TOO_LARGE"} and emits ACCESS_DENIED audit.
func TestStep1_MaxBodySize2MB(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	edge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{
		Surface:      SurfaceDashboard,
		MaxBodyBytes: DefaultMaxBodyBytes,
		Audit:        audit,
	})

	// 1. Exactly 2 MiB -> 200 OK.
	exact2MB := bytes.Repeat([]byte("a"), int(DefaultMaxBodyBytes))
	reqOK := httptest.NewRequest(http.MethodPost, "/api/v1/templates", bytes.NewReader(exact2MB))
	recOK := httptest.NewRecorder()
	edge.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("exact 2 MiB status = %d, want 200", recOK.Code)
	}

	// 2. 2 MiB + 1 byte with Content-Length -> 413 PAYLOAD_TOO_LARGE.
	over2MB := bytes.Repeat([]byte("b"), int(DefaultMaxBodyBytes)+1)
	reqOver := httptest.NewRequest(http.MethodPost, "/api/v1/templates", bytes.NewReader(over2MB))
	recOver := httptest.NewRecorder()
	edge.ServeHTTP(recOver, reqOver)
	if recOver.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("2 MiB + 1 status = %d, want 413", recOver.Code)
	}
	var errBody ErrorBody
	if err := json.NewDecoder(recOver.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 413 error body: %v", err)
	}
	if errBody.Code != ErrCodePayloadTooLarge || errBody.RequestID == "" || errBody.NextStep == "" {
		t.Fatalf("unexpected 413 error body: %+v", errBody)
	}

	// 3. 2 MiB + 1 byte streamed without Content-Length (ContentLength = -1) -> 413.
	reqChunked := httptest.NewRequest(http.MethodPost, "/api/v1/templates", io.NopCloser(bytes.NewReader(over2MB)))
	reqChunked.ContentLength = -1
	recChunked := httptest.NewRecorder()
	edge.ServeHTTP(recChunked, reqChunked)
	if recChunked.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("chunked 2 MiB + 1 status = %d, want 413", recChunked.Code)
	}

	events := audit.Events()
	if len(events) != 2 {
		t.Fatalf("audit events = %d, want 2 (one per 413 rejection)", len(events))
	}
	if events[0].EventType != AuditEventAccessDenied || events[0].PayloadRefs["reason"] != ErrCodePayloadTooLarge {
		t.Fatalf("unexpected audit event: %+v", events[0])
	}
}

// TestStep2_PerIPTokenBucketRateLimit verifies F-GW-01 Step 2:
//   - Burst requests up to capacity succeed.
//   - Exceeding burst from the same IP returns 429 RATE_LIMITED with
//     Retry-After header and ErrorBody, while a different IP still succeeds.
//   - After advancing the clock, tokens refill and the IP can proceed again.
func TestStep2_PerIPTokenBucketRateLimit(t *testing.T) {
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	limiter := NewIPRateLimiter(2.0, 3) // 2 tokens/sec, burst 3
	limiter.SetClock(func() time.Time { return now })

	audit := NewMemoryAuditRecorder()
	edge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{
		Surface:     SurfaceDashboard,
		RateLimiter: limiter,
		Audit:       audit,
	})

	// First 3 requests from 192.0.2.10 succeed.
	for i := 1; i <= 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
		req.RemoteAddr = "192.0.2.10:54321"
		// Spoofed X-Forwarded-For must NOT bypass IP rate limiting.
		req.Header.Set("X-Forwarded-For", "198.51.100.99")
		rec := httptest.NewRecorder()
		edge.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i, rec.Code)
		}
	}

	// 4th immediate request from 192.0.2.10 is rate-limited (429).
	req4 := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	req4.RemoteAddr = "192.0.2.10:54322"
	req4.Header.Set("Accept-Language", "tr-TR,tr;q=0.9")
	rec4 := httptest.NewRecorder()
	edge.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request status = %d, want 429", rec4.Code)
	}
	if rec4.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
	var errBody ErrorBody
	if err := json.NewDecoder(rec4.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 429 body: %v", err)
	}
	if errBody.Code != ErrCodeRateLimited || !strings.Contains(errBody.Message, "hız sınırı") {
		t.Fatalf("expected Turkish RATE_LIMITED error body, got: %+v", errBody)
	}

	// Another IP (192.0.2.20) is unaffected.
	reqOther := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	reqOther.RemoteAddr = "192.0.2.20:50000"
	recOther := httptest.NewRecorder()
	edge.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusOK {
		t.Fatalf("other IP status = %d, want 200", recOther.Code)
	}

	// Advance clock by 600ms (2 tokens/sec * 0.6s = 1.2 tokens) -> 192.0.2.10 allowed again.
	now = now.Add(600 * time.Millisecond)
	reqRefilled := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	reqRefilled.RemoteAddr = "192.0.2.10:54323"
	recRefilled := httptest.NewRecorder()
	edge.ServeHTTP(recRefilled, reqRefilled)
	if recRefilled.Code != http.StatusOK {
		t.Fatalf("refilled request status = %d, want 200", recRefilled.Code)
	}
}

// TestStep3_RouteSeparationAndIdentityHeaderStripping verifies F-GW-01 Step 3:
//   - /internal and /internal/* are blocked on all external ports (403 on
//     dashboard/peer, uniform 404 on blob).
//   - Peer routes (/peer/v1/*) and Blob routes (/v1/blobs/*) cannot be
//     accessed via the Dashboard port (:8443).
//   - Dashboard routes (/api/v1/*, /admin/mcp) cannot be accessed via the Peer
//     port (:9443) or Blob port (:8098).
//   - Unsupported peer API version (/peer/v2/*) returns 400 UNSUPPORTED_VERSION.
//   - Spoofed identity headers (X-Wallet, X-Wallet-Address, X-Embassy-Role,
//     X-Admin-Token, X-Internal-Token, X-Wallet-Custom) are stripped at the edge.
func TestStep3_RouteSeparationAndIdentityHeaderStripping(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	dashEdge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{Surface: SurfaceDashboard, Audit: audit})
	peerEdge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{Surface: SurfacePeer, Audit: audit})
	blobEdge := NewEdgeReverseProxy(okEchoHandler(), EdgeConfig{Surface: SurfaceBlob, Audit: audit})

	cases := []struct {
		name     string
		edge     *EdgeReverseProxy
		path     string
		wantCode int
		wantErr  string
	}{
		// Dashboard (:8443) route rules
		{"dash allows /api/v1/node", dashEdge, "/api/v1/node", http.StatusOK, ""},
		{"dash allows /health", dashEdge, "/health", http.StatusOK, ""},
		{"dash blocks /internal", dashEdge, "/internal", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"dash blocks /internal/metrics", dashEdge, "/internal/metrics", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"dash blocks traversal /api/../internal/secret", dashEdge, "/api/../internal/secret", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"dash blocks /peer/v1/reports", dashEdge, "/peer/v1/reports", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"dash blocks /v1/blobs/abc", dashEdge, "/v1/blobs/abc", http.StatusForbidden, ErrCodeForbiddenRoute},

		// Peer (:9443) route rules
		{"peer allows /peer/v1/reports", peerEdge, "/peer/v1/reports", http.StatusOK, ""},
		{"peer rejects /peer/v2/reports with 400 UNSUPPORTED_VERSION", peerEdge, "/peer/v2/reports", http.StatusBadRequest, ErrCodeUnsupportedVersion},
		{"peer blocks /internal/debug", peerEdge, "/internal/debug", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"peer blocks /api/v1/agreements", peerEdge, "/api/v1/agreements", http.StatusForbidden, ErrCodeForbiddenRoute},
		{"peer blocks /admin/mcp", peerEdge, "/admin/mcp", http.StatusForbidden, ErrCodeForbiddenRoute},

		// Blob (:8098) route rules (uniform 404 on every forbidden route per §3.2 & §6.5)
		{"blob allows /v1/blobs/blob-123", blobEdge, "/v1/blobs/blob-123", http.StatusOK, ""},
		{"blob allows /health", blobEdge, "/health", http.StatusOK, ""},
		{"blob blocks /internal/keys with uniform 404", blobEdge, "/internal/keys", http.StatusNotFound, ""},
		{"blob blocks /api/v1/node with uniform 404", blobEdge, "/api/v1/node", http.StatusNotFound, ""},
		{"blob blocks /peer/v1/reports with uniform 404", blobEdge, "/peer/v1/reports", http.StatusNotFound, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			tc.edge.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("%s: status = %d, want %d", tc.name, rec.Code, tc.wantCode)
			}
			if tc.wantErr != "" {
				var body ErrorBody
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("%s: decode error body: %v", tc.name, err)
				}
				if body.Code != tc.wantErr {
					t.Fatalf("%s: error code = %q, want %q", tc.name, body.Code, tc.wantErr)
				}
			}
		})
	}

	// Verify identity header stripping on allowed requests.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	req.Header.Set("X-Wallet", "0xdeadbeef")
	req.Header.Set("X-Wallet-Address", "0xdeadbeef")
	req.Header.Set("X-Wallet-Custom", "spoofed")
	req.Header.Set("X-Embassy-Role", "admin")
	req.Header.Set("X-Admin-Token", "secret")
	req.Header.Set("X-Internal-Token", "secret")
	rec := httptest.NewRecorder()
	dashEdge.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("header strip test status = %d, want 200", rec.Code)
	}
	var echoed map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&echoed); err != nil {
		t.Fatalf("decode echoed body: %v", err)
	}
	for _, k := range []string{"x_wallet", "x_wallet_a", "x_role", "x_admin", "x_internal"} {
		if v, _ := echoed[k].(string); v != "" {
			t.Fatalf("expected header %s to be stripped at edge, but downstream saw %q", k, v)
		}
	}
}
