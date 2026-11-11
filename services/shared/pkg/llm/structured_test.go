package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMigrateFromLMFormatEnforcer(t *testing.T) {
	rawSchema := json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"},"qty":{"type":"integer"}},"required":["sku","qty"]}`)

	rf, err := NormalizeStructuredInput(LegacyGuidedInput{
		GuidedJSON:            rawSchema,
		GuidedDecodingBackend: "lm-format-enforcer",
	})
	if err != nil {
		t.Fatalf("NormalizeStructuredInput error: %v", err)
	}
	if rf.Type != ResponseFormatJSONSchema {
		t.Fatalf("rf.Type = %q, want %q", rf.Type, ResponseFormatJSONSchema)
	}
	if rf.JSONSchema == nil || rf.JSONSchema.Name != "guided_json" {
		t.Fatalf("expected JSONSchema with name 'guided_json', got %+v", rf.JSONSchema)
	}
	if rf.JSONSchema.Strict == nil || !*rf.JSONSchema.Strict {
		t.Fatalf("expected Strict=true on migrated schema")
	}
	if rf.StructuredOutputs == nil || len(rf.StructuredOutputs.JSON) == 0 {
		t.Fatalf("expected StructuredOutputs.JSON to be populated for vLLM compatibility")
	}

	// Also verify string-encoded guided_json (legacy lm-format-enforcer callers).
	quotedSchema, _ := json.Marshal(string(rawSchema))
	rfQuoted, err := NormalizeStructuredInput(LegacyGuidedInput{
		GuidedJSON:            quotedSchema,
		GuidedDecodingBackend: "lm-format-enforcer",
	})
	if err != nil {
		t.Fatalf("NormalizeStructuredInput(quoted) error: %v", err)
	}
	if rfQuoted.Type != ResponseFormatJSONSchema || len(rfQuoted.EffectiveSchema()) == 0 {
		t.Fatalf("expected valid schema from quoted guided_json, got %+v", rfQuoted)
	}
}

func TestOpenAICompatSendsResponseFormatJSONSchema(t *testing.T) {
	var capturedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &capturedBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {
					"role": "assistant",
					"content": "~~~"
				}
			}]
		}`))
	}))
	defer srv.Close()

	// Replace response with markdown-fenced JSON to verify automatic fence stripping too.
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &capturedBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"choices\":[{\"finish_reason\":\"stop\",\"message\":{\"role\":\"assistant\",\"content\":\"```json\\n{\\\"sku\\\":\\\"SKU-101\\\",\\\"qty\\\":42,}\\n```\"}}]}"))
	})

	p, err := NewOpenAICompat(srv.URL, "", "phi-3.5-mini", "openai-compat")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}

	schema := json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"},"qty":{"type":"integer"}},"required":["sku","qty"]}`)
	ctx := WithJSONSchema(context.Background(), "inventory_item", schema, true)

	out, err := p.Complete(ctx, "You are a warehouse assistant.", "Check SKU-101")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if out != `{"sku":"SKU-101","qty":42}` {
		t.Fatalf("Complete output = %q, want canonical JSON `{\"sku\":\"SKU-101\",\"qty\":42}`", out)
	}

	rfMap, ok := capturedBody["response_format"].(map[string]any)
	if !ok {
		t.Fatalf("expected response_format in wire payload, got %#v", capturedBody["response_format"])
	}
	if rfMap["type"] != "json_schema" {
		t.Fatalf("response_format.type = %v, want json_schema", rfMap["type"])
	}
	jsMap, ok := rfMap["json_schema"].(map[string]any)
	if !ok || jsMap["name"] != "inventory_item" || jsMap["strict"] != true {
		t.Fatalf("unexpected response_format.json_schema: %#v", jsMap)
	}
}

func TestOpenAICompatFallsBackWhenRuntimeRejectsJSONSchema(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callNum := atomic.AddInt32(&calls, 1)
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)

		if callNum == 1 {
			// Simulate a legacy local runtime rejecting `json_schema` with 400.
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"response_format json_schema not supported"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"sku\":\"SKU-202\",\"qty\":7}"}}]}`))
	}))
	defer srv.Close()

	p, err := NewOpenAICompat(srv.URL, "", "phi-3.5-mini", "openai-compat")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}

	schema := json.RawMessage(`{"type":"object","properties":{"sku":{"type":"string"},"qty":{"type":"integer"}},"required":["sku","qty"]}`)
	ctx := WithJSONSchema(context.Background(), "inventory_item", schema, true)

	out, err := p.Complete(ctx, "System", "Query")
	if err != nil {
		t.Fatalf("Complete fallback failed: %v", err)
	}
	if out != `{"sku":"SKU-202","qty":7}` {
		t.Fatalf("out = %q, want `{\"sku\":\"SKU-202\",\"qty\":7}`", out)
	}
	if atomic.LoadInt32(&calls) < 2 {
		t.Fatalf("expected fallback retry call, got %d call(s)", calls)
	}
}

func TestCompleteStructuredPerformsSingleRepairRetryOnSchemaViolation(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callNum := atomic.AddInt32(&calls, 1)
		raw, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if callNum == 1 {
			// Missing required "qty" field on first attempt.
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"sku\":\"SKU-900\"}"}}]}`))
			return
		}
		// Verify the repair prompt mentioned the missing required field "qty".
		if !strings.Contains(string(raw), "missing required field") {
			t.Errorf("expected repair prompt to contain validation error, got: %s", string(raw))
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"sku\":\"SKU-900\",\"qty\":15}"}}]}`))
	}))
	defer srv.Close()

	p, err := NewOpenAICompat(srv.URL, "", "phi-3.5-mini", "openai-compat")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}

	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"sku": {"type": "string"},
			"qty": {"type": "integer"}
		},
		"required": ["sku", "qty"],
		"additionalProperties": false
	}`)
	strict := true
	rf := ResponseFormat{
		Type: ResponseFormatJSONSchema,
		JSONSchema: &JSONSchemaConfig{
			Name:   "stock_check",
			Schema: schema,
			Strict: &strict,
		},
	}

	res, err := CompleteStructured(
		context.Background(),
		p,
		"You are an inventory agent.",
		[]Message{TextMessage("user", "How many SKU-900 are in stock?")},
		nil,
		rf,
	)
	if err != nil {
		t.Fatalf("CompleteStructured: %v", err)
	}
	if !res.Repaired || res.Repairs != 1 {
		t.Fatalf("expected Repaired=true, Repairs=1, got %+v", res)
	}
	if string(res.Output) != `{"sku":"SKU-900","qty":15}` {
		t.Fatalf("Output = %s, want `{\"sku\":\"SKU-900\",\"qty\":15}`", string(res.Output))
	}
}
