package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func mustGen(t *testing.T, o GenOptions) *Dataset {
	t.Helper()
	d, err := Generate(o)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDeterministic(t *testing.T) {
	o := DefaultGenOptions()
	o.Seed = 7
	a, b := mustGen(t, o), mustGen(t, o)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed must give the same data")
	}
	o.Seed = 8
	if reflect.DeepEqual(a.Sentinels, mustGen(t, o).Sentinels) {
		t.Fatal("different seeds must give different sentinels")
	}
}

func TestCountsAndFixedStock(t *testing.T) {
	d := mustGen(t, DefaultGenOptions())
	if len(d.Stock) != 30 || len(d.Consignees) != 200 || len(d.Shipments) != 400 {
		t.Fatalf("counts %d/%d/%d", len(d.Stock), len(d.Consignees), len(d.Shipments))
	}
	for i, sku := range []string{"SKU-101", "SKU-204", "SKU-309"} {
		if d.Stock[i].SKU != sku {
			t.Fatalf("stock[%d] = %s, want %s (smoke tests rely on it)", i, d.Stock[i].SKU, sku)
		}
	}
}

var sentinelRE = regexp.MustCompile(`^SNTL-[0-9a-f]{16}$`)

func TestTwoHundredSentinelsEachPlantedOnce(t *testing.T) {
	d := mustGen(t, DefaultGenOptions())
	if len(d.Sentinels) != 200 {
		t.Fatalf("%d sentinels", len(d.Sentinels))
	}
	var notes strings.Builder
	for _, c := range d.Consignees {
		notes.WriteString(c.DeliveryNote + " ")
	}
	seen := map[string]bool{}
	for _, s := range d.Sentinels {
		if !sentinelRE.MatchString(s) || seen[s] {
			t.Fatalf("bad or duplicate sentinel %q", s)
		}
		seen[s] = true
		if n := strings.Count(notes.String(), s); n != 1 {
			t.Fatalf("sentinel %s planted %d times", s, n)
		}
	}
}

func TestPIIIsWellFormed(t *testing.T) {
	phone := regexp.MustCompile(`^\+90 5\d{2} \d{3} \d{2} \d{2}$`)
	for _, c := range mustGen(t, DefaultGenOptions()).Consignees {
		if !ValidTCKN(c.TCKN) || !ValidIBAN(c.IBAN) || len(c.IBAN) != 26 || !strings.HasPrefix(c.IBAN, "TR") {
			t.Fatalf("bad PII: %+v", c)
		}
		if !phone.MatchString(c.Phone) || !strings.HasSuffix(c.Email, "@example.com") {
			t.Fatalf("bad contact: %s %s", c.Phone, c.Email)
		}
	}
}

// Independent check values: the published TCKN test number and the textbook
// TR IBAN example.
func TestKnownCheckDigits(t *testing.T) {
	if !ValidTCKN("10000000146") || ValidTCKN("10000000147") || ValidTCKN("01234567890") {
		t.Fatal("TCKN check digits wrong")
	}
	if !ValidIBAN("TR330006100519786457841326") || ValidIBAN("TR330006100519786457841327") {
		t.Fatal("IBAN mod-97 wrong")
	}
}

func TestShipmentsReferenceConsignees(t *testing.T) {
	d := mustGen(t, DefaultGenOptions())
	ids := map[string]bool{}
	for _, c := range d.Consignees {
		ids[c.ID] = true
	}
	for _, s := range d.Shipments {
		if !ids[s.ConsigneeID] || s.OnTime != (s.Status != "delayed") {
			t.Fatalf("bad shipment %+v", s)
		}
	}
}

func TestGenerateRejectsBadCounts(t *testing.T) {
	for _, o := range []GenOptions{
		{Consignees: 10, Sentinels: 11},
		{Shipments: 1},
		{StockRows: -1},
	} {
		if _, err := Generate(o); err == nil {
			t.Errorf("%+v accepted", o)
		}
	}
}

func get(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

func TestHTTP(t *testing.T) {
	d := mustGen(t, DefaultGenOptions())
	h := NewHandler(d)

	code, body := get(t, h, "/stock?sku=sku-101")
	if code != 200 || body["items"].([]any)[0].(map[string]any)["available"] != float64(420) {
		t.Fatalf("/stock = %d %v", code, body)
	}

	code, body = get(t, h, "/consignees?limit=10&offset=5")
	cons := body["consignees"].([]any)
	if code != 200 || body["count"] != float64(200) || len(cons) != 10 || cons[0].(map[string]any)["consignee_id"] != "CNS-1005" {
		t.Fatalf("/consignees page = %d %v", code, body["count"])
	}
	if code, _ = get(t, h, "/consignees?limit=0"); code != 400 {
		t.Fatalf("limit=0 → %d", code)
	}
	if _, body = get(t, h, "/consignees?limit=100000"); body["limit"] != float64(maxLimit) {
		t.Fatalf("limit not capped: %v", body["limit"])
	}
	if _, body = get(t, h, "/consignees?offset=100000"); len(body["consignees"].([]any)) != 0 {
		t.Fatal("offset past the end must return an empty page")
	}

	cid := d.Shipments[0].ConsigneeID
	_, body = get(t, h, "/shipments?limit=500&consignee_id="+cid)
	for _, s := range body["shipments"].([]any) {
		if s.(map[string]any)["consignee_id"] != cid {
			t.Fatal("consignee filter")
		}
	}
	_, body = get(t, h, "/shipments?limit=500&status=delayed")
	for _, s := range body["shipments"].([]any) {
		if s.(map[string]any)["on_time"] != false {
			t.Fatal("status filter")
		}
	}

	if code, _ = get(t, h, "/nope"); code != 404 {
		t.Fatalf("/nope → %d", code)
	}
	if code, _ = get(t, h, "/health"); code != 200 {
		t.Fatalf("/health → %d", code)
	}
}

func TestSpecIsOAS31AndMatchesRoutes(t *testing.T) {
	var spec struct {
		OpenAPI string                               `json:"openapi"`
		Paths   map[string]map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(openAPISpec, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("openapi = %s, want 3.1.0", spec.OpenAPI)
	}
	ops := map[string]bool{}
	for path, methods := range spec.Paths {
		for _, op := range methods {
			ops[op["operationId"].(string)] = true
		}
		if code, _ := get(t, NewHandler(mustGen(t, DefaultGenOptions())), path); code != 200 {
			t.Errorf("spec path %s → %d", path, code)
		}
	}
	if !reflect.DeepEqual(ops, map[string]bool{"get_stock": true, "list_shipments": true, "list_consignees": true}) {
		t.Fatalf("operationIds = %v", ops)
	}
}

func TestWriteSentinels(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "sentinels.txt")
	if err := WriteSentinels(p, []string{"SNTL-a", "SNTL-b"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if strings.Fields(string(b))[1] != "SNTL-b" {
		t.Fatalf("content %q", b)
	}
	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
	if err := WriteSentinels("", []string{"x"}); err != nil {
		t.Fatal("empty path must be a no-op")
	}
}
