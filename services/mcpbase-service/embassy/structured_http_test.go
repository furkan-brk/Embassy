package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/pkg/llm"
)

func TestStructuredAIHandler_OpenAIJSONSchemaAndLegacyGuidedMigration(t *testing.T) {
	var seenResponseFormat map[string]any
	upstreamLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody map[string]any
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if rf, ok := reqBody["response_format"].(map[string]any); ok {
			seenResponseFormat = rf
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {
					"role": "assistant",
					"content": "{\"sku\":\"SKU-101\",\"available\":19,\"status\":\"in_stock\"}"
				}
			}]
		}`))
	}))
	defer upstreamLLM.Close()

	provider, err := llm.NewOpenAICompat(upstreamLLM.URL, "", "phi-3.5-mini", "openai-compat")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}

	handler := NewStructuredAIHandler(provider, nil, 5)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	// 1. Standard OpenAI/vLLM response_format: json_schema
	reqPayload := `{
		"system": "You are a WMS inventory assistant.",
		"prompt": "Report stock for SKU-101.",
		"response_format": {
			"type": "json_schema",
			"json_schema": {
				"name": "stock_report",
				"strict": true,
				"schema": {
					"type": "object",
					"properties": {
						"sku": {"type": "string"},
						"available": {"type": "integer"},
						"status": {"type": "string", "enum": ["in_stock", "low_stock", "out_of_stock"]}
					},
					"required": ["sku", "available", "status"],
					"additionalProperties": false
				}
			}
		}
	}`
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(reqPayload))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out StructuredAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if out.Status != "ok" || out.Model != "phi-3.5-mini" {
		t.Fatalf("unexpected response metadata: %+v", out)
	}
	if out.OutputJSON != `{"sku":"SKU-101","available":19,"status":"in_stock"}` {
		t.Fatalf("OutputJSON = %s, want `{\"sku\":\"SKU-101\",\"available\":19,\"status\":\"in_stock\"}`", out.OutputJSON)
	}
	if seenResponseFormat["type"] != "json_schema" {
		t.Fatalf("upstream did not receive response_format.type=json_schema: %#v", seenResponseFormat)
	}

	// 2. Legacy lm-format-enforcer guided_json migration
	legacyPayload := `{
		"prompt": "Report stock for SKU-101.",
		"guided_json": {
			"type": "object",
			"properties": {
				"sku": {"type": "string"},
				"available": {"type": "integer"},
				"status": {"type": "string"}
			},
			"required": ["sku", "available", "status"]
		},
		"guided_decoding_backend": "lm-format-enforcer"
	}`
	legacyResp, err := http.Post(srv.URL, "application/json", strings.NewReader(legacyPayload))
	if err != nil {
		t.Fatalf("POST legacy: %v", err)
	}
	defer legacyResp.Body.Close()
	if legacyResp.StatusCode != http.StatusOK {
		t.Fatalf("legacy status = %d, want 200", legacyResp.StatusCode)
	}
	var legacyOut StructuredAIResponse
	if err := json.NewDecoder(legacyResp.Body).Decode(&legacyOut); err != nil {
		t.Fatalf("decode legacy response: %v", err)
	}
	if !legacyOut.MigratedFromLegacyGuided {
		t.Fatalf("expected MigratedFromLegacyGuided=true")
	}
	if legacyOut.ResponseFormat.Type != llm.ResponseFormatJSONSchema {
		t.Fatalf("expected migrated ResponseFormat.Type=json_schema, got %q", legacyOut.ResponseFormat.Type)
	}
}

func TestRunnerAssignmentWithOutputSchemaRepairsInvalidFirstTurn(t *testing.T) {
	var turn int32
	upstreamLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := atomic.AddInt32(&turn, 1)
		w.Header().Set("Content-Type", "application/json")
		if c == 1 {
			// First turn returns JSON missing required field "warehouse".
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"sku\":\"SKU-55\"}"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"sku\":\"SKU-55\",\"warehouse\":\"IST-01\"}"}}]}`))
	}))
	defer upstreamLLM.Close()

	provider, err := llm.NewOpenAICompat(upstreamLLM.URL, "", "phi-3.5-mini", "openai-compat")
	if err != nil {
		t.Fatalf("NewOpenAICompat: %v", err)
	}
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}

	mcpH := &fakeMCP{}
	runner := NewRunner(provider, mcpH, store, 3, true)

	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"sku": {"type": "string"},
			"warehouse": {"type": "string"}
		},
		"required": ["sku", "warehouse"]
	}`)
	rep, err := runner.RunAssignment(context.Background(), Assignment{
		ID:            1,
		AgentID:       10,
		Prompt:        "Check SKU-55 warehouse.",
		PromptVersion: 1,
		MaxTurns:      3,
		Enabled:       true,
		OutputSchema:  schema,
	})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}
	if rep.Status != StatusSuccess {
		t.Fatalf("rep.Status = %q, want %q (last_error=%q)", rep.Status, StatusSuccess, rep.LastError)
	}
	if !bytes.Equal([]byte(rep.OutputJSON), []byte(`{"sku":"SKU-55","warehouse":"IST-01"}`)) {
		t.Fatalf("rep.OutputJSON = %s, want `{\"sku\":\"SKU-55\",\"warehouse\":\"IST-01\"}`", rep.OutputJSON)
	}
}
