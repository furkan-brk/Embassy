package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

const secret = "SENTINEL-c0ffee"

// F-EXE-05: {ok, violations:[{path, kind}]} and no value ever in a violation.
func TestValidateReportJSON_StructuredValueFree(t *testing.T) {
	schema := json.RawMessage(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,
	 "required":["sku","qty","status"],"properties":{"sku":{"type":"string","pattern":"^SKU-[0-9]+$"},
	 "qty":{"type":"integer","minimum":0},"status":{"enum":["ok","late"]},"items":{"type":"array","maxItems":1,"items":{"type":"string"}}}}`)
	ok := ValidateReportJSON([]byte(`{"sku":"SKU-1","qty":3,"status":"ok"}`), schema)
	if !ok.OK || len(ok.Violations) != 0 {
		t.Fatalf("valid report: %+v", ok)
	}
	bad := ValidateReportJSON([]byte(`{"sku":"`+secret+`","qty":-1.5,"status":"`+secret+`","items":[1,"a"],"extra":"`+secret+`"}`), schema)
	got := strings.Join(bad.Strings(), "|")
	for _, want := range []string{"$.sku: pattern", "$.qty: type", "$.status: enum", "$.items: max_items", "$.items[0]: type", "$.extra: additional_property"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	raw, _ := json.Marshal(bad)
	if bad.OK || strings.Contains(string(raw), secret) || strings.Contains(string(raw), "1.5") {
		t.Fatalf("violations leak values: %s", raw)
	}
	if r := ValidateReportJSON([]byte(`{"qty":1,"status":"ok"}`), schema); r.Strings()[0] != "$.sku: required" {
		t.Fatalf("required: %+v", r)
	}
	if r := ValidateReportJSON([]byte(`{bad`), schema); r.Violations[0].Kind != "syntax" {
		t.Fatalf("syntax: %+v", r)
	}
	// A verdict the walk cannot place ($ref) still fails, as {$, schema}.
	refSchema := json.RawMessage(`{"$defs":{"n":{"type":"integer"}},"type":"object","properties":{"a":{"$ref":"#/$defs/n"}}}`)
	if r := ValidateReportJSON([]byte(`{"a":"x"}`), refSchema); r.OK || r.Violations[0] != (Violation{"$", "schema"}) {
		t.Fatalf("$ref fallback: %+v", r)
	}
}

func TestValidateReportCSV_TurkishDecimalAndPaths(t *testing.T) {
	spec := CSVSpec{Delimiter: ";", DecimalSeparator: ",", Columns: []CSVColumn{{Name: "sku", Required: true},
		{Name: "amount", Type: CSVDecimal, Required: true}, {Name: "day", Type: CSVDate}}}
	if r := ValidateReportCSV([]byte("sku;amount;day\nA;1234,56;2026-11-25\nB;-3;\n"), spec); !r.OK {
		t.Fatalf("valid TR csv: %+v", r)
	}
	r := ValidateReportCSV([]byte("sku;amt;day\n;1.234,56;"+secret+"\nB;1,5\n"), spec)
	got := strings.Join(r.Strings(), "|")
	for _, want := range []string{"header[1]: column_name", "row[1].sku: required", "row[1].amount: type_decimal", "row[1].day: type_date", "row[2]: field_count"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, secret) {
		t.Fatal("csv violation leaks a value")
	}
	// The old string API accepts decimal too.
	if v, err := ValidateCSV([]byte("sku;amount;day\nA;1,5;\n"), spec); err != nil || len(v) != 0 {
		t.Fatalf("ValidateCSV decimal: %v %v", v, err)
	}
}
