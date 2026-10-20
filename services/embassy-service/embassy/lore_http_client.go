package embassy

// lore_http_client.go implements LoreBridge over lore-service's public HTTP
// surface for the standalone embassysvc binary — the same bridge pattern
// agent_grants.go's HTTPAgentOwnerLookup uses to reach agent-service. Before
// this existed, a KindLore toolset always returned "lore bridge not
// available on this deployment" outside the monolith.
//
// No Go import of services/lore-service exists here (nor may it) — only
// plain HTTP and local request/response shapes mirroring its JSON API.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	loreBridgeClientTimeout = 15 * time.Second
	loreBridgeBodyLimit     = 2 << 20 // 2 MiB per response
)

// HTTPLoreBridge is a LoreBridge backed by lore-service.
type HTTPLoreBridge struct {
	baseURL string
	http    *http.Client
}

// NewHTTPLoreBridge wires the bridge to lore-service's base URL (resolved
// from config.LoreServiceURL — no new environment variable).
func NewHTTPLoreBridge(loreBaseURL string) *HTTPLoreBridge {
	return &HTTPLoreBridge{
		baseURL: strings.TrimRight(loreBaseURL, "/"),
		http:    &http.Client{Timeout: loreBridgeClientTimeout},
	}
}

// Search mirrors lore-service's own Service.Retrieve (lore/retrieve.go): join
// the search hits into a budget-capped text block, ready to feed back to the
// model as a tool result.
func (b *HTTPLoreBridge) Search(ctx context.Context, wallet, slug, query string, topK int) (string, error) {
	body, err := json.Marshal(map[string]any{"query": query, "top_k": topK})
	if err != nil {
		return "", err
	}
	respBody, err := b.do(ctx, http.MethodPost, "/api/v1/lore/bases/"+slug+"/search", wallet, body)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Hits []struct {
			DocTitle string `json:"doc_title"`
			Layer    string `json:"layer"`
			Content  string `json:"content"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("lore search: invalid response: %w", err)
	}
	var sb strings.Builder
	for _, h := range parsed.Hits {
		src := h.DocTitle
		if src == "" && h.Layer != "" {
			src = "memory:" + h.Layer
		}
		if src != "" {
			sb.WriteString("[")
			sb.WriteString(src)
			sb.WriteString("]\n")
		}
		sb.WriteString(h.Content)
		sb.WriteString("\n\n")
	}
	return strings.TrimSpace(sb.String()), nil
}

// ListDocuments mirrors the monolith's loreBridgeAdapter.ListDocuments
// formatting exactly, so the tool result looks identical in both modes.
func (b *HTTPLoreBridge) ListDocuments(ctx context.Context, wallet, slug string) (string, error) {
	respBody, err := b.do(ctx, http.MethodGet, "/api/v1/lore/bases/"+slug+"/documents", wallet, nil)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Documents []struct {
			Title      string `json:"title"`
			Status     string `json:"status"`
			ChunkCount int    `json:"chunk_count"`
		} `json:"documents"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("lore documents: invalid response: %w", err)
	}
	if len(parsed.Documents) == 0 {
		return "(no documents)", nil
	}
	var sb strings.Builder
	for _, d := range parsed.Documents {
		fmt.Fprintf(&sb, "- %s [%s, %d chunk(s)]\n", d.Title, d.Status, d.ChunkCount)
	}
	return sb.String(), nil
}

// ReadLore fetches chunks by layer or id from the Lore service (E8b #19).
func (b *HTTPLoreBridge) ReadLore(ctx context.Context, wallet, slug, layer string, chunkID uint64) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/chunks"
	if layer != "" {
		path = "/api/v1/lore/bases/" + slug + "/layers/" + layer + "/chunks"
	}
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// ProposeMemory submits a candidate memory chunk to the Lore's approval queue (E8b #19).
func (b *HTTPLoreBridge) ProposeMemory(ctx context.Context, wallet, slug, content, sessionID string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"content":         content,
		"session_id":      sessionID,
		"approval_status": "candidate",
	})
	if err != nil {
		return "", err
	}
	respBody, err := b.do(ctx, http.MethodPost, "/api/v1/lore/bases/"+slug+"/layers/l1/chunks", wallet, body)
	if err != nil {
		return "", err
	}
	return "Proposed memory submitted for approval: " + string(respBody), nil
}

// SearchMemory searches memory layers only (l1/l2/l3).
func (b *HTTPLoreBridge) SearchMemory(ctx context.Context, wallet, slug, query, layer string, topK int) (string, error) {
	layers := []string{"l1", "l2", "l3"}
	if layer != "" {
		layers = []string{layer}
	}
	body, err := json.Marshal(map[string]any{"query": query, "layers": layers, "top_k": topK})
	if err != nil {
		return "", err
	}
	respBody, err := b.do(ctx, http.MethodPost, "/api/v1/lore/bases/"+slug+"/search", wallet, body)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// GraphNeighbors inspects entity relations in Track C graph.
func (b *HTTPLoreBridge) GraphNeighbors(ctx context.Context, wallet, slug, entity string) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/graph/neighbors?name=" + url.QueryEscape(entity)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// SearchSkills runs hybrid search over procedural LoreSkills.
func (b *HTTPLoreBridge) SearchSkills(ctx context.Context, wallet, slug, query string, topK int) (string, error) {
	body, err := json.Marshal(map[string]any{"query": query, "top_k": topK})
	if err != nil {
		return "", err
	}
	respBody, err := b.do(ctx, http.MethodPost, "/api/v1/lore/bases/"+slug+"/skills/search", wallet, body)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// GetSkill fetches a single procedural LoreSkill by slug.
func (b *HTTPLoreBridge) GetSkill(ctx context.Context, wallet, slug, skillSlug string) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/skills/" + url.PathEscape(skillSlug)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// WikiSearch searches Markdown wiki pages inside the Lore.
func (b *HTTPLoreBridge) WikiSearch(ctx context.Context, wallet, slug, query string, limit int) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/wiki/search?q=" + url.QueryEscape(query) + "&limit=" + strconv.Itoa(limit)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// WikiRead reads a Markdown wiki page with multi-hop [[wikilink]] expansion.
func (b *HTTPLoreBridge) WikiRead(ctx context.Context, wallet, slug, pageSlug string, hops int) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/wiki/" + url.PathEscape(pageSlug) + "?hops=" + strconv.Itoa(hops)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// CodeSearch searches AST code symbols inside the Lore's CodeGraph.
func (b *HTTPLoreBridge) CodeSearch(ctx context.Context, wallet, slug, query, kind string, limit int) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/code/search?q=" + url.QueryEscape(query) +
		"&kind=" + url.QueryEscape(kind) + "&limit=" + strconv.Itoa(limit)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// CodeCallers lists direct callers of a symbol in the CodeGraph.
func (b *HTTPLoreBridge) CodeCallers(ctx context.Context, wallet, slug, symbol string) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/code/callers?symbol=" + url.QueryEscape(symbol)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

// CodeImpact computes the transitive reverse-call blast radius for a symbol.
func (b *HTTPLoreBridge) CodeImpact(ctx context.Context, wallet, slug, symbol string, maxDepth int) (string, error) {
	path := "/api/v1/lore/bases/" + slug + "/code/impact?symbol=" + url.QueryEscape(symbol) + "&depth=" + strconv.Itoa(maxDepth)
	respBody, err := b.do(ctx, http.MethodGet, path, wallet, nil)
	if err != nil {
		return "", err
	}
	return string(respBody), nil
}

func (b *HTTPLoreBridge) do(ctx context.Context, method, path, wallet string, body []byte) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, b.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if wallet != "" {
		req.Header.Set("X-Wallet-Address", wallet)
	}
	resp, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, loreBridgeBodyLimit))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("lore-service returned HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}
