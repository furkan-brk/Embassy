package openapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// AuthApplier attaches a credential to an outgoing request. It runs after the
// URL, body and default headers are in place, so it may add a header or a
// query parameter. nil means "no auth".
type AuthApplier func(*http.Request) error

// BuildRequest assembles the upstream HTTP request for one parsed operation,
// using the argument-location convention the parser writes into InputSchema:
// path-template tokens come from same-named args, "body" becomes the JSON
// body, and every other DECLARED property becomes a query parameter
// (undeclared args are dropped — a model must not invent ?admin=true).
// Schema-required arguments must be present before anything is built, so an
// unvalidated body never reaches the third party.
//
// It is a pure function: no I/O, no SSRF check. Callers own the transport and
// must send the result through their own guard (netguard on the platform, the
// operator-configured upstream on the on-prem node). Both the platform
// executor (embassy-service) and the on-prem node (mcpbase-service
// cmd/mcpbase) call it so the two cannot drift.
func BuildRequest(ctx context.Context, baseURL string, t *Tool, args map[string]any, auth AuthApplier) (*http.Request, error) {
	if t == nil {
		return nil, fmt.Errorf("nil tool definition")
	}
	props, _ := t.InputSchema["properties"].(map[string]any)

	var missing []string
	for _, name := range requiredNames(t.InputSchema["required"]) {
		if v, ok := args[name]; !ok || v == nil {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required parameter(s): %s", strings.Join(missing, ", "))
	}

	// Iterate in a stable order so the same call always yields the same URL.
	names := make([]string, 0, len(args))
	for name := range args {
		names = append(names, name)
	}
	sort.Strings(names)

	path := t.PathTemplate
	used := map[string]bool{}
	for _, name := range names {
		token := "{" + name + "}"
		if strings.Contains(path, token) {
			path = strings.ReplaceAll(path, token, url.PathEscape(fmt.Sprintf("%v", args[name])))
			used[name] = true
		}
	}
	if strings.Contains(path, "{") {
		return nil, fmt.Errorf("missing path parameter(s) in %s", path)
	}

	var bodyReader io.Reader
	hasBody := false
	if bodyVal, ok := args["body"]; ok && !used["body"] {
		used["body"] = true
		b, err := json.Marshal(bodyVal)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
		hasBody = true
	}

	query := url.Values{}
	for _, name := range names {
		if used[name] {
			continue
		}
		if _, declared := props[name]; !declared {
			continue
		}
		query.Set(name, fmt.Sprintf("%v", args[name]))
	}

	fullURL := strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(path, "/")
	if enc := query.Encode(); enc != "" {
		if strings.Contains(fullURL, "?") {
			fullURL += "&" + enc
		} else {
			fullURL += "?" + enc
		}
	}

	req, err := http.NewRequestWithContext(ctx, t.HTTPMethod, fullURL, bodyReader)
	if err != nil {
		return nil, err
	}
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if auth != nil {
		if err := auth(req); err != nil {
			return nil, err
		}
	}
	return req, nil
}

// requiredNames reads a JSON-Schema "required" list whether it arrived as
// []string (built in Go by the parser) or []any (decoded from stored JSON).
func requiredNames(v any) []string {
	switch r := v.(type) {
	case []string:
		return r
	case []any:
		out := make([]string, 0, len(r))
		for _, x := range r {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// ToolFromStored rebuilds the request-relevant part of a Tool from its
// persisted form (models.ToolDef keeps the schema as a JSON string).
func ToolFromStored(name, method, pathTemplate, inputSchema string) (*Tool, error) {
	t := &Tool{Name: name, HTTPMethod: method, PathTemplate: pathTemplate}
	if strings.TrimSpace(inputSchema) != "" {
		if err := json.Unmarshal([]byte(inputSchema), &t.InputSchema); err != nil {
			return nil, fmt.Errorf("corrupt input schema: %w", err)
		}
	}
	return t, nil
}
