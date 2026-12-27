// Package openapi is a minimal, dependency-free OpenAPI 3.x / Swagger 2.0
// parser that turns an API spec into MCP tool definitions. It deliberately
// covers only what the MCP bridge needs — operations, parameters, JSON request
// bodies and local $ref resolution — instead of vendoring kin-openapi (the
// repo's pinned dependency tree makes new modules expensive; see CLAUDE.md).
//
// Argument-location convention encoded into each tool's input schema:
//   - path parameters  → top-level properties also present in the path template
//   - query parameters → remaining top-level properties (marked "x-location":"query")
//   - request body     → a single top-level "body" object property
//
// The executor (embassy-service/embassy/executor.go) routes call arguments
// back to the HTTP request using the same convention.
package openapi

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Tool is one parsed operation, ready to persist as a models.ToolDef.
type Tool struct {
	Name         string
	Description  string
	HTTPMethod   string
	PathTemplate string
	InputSchema  map[string]any
	// UnsupportedRequiredParams names required header/cookie parameters that
	// were deliberately dropped (see parseOperation). A tool with any of these
	// can never satisfy its upstream contract, so the import reports them
	// instead of silently shipping a tool that always fails.
	UnsupportedRequiredParams []string
}

// Doc is the parse result: API metadata plus the flattened tool list.
type Doc struct {
	Title       string
	Description string
	Tools       []Tool
	// HasUnsupportedRequiredParams is true when any tool lost a required
	// header/cookie parameter during translation.
	HasUnsupportedRequiredParams bool
}

// maxRefDepth caps $ref chasing so a cyclic spec can't recurse forever.
const maxRefDepth = 12

var httpMethods = []string{"get", "post", "put", "patch", "delete"}

// toolNameRE matches runs of characters outside the MCP tool-name grammar.
// "_" is intentionally excluded from the allowed class so a run of separators
// (e.g. the "_/" + "/{" produced when deriving a name from method+"_"+path)
// collapses to a single underscore — "get_/pets/{petId}" → "get_pets_petId",
// not "get__pets_petId". A single underscore in an operationId is preserved.
var toolNameRE = regexp.MustCompile(`[^a-zA-Z0-9-]+`)

// Parse decodes a JSON or YAML OpenAPI/Swagger spec into tool definitions.
func Parse(spec []byte) (*Doc, error) {
	root, err := decode(spec)
	if err != nil {
		return nil, err
	}

	isV2 := false
	if _, ok := root["openapi"]; !ok {
		if _, ok := root["swagger"]; ok {
			isV2 = true
		} else {
			return nil, fmt.Errorf("openapi: not an OpenAPI 3.x or Swagger 2.0 document")
		}
	}

	doc := &Doc{}
	if info, ok := root["info"].(map[string]any); ok {
		doc.Title, _ = info["title"].(string)
		doc.Description, _ = info["description"].(string)
	}

	paths, ok := root["paths"].(map[string]any)
	if !ok || len(paths) == 0 {
		return nil, fmt.Errorf("openapi: document has no paths")
	}

	// Deterministic order: sorted paths, then fixed method order.
	pathKeys := make([]string, 0, len(paths))
	for p := range paths {
		pathKeys = append(pathKeys, p)
	}
	sort.Strings(pathKeys)

	seen := map[string]bool{}
	for _, path := range pathKeys {
		item, ok := paths[path].(map[string]any)
		if !ok {
			continue
		}
		// Path-level parameters apply to every operation under the path.
		sharedParams, _ := item["parameters"].([]any)
		for _, method := range httpMethods {
			op, ok := item[method].(map[string]any)
			if !ok {
				continue
			}
			tool, err := parseOperation(root, isV2, method, path, op, sharedParams)
			if err != nil {
				return nil, fmt.Errorf("openapi: %s %s: %w", strings.ToUpper(method), path, err)
			}
			// De-dupe colliding names (missing operationIds can collide).
			base, n := tool.Name, 2
			for seen[tool.Name] {
				tool.Name = fmt.Sprintf("%s_%d", base, n)
				n++
			}
			seen[tool.Name] = true
			if len(tool.UnsupportedRequiredParams) > 0 {
				doc.HasUnsupportedRequiredParams = true
			}
			doc.Tools = append(doc.Tools, *tool)
		}
	}
	if len(doc.Tools) == 0 {
		return nil, fmt.Errorf("openapi: no operations found")
	}
	return doc, nil
}

// decode tries JSON first (fast path, exact errors), then YAML. YAML also
// happens to parse JSON, but going JSON-first keeps error messages crisp for
// the common case.
func decode(spec []byte) (map[string]any, error) {
	trimmed := strings.TrimSpace(string(spec))
	if trimmed == "" {
		return nil, fmt.Errorf("openapi: empty spec")
	}
	if strings.HasPrefix(trimmed, "{") {
		var root map[string]any
		if err := json.Unmarshal(spec, &root); err != nil {
			return nil, fmt.Errorf("openapi: invalid JSON: %w", err)
		}
		return root, nil
	}
	var root map[string]any
	if err := yaml.Unmarshal(spec, &root); err != nil {
		return nil, fmt.Errorf("openapi: invalid YAML: %w", err)
	}
	return normalizeYAML(root).(map[string]any), nil
}

// normalizeYAML rewrites yaml.v3's map[string]any values recursively so nested
// structures behave like json.Unmarshal output (yaml.v3 already keys maps by
// string, but nested any-typed containers still need a uniform walk for the
// map[string]any assertions used throughout the parser).
func normalizeYAML(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			t[k] = normalizeYAML(val)
		}
		return t
	case map[any]any: // defensive: yaml.v2-style keys
		m := make(map[string]any, len(t))
		for k, val := range t {
			m[fmt.Sprintf("%v", k)] = normalizeYAML(val)
		}
		return m
	case []any:
		for i := range t {
			t[i] = normalizeYAML(t[i])
		}
		return t
	default:
		return v
	}
}

func parseOperation(root map[string]any, isV2 bool, method, path string, op map[string]any, sharedParams []any) (*Tool, error) {
	tool := &Tool{
		HTTPMethod:   strings.ToUpper(method),
		PathTemplate: path,
	}

	if id, _ := op["operationId"].(string); id != "" {
		tool.Name = sanitizeName(id)
	} else {
		tool.Name = sanitizeName(method + "_" + path)
	}

	if s, _ := op["summary"].(string); s != "" {
		tool.Description = s
	}
	if d, _ := op["description"].(string); d != "" {
		if tool.Description != "" && tool.Description != d {
			tool.Description += " — " + d
		} else {
			tool.Description = d
		}
	}

	properties := map[string]any{}
	var required []string

	// Parameters: shared (path-level) first, operation-level overrides.
	params, _ := op["parameters"].([]any)
	for _, raw := range append(append([]any{}, sharedParams...), params...) {
		p, ok := resolveRef(root, raw, 0)
		if !ok {
			continue
		}
		pm, ok := p.(map[string]any)
		if !ok {
			continue
		}
		name, _ := pm["name"].(string)
		in, _ := pm["in"].(string)
		if name == "" {
			continue
		}
		switch in {
		case "path", "query":
			prop := paramSchema(root, isV2, pm)
			prop["x-location"] = in
			properties[name] = prop
			if req, _ := pm["required"].(bool); req || in == "path" {
				required = appendUnique(required, name)
			}
		case "body": // Swagger 2.0 body parameter
			if schema, ok := pm["schema"]; ok {
				body := resolveSchema(root, schema, 0)
				body["x-location"] = "body"
				properties["body"] = body
				if req, _ := pm["required"].(bool); req {
					required = appendUnique(required, "body")
				}
			}
		case "header", "cookie":
			// Intentionally skipped — auth headers are owned by the toolset
			// credential, and arbitrary header injection from tool args would be
			// an SSRF/smuggling surface. Required ones are still recorded so the
			// import can warn that this tool cannot be called successfully.
			if req, _ := pm["required"].(bool); req {
				tool.UnsupportedRequiredParams = appendUnique(tool.UnsupportedRequiredParams, in+":"+name)
			}
		}
	}

	// OpenAPI 3.x requestBody (application/json only).
	if rb, ok := op["requestBody"]; ok && !isV2 {
		rbResolved, ok := resolveRef(root, rb, 0)
		if ok {
			if rbm, ok := rbResolved.(map[string]any); ok {
				if content, ok := rbm["content"].(map[string]any); ok {
					if mt, ok := content["application/json"].(map[string]any); ok {
						if schema, ok := mt["schema"]; ok {
							body := resolveSchema(root, schema, 0)
							body["x-location"] = "body"
							properties["body"] = body
							if req, _ := rbm["required"].(bool); req {
								required = appendUnique(required, "body")
							}
						}
					}
				}
			}
		}
	}

	schema := map[string]any{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		sort.Strings(required)
		schema["required"] = required
	}
	tool.InputSchema = schema
	return tool, nil
}

// paramSchema extracts the JSON-Schema fragment for a (path|query) parameter.
// OpenAPI 3.x nests it under "schema"; Swagger 2.0 inlines type/format/enum.
func paramSchema(root map[string]any, isV2 bool, pm map[string]any) map[string]any {
	var prop map[string]any
	if s, ok := pm["schema"]; ok {
		prop = resolveSchema(root, s, 0)
	} else if isV2 {
		prop = map[string]any{}
		for _, k := range []string{"type", "format", "enum", "default", "items"} {
			if v, ok := pm[k]; ok {
				prop[k] = v
			}
		}
	} else {
		prop = map[string]any{}
	}
	if _, ok := prop["type"]; !ok {
		prop["type"] = "string"
	}
	if d, _ := pm["description"].(string); d != "" {
		if _, ok := prop["description"]; !ok {
			prop["description"] = d
		}
	}
	return prop
}

// resolveSchema resolves a schema node (chasing local $refs) and returns a
// deep-ish copy safe to annotate with x-location.
func resolveSchema(root map[string]any, node any, depth int) map[string]any {
	resolved, ok := resolveRef(root, node, depth)
	if !ok {
		return map[string]any{"type": "object"}
	}
	m, ok := resolved.(map[string]any)
	if !ok {
		return map[string]any{"type": "object"}
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		switch k {
		case "properties":
			if props, ok := v.(map[string]any); ok {
				cp := make(map[string]any, len(props))
				for pk, pv := range props {
					cp[pk] = resolveSchema(root, pv, depth+1)
				}
				out[k] = cp
				continue
			}
			out[k] = v
		case "items":
			out[k] = resolveSchema(root, v, depth+1)
		default:
			out[k] = v
		}
	}
	return out
}

// resolveRef chases "$ref": "#/..." pointers within the same document. Remote
// and URL refs are refused (returns ok=false) — fetching them would reopen the
// SSRF door the bridge otherwise guards.
func resolveRef(root map[string]any, node any, depth int) (any, bool) {
	if depth > maxRefDepth {
		return nil, false
	}
	m, ok := node.(map[string]any)
	if !ok {
		return node, true
	}
	ref, ok := m["$ref"].(string)
	if !ok {
		return node, true
	}
	if !strings.HasPrefix(ref, "#/") {
		return nil, false
	}
	var cur any = root
	for _, seg := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		seg = strings.ReplaceAll(strings.ReplaceAll(seg, "~1", "/"), "~0", "~")
		cm, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = cm[seg]
		if !ok {
			return nil, false
		}
	}
	return resolveRef(root, cur, depth+1)
}

func sanitizeName(s string) string {
	s = toolNameRE.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if len(s) > 64 {
		s = s[:64]
	}
	if s == "" {
		s = "op"
	}
	return s
}

// MarshalSchema renders a parsed input schema back to the JSON string stored
// on models.ToolDef.InputSchema.
func MarshalSchema(schema map[string]any) (string, error) {
	b, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("openapi: marshal schema: %w", err)
	}
	return string(b), nil
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}
