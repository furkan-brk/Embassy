// HTTP client for lore-service: context for prompts, and capture of
// results.

package mcpbase

// lore_http_client.go implements LoreContextBuilder + MemorySink over
// lore-service's public HTTP surface for embassysvc. The platform side of
// the embassy uses these to inject the agent's Lore context into the
// assignment prompt at sync and to capture the returned report as L0 memory.
//
// No Go import of services/lore-service exists here (nor may it).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HTTPLoreClient satisfies both LoreContextBuilder and MemorySink.
type HTTPLoreClient struct {
	baseURL string
	http    *http.Client
}

// NewHTTPLoreClient returns a client for the lore-service at loreBaseURL.
func NewHTTPLoreClient(loreBaseURL string) *HTTPLoreClient {
	return &HTTPLoreClient{
		baseURL: strings.TrimRight(loreBaseURL, "/"),
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// BuildContext returns Lore text for an agent's prompt.
func (c *HTTPLoreClient) BuildContext(ctx context.Context, wallet string, agentID uint, query string) (string, error) {
	body, _ := json.Marshal(map[string]any{"query": query})
	raw, err := c.do(ctx, "/api/v1/lore/agents/"+strconv.FormatUint(uint64(agentID), 10)+"/context", wallet, body)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Context string `json:"context"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("lore context: %w", err)
	}
	return parsed.Context, nil
}

// Capture stores one question and answer as agent memory.
func (c *HTTPLoreClient) Capture(ctx context.Context, wallet, sessionID string, agentID uint, userText, assistantText string) {
	go func() {
		defer func() { _ = recover() }()
		bg, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		body, _ := json.Marshal(map[string]any{
			"session_id": sessionID,
			"agent_id":   agentID,
			"surface":    "embassy",
			// Only approved deliveries are captured (embassy.go).
			"provenance": embassyProvenance,
			"turns": []map[string]string{
				{"sender": "user", "text": userText},
				{"sender": "assistant", "text": assistantText},
			},
		})
		if _, err := c.do(bg, "/api/v1/lore/memory/append", wallet, body); err != nil {
			log.Printf("[lore] embassy memory capture failed (agent=%d): %v", agentID, err)
		}
	}()
}

// CaptureDocument persists the full embassy report as a document in the
// agent's per-agent memory Lore (slug "mem-<agentID>"), which lore-service
// auto-creates on first paste. Synchronous by design: the caller decides
// whether a failure is fatal (it never is for report delivery).
func (c *HTTPLoreClient) CaptureDocument(ctx context.Context, wallet string, agentID uint, title, text string) error {
	body, _ := json.Marshal(map[string]any{"title": title, "text": text, "provenance": embassyProvenance})
	slug := "mem-" + strconv.FormatUint(uint64(agentID), 10)
	_, err := c.do(ctx, "/api/v1/lore/bases/"+slug+"/documents/paste", wallet, body)
	return err
}

func (c *HTTPLoreClient) do(ctx context.Context, path, wallet string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if wallet != "" {
		req.Header.Set("X-Wallet-Address", wallet)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("lore-service HTTP %d: %s", resp.StatusCode, string(raw))
	}
	return raw, nil
}

// embassyProvenance marks a captured report as an approved Embassy delivery,
// the only kind lore-service accepts as an Embassy source.
var embassyProvenance = map[string]any{"source": "embassy", "verified": true, "outcome": "succeeded"}
