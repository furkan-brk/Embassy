package openapi

import (
	"testing"
)

const specV3 = `{
  "openapi": "3.0.3",
  "info": {"title": "Pet API", "description": "pets"},
  "paths": {
    "/pets": {
      "get": {
        "operationId": "listPets",
        "summary": "List pets",
        "parameters": [
          {"name": "limit", "in": "query", "schema": {"type": "integer"}},
          {"name": "x-trace", "in": "header", "schema": {"type": "string"}}
        ]
      },
      "post": {
        "operationId": "createPet",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/Pet"}
            }
          }
        }
      }
    },
    "/pets/{petId}": {
      "parameters": [
        {"name": "petId", "in": "path", "required": true, "schema": {"type": "integer"}}
      ],
      "get": {"summary": "Get one pet"},
      "delete": {"operationId": "deletePet"}
    }
  },
  "components": {
    "schemas": {
      "Pet": {
        "type": "object",
        "required": ["name"],
        "properties": {
          "name": {"type": "string"},
          "tag": {"$ref": "#/components/schemas/Tag"}
        }
      },
      "Tag": {"type": "string"}
    }
  }
}`

func TestParseOpenAPI3(t *testing.T) {
	doc, err := Parse([]byte(specV3))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Title != "Pet API" {
		t.Errorf("title = %q, want Pet API", doc.Title)
	}
	if len(doc.Tools) != 4 {
		t.Fatalf("tools = %d, want 4", len(doc.Tools))
	}

	byName := map[string]Tool{}
	for _, tl := range doc.Tools {
		byName[tl.Name] = tl
	}

	list, ok := byName["listPets"]
	if !ok {
		t.Fatalf("listPets missing; have %v", keys(byName))
	}
	if list.HTTPMethod != "GET" || list.PathTemplate != "/pets" {
		t.Errorf("listPets = %s %s", list.HTTPMethod, list.PathTemplate)
	}
	props := list.InputSchema["properties"].(map[string]any)
	if _, ok := props["limit"]; !ok {
		t.Error("listPets should expose query param limit")
	}
	if _, ok := props["x-trace"]; ok {
		t.Error("header params must be skipped")
	}
	if loc := props["limit"].(map[string]any)["x-location"]; loc != "query" {
		t.Errorf("limit x-location = %v, want query", loc)
	}

	create := byName["createPet"]
	body, ok := create.InputSchema["properties"].(map[string]any)["body"].(map[string]any)
	if !ok {
		t.Fatal("createPet should have a body property")
	}
	bodyProps := body["properties"].(map[string]any)
	if _, ok := bodyProps["name"]; !ok {
		t.Error("$ref Pet schema not resolved into body")
	}
	if tag, ok := bodyProps["tag"].(map[string]any); !ok || tag["type"] != "string" {
		t.Errorf("nested $ref Tag not resolved: %v", bodyProps["tag"])
	}
	if req, _ := create.InputSchema["required"].([]string); len(req) != 1 || req[0] != "body" {
		t.Errorf("createPet required = %v, want [body]", req)
	}

	// No operationId → derived name; shared path-level param applies.
	getOne, ok := byName["get_pets_petId"]
	if !ok {
		t.Fatalf("derived-name tool missing; have %v", keys(byName))
	}
	gp := getOne.InputSchema["properties"].(map[string]any)
	if _, ok := gp["petId"]; !ok {
		t.Error("path-level petId param should be inherited")
	}
	if req, _ := getOne.InputSchema["required"].([]string); len(req) != 1 || req[0] != "petId" {
		t.Errorf("petId should be required, got %v", req)
	}
}

const specV2YAML = `
swagger: "2.0"
info:
  title: Legacy API
paths:
  /users/{id}:
    put:
      operationId: updateUser
      parameters:
        - name: id
          in: path
          required: true
          type: integer
        - name: payload
          in: body
          required: true
          schema:
            $ref: "#/definitions/User"
definitions:
  User:
    type: object
    properties:
      email:
        type: string
`

func TestParseSwagger2YAML(t *testing.T) {
	doc, err := Parse([]byte(specV2YAML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Tools) != 1 {
		t.Fatalf("tools = %d, want 1", len(doc.Tools))
	}
	tool := doc.Tools[0]
	if tool.Name != "updateUser" || tool.HTTPMethod != "PUT" {
		t.Errorf("tool = %s %s", tool.Name, tool.HTTPMethod)
	}
	props := tool.InputSchema["properties"].(map[string]any)
	if idp, ok := props["id"].(map[string]any); !ok || idp["type"] != "integer" {
		t.Errorf("swagger2 inline param type lost: %v", props["id"])
	}
	body, ok := props["body"].(map[string]any)
	if !ok {
		t.Fatal("body param missing")
	}
	if _, ok := body["properties"].(map[string]any)["email"]; !ok {
		t.Error("#/definitions/User not resolved")
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, bad := range []string{"", "{}", `{"openapi":"3.0.0","paths":{}}`, "not: openapi"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
}

func TestParseCyclicRefDoesNotHang(t *testing.T) {
	cyclic := `{
	  "openapi": "3.0.0",
	  "info": {"title": "c"},
	  "paths": {"/a": {"post": {
	    "operationId": "a",
	    "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/A"}}}}
	  }}},
	  "components": {"schemas": {"A": {"$ref": "#/components/schemas/A"}}}
	}`
	doc, err := Parse([]byte(cyclic))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Tools) != 1 {
		t.Fatalf("tools = %d, want 1", len(doc.Tools))
	}
}

// TestParseOpenAPI31: locks the parser's actual (already-adequate) behaviour
// on OpenAPI 3.1 documents, recorded when evaluating a switch to libopenapi
// (docs/MDFiles/SPRINT_HISTORY.md v3.87 — not done: libopenapi's bundler
// package only builds v3 models, so adopting it would mean keeping this
// file's Swagger-2 path anyway and bolting on a v3-only integration,
// growing rather than shrinking this parser). Covers the two 3.1 features
// the "Parse decodes... only checks openapi key exists" comment implied were
// untested: nullable-as-type-array ("type":["string","null"]) and plural
// "examples" — both pass through paramSchema/resolveSchema untouched, which
// is correct: this parser emits raw JSON-Schema fragments, not a validated
// object model, so 3.1-only keywords need no special casing. A top-level
// "webhooks" map (sibling of "paths", also new in 3.1) is silently ignored,
// since Parse only reads root["paths"] — documented here, not fixed: no
// caller has asked for webhook-as-tool import.
func TestParseOpenAPI31(t *testing.T) {
	const spec31 = `{
	  "openapi": "3.1.0",
	  "info": {"title": "Widget API 3.1"},
	  "paths": {
	    "/widgets/{id}": {
	      "get": {
	        "operationId": "getWidget",
	        "parameters": [
	          {"name": "id", "in": "path", "required": true, "schema": {"type": "string"}}
	        ]
	      }
	    },
	    "/widgets": {
	      "post": {
	        "operationId": "createWidget",
	        "requestBody": {
	          "required": true,
	          "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Widget"}}}
	        }
	      }
	    }
	  },
	  "webhooks": {
	    "widgetCreated": {"post": {"operationId": "widgetCreatedHook"}}
	  },
	  "components": {
	    "schemas": {
	      "Widget": {
	        "type": "object",
	        "required": ["name"],
	        "properties": {
	          "name": {"type": "string"},
	          "note": {"type": ["string", "null"], "examples": ["hi", "there"]},
	          "tag": {"$ref": "#/components/schemas/Tag"}
	        }
	      },
	      "Tag": {"type": ["string", "null"]}
	    }
	  }
	}`

	doc, err := Parse([]byte(spec31))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Tools) != 2 {
		t.Fatalf("tools = %d, want 2 (webhooks are not paths and must not appear): %v", len(doc.Tools), keys(toolMap(doc.Tools)))
	}

	create := toolMap(doc.Tools)["createWidget"]
	body, ok := create.InputSchema["properties"].(map[string]any)["body"].(map[string]any)
	if !ok {
		t.Fatal("createWidget should have a body property")
	}
	props := body["properties"].(map[string]any)

	note, ok := props["note"].(map[string]any)
	if !ok {
		t.Fatal("note property missing")
	}
	if nt, ok := note["type"].([]any); !ok || len(nt) != 2 || nt[0] != "string" || nt[1] != "null" {
		t.Errorf(`note["type"] = %#v, want ["string","null"] passed through as-is`, note["type"])
	}
	if ex, ok := note["examples"].([]any); !ok || len(ex) != 2 {
		t.Errorf(`note["examples"] = %#v, want the 2-element array passed through as-is`, note["examples"])
	}

	tag, ok := props["tag"].(map[string]any)
	if !ok {
		t.Fatal("$ref'd Tag schema not resolved into body")
	}
	if tt, ok := tag["type"].([]any); !ok || len(tt) != 2 || tt[0] != "string" || tt[1] != "null" {
		t.Errorf(`resolved $ref tag["type"] = %#v, want ["string","null"]`, tag["type"])
	}
}

func toolMap(tools []Tool) map[string]Tool {
	m := make(map[string]Tool, len(tools))
	for _, tl := range tools {
		m[tl.Name] = tl
	}
	return m
}

func keys(m map[string]Tool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestRequiredHeaderParamReported: header/cookie parameters are dropped by
// design (credential smuggling / SSRF surface), but a REQUIRED one leaves a
// tool that can never succeed — the import must say so rather than ship it
// silently.
func TestRequiredHeaderParamReported(t *testing.T) {
	spec := `{
	  "openapi": "3.0.3",
	  "info": {"title": "H"},
	  "paths": {"/x": {"get": {"operationId": "getX", "parameters": [
	    {"name": "X-Tenant", "in": "header", "required": true, "schema": {"type": "string"}},
	    {"name": "X-Trace", "in": "header", "schema": {"type": "string"}},
	    {"name": "q", "in": "query", "schema": {"type": "string"}}
	  ]}}}
	}`
	doc, err := Parse([]byte(spec))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !doc.HasUnsupportedRequiredParams {
		t.Fatal("doc should flag the dropped required header")
	}
	got := doc.Tools[0].UnsupportedRequiredParams
	if len(got) != 1 || got[0] != "header:X-Tenant" {
		t.Errorf("UnsupportedRequiredParams = %v, want [header:X-Tenant] (optional headers are not warnings)", got)
	}
	if _, ok := doc.Tools[0].InputSchema["properties"].(map[string]any)["X-Tenant"]; ok {
		t.Error("header parameter must still not become a callable property")
	}
}
