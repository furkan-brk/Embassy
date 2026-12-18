// Command retail-sim serves NovaRetail's synthetic store data (store stock,
// daily sales, replenishment orders) for Embassy node A's tool catalogue.
// Standard library only; all data is fake.
package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed openapi.json
var openAPISpec []byte

func main() {
	seed := int64(20261218)
	if v, err := strconv.ParseInt(os.Getenv("RETAIL_SEED"), 10, 64); err == nil {
		seed = v
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	d := Generate(seed)
	log.Printf("retail-sim: %d stock rows, %d sales rows, %d orders on :%s", len(d.Stock), len(d.Sales), len(d.Orders), port)
	srv := &http.Server{Addr: ":" + port, Handler: NewHandler(d), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func NewHandler(d *Dataset) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok", "service": "retail-sim"})
	})
	spec := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(openAPISpec)
	}
	for _, p := range []string{"/openapi.json", "/v3/api-docs", "/swagger.json"} {
		mux.HandleFunc("GET "+p, spec)
	}
	match := func(want, got string) bool {
		want = strings.TrimSpace(want)
		return want == "" || strings.EqualFold(want, got)
	}
	mux.HandleFunc("GET /store-stock", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		low := q.Get("below_reorder") == "true"
		items := make([]StoreStock, 0)
		for _, s := range d.Stock {
			if match(q.Get("store"), s.Store) && match(q.Get("sku"), s.SKU) && (!low || s.BelowReorder) {
				items = append(items, s)
			}
		}
		writeJSON(w, map[string]any{"items": items, "count": len(items)})
	})
	mux.HandleFunc("GET /sales", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		items := make([]DailySales, 0)
		total := 0
		for _, s := range d.Sales {
			if match(q.Get("store"), s.Store) && match(q.Get("sku"), s.SKU) && match(q.Get("date"), s.Date) {
				items = append(items, s)
				total += s.Units
			}
		}
		writeJSON(w, map[string]any{"items": items, "count": len(items), "total_units": total})
	})
	mux.HandleFunc("GET /replenishment-orders", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		items := make([]ReplenishmentOrder, 0)
		for _, o := range d.Orders {
			if match(q.Get("store"), o.Store) && match(q.Get("status"), o.Status) {
				items = append(items, o)
			}
		}
		writeJSON(w, map[string]any{"items": items, "count": len(items)})
	})
	mux.HandleFunc("GET /products", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"items": d.Products, "count": len(d.Products)})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
