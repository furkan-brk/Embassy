// Command wms-sim is the synthetic WMS API for Embassy node B (Kuzey
// Logistics), F-FND-07.
//
//	wms-sim -seed 20261124 -rows 400 -addr :8080 -sentinel-file /data/sentinels.txt
//	wms-sim -init-db    load the data into Postgres with the owner's DSN, then exit
//
// With WMS_DB_DSN the API reads Postgres as the SELECT-only user (store.go);
// without it the generated data is served from memory.
//
// Every flag falls back to an environment variable so the compose files can
// configure it: PORT, WMS_SEED, SHIPMENT_COUNT (-rows), CONSIGNEE_COUNT,
// STOCK_COUNT, SENTINEL_COUNT, SENTINEL_FILE. -init-db reads WMS_DB_OWNER_DSN
// and WMS_DB_READER_PASSWORD.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed openapi.json
var openAPISpec []byte

const (
	defaultLimit = 50
	maxLimit     = 500

	defaultLowStock = 3
	maxLowStock     = 20
)

func main() {
	def := DefaultGenOptions()
	seed := flag.Int64("seed", envInt64("WMS_SEED", def.Seed), "generator seed (same seed → same data)")
	rows := flag.Int("rows", envInt("SHIPMENT_COUNT", def.Shipments), "number of shipments")
	consignees := flag.Int("consignees", envInt("CONSIGNEE_COUNT", def.Consignees), "number of consignees")
	stock := flag.Int("stock", envInt("STOCK_COUNT", def.StockRows), "number of stock rows (the first three are fixed)")
	sentinels := flag.Int("sentinels", envInt("SENTINEL_COUNT", def.Sentinels), "sentinel strings planted in delivery notes")
	sentinelFile := flag.String("sentinel-file", envStr("SENTINEL_FILE", "/data/sentinels.txt"), "where to write the sentinels (empty = skip)")
	addr := flag.String("addr", ":"+envStr("PORT", "8080"), "listen address")
	initDB := flag.Bool("init-db", false, "load the data into Postgres and exit")
	flag.Parse()

	d, err := Generate(GenOptions{Seed: *seed, StockRows: *stock, Consignees: *consignees, Shipments: *rows, Sentinels: *sentinels})
	if err != nil {
		log.Fatalf("wms-sim: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if *initDB {
		if err := InitDB(ctx, os.Getenv("WMS_DB_OWNER_DSN"), os.Getenv("WMS_DB_READER_PASSWORD"), d); err != nil {
			log.Fatalf("wms-sim: init database: %v", err)
		}
		log.Printf("wms-sim: database loaded; %s may only SELECT", ReaderRole)
		return
	}
	src, from := Static(d), "memory"
	if dsn := envStr("WMS_DB_DSN", ""); dsn != "" {
		db, err := OpenReader(ctx, dsn)
		if err != nil {
			log.Fatalf("wms-sim: database: %v", err)
		}
		src, from = FromDB(db), "postgres (read-only user)"
	}
	if err := WriteSentinels(*sentinelFile, d.Sentinels); err != nil {
		log.Fatalf("wms-sim: sentinel file: %v", err)
	}
	log.Printf("wms-sim: %d stock, %d consignees, %d shipments, %d sentinels from %s on %s",
		len(d.Stock), len(d.Consignees), len(d.Shipments), len(d.Sentinels), from, *addr)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           NewHandler(src),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// WriteSentinels writes one sentinel per line atomically (temp + rename).
func WriteSentinels(path string, sentinels []string) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(sentinels, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// NewHandler serves the dataset. Request logging is deliberately absent:
// query strings may carry consignee ids.
func NewHandler(src Source) http.Handler {
	mux := http.NewServeMux()
	data := func(h func(http.ResponseWriter, *http.Request, *Dataset)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			d, err := src(r.Context())
			if err != nil {
				log.Printf("wms-sim: read data: %v", err)
				writeJSON(w, 503, map[string]string{"error": "data source unavailable"})
				return
			}
			h(w, r, d)
		}
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "service": "wms-sim"})
	})
	spec := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(openAPISpec)
	}
	for _, p := range []string{"/openapi.json", "/v3/api-docs", "/swagger.json"} {
		mux.HandleFunc("GET "+p, spec)
	}
	mux.HandleFunc("GET /stock", data(func(w http.ResponseWriter, r *http.Request, d *Dataset) {
		sku := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("sku")))
		items := make([]Stock, 0)
		for _, s := range d.Stock {
			if sku == "" || s.SKU == sku {
				items = append(items, s)
			}
		}
		writeJSON(w, 200, map[string]any{"items": items, "total_skus": len(items)})
	}))
	mux.HandleFunc("GET /stock/low", data(func(w http.ResponseWriter, r *http.Request, d *Dataset) {
		limit := defaultLowStock
		if v := r.URL.Query().Get("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				writeJSON(w, 400, map[string]string{"error": "limit must be an integer >= 1"})
				return
			}
			limit = min(n, maxLowStock)
		}
		items := LowStock(d.Stock, limit)
		writeJSON(w, 200, map[string]any{"as_of": time.Now().Format(time.DateOnly), "items": items, "summary": LowStockSummary(items)})
	}))
	mux.HandleFunc("GET /shipments", data(func(w http.ResponseWriter, r *http.Request, d *Dataset) {
		q := r.URL.Query()
		region := strings.ToLower(strings.TrimSpace(q.Get("region")))
		status := strings.ToLower(strings.TrimSpace(q.Get("status")))
		cid := strings.TrimSpace(q.Get("consignee_id"))
		items := make([]Shipment, 0)
		for _, s := range d.Shipments {
			if (region == "" || strings.ToLower(s.Region) == region) && (status == "" || s.Status == status) && (cid == "" || s.ConsigneeID == cid) {
				items = append(items, s)
			}
		}
		page(w, r, "shipments", items)
	}))
	mux.HandleFunc("GET /consignees", data(func(w http.ResponseWriter, r *http.Request, d *Dataset) {
		cid := strings.TrimSpace(r.URL.Query().Get("consignee_id"))
		items := make([]Consignee, 0)
		for _, c := range d.Consignees {
			if cid == "" || c.ID == cid {
				items = append(items, c)
			}
		}
		page(w, r, "consignees", items)
	}))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 404, map[string]string{"error": "not found"})
	})
	return mux
}

func page[T any](w http.ResponseWriter, r *http.Request, name string, items []T) {
	limit, offset, err := pageArgs(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	end := min(offset+limit, len(items))
	out := items[min(offset, len(items)):end]
	writeJSON(w, 200, map[string]any{name: out, "count": len(items), "limit": limit, "offset": offset})
}

func pageArgs(r *http.Request) (limit, offset int, err error) {
	limit, offset = defaultLimit, 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 {
			return 0, 0, errors.New("limit must be an integer >= 1")
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if offset, err = strconv.Atoi(v); err != nil || offset < 0 {
			return 0, 0, errors.New("offset must be an integer >= 0")
		}
	}
	return min(limit, maxLimit), offset, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, "wms-sim: write:", err)
	}
}

func envStr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return n
	}
	return def
}

func envInt64(k string, def int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(k), 10, 64); err == nil {
		return n
	}
	return def
}
