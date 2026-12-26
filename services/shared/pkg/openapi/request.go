// Package openapi holds the one HTTP request builder every "call a tool over
// REST" executor shares: the embassy bridge, the on-prem node and the in-app
// assistant. It is pure — no I/O, no SSRF check — so each caller keeps its own
// transport and guard.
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

// RequestSpec is the request-relevant part of a tool definition.
type RequestSpec struct {
	Name         string
	Method       string
	PathTemplate string
	// InputSchema is a JSON-Schema object. "properties" declares which
	// arguments may travel as query parameters; "required" is enforced before
	// anything is built.
	InputSchema map[string]any
}

// SpecFromStored rebuilds a RequestSpec from a persisted schema (a JSON
// string or raw JSON). An empty schema is valid and means "no declared
// properties".
func SpecFromStored(name, method, pathTemplate string, inputSchema []byte) (*RequestSpec, error) {
	s := &RequestSpec{Name: name, Method: method, PathTemplate: pathTemplate}
	if len(bytes.TrimSpace(inputSchema)) != 0 {
		if err := json.Unmarshal(inputSchema, &s.InputSchema); err != nil {
			return nil, fmt.Errorf("corrupt input schema: %w", err)
		}
	}
	return s, nil
}

// BuildRequest assembles the HTTP request for one operation, using the
// argument-location convention the parser writes into InputSchema:
// path-template tokens come from same-named args, "body" becomes the JSON
// body, and every other DECLARED property becomes a query parameter
// (undeclared args are dropped — a model must not invent ?admin=true).
// Schema-required arguments must be present before anything is built, so an
// unvalidated body never reaches the target.
func BuildRequest(ctx context.Context, baseURL string, s *RequestSpec, args map[string]any, auth AuthApplier) (*http.Request, error) {
	if s == nil {
		return nil, fmt.Errorf("nil tool definition")
	}
	props, _ := s.InputSchema["properties"].(map[string]any)

	var missing []string
	for _, name := range requiredNames(s.InputSchema["required"]) {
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

	path := s.PathTemplate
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

	req, err := http.NewRequestWithContext(ctx, s.Method, fullURL, bodyReader)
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
