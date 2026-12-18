package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDatasetIsDeterministicAndTellsTheStory(t *testing.T) {
	a, b := Generate(1), Generate(1)
	if len(a.Stock) != len(b.Stock) || a.Stock[3] != b.Stock[3] {
		t.Fatal("same seed must give the same data")
	}
	low := 0
	for _, s := range a.Stock {
		if s.SKU == "SKU-101" && s.Store == "Kadıköy" && !s.BelowReorder {
			t.Fatalf("milk in Kadıköy must be below reorder: %+v", s)
		}
		if s.BelowReorder {
			low++
		}
	}
	if low == 0 || len(a.Orders) != low {
		t.Fatalf("one replenishment order per low row: low=%d orders=%d", low, len(a.Orders))
	}
}

func TestEndpointsAndSpec(t *testing.T) {
	h := NewHandler(Generate(20261218))
	for _, path := range []string{"/health", "/openapi.json", "/store-stock?below_reorder=true&store=kadıköy", "/sales?sku=SKU-101", "/replenishment-orders", "/products"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, rec.Code)
		}
		var v map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
			t.Fatalf("%s: not JSON: %v", path, err)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/store-stock?below_reorder=true&store=Kad%C4%B1k%C3%B6y", nil))
	var res struct{ Count int }
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Count == 0 {
		t.Fatal("Kadıköy must have rows below reorder")
	}
}
