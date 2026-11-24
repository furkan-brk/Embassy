package llm

import (
	"encoding/json"
	"testing"
)

// F-EXE-05: the validator is a full JSON Schema 2020-12 implementation, not a
// subset — keywords the old tree walk ignored must now fail.
func TestValidateStructuredJSONFull2020_12(t *testing.T) {
	schema := json.RawMessage(`{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"required": ["sku", "qty", "region"],
		"additionalProperties": false,
		"properties": {
			"sku":    {"type": "string", "pattern": "^SKU-[0-9]{3}$"},
			"qty":    {"type": "integer", "minimum": 0},
			"region": {"$ref": "#/$defs/region"},
			"tags":   {"type": "array", "minItems": 1, "items": {"type": "string"}},
			"kind":   {"oneOf": [{"const": "pallet"}, {"const": "box"}]}
		},
		"$defs": {"region": {"enum": ["Marmara", "Ege", "IcAnadolu"]}}
	}`)

	cases := []struct {
		name string
		doc  string
		ok   bool
	}{
		{"valid", `{"sku":"SKU-101","qty":3,"region":"Ege","tags":["a"],"kind":"box"}`, true},
		{"pattern", `{"sku":"101","qty":3,"region":"Ege"}`, false},
		{"minimum", `{"sku":"SKU-101","qty":-1,"region":"Ege"}`, false},
		{"$ref enum", `{"sku":"SKU-101","qty":1,"region":"Mars"}`, false},
		{"minItems", `{"sku":"SKU-101","qty":1,"region":"Ege","tags":[]}`, false},
		{"oneOf/const", `{"sku":"SKU-101","qty":1,"region":"Ege","kind":"crate"}`, false},
		{"additionalProperties", `{"sku":"SKU-101","qty":1,"region":"Ege","x":1}`, false},
		{"required", `{"sku":"SKU-101","qty":1}`, false},
		{"integer", `{"sku":"SKU-101","qty":1.5,"region":"Ege"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			violations, err := ValidateStructuredJSON([]byte(tc.doc), schema)
			if tc.ok && err != nil {
				t.Fatalf("valid document rejected: %v", violations)
			}
			if !tc.ok && (err == nil || len(violations) == 0) {
				t.Fatalf("invalid document accepted (want a %s violation)", tc.name)
			}
		})
	}
}

func TestValidateStructuredJSONRejectsBrokenSchema(t *testing.T) {
	if _, err := ValidateStructuredJSON([]byte(`{}`), json.RawMessage(`{"type": 5}`)); err == nil {
		t.Fatal("a schema with a non-string type was accepted")
	}
}
