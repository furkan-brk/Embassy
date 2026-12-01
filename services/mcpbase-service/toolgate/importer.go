// Package toolgate is the Embassy node's tool layer (EPIC 4, F-MCP-01..06):
// it imports an organisation's OpenAPI spec into tools, keeps them in a
// catalogue with a data class and an agent flag, executes calls against the
// upstream behind the SSRF guard, produces masked test previews and serves the
// enabled tools over the standard MCP protocol.
//
// The OpenAPI translation itself is the shared parser
// (embassy-service/embassy/openapi) — the node and the platform import specs
// with the same code.
package toolgate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
	"gopkg.in/yaml.v3"
)

// MaxSpecBytes is the largest spec the node imports (F-MCP-02): 10 MiB.
const MaxSpecBytes = 10 << 20

var (
	// ErrSpecTooLarge: the spec is larger than MaxSpecBytes (UC-03 3.0.E1).
	ErrSpecTooLarge = errors.New("toolgate: spec exceeds 10 MiB")
	// ErrSpecMissing: no spec, spec_base64 or spec_url (UC-03 3.0.E1).
	ErrSpecMissing = errors.New("toolgate: spec, spec_base64 (file) or spec_url is required")
	// ErrSpecInvalid: the bytes are not an OpenAPI 3.x / Swagger 2.0
	// document (UC-03 3.0.E3; the message carries the line when known).
	ErrSpecInvalid = newPortError("toolgate: not a valid OpenAPI document", embassyports.ErrSpecParse)
)

// SkippedItem is one part of the spec that did not become a tool.
type SkippedItem struct {
	Where  string `json:"where"`  // "webhooks", "POST /orders callbacks", …
	Reason string `json:"reason"` // human-readable
}

// ImportReport is what an import produced, shown to the operator before the
// catalogue changes (F-MCP-02 / F-MCP-03).
type ImportReport struct {
	Title    string        `json:"title"`
	Tools    []string      `json:"tools"`
	Skipped  []SkippedItem `json:"skipped"`
	Bytes    int           `json:"bytes"`
	Warnings []string      `json:"warnings,omitempty"`
}

// Import parses spec bytes (≤ MaxSpecBytes) into a Doc and its report.
func Import(raw []byte) (*openapi.Doc, ImportReport, error) {
	if len(raw) > MaxSpecBytes {
		return nil, ImportReport{}, fmt.Errorf("%w (%d bytes)", ErrSpecTooLarge, len(raw))
	}
	doc, err := openapi.Parse(raw)
	if err != nil {
		if pos := syntaxPosition(raw); pos != "" {
			return nil, ImportReport{}, fmt.Errorf("%w: %v (%s)", ErrSpecInvalid, err, pos)
		}
		return nil, ImportReport{}, fmt.Errorf("%w: %v", ErrSpecInvalid, err)
	}
	rep := ImportReport{Title: doc.Title, Bytes: len(raw)}
	for _, t := range doc.Tools {
		rep.Tools = append(rep.Tools, t.Name)
		if len(t.UnsupportedRequiredParams) > 0 {
			rep.Skipped = append(rep.Skipped, SkippedItem{
				Where:  t.HTTPMethod + " " + t.PathTemplate,
				Reason: "required header/cookie parameter(s) not supported: " + strings.Join(t.UnsupportedRequiredParams, ", "),
			})
		}
	}
	rep.Skipped = append(rep.Skipped, unsupportedStructures(raw)...)
	if len(doc.Tools) == 0 {
		rep.Warnings = append(rep.Warnings, "the spec defines no operations")
	}
	return doc, rep, nil
}

// syntaxPosition locates a JSON syntax error as "line L, column C" (YAML
// errors already name their line). "" when the document is syntactically
// fine or not JSON.
func syntaxPosition(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if !strings.HasPrefix(trimmed, "{") {
		return ""
	}
	var v any
	err := json.Unmarshal(raw, &v)
	var se *json.SyntaxError
	var te *json.UnmarshalTypeError
	var off int64
	switch {
	case errors.As(err, &se):
		off = se.Offset
	case errors.As(err, &te):
		off = te.Offset
	default:
		return ""
	}
	if off > int64(len(raw)) {
		off = int64(len(raw))
	}
	line, col := 1, 1
	for _, b := range raw[:off] {
		if b == 0x0a {
			line, col = line+1, 1
		} else {
			col++
		}
	}
	return fmt.Sprintf("line %d, column %d", line, col)
}

// unsupportedStructures lists the spec parts the translator ignores by design:
// OAS 3.1 webhooks and per-operation callbacks (the node only makes outbound
// calls, it never receives them).
func unsupportedStructures(raw []byte) []SkippedItem {
	var root map[string]any
	if json.Unmarshal(raw, &root) != nil {
		if yaml.Unmarshal(raw, &root) != nil {
			return nil
		}
	}
	var out []SkippedItem
	if wh, ok := root["webhooks"].(map[string]any); ok && len(wh) > 0 {
		names := make([]string, 0, len(wh))
		for k := range wh {
			names = append(names, k)
		}
		sort.Strings(names)
		out = append(out, SkippedItem{Where: "webhooks", Reason: "inbound webhooks are not tools: " + strings.Join(names, ", ")})
	}
	paths, _ := root["paths"].(map[string]any)
	keys := make([]string, 0, len(paths))
	for k := range paths {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, p := range keys {
		item, _ := paths[p].(map[string]any)
		for _, m := range []string{"get", "put", "post", "delete", "patch", "head", "options", "trace"} {
			op, _ := item[m].(map[string]any)
			if cb, ok := op["callbacks"].(map[string]any); ok && len(cb) > 0 {
				out = append(out, SkippedItem{Where: strings.ToUpper(m) + " " + p + " callbacks",
					Reason: "callbacks are inbound requests and are not imported"})
			}
		}
	}
	return out
}

// Fetch downloads a spec through the SSRF guard with the 10 MiB cap: a body of
// MaxSpecBytes+1 bytes is rejected, not truncated (a cut spec would import a
// silently incomplete tool set).
func Fetch(ctx context.Context, guard *netguard.Guard, rawURL string, timeout time.Duration) ([]byte, error) {
	if guard == nil {
		return nil, errors.New("toolgate: spec fetch needs an SSRF guard")
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := guard.DoResponse(&http.Client{Timeout: timeout}, req)
	if err != nil {
		if isSSRF(err) {
			return nil, fmt.Errorf("%w: fetch spec: %w", ErrSSRFBlocked, err)
		}
		return nil, fmt.Errorf("toolgate: fetch spec: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("toolgate: fetch spec: HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxSpecBytes+1))
	if err != nil {
		return nil, fmt.Errorf("toolgate: read spec: %w", err)
	}
	if len(raw) > MaxSpecBytes {
		return nil, ErrSpecTooLarge
	}
	return raw, nil
}
