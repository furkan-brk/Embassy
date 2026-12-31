package embassy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

// SC-9: 30 report tasks (three demo templates, ten tasks each) for one model.
// Run it once with the local model and once with a cloud model, then divide the
// two mean scores. Only the synthetic data of wms-sim and retail-sim is used
// (ADR-K09); the node itself never gets a cloud provider from this file.
//
// Rules, fixed before the first run:
//   - The prompt, the tools, the five-turn limit and the single repair are the
//     product's own. Every task runs once.
//   - The right answer is computed from the same HTTP API, never by a model.
//   - A report is a set of facts (one per value, one per listed id). Score =
//     correct facts / max(expected facts, reported facts), so inventions cost
//     as much as omissions. The free-text summary is not scored.
//   - The on-time ratio may differ by 0.005. Everything else must be equal.
//   - A run that ends without a valid report scores 0. Only a broken model
//     service (model_error) is repeated, once.
//
// Settings: EMBASSY_EVAL_URL, EMBASSY_EVAL_MODEL, EMBASSY_EVAL_KEY_ENV (the NAME
// of the variable that holds the key; empty for a local model),
// EMBASSY_EVAL_WMS_BIN, EMBASSY_EVAL_RETAIL_BIN (built simulators),
// EMBASSY_EVAL_LOG (JSONL file).

type evalTask struct {
	id, template, purpose string
	seed                  int
	size                  int // rows or items asked for
	bin                   string
	env, args             []string
	tools                 []string
	schema                string
	expected              func(get evalGet) map[string]string
	facts                 func(out map[string]any) map[string]string
}

type evalGet func(path string) map[string]any

const (
	evalStockSchema = `{"type":"object","additionalProperties":false,"required":["rapor_tarihi","kalemler","ozet"],"properties":{"rapor_tarihi":{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}$","description":"YYYY-MM-DD. Copy as_of from get_low_stock"},"kalemler":{"type":"array","description":"Copy every get_low_stock item in order: sku, depo = warehouse, depo_stogu = available, rezerve = reserved, onerilen_sevkiyat = suggested_shipment","minItems":1,"maxItems":20,"items":{"type":"object","additionalProperties":false,"required":["sku","depo","depo_stogu","rezerve","onerilen_sevkiyat"],"properties":{"sku":{"type":"string"},"depo":{"type":"string"},"depo_stogu":{"type":"integer","minimum":0},"rezerve":{"type":"integer","minimum":0},"onerilen_sevkiyat":{"type":"integer","minimum":0}}}},"ozet":{"type":"string","minLength":20,"maxLength":1200,"description":"Copy summary from get_low_stock unchanged"}}}`

	evalShipSchema = `{"type":"object","additionalProperties":false,"required":["bolge","toplam_sevkiyat","zamaninda_oran","gecikenler"],"properties":{"bolge":{"type":"string","description":"Region of the report"},"toplam_sevkiyat":{"type":"integer","minimum":0,"description":"Number of shipments of the region"},"zamaninda_oran":{"type":"number","minimum":0,"maximum":1,"description":"Shipments with on_time true divided by all shipments of the region, two decimals"},"gecikenler":{"type":"array","maxItems":10,"items":{"type":"string"},"description":"shipment_id of the shipments with on_time false, in list order, only the first 10"}}}`

	evalStoreSchema = `{"type":"object","additionalProperties":false,"required":["rapor_tarihi","magazalar","ozet"],"properties":{"rapor_tarihi":{"type":"string","description":"YYYY-MM-DD, the latest sales date"},"magazalar":{"type":"array","maxItems":10,"description":"One object per store: magaza = store, kritik_sku_sayisi = number of SKUs with below_reorder true, kritik_skular = those SKUs, haftalik_satis = units sold in the 7 days","items":{"type":"object","additionalProperties":false,"required":["magaza","kritik_sku_sayisi","kritik_skular","haftalik_satis"],"properties":{"magaza":{"type":"string"},"kritik_sku_sayisi":{"type":"integer","minimum":0},"kritik_skular":{"type":"array","maxItems":10,"items":{"type":"string"}},"haftalik_satis":{"type":"integer","minimum":0}}}},"ozet":{"type":"string","maxLength":600,"description":"One short sentence"}}}`
)

func evalStr(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func evalList(v any) []any { l, _ := v.([]any); return l }
func evalMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func evalTasks(wmsBin, retailBin string) []evalTask {
	regions := []string{"Marmara", "Ege", "IcAnadolu", "Akdeniz", "Karadeniz"}
	stores := []string{"Kadıköy", "Beşiktaş", "Çankaya", "Alsancak"}
	var out []evalTask
	for i := range 10 {
		n := i + 3 // 3 to 12 items
		seed := 900100 + i
		out = append(out, evalTask{
			id: fmt.Sprintf("stok-%02d", i+1), template: "stok-yenileme", seed: seed, size: n, bin: wmsBin,
			purpose: fmt.Sprintf("Depo stoğuna göre önerilen sevkiyatlar. Yalnız en acil %d ürünü raporla (limit=%d).", n, n),
			env:     []string{fmt.Sprintf("WMS_SEED=%d", seed), "STOCK_COUNT=400"}, args: []string{"-sentinel-file="},
			tools: []string{"get_low_stock"}, schema: evalStockSchema,
			expected: func(get evalGet) map[string]string {
				d := get(fmt.Sprintf("/stock/low?limit=%d", n))
				f := map[string]string{"date": evalStr(d["as_of"])}
				for _, x := range evalList(d["items"]) {
					m := evalMap(x)
					k := evalStr(m["sku"])
					f[k+".depo"], f[k+".stok"] = evalStr(m["warehouse"]), evalStr(m["available"])
					f[k+".rezerve"], f[k+".oneri"] = evalStr(m["reserved"]), evalStr(m["suggested_shipment"])
				}
				return f
			},
			facts: func(o map[string]any) map[string]string {
				f := map[string]string{"date": evalStr(o["rapor_tarihi"])}
				for _, x := range evalList(o["kalemler"]) {
					m := evalMap(x)
					k := evalStr(m["sku"])
					f[k+".depo"], f[k+".stok"] = evalStr(m["depo"]), evalStr(m["depo_stogu"])
					f[k+".rezerve"], f[k+".oneri"] = evalStr(m["rezerve"]), evalStr(m["onerilen_sevkiyat"])
				}
				return f
			},
		})
	}
	for i := range 10 {
		total := 40 + 20*i // 40 to 220 shipments over five regions
		seed, region := 900200+i, regions[i%5]
		out = append(out, evalTask{
			id: fmt.Sprintf("sevkiyat-%02d", i+1), template: "sevkiyat-durumu", seed: seed, size: total, bin: wmsBin,
			purpose: fmt.Sprintf("%s bölgesi için sevkiyat sayısı, zamanında teslim oranı ve gecikenler. Yalnız bu bölge (region=%s).", region, region),
			env:     []string{fmt.Sprintf("WMS_SEED=%d", seed), fmt.Sprintf("SHIPMENT_COUNT=%d", total)}, args: []string{"-sentinel-file="},
			tools: []string{"list_shipments"}, schema: evalShipSchema,
			expected: func(get evalGet) map[string]string {
				rows := evalList(get("/shipments?limit=500&region=" + region)["shipments"])
				late := 0
				f := map[string]string{"bolge": strings.ToLower(region), "toplam": strconv.Itoa(len(rows))}
				for _, x := range rows {
					if m := evalMap(x); m["on_time"] == false {
						if late++; late <= 10 {
							f["late."+evalStr(m["shipment_id"])] = "1"
						}
					}
				}
				f["oran"] = strconv.FormatFloat(float64(len(rows)-late)/float64(len(rows)), 'f', -1, 64)
				return f
			},
			facts: func(o map[string]any) map[string]string {
				f := map[string]string{"bolge": strings.ToLower(evalStr(o["bolge"])), "toplam": evalStr(o["toplam_sevkiyat"]), "oran": evalStr(o["zamaninda_oran"])}
				for _, x := range evalList(o["gecikenler"]) {
					f["late."+evalStr(x)] = "1"
				}
				return f
			},
		})
	}
	for i := range 10 {
		pick := []string{stores[i%4]} // odd tasks: one store, even tasks: two
		if i%2 == 1 {
			pick = append(pick, stores[(i+1)%4])
		}
		seed := 900300 + i
		out = append(out, evalTask{
			id: fmt.Sprintf("magaza-%02d", i+1), template: "magaza-stok-ozeti", seed: seed, size: len(pick), bin: retailBin,
			purpose: fmt.Sprintf("Mağazaların kritik ürünleri ve 7 günlük satışı. Yalnız şu mağazalar: %s. Araçları her mağaza için ayrı çağır.", strings.Join(pick, ", ")),
			env:     []string{fmt.Sprintf("RETAIL_SEED=%d", seed)},
			tools:   []string{"get_store_stock", "get_daily_sales"}, schema: evalStoreSchema,
			expected: func(get evalGet) map[string]string {
				f := map[string]string{}
				for _, s := range pick {
					low := evalList(get("/store-stock?below_reorder=true&store=" + url.QueryEscape(s))["items"])
					sales := get("/sales?store=" + url.QueryEscape(s))
					for _, x := range evalList(sales["items"]) {
						f["date"] = max(f["date"], evalStr(evalMap(x)["date"]))
					}
					f[s+".sayi"], f[s+".satis"] = strconv.Itoa(len(low)), evalStr(sales["total_units"])
					for _, x := range low {
						f[s+"."+evalStr(evalMap(x)["sku"])] = "1"
					}
				}
				return f
			},
			facts: func(o map[string]any) map[string]string {
				f := map[string]string{"date": evalStr(o["rapor_tarihi"])}
				for _, x := range evalList(o["magazalar"]) {
					m := evalMap(x)
					s := evalStr(m["magaza"])
					f[s+".sayi"], f[s+".satis"] = evalStr(m["kritik_sku_sayisi"]), evalStr(m["haftalik_satis"])
					for _, k := range evalList(m["kritik_skular"]) {
						f[s+"."+evalStr(k)] = "1"
					}
				}
				return f
			},
		})
	}
	return out
}

func evalScore(want, got map[string]string) (correct, of int) {
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			continue
		}
		if k == "oran" {
			a, _ := strconv.ParseFloat(w, 64)
			b, err := strconv.ParseFloat(g, 64)
			ok = err == nil && math.Abs(a-b) <= 0.005+1e-9
		} else {
			ok = g == w
		}
		if ok {
			correct++
		}
	}
	return correct, max(len(want), len(got))
}

// evalSource offers a simulator's own OpenAPI operations as tools.
type evalSource struct {
	base  string
	paths map[string]string
	defs  []mcp.Tool
}

func (s *evalSource) ServerName() string                            { return "source" }
func (s *evalSource) ListTools(context.Context) ([]mcp.Tool, error) { return s.defs, nil }
func (s *evalSource) CallTool(_ context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	q := url.Values{}
	for k, v := range args {
		if v != nil {
			q.Set(k, evalStr(v))
		}
	}
	raw, code, err := evalHTTP(s.base + s.paths[name] + "?" + q.Encode())
	if err != nil {
		return nil, err
	}
	return mcp.TextResult(string(raw), code != http.StatusOK), nil
}

func evalHTTP(u string) ([]byte, int, error) {
	res, err := http.Get(u)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return raw, res.StatusCode, err
}

// startEvalSource runs one simulator with the task's seed on a free port.
func startEvalSource(t *testing.T, task evalTask) (*evalSource, evalGet) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	cmd := exec.Command(task.bin, task.args...)
	cmd.Env = append(os.Environ(), append(task.env, fmt.Sprintf("PORT=%d", port))...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	s := &evalSource{base: fmt.Sprintf("http://127.0.0.1:%d", port), paths: map[string]string{}}
	var raw []byte
	for range 100 {
		if raw, _, err = evalHTTP(s.base + "/openapi.json"); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Parameters  []struct {
				Name        string         `json:"name"`
				Description string         `json:"description"`
				Schema      map[string]any `json:"schema"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	for path, ops := range spec.Paths {
		op, ok := ops["get"]
		if !ok {
			continue
		}
		props := map[string]any{}
		for _, p := range op.Parameters {
			sc := map[string]any{}
			for k, v := range p.Schema {
				sc[k] = v
			}
			if p.Description != "" {
				sc["description"] = p.Description
			}
			props[p.Name] = sc
		}
		in, _ := json.Marshal(map[string]any{"type": "object", "properties": props})
		desc := op.Description
		if desc == "" {
			desc = op.Summary
		}
		s.paths[op.OperationID] = path
		s.defs = append(s.defs, mcp.Tool{Name: op.OperationID, Description: desc, InputSchema: in})
	}
	return s, func(path string) map[string]any {
		raw, code, err := evalHTTP(s.base + path)
		var m map[string]any
		if err != nil || code != http.StatusOK || json.Unmarshal(raw, &m) != nil {
			t.Fatalf("%s: %d %v", path, code, err)
		}
		return m
	}
}

func evalBins(t *testing.T) (string, string) {
	wms, retail := os.Getenv("EMBASSY_EVAL_WMS_BIN"), os.Getenv("EMBASSY_EVAL_RETAIL_BIN")
	if wms == "" || retail == "" {
		t.Skip("EMBASSY_EVAL_WMS_BIN / EMBASSY_EVAL_RETAIL_BIN not set")
	}
	return wms, retail
}

// TestEval_Scoring checks the reference and the score without any model: a
// perfect report gets full marks, a wrong, missing or invented fact costs.
func TestEval_Scoring(t *testing.T) {
	wms, retail := evalBins(t)
	for _, task := range evalTasks(wms, retail) {
		_, get := startEvalSource(t, task)
		want := task.expected(get)
		if len(want) < 3 {
			t.Errorf("%s: only %d facts", task.id, len(want))
		}
		if c, of := evalScore(want, want); c != of {
			t.Errorf("%s: a perfect report got %d/%d", task.id, c, of)
		}
		worse := map[string]string{"invented": "1"}
		first := true
		for k, v := range want {
			if first {
				v, first = v+"9", false
				if k == "oran" {
					v = "9"
				}
			}
			worse[k] = v
		}
		if c, of := evalScore(want, worse); c != len(want)-1 || of != len(want)+1 {
			t.Errorf("%s: one wrong and one invented fact got %d/%d of %d", task.id, c, of, len(want))
		}
		t.Logf("%s seed=%d size=%d facts=%d", task.id, task.seed, task.size, len(want))
	}
}

func TestLive_ModelEvaluation(t *testing.T) {
	base, model := os.Getenv("EMBASSY_EVAL_URL"), os.Getenv("EMBASSY_EVAL_MODEL")
	if base == "" || model == "" {
		t.Skip("EMBASSY_EVAL_URL / EMBASSY_EVAL_MODEL not set")
	}
	wms, retail := evalBins(t)
	// The local model goes through the connection the node itself uses, with
	// its reasoning setting; the cloud model through the compatible endpoint.
	var provider llm.Provider
	if name := os.Getenv("EMBASSY_EVAL_KEY_ENV"); name != "" {
		key := os.Getenv(name)
		if key == "" {
			t.Fatalf("%s is empty", name)
		}
		p, err := llm.NewOpenAICompat(base, model, key)
		if err != nil {
			t.Fatal(err)
		}
		provider = p
	} else {
		local, err := llm.NewNodeLocalText(base, model, "")
		if err != nil {
			t.Fatal(err)
		}
		provider = local.ToolProvider()
	}
	log := io.Discard
	if path := os.Getenv("EMBASSY_EVAL_LOG"); path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		log = f
	}
	var sum float64
	valid, repaired, done := 0, 0, 0
	for _, task := range evalTasks(wms, retail) {
		src, get := startEvalSource(t, task)
		want := task.expected(get)
		schema := json.RawMessage(task.schema)
		prompt, _ := BuildAgreementPrompt(BindContext{Purpose: task.purpose, Format: "json", Fields: FieldsFromTemplate("json", schema, nil)})
		a := Assignment{ID: 1, AllowList: task.tools, Format: "json", Prompt: prompt, OutputSchema: schema, AgreementID: "eval"}
		var rep Report
		var took time.Duration
		attempts := 0
		for attempts < 2 {
			attempts++
			start := time.Now()
			var err error
			rep, err = NewRunner(provider, src, newTestStore(t), DefaultMaxToolTurns, false).RunAssignment(context.Background(), a)
			took = time.Since(start)
			if err != nil {
				t.Fatal(err)
			}
			if rep.FailureReason != FailModelError {
				break
			}
		}
		if rep.FailureReason == FailModelError {
			t.Fatalf("%s: the model service broke twice: %s", task.id, rep.LastError)
		}
		correct, of := 0, len(want)
		var out map[string]any
		ok := rep.Status == StatusSuccess && json.Unmarshal([]byte(rep.OutputJSON), &out) == nil
		fixed := strings.Contains(rep.Summary+rep.LastError, "repaired output")
		if ok {
			valid++
			correct, of = evalScore(want, task.facts(out))
		}
		if fixed {
			repaired++
		}
		score := float64(correct) / float64(of)
		sum += score
		done++
		calls := []string{}
		for _, c := range rep.ToolCalls {
			calls = append(calls, c.Name)
		}
		_ = json.NewEncoder(log).Encode(map[string]any{"criterion": "SC-9", "task": task.id, "template": task.template, "seed": task.seed, "size": task.size,
			"model": model, "valid": ok, "repaired": fixed, "failure": rep.FailureReason, "violations": rep.Violations, "correct": correct, "of": of,
			"score": math.Round(score*1e4) / 1e4, "seconds": math.Round(took.Seconds()*10) / 10, "attempts": attempts, "tool_calls": calls, "output": out, "expected": want})
		t.Logf("%s %s valid=%v repaired=%v score=%d/%d %s calls=%v failure=%q", model, task.id, ok, fixed, correct, of, took.Round(time.Second), calls, rep.FailureReason)
	}
	t.Logf("SUMMARY %s: valid %d/%d, repaired %d, mean score %.4f", model, valid, done, repaired, sum/float64(done))
}
