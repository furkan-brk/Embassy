// Package httputil is the HTTP client services use to call each other's
// internal endpoints.
package httputil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/agenttale/shared/pkg/elog"
)

// InternalToken is the shared secret sent as X-Internal-Service-Token on
// every outgoing ServiceClient request. Each service's cmd/*/main.go sets
// this once at startup from config.Config.InternalServiceToken — a
// process-wide value, mirroring the database.DB global-singleton idiom
// already used elsewhere in shared/pkg, since a single binary only ever
// talks to one internal-token domain. Left empty ("") in binaries that never
// call another service's /internal routes.
var InternalToken string

// ServiceClient provides HTTP communication between microservices.
type ServiceClient struct {
	baseURL    string
	httpClient *http.Client
}

// setInternalToken attaches the shared internal-service secret, when set, so
// the receiving service's middleware.InternalServiceAuth accepts the call.
//
// It also forwards the caller's request id (elog.Middleware put it in the
// context), so one user request can be followed across services in the logs.
func setInternalToken(req *http.Request) {
	if InternalToken != "" {
		req.Header.Set("X-Internal-Service-Token", InternalToken)
	}
	if id := elog.RequestID(req.Context()); id != "" && req.Header.Get(elog.HeaderRequestID) == "" {
		req.Header.Set(elog.HeaderRequestID, id)
	}
}

// NewServiceClient creates a new inter-service HTTP client.
func NewServiceClient(baseURL string) *ServiceClient {
	return &ServiceClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewServiceClientWithTimeout creates a client with a custom timeout.
func NewServiceClientWithTimeout(baseURL string, timeout time.Duration) *ServiceClient {
	return &ServiceClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Get performs an HTTP GET and decodes the JSON response into dest.
func (c *ServiceClient) Get(ctx context.Context, path string, dest interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	return c.doJSON(req, dest)
}

// GetWithWallet performs an HTTP GET with the X-Wallet-Address header.
func (c *ServiceClient) GetWithWallet(ctx context.Context, path, wallet string, dest interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Wallet-Address", wallet)
	return c.doJSON(req, dest)
}

// Post performs an HTTP POST with a JSON body and decodes the response into dest.
func (c *ServiceClient) Post(ctx context.Context, path string, body interface{}, dest interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	return c.doJSON(req, dest)
}

// PostWithWallet performs an HTTP POST with the X-Wallet-Address header.
func (c *ServiceClient) PostWithWallet(ctx context.Context, path, wallet string, body interface{}, dest interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Wallet-Address", wallet)
	return c.doJSON(req, dest)
}

// Delete performs an HTTP DELETE and discards the response body. Additive
// (v3.86): the internal stdio-runner tear-down route needs a DELETE, and every
// other verb here already attaches the internal-service token for callers.
func (c *ServiceClient) Delete(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE", c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	return c.doJSON(req, nil)
}

// PostRaw performs an HTTP POST and returns raw response bytes.
func (c *ServiceClient) PostRaw(ctx context.Context, path string, body interface{}) ([]byte, int, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.send(req)
	if err != nil {
		return nil, 0, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return b, resp.StatusCode, nil
}

func (c *ServiceClient) doJSON(req *http.Request, dest interface{}) error {
	resp, err := c.send(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("service error %d: %s", resp.StatusCode, string(body))
	}

	if dest != nil && len(body) > 0 {
		if err := json.Unmarshal(body, dest); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// SlowCall is the latency above which a service-to-service call is logged at
// WARN even when it succeeds.
const SlowCall = 2 * time.Second

// send stamps the internal token + request id and performs req, logging the
// call: DEBUG normally, WARN when it failed, returned 5xx or was slow. The
// line carries the caller's request_id (slog handler from shared/pkg/elog).
func (c *ServiceClient) send(req *http.Request) (*http.Response, error) {
	setInternalToken(req)
	start := time.Now()
	resp, err := c.httpClient.Do(req)
	elapsed := time.Since(start)
	attrs := []any{
		"method", req.Method,
		"url", req.URL.Redacted(),
		"duration_ms", elapsed.Milliseconds(),
	}
	level := slog.LevelDebug
	switch {
	case err != nil:
		level = slog.LevelWarn
		attrs = append(attrs, "error", err.Error())
	default:
		attrs = append(attrs, "status", resp.StatusCode)
		if resp.StatusCode >= 500 || elapsed >= SlowCall {
			level = slog.LevelWarn
		}
	}
	slog.Log(req.Context(), level, "service call", attrs...)
	return resp, err
}
