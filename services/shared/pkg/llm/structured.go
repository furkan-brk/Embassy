// Structured output: response formats, schemas and older request styles.

package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// ResponseFormatType identifies the OpenAI / vLLM structured output mode.
type ResponseFormatType string

const (
	ResponseFormatText       ResponseFormatType = "text"
	ResponseFormatJSONObject ResponseFormatType = "json_object"
	ResponseFormatJSONSchema ResponseFormatType = "json_schema"
)

// JSONSchemaConfig represents the OpenAI / vLLM `response_format.json_schema`
// payload:
//
//	{
//	  "type": "json_schema",
//	  "json_schema": {
//	    "name": "stock_report",
//	    "description": "...",
//	    "schema": { ... },
//	    "strict": true
//	  }
//	}
type JSONSchemaConfig struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
	Strict      *bool           `json:"strict,omitempty"`
}

// StructuredOutputsConfig represents vLLM's top-level `structured_outputs`
// parameter, which replaced the legacy `lm-format-enforcer` `guided_*` fields
// (see https://docs.vllm.ai/en/latest/features/structured_outputs/#migrating-from-lm-format-enforcer).
type StructuredOutputsConfig struct {
	JSON              json.RawMessage `json:"json,omitempty"`
	Regex             string          `json:"regex,omitempty"`
	Choice            []string        `json:"choice,omitempty"`
	Grammar           string          `json:"grammar,omitempty"`
	WhitespacePattern string          `json:"whitespace_pattern,omitempty"`
}

// IsEmpty reports whether no vLLM structured_outputs constraint is set.
func (s *StructuredOutputsConfig) IsEmpty() bool {
	if s == nil {
		return true
	}
	return len(bytes.TrimSpace(s.JSON)) == 0 &&
		s.Regex == "" &&
		len(s.Choice) == 0 &&
		s.Grammar == "" &&
		s.WhitespacePattern == ""
}

// ResponseFormat configures structured output generation on an LLM request.
// It supports both the standard OpenAI `response_format` (`json_schema` /
// `json_object`) and vLLM's `structured_outputs` parameter.
type ResponseFormat struct {
	Type              ResponseFormatType       `json:"type"`
	JSONSchema        *JSONSchemaConfig        `json:"json_schema,omitempty"`
	StructuredOutputs *StructuredOutputsConfig `json:"structured_outputs,omitempty"`
}

// IsStructured reports whether this format requests structured JSON or grammar output.
func (rf ResponseFormat) IsStructured() bool {
	if rf.Type == ResponseFormatJSONSchema || rf.Type == ResponseFormatJSONObject {
		return true
	}
	return !rf.StructuredOutputs.IsEmpty()
}

// EffectiveSchema returns the JSON Schema bytes from either `json_schema.schema`
// or `structured_outputs.json` if present.
func (rf ResponseFormat) EffectiveSchema() json.RawMessage {
	if rf.JSONSchema != nil && len(bytes.TrimSpace(rf.JSONSchema.Schema)) > 0 {
		return rf.JSONSchema.Schema
	}
	if rf.StructuredOutputs != nil && len(bytes.TrimSpace(rf.StructuredOutputs.JSON)) > 0 {
		return rf.StructuredOutputs.JSON
	}
	return nil
}

// WireResponseFormat returns the OpenAI-compatible `response_format` object
// suitable for serializing into `/v1/chat/completions`.
func (rf ResponseFormat) WireResponseFormat() map[string]any {
	switch rf.Type {
	case ResponseFormatJSONSchema:
		schema := rf.EffectiveSchema()
		if len(schema) == 0 {
			return map[string]any{"type": string(ResponseFormatJSONObject)}
		}
		name := "structured_output"
		var desc string
		strict := true
		if rf.JSONSchema != nil {
			if strings.TrimSpace(rf.JSONSchema.Name) != "" {
				name = strings.TrimSpace(rf.JSONSchema.Name)
			}
			desc = rf.JSONSchema.Description
			if rf.JSONSchema.Strict != nil {
				strict = *rf.JSONSchema.Strict
			}
		}
		js := map[string]any{
			"name":   name,
			"schema": json.RawMessage(schema),
			"strict": strict,
		}
		if desc != "" {
			js["description"] = desc
		}
		return map[string]any{
			"type":        string(ResponseFormatJSONSchema),
			"json_schema": js,
		}
	case ResponseFormatJSONObject:
		return map[string]any{"type": string(ResponseFormatJSONObject)}
	default:
		if len(rf.EffectiveSchema()) > 0 {
			promoted := rf
			promoted.Type = ResponseFormatJSONSchema
			return promoted.WireResponseFormat()
		}
		return nil
	}
}

// LegacyGuidedInput captures the deprecated vLLM `lm-format-enforcer` request
// fields alongside modern `response_format` and `structured_outputs` so callers
// can transparently migrate to the new vLLM Structured Outputs API.
type LegacyGuidedInput struct {
	ResponseFormat        *ResponseFormat          `json:"response_format,omitempty"`
	StructuredOutputs     *StructuredOutputsConfig `json:"structured_outputs,omitempty"`
	Schema                json.RawMessage          `json:"schema,omitempty"`
	SchemaName            string                   `json:"schema_name,omitempty"`
	GuidedJSON            json.RawMessage          `json:"guided_json,omitempty"`
	GuidedRegex           string                   `json:"guided_regex,omitempty"`
	GuidedChoice          []string                 `json:"guided_choice,omitempty"`
	GuidedGrammar         string                   `json:"guided_grammar,omitempty"`
	GuidedDecodingBackend string                   `json:"guided_decoding_backend,omitempty"`
}

// NormalizeStructuredInput converts any combination of modern OpenAI
// `response_format`, vLLM `structured_outputs`, shorthand `schema`, or legacy
// `lm-format-enforcer` `guided_*` parameters into a canonical ResponseFormat.
//
// Specifically, per https://docs.vllm.ai/en/latest/features/structured_outputs/#migrating-from-lm-format-enforcer:
//   - `guided_json` is migrated to `response_format: {type: "json_schema", json_schema: ...}`
//     and `structured_outputs: {json: ...}`.
//   - `guided_regex`, `guided_choice`, `guided_grammar` are migrated to `structured_outputs`.
//   - `guided_decoding_backend` (e.g. "lm-format-enforcer") is stripped/ignored.
func NormalizeStructuredInput(in LegacyGuidedInput) (ResponseFormat, error) {
	var rf ResponseFormat
	if in.ResponseFormat != nil {
		rf = *in.ResponseFormat
	}
	if in.StructuredOutputs != nil && !in.StructuredOutputs.IsEmpty() {
		cp := *in.StructuredOutputs
		rf.StructuredOutputs = &cp
	}

	schemaName := strings.TrimSpace(in.SchemaName)
	if schemaName == "" {
		schemaName = "structured_output"
	}

	// Migrate shorthand `schema` or legacy `guided_json`.
	rawSchema := in.Schema
	if len(bytes.TrimSpace(rawSchema)) == 0 && len(bytes.TrimSpace(in.GuidedJSON)) > 0 {
		rawSchema = in.GuidedJSON
		if schemaName == "structured_output" {
			schemaName = "guided_json"
		}
	}
	if len(bytes.TrimSpace(rawSchema)) > 0 {
		normalizedSchema, err := normalizeRawJSONSchema(rawSchema)
		if err != nil {
			return ResponseFormat{}, fmt.Errorf("invalid json schema: %w", err)
		}
		strict := true
		if rf.JSONSchema == nil {
			rf.JSONSchema = &JSONSchemaConfig{
				Name:   schemaName,
				Schema: normalizedSchema,
				Strict: &strict,
			}
		} else if len(bytes.TrimSpace(rf.JSONSchema.Schema)) == 0 {
			rf.JSONSchema.Schema = normalizedSchema
			if rf.JSONSchema.Name == "" {
				rf.JSONSchema.Name = schemaName
			}
			if rf.JSONSchema.Strict == nil {
				rf.JSONSchema.Strict = &strict
			}
		}
		if rf.Type == "" || rf.Type == ResponseFormatText {
			rf.Type = ResponseFormatJSONSchema
		}
		// If migrated from legacy guided_json, also populate StructuredOutputs.JSON
		// for vLLM compatibility.
		if len(bytes.TrimSpace(in.GuidedJSON)) > 0 {
			if rf.StructuredOutputs == nil {
				rf.StructuredOutputs = &StructuredOutputsConfig{}
			}
			if len(bytes.TrimSpace(rf.StructuredOutputs.JSON)) == 0 {
				rf.StructuredOutputs.JSON = normalizedSchema
			}
		}
	}

	// If structured_outputs.json was provided directly without response_format,
	// also populate response_format.json_schema so OpenAI-compatible servers and
	// local models both understand the schema.
	if rf.StructuredOutputs != nil && len(bytes.TrimSpace(rf.StructuredOutputs.JSON)) > 0 {
		normalizedSchema, err := normalizeRawJSONSchema(rf.StructuredOutputs.JSON)
		if err != nil {
			return ResponseFormat{}, fmt.Errorf("invalid structured_outputs.json schema: %w", err)
		}
		rf.StructuredOutputs.JSON = normalizedSchema
		if rf.JSONSchema == nil {
			strict := true
			rf.JSONSchema = &JSONSchemaConfig{
				Name:   schemaName,
				Schema: normalizedSchema,
				Strict: &strict,
			}
		}
		if rf.Type == "" || rf.Type == ResponseFormatText {
			rf.Type = ResponseFormatJSONSchema
		}
	}

	// Migrate remaining legacy guided_* parameters into StructuredOutputs.
	if in.GuidedRegex != "" || len(in.GuidedChoice) > 0 || in.GuidedGrammar != "" {
		if rf.StructuredOutputs == nil {
			rf.StructuredOutputs = &StructuredOutputsConfig{}
		}
		if rf.StructuredOutputs.Regex == "" && in.GuidedRegex != "" {
			rf.StructuredOutputs.Regex = in.GuidedRegex
		}
		if len(rf.StructuredOutputs.Choice) == 0 && len(in.GuidedChoice) > 0 {
			rf.StructuredOutputs.Choice = append([]string(nil), in.GuidedChoice...)
		}
		if rf.StructuredOutputs.Grammar == "" && in.GuidedGrammar != "" {
			rf.StructuredOutputs.Grammar = in.GuidedGrammar
		}
	}

	// Validate existing JSONSchema if provided via ResponseFormat.
	if rf.JSONSchema != nil && len(bytes.TrimSpace(rf.JSONSchema.Schema)) > 0 {
		normalizedSchema, err := normalizeRawJSONSchema(rf.JSONSchema.Schema)
		if err != nil {
			return ResponseFormat{}, fmt.Errorf("invalid response_format.json_schema.schema: %w", err)
		}
		rf.JSONSchema.Schema = normalizedSchema
		if strings.TrimSpace(rf.JSONSchema.Name) == "" {
			rf.JSONSchema.Name = schemaName
		}
		if rf.JSONSchema.Strict == nil {
			strict := true
			rf.JSONSchema.Strict = &strict
		}
		if rf.Type == "" {
			rf.Type = ResponseFormatJSONSchema
		}
	}

	// Default to json_object if no schema or type was provided at all.
	if rf.Type == "" && rf.StructuredOutputs.IsEmpty() {
		rf.Type = ResponseFormatJSONObject
	}
	return rf, nil
}

// normalizeRawJSONSchema accepts either a JSON object (`{...}`) or a JSON string
// containing a serialized JSON object (`"{\"type\":\"object\",...}"`, which
// legacy lm-format-enforcer callers sometimes sent) and returns canonical JSON.
func normalizeRawJSONSchema(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty schema")
	}
	if trimmed[0] == '"' {
		var unquoted string
		if err := json.Unmarshal(trimmed, &unquoted); err != nil {
			return nil, err
		}
		trimmed = bytes.TrimSpace([]byte(unquoted))
	}
	var obj map[string]any
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, fmt.Errorf("schema must be a JSON object: %w", err)
	}
	canonical, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	return canonical, nil
}

type responseFormatCtxKey struct{}

// WithResponseFormat attaches a structured output configuration to ctx so
// Provider.Complete and Provider.CompleteWithTools include `response_format`
// (and optional `structured_outputs`) in the upstream LLM request.
func WithResponseFormat(ctx context.Context, rf ResponseFormat) context.Context {
	return context.WithValue(ctx, responseFormatCtxKey{}, rf)
}

// WithJSONSchema is a convenience helper that attaches a strict `json_schema`
// ResponseFormat to ctx.
func WithJSONSchema(ctx context.Context, name string, schema json.RawMessage, strict bool) context.Context {
	if strings.TrimSpace(name) == "" {
		name = "structured_output"
	}
	return WithResponseFormat(ctx, ResponseFormat{
		Type: ResponseFormatJSONSchema,
		JSONSchema: &JSONSchemaConfig{
			Name:   name,
			Schema: schema,
			Strict: &strict,
		},
	})
}

// WithJSONObject attaches `response_format: {"type": "json_object"}` to ctx.
func WithJSONObject(ctx context.Context) context.Context {
	return WithResponseFormat(ctx, ResponseFormat{
		Type: ResponseFormatJSONObject,
	})
}

// ResponseFormatFromContext retrieves the ResponseFormat attached to ctx, if any.
func ResponseFormatFromContext(ctx context.Context) (ResponseFormat, bool) {
	if ctx == nil {
		return ResponseFormat{}, false
	}
	rf, ok := ctx.Value(responseFormatCtxKey{}).(ResponseFormat)
	if !ok || !rf.IsStructured() {
		return ResponseFormat{}, false
	}
	return rf, true
}

// BuildSchemaSystemSupplement generates a deterministic system prompt section
// instructing the model to emit ONLY valid JSON matching the schema. This is
// especially helpful for smaller local models (e.g. Phi-3.5-mini on Ollama or
// Foundry Local) alongside wire-level `response_format`.
func BuildSchemaSystemSupplement(rf ResponseFormat) string {
	if !rf.IsStructured() {
		return ""
	}
	schema := rf.EffectiveSchema()
	if len(schema) > 0 {
		return fmt.Sprintf(
			"CRITICAL OUTPUT REQUIREMENT: You MUST respond with ONLY a single valid JSON object conforming strictly to the following JSON Schema. Do NOT wrap the JSON in markdown code fences, and do NOT include any explanatory text before or after the JSON.\nJSON_SCHEMA:\n%s",
			string(schema),
		)
	}
	if rf.Type == ResponseFormatJSONObject {
		return "CRITICAL OUTPUT REQUIREMENT: You MUST respond with ONLY a single valid JSON object. Do NOT wrap the JSON in markdown code fences, and do NOT include any explanatory text before or after the JSON."
	}
	return ""
}

// ExtractJSONBytes extracts a JSON object or array from raw LLM output,
// stripping markdown code fences, surrounding prose, and repairing common
// small-model JSON syntax glitches (such as trailing commas).
func ExtractJSONBytes(raw string) ([]byte, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, false
	}

	// Fast path: already valid JSON object or array.
	if (strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) ||
		(strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]")) {
		if json.Valid([]byte(s)) {
			return compactJSON([]byte(s)), true
		}
		if repaired := repairJSONObject(s); json.Valid([]byte(repaired)) {
			return compactJSON([]byte(repaired)), true
		}
	}

	// Check markdown ```json ... ``` fences.
	if fenced := extractMarkdownCodeBlock(s); fenced != "" {
		if json.Valid([]byte(fenced)) {
			return compactJSON([]byte(fenced)), true
		}
		if repaired := repairJSONObject(fenced); json.Valid([]byte(repaired)) {
			return compactJSON([]byte(repaired)), true
		}
	}

	// Balanced object extraction `{ ... }`.
	if obj := extractBalancedObject(s, '{'); obj != "" {
		if json.Valid([]byte(obj)) {
			return compactJSON([]byte(obj)), true
		}
		if repaired := repairJSONObject(obj); json.Valid([]byte(repaired)) {
			return compactJSON([]byte(repaired)), true
		}
	}

	// If a small model hit max_tokens right before closing braces, try closing
	// any unclosed braces/brackets on a `{...` prefix.
	if idx := strings.IndexByte(s, '{'); idx >= 0 {
		if closed := closeTruncatedJSONObject(s[idx:]); closed != "" {
			if json.Valid([]byte(closed)) {
				return compactJSON([]byte(closed)), true
			}
			if repaired := repairJSONObject(closed); json.Valid([]byte(repaired)) {
				return compactJSON([]byte(repaired)), true
			}
		}
	}

	return nil, false
}

func compactJSON(b []byte) []byte {
	var buf bytes.Buffer
	if err := json.Compact(&buf, b); err == nil {
		return buf.Bytes()
	}
	return b
}

func extractMarkdownCodeBlock(s string) string {
	idx := strings.Index(s, "```")
	if idx < 0 {
		return ""
	}
	rest := s[idx+3:]
	if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
		firstLine := strings.TrimSpace(rest[:nl])
		if firstLine == "" || strings.EqualFold(firstLine, "json") {
			rest = rest[nl+1:]
		}
	}
	if end := strings.Index(rest, "```"); end >= 0 {
		return strings.TrimSpace(rest[:end])
	}
	return strings.TrimSpace(rest)
}

func extractBalancedObject(s string, open byte) string {
	closeCh := byte('}')
	if open == '[' {
		closeCh = ']'
	}
	start := strings.IndexByte(s, open)
	if start < 0 {
		return ""
	}
	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if esc {
			esc = false
			continue
		}
		if c == '\\' && inStr {
			esc = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		if c == open {
			depth++
		} else if c == closeCh {
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return ""
}

func closeTruncatedJSONObject(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "{") {
		return ""
	}
	var stack []byte
	inStr := false
	esc := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if esc {
			esc = false
			continue
		}
		if c == '\\' && inStr {
			esc = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		switch c {
		case '{':
			stack = append(stack, '}')
		case '[':
			stack = append(stack, ']')
		case '}', ']':
			if len(stack) > 0 && stack[len(stack)-1] == c {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(stack) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(s, ", \t\r\n"))
	if inStr {
		b.WriteByte('"')
	}
	for i := len(stack) - 1; i >= 0; i-- {
		b.WriteByte(stack[i])
	}
	return b.String()
}

// ValidateStructuredJSON checks whether data is valid JSON and, when schemaRaw
// is non-empty, validates it against the schema with a full JSON Schema
// draft 2020-12 (and draft-07) validator (F-EXE-05). It returns
// human-readable violations: the validator's verdict first, then any extra
// type/required/enum/additionalProperties findings from a tree walk, so a
// repair turn (F-EXE-07) can tell the model everything that is wrong at once.
func ValidateStructuredJSON(data []byte, schemaRaw json.RawMessage) ([]string, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return []string{"response is empty"}, fmt.Errorf("empty JSON output")
	}
	var val any
	if err := json.Unmarshal(trimmed, &val); err != nil {
		return []string{fmt.Sprintf("invalid JSON syntax: %v", err)}, err
	}
	if len(bytes.TrimSpace(schemaRaw)) == 0 {
		return nil, nil
	}
	var schema map[string]any
	if err := json.Unmarshal(schemaRaw, &schema); err != nil {
		return nil, fmt.Errorf("invalid schema JSON: %w", err)
	}
	var full jsonschema.Schema
	if err := json.Unmarshal(schemaRaw, &full); err != nil {
		return nil, fmt.Errorf("invalid JSON Schema: %w", err)
	}
	resolved, err := full.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON Schema: %w", err)
	}
	verdict := resolved.Validate(val)
	walk := validateJSONValue("$", val, schema)
	if verdict == nil && len(walk) == 0 {
		return nil, nil
	}
	var violations []string
	if verdict != nil {
		violations = append(violations, verdict.Error())
	}
	violations = append(violations, walk...)
	return violations, fmt.Errorf("json schema validation failed: %s", strings.Join(violations, "; "))
}

func validateJSONValue(path string, val any, schema map[string]any) []string {
	var violations []string

	if expectedType, ok := schema["type"].(string); ok && expectedType != "" {
		if !matchesJSONType(val, expectedType) {
			violations = append(violations, fmt.Sprintf("%s: expected type %q, got %s", path, expectedType, jsonTypeOf(val)))
			return violations
		}
	}

	if enumVals, ok := schema["enum"].([]any); ok && len(enumVals) > 0 {
		matched := false
		for _, allowed := range enumVals {
			if fmt.Sprintf("%v", val) == fmt.Sprintf("%v", allowed) {
				matched = true
				break
			}
		}
		if !matched {
			violations = append(violations, fmt.Sprintf("%s: value %v is not in allowed enum %v", path, val, enumVals))
		}
	}

	if obj, ok := val.(map[string]any); ok {
		if reqList, ok := schema["required"].([]any); ok {
			for _, r := range reqList {
				reqKey, ok := r.(string)
				if !ok || reqKey == "" {
					continue
				}
				if _, exists := obj[reqKey]; !exists {
					violations = append(violations, fmt.Sprintf("%s: missing required field %q", path, reqKey))
				}
			}
		}

		props, _ := schema["properties"].(map[string]any)
		if addl, ok := schema["additionalProperties"].(bool); ok && !addl && props != nil {
			for k := range obj {
				if _, declared := props[k]; !declared {
					violations = append(violations, fmt.Sprintf("%s: unexpected additional property %q", path, k))
				}
			}
		}

		for k, propSchemaRaw := range props {
			propVal, exists := obj[k]
			if !exists || propVal == nil {
				continue
			}
			if propSchema, ok := propSchemaRaw.(map[string]any); ok {
				violations = append(violations, validateJSONValue(path+"."+k, propVal, propSchema)...)
			}
		}
	}

	if arr, ok := val.([]any); ok {
		if itemsSchema, ok := schema["items"].(map[string]any); ok {
			for i, elem := range arr {
				violations = append(violations, validateJSONValue(fmt.Sprintf("%s[%d]", path, i), elem, itemsSchema)...)
			}
		}
	}

	return violations
}

func matchesJSONType(val any, expected string) bool {
	switch expected {
	case "object":
		_, ok := val.(map[string]any)
		return ok
	case "array":
		_, ok := val.([]any)
		return ok
	case "string":
		_, ok := val.(string)
		return ok
	case "boolean":
		_, ok := val.(bool)
		return ok
	case "number":
		_, ok := val.(float64)
		return ok
	case "integer":
		f, ok := val.(float64)
		return ok && f == float64(int64(f))
	case "null":
		return val == nil
	default:
		return true
	}
}

func jsonTypeOf(val any) string {
	switch val.(type) {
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
	default:
		return fmt.Sprintf("%T", val)
	}
}

// StructuredResponse holds the validated structured JSON output alongside raw
// model output and repair metadata.
type StructuredResponse struct {
	Output         json.RawMessage `json:"output"`
	RawText        string          `json:"raw_text"`
	Repaired       bool            `json:"repaired"`
	Repairs        int             `json:"repairs"`
	Violations     []string        `json:"violations,omitempty"`
	ToolCalls      []ContentBlock  `json:"tool_calls,omitempty"`
	StopReason     string          `json:"stop_reason,omitempty"`
	ResponseFormat ResponseFormat  `json:"response_format"`
}

// CompleteStructured executes an LLM turn with `rf` attached to the context,
// extracts the JSON object, validates it against `rf.EffectiveSchema()`, and if
// invalid, performs 1 automatic repair retry (F-EXE-07 / R17) with the exact
// schema violations fed back to the model.
func CompleteStructured(
	ctx context.Context,
	p Provider,
	system string,
	msgs []Message,
	tools []Tool,
	rf ResponseFormat,
) (*StructuredResponse, error) {
	if p == nil {
		return nil, fmt.Errorf("llm: nil provider")
	}
	if !rf.IsStructured() {
		rf.Type = ResponseFormatJSONObject
	}

	ctxWithRF := WithResponseFormat(ctx, rf)
	schema := rf.EffectiveSchema()

	// Ensure system prompt includes the schema instructions so providers that
	// don't inspect context (e.g. test fakes or custom adapters) and small local
	// models both receive the schema contract.
	augSystem := appendSchemaToSystem(system, rf)

	resp, err := p.CompleteWithTools(ctxWithRF, augSystem, msgs, tools)
	if err != nil {
		return nil, err
	}

	respText := resp.Text()
	toolUses := resp.ToolUses()

	// If the model requested tool calls on this turn, return them immediately so
	// the caller's tool loop can execute the tools first.
	if len(toolUses) > 0 {
		return &StructuredResponse{
			RawText:        respText,
			ToolCalls:      toolUses,
			StopReason:     resp.StopReason,
			ResponseFormat: rf,
		}, nil
	}

	extracted, ok := ExtractJSONBytes(respText)
	repairedSyntax := ok && strings.TrimSpace(respText) != string(extracted)
	var violations []string
	var valErr error
	if !ok {
		violations = []string{"response did not contain a valid JSON object"}
		valErr = fmt.Errorf("response is not valid JSON")
	} else {
		violations, valErr = ValidateStructuredJSON(extracted, schema)
	}

	if valErr == nil {
		return &StructuredResponse{
			Output:         extracted,
			RawText:        respText,
			Repaired:       repairedSyntax,
			StopReason:     resp.StopReason,
			ResponseFormat: rf,
		}, nil
	}

	// F-EXE-07: Single repair retry turn with explicit violation feedback.
	repairPrompt := buildRepairUserMessage(respText, violations, schema)
	repairMsgs := make([]Message, 0, len(msgs)+2)
	repairMsgs = append(repairMsgs, msgs...)
	repairMsgs = append(repairMsgs,
		TextMessage("assistant", respText),
		TextMessage("user", repairPrompt),
	)

	retryResp, retryErr := p.CompleteWithTools(ctxWithRF, augSystem, repairMsgs, nil)
	if retryErr != nil {
		return &StructuredResponse{
			RawText:        respText,
			Violations:     violations,
			StopReason:     resp.StopReason,
			ResponseFormat: rf,
		}, fmt.Errorf("structured output validation failed (%v) and repair turn errored: %w", valErr, retryErr)
	}

	retryText := retryResp.Text()
	retryExtracted, retryOK := ExtractJSONBytes(retryText)
	if !retryOK {
		return &StructuredResponse{
			RawText:        retryText,
			Repaired:       true,
			Repairs:        1,
			Violations:     []string{"repair response did not contain a valid JSON object"},
			StopReason:     retryResp.StopReason,
			ResponseFormat: rf,
		}, fmt.Errorf("structured output repair failed: model did not return valid JSON")
	}

	retryViolations, retryValErr := ValidateStructuredJSON(retryExtracted, schema)
	if retryValErr != nil {
		return &StructuredResponse{
			Output:         retryExtracted,
			RawText:        retryText,
			Repaired:       true,
			Repairs:        1,
			Violations:     retryViolations,
			StopReason:     retryResp.StopReason,
			ResponseFormat: rf,
		}, retryValErr
	}

	return &StructuredResponse{
		Output:         retryExtracted,
		RawText:        retryText,
		Repaired:       true,
		Repairs:        1,
		StopReason:     retryResp.StopReason,
		ResponseFormat: rf,
	}, nil
}

func appendSchemaToSystem(system string, rf ResponseFormat) string {
	supp := BuildSchemaSystemSupplement(rf)
	if supp == "" {
		return system
	}
	if strings.Contains(system, "CRITICAL OUTPUT REQUIREMENT:") {
		return system
	}
	if strings.TrimSpace(system) == "" {
		return supp
	}
	return system + "\n\n" + supp
}

func buildRepairUserMessage(previousOutput string, violations []string, schema json.RawMessage) string {
	var b strings.Builder
	b.WriteString("Your previous response failed JSON Schema validation.\n")
	if len(violations) > 0 {
		b.WriteString("Validation errors:\n")
		for _, v := range violations {
			b.WriteString("- " + v + "\n")
		}
	}
	if len(schema) > 0 {
		b.WriteString("\nRequired JSON Schema:\n")
		b.Write(schema)
		b.WriteByte('\n')
	}
	b.WriteString("\nPrevious invalid output:\n")
	b.WriteString(previousOutput)
	b.WriteString("\n\nRespond ONLY with the corrected valid JSON object matching the schema. Do not include markdown fences or explanations.")
	return b.String()
}
