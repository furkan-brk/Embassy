// Checks a JSON or CSV report against its template and lists every
// violation.

package llm

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
)

// Structured, value-free report validation (F-EXE-05, UC-12). The runner,
// the repair turn (F-EXE-07) and the inbound validator (F-DLV-07) share it.
// A Violation names WHERE and WHAT KIND — never the offending value — so the
// result can be audited, shown to the Officer and sent to the model.

// CSVDecimal is a decimal column whose separator is CSVSpec.DecimalSeparator
// ("," for Turkish reports: 1234,56). No thousands separator.
const CSVDecimal = "decimal"

// Violation is one place where a report breaks its template.
type Violation struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// ValidationResult is {ok, violations:[{path, kind}]}.
type ValidationResult struct {
	OK         bool        `json:"ok"`
	Violations []Violation `json:"violations"`
}

// Strings renders "path: kind" lines (repair prompts, logs).
func (r ValidationResult) Strings() []string {
	out := make([]string, 0, len(r.Violations))
	for _, v := range r.Violations {
		out = append(out, v.Path+": "+v.Kind)
	}
	return out
}

func result(v []Violation) ValidationResult {
	if len(v) > maxCSVViolations {
		v = v[:maxCSVViolations]
	}
	return ValidationResult{OK: len(v) == 0, Violations: append([]Violation{}, v...)}
}

// ValidateReportJSON checks data against a JSON Schema 2020-12. The verdict
// is the full validator's; the paths and kinds come from a schema walk, and
// a verdict the walk cannot place is reported as {$, schema}.
func ValidateReportJSON(data []byte, schemaRaw json.RawMessage) ValidationResult {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return result([]Violation{{"$", "empty"}})
	}
	var val any
	if err := json.Unmarshal(trimmed, &val); err != nil {
		return result([]Violation{{"$", "syntax"}})
	}
	if len(bytes.TrimSpace(schemaRaw)) == 0 {
		return result(nil)
	}
	var schema map[string]any
	var full jsonschema.Schema
	if json.Unmarshal(schemaRaw, &schema) != nil || json.Unmarshal(schemaRaw, &full) != nil {
		return result([]Violation{{"$", "invalid_schema"}})
	}
	resolved, err := full.Resolve(nil)
	if err != nil {
		return result([]Violation{{"$", "invalid_schema"}})
	}
	verdict := resolved.Validate(val)
	walk := walkSchema("$", val, schema)
	if verdict != nil && len(walk) == 0 {
		walk = []Violation{{"$", "schema"}}
	}
	sort.SliceStable(walk, func(i, j int) bool { return walk[i].Path < walk[j].Path })
	return result(walk)
}

func jsonKind(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

func typeMatches(v any, t string) bool {
	switch t {
	case "integer":
		f, ok := v.(float64)
		return ok && f == math.Trunc(f)
	case "number":
		_, ok := v.(float64)
		return ok
	default:
		return jsonKind(v) == t
	}
}

func num(m map[string]any, k string) (float64, bool) {
	f, ok := m[k].(float64)
	return f, ok
}

// walkSchema reports value-free violations for the common keywords.
func walkSchema(path string, v any, s map[string]any) []Violation {
	var out []Violation
	add := func(p, k string) { out = append(out, Violation{p, k}) }
	switch t := s["type"].(type) {
	case string:
		if !typeMatches(v, t) {
			add(path, "type")
			return out
		}
	case []any:
		ok := false
		for _, x := range t {
			if ts, _ := x.(string); ts != "" && typeMatches(v, ts) {
				ok = true
			}
		}
		if !ok {
			add(path, "type")
			return out
		}
	}
	if enum, ok := s["enum"].([]any); ok {
		match := false
		for _, e := range enum {
			if fmt.Sprint(e) == fmt.Sprint(v) && jsonKind(e) == jsonKind(v) {
				match = true
			}
		}
		if !match {
			add(path, "enum")
		}
	}
	if c, ok := s["const"]; ok && (fmt.Sprint(c) != fmt.Sprint(v) || jsonKind(c) != jsonKind(v)) {
		add(path, "const")
	}
	switch x := v.(type) {
	case map[string]any:
		props, _ := s["properties"].(map[string]any)
		if req, ok := s["required"].([]any); ok {
			for _, r := range req {
				if name, _ := r.(string); name != "" {
					if _, has := x[name]; !has {
						add(path+"."+name, "required")
					}
				}
			}
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if ps, ok := props[k].(map[string]any); ok {
				out = append(out, walkSchema(path+"."+k, x[k], ps)...)
			} else if ap, ok := s["additionalProperties"].(bool); ok && !ap {
				add(path+"."+k, "additional_property")
			}
		}
	case []any:
		if n, ok := num(s, "minItems"); ok && float64(len(x)) < n {
			add(path, "min_items")
		}
		if n, ok := num(s, "maxItems"); ok && float64(len(x)) > n {
			add(path, "max_items")
		}
		if items, ok := s["items"].(map[string]any); ok {
			for i, e := range x {
				out = append(out, walkSchema(fmt.Sprintf("%s[%d]", path, i), e, items)...)
			}
		}
	case string:
		if n, ok := num(s, "minLength"); ok && float64(utf8.RuneCountInString(x)) < n {
			add(path, "min_length")
		}
		if n, ok := num(s, "maxLength"); ok && float64(utf8.RuneCountInString(x)) > n {
			add(path, "max_length")
		}
		if p, ok := s["pattern"].(string); ok {
			if re, err := regexp.Compile(p); err == nil && !re.MatchString(x) {
				add(path, "pattern")
			}
		}
	case float64:
		if n, ok := num(s, "minimum"); ok && x < n {
			add(path, "minimum")
		}
		if n, ok := num(s, "maximum"); ok && x > n {
			add(path, "maximum")
		}
		if n, ok := num(s, "exclusiveMinimum"); ok && x <= n {
			add(path, "exclusive_minimum")
		}
		if n, ok := num(s, "exclusiveMaximum"); ok && x >= n {
			add(path, "exclusive_maximum")
		}
	}
	return out
}

var reDecimal = map[string]*regexp.Regexp{
	",": regexp.MustCompile(`^-?\d+(,\d+)?$`),
	".": regexp.MustCompile(`^-?\d+(\.\d+)?$`),
}

func cellOK(cell, typ, decSep string) bool {
	switch typ {
	case CSVInt:
		_, err := strconv.ParseInt(cell, 10, 64)
		return err == nil
	case CSVNumber:
		_, err := strconv.ParseFloat(cell, 64)
		return err == nil
	case CSVDecimal:
		if decSep == "" {
			decSep = "."
		}
		re := reDecimal[decSep]
		return re != nil && re.MatchString(cell)
	case CSVBool:
		_, err := strconv.ParseBool(cell)
		return err == nil
	case CSVDate:
		_, err := time.Parse("2006-01-02", cell)
		return err == nil
	}
	return true
}

// ValidateReportCSV checks header order, field counts, required cells and
// cell types (int, number, decimal with the spec's separator, bool, ISO
// date). Paths are header[i] / row[n] / row[n].<column>.
func ValidateReportCSV(data []byte, spec CSVSpec) ValidationResult {
	if len(spec.Columns) == 0 {
		return result([]Violation{{"$", "invalid_spec"}})
	}
	delim := ','
	if spec.Delimiter != "" {
		r, size := utf8.DecodeRuneInString(spec.Delimiter)
		if size != len(spec.Delimiter) || r == '"' || r == '\r' || r == '\n' {
			return result([]Violation{{"$", "invalid_spec"}})
		}
		delim = r
	}
	if spec.DecimalSeparator != "" && spec.DecimalSeparator != "," && spec.DecimalSeparator != "." {
		return result([]Violation{{"$", "invalid_spec"}})
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return result([]Violation{{"$", "empty"}})
	}
	rd := csv.NewReader(bytes.NewReader(trimmed))
	rd.Comma = delim
	rd.FieldsPerRecord = -1
	var out []Violation
	header, err := rd.Read()
	if err != nil {
		return result([]Violation{{"header", "unreadable"}})
	}
	if len(header) != len(spec.Columns) {
		out = append(out, Violation{"header", "column_count"})
	}
	for i, c := range spec.Columns {
		if i < len(header) && strings.TrimSpace(header[i]) != c.Name {
			out = append(out, Violation{fmt.Sprintf("header[%d]", i), "column_name"})
		}
	}
	rows := 0
	for len(out) < maxCSVViolations {
		rec, err := rd.Read()
		if err == io.EOF {
			break
		}
		rows++
		row := fmt.Sprintf("row[%d]", rows)
		if err != nil {
			out = append(out, Violation{row, "unreadable"})
			break
		}
		if spec.MaxRows > 0 && rows > spec.MaxRows {
			out = append(out, Violation{"$", "max_rows"})
			break
		}
		if len(rec) != len(spec.Columns) {
			out = append(out, Violation{row, "field_count"})
			continue
		}
		for i, c := range spec.Columns {
			cell := strings.TrimSpace(rec[i])
			switch {
			case cell == "" && c.Required:
				out = append(out, Violation{row + "." + c.Name, "required"})
			case cell != "" && !cellOK(cell, c.Type, spec.DecimalSeparator):
				out = append(out, Violation{row + "." + c.Name, "type_" + c.Type})
			}
		}
	}
	return result(out)
}
