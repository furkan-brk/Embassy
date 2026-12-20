package toolgate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/netguard"
)

var ctx = context.Background()

func wmsSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "dev", "embassy", "wms-sim", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// ── F-MCP-02 import ────────────────────────────────────────────────────────

func TestImport_WMSSimSpec(t *testing.T) {
	doc, rep, err := Import(wmsSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Tools) != 4 || len(rep.Tools) != 4 {
		t.Fatalf("tools = %v", rep.Tools)
	}
	if len(rep.Skipped) != 0 {
		t.Fatalf("unexpected skipped: %+v", rep.Skipped)
	}
}

func TestImport_SizeLimit(t *testing.T) {
	big := bytes.Repeat([]byte(" "), MaxSpecBytes+1)
	if _, _, err := Import(big); !errors.Is(err, ErrSpecTooLarge) {
		t.Fatalf("10 MiB + 1 accepted: %v", err)
	}
	// Exactly 10 MiB passes the size gate (and then fails as not-a-spec).
	exact := append([]byte(`{"openapi":"3.0.0","info":{"title":"x"},"paths":{}}`), bytes.Repeat([]byte(" "), MaxSpecBytes-51)...)
	if len(exact) != MaxSpecBytes {
		t.Fatalf("fixture is %d bytes", len(exact))
	}
	if _, _, err := Import(exact); errors.Is(err, ErrSpecTooLarge) {
		t.Fatal("exactly 10 MiB rejected as too large")
	}
	// Over the wire: a body of 10 MiB + 1 is rejected, not truncated.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(big) }))
	defer srv.Close()
	if _, err := Fetch(ctx, netguard.New([]string{"127.0.0.1/32"}), srv.URL, 0); !errors.Is(err, ErrSpecTooLarge) {
		t.Fatalf("fetch of 10 MiB + 1: %v", err)
	}
	// The guard applies to spec URLs too.
	if _, err := Fetch(ctx, netguard.New(nil), srv.URL, 0); err == nil {
		t.Fatal("spec fetch from loopback without an allow-list succeeded")
	}
	if _, _, err := Import([]byte("not a spec")); !errors.Is(err, ErrSpecInvalid) {
		t.Fatalf("garbage: %v", err)
	}
}

func TestImport_ReportsSkippedStructures(t *testing.T) {
	spec := `{"openapi":"3.1.0","info":{"title":"t","version":"1"},
	 "paths":{"/orders":{"post":{"operationId":"create_order","callbacks":{"done":{}},
	   "parameters":[{"name":"X-Tenant","in":"header","required":true,"schema":{"type":"string"}}],
	   "responses":{"200":{"description":"ok"}}}}},
	 "webhooks":{"orderShipped":{"post":{"responses":{"200":{"description":"ok"}}}}}}`
	_, rep, err := Import([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	var where []string
	for _, s := range rep.Skipped {
		where = append(where, s.Where)
	}
	got := strings.Join(where, "|")
	for _, want := range []string{"webhooks", "POST /orders callbacks", "POST /orders"} {
		if !strings.Contains(got, want) {
			t.Errorf("skipped %q missing from %q", want, got)
		}
	}
}

// ── F-MCP-03 catalogue ─────────────────────────────────────────────────────

type auditLog struct{ recs []embassyports.AuditRecord }

func (a *auditLog) fn(_ context.Context, r embassyports.AuditRecord) { a.recs = append(a.recs, r) }

func newCatalog(t *testing.T) (*Catalog, *auditLog, string) {
	t.Helper()
	dir := t.TempDir()
	a := &auditLog{}
	c, err := OpenCatalog(dir, a.fn)
	if err != nil {
		t.Fatal(err)
	}
	return c, a, dir
}

func TestCatalog_BootstrapClassifiesAndDeniesConfidential(t *testing.T) {
	c, a, dir := newCatalog(t)
	doc, _, _ := Import(wmsSpec(t))
	if d, err := c.Sync(ctx, doc, "op"); err != nil || d != nil {
		t.Fatalf("bootstrap: %v %v", d, err)
	}
	want := map[string]DataClass{"get_stock": ClassInternal, "list_shipments": ClassConfidential, "list_consignees": ClassConfidential}
	for name, class := range want {
		e, ok := c.Get(name)
		if !ok || e.DataClass != class {
			t.Fatalf("%s: %+v", name, e)
		}
		if e.AgentEnabled != (class != ClassConfidential) {
			t.Fatalf("%s agent_enabled = %v", name, e.AgentEnabled)
		}
	}
	if !c.AgentAllowed("get_stock") || c.AgentAllowed("list_consignees") || c.AgentAllowed("nope") {
		t.Fatal("AgentAllowed wrong")
	}
	// Confidential stays denied: enabling fails, also together with a class change to confidential.
	yes := true
	if _, err := c.Update(ctx, "list_consignees", "op", nil, &yes); !errors.Is(err, ErrConfidentialAgent) {
		t.Fatalf("enable confidential: %v", err)
	}
	conf := ClassConfidential
	if _, err := c.Update(ctx, "get_stock", "op", &conf, &yes); !errors.Is(err, ErrConfidentialAgent) {
		t.Fatalf("class->confidential + enable: %v", err)
	}
	bad := DataClass("secret")
	if _, err := c.Update(ctx, "get_stock", "op", &bad, nil); !errors.Is(err, ErrBadClass) {
		t.Fatalf("bad class: %v", err)
	}
	// Lowering the class (audited) lets the operator enable it.
	internal := ClassInternal
	e, err := c.Update(ctx, "list_shipments", "op", &internal, &yes)
	if err != nil || !e.AgentEnabled || e.ClassSource != "operator" {
		t.Fatalf("reclassify: %+v %v", e, err)
	}
	// Making an enabled tool confidential disables it.
	e, _ = c.Update(ctx, "get_stock", "op", &conf, nil)
	if e.AgentEnabled {
		t.Fatal("confidential tool left enabled")
	}
	// Persisted across reopen; audit has every decision.
	c2, err := OpenCatalog(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := c2.Get("list_shipments"); e.DataClass != ClassInternal || !e.AgentEnabled {
		t.Fatalf("not persisted: %+v", e)
	}
	if len(a.recs) < 3 || a.recs[0].EventType != EventToolsImported {
		t.Fatalf("audit: %+v", a.recs)
	}
}

func TestCatalog_ResyncDiffNeedsApproval(t *testing.T) {
	c, _, _ := newCatalog(t)
	doc, _, _ := Import(wmsSpec(t))
	_, _ = c.Sync(ctx, doc, "op")
	before, _ := c.Get("get_stock")

	// New spec: get_stock gains a parameter, list_consignees removed, ping added.
	next := &openapi.Doc{Tools: []openapi.Tool{}}
	for _, tl := range doc.Tools {
		switch tl.Name {
		case "list_consignees":
			continue
		case "get_stock":
			tl.InputSchema = map[string]any{"type": "object", "properties": map[string]any{"sku": map[string]any{"type": "string"}, "warehouse": map[string]any{"type": "string"}}}
		}
		next.Tools = append(next.Tools, tl)
	}
	next.Tools = append(next.Tools, openapi.Tool{Name: "ping", HTTPMethod: "GET", PathTemplate: "/ping", InputSchema: map[string]any{"type": "object"}})

	d, err := c.Sync(ctx, next, "op")
	if err != nil || d == nil || len(d.Changes) != 3 {
		t.Fatalf("diff: %+v %v", d, err)
	}
	// Not applied yet: the live entry is unchanged and removed/added tools are as before.
	if e, _ := c.Get("get_stock"); e.SchemaHash != before.SchemaHash {
		t.Fatal("resync applied without approval")
	}
	if _, ok := c.Get("ping"); ok {
		t.Fatal("added tool live without approval")
	}
	if _, ok := c.Get("list_consignees"); !ok {
		t.Fatal("removed tool gone without approval")
	}
	// The same spec again keeps the same pending diff.
	d2, _ := c.Sync(ctx, next, "op")
	if d2.ID != d.ID {
		t.Fatal("pending diff churned")
	}
	if err := c.ApproveResync(ctx, "wrong", "op"); !errors.Is(err, ErrDiffMismatch) {
		t.Fatalf("wrong id: %v", err)
	}
	if err := c.ApproveResync(ctx, d.ID, "op"); err != nil {
		t.Fatal(err)
	}
	if e, _ := c.Get("get_stock"); e.SchemaHash == before.SchemaHash || !e.AgentEnabled {
		t.Fatalf("changed tool: %+v", e)
	}
	if e, ok := c.Get("ping"); !ok || e.AgentEnabled {
		t.Fatalf("added tool must arrive disabled: %+v", e)
	}
	if _, ok := c.Get("list_consignees"); ok {
		t.Fatal("removed tool still live")
	}
	if c.Pending() != nil {
		t.Fatal("pending not cleared")
	}
	if err := c.ApproveResync(ctx, d.ID, "op"); !errors.Is(err, ErrNoPendingDiff) {
		t.Fatalf("double approve: %v", err)
	}
}

// ── F-MCP-04 executor ──────────────────────────────────────────────────────

func stockTool() openapi.Tool {
	return openapi.Tool{Name: "get_stock", HTTPMethod: "GET", PathTemplate: "/stock",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"sku": map[string]any{"type": "string"}}}}
}

func TestExecutor_CredentialTimeoutAndErrorCut(t *testing.T) {
	var gotAuth atomic.Value
	gotAuth.Store("")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth.Store(r.Header.Get("Authorization"))
		switch r.URL.Query().Get("sku") {
		case "slow":
			time.Sleep(1500 * time.Millisecond)
		case "fail":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write(bytes.Repeat([]byte("E"), 10_000))
			return
		case "redirect":
			http.Redirect(w, r, "/stock?sku=ok", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(`{"sku":"ok","qty":3}`))
	}))
	defer srv.Close()
	cred := Bearer("s3cret-token")
	ex := &Executor{BaseURL: srv.URL, Guard: netguard.New([]string{"127.0.0.1/32"}), Credential: cred, Timeout: time.Second}

	res, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "ok"})
	if err != nil || res.Status != 200 || gotAuth.Load() != "Bearer s3cret-token" {
		t.Fatalf("ok call: %+v %v auth=%q", res, err, gotAuth.Load())
	}
	res, err = ex.Call(ctx, stockTool(), map[string]any{"sku": "fail"})
	if err != nil || !res.IsError() || len(res.Body) != MaxErrorBodyText || !res.Truncated {
		t.Fatalf("error body: len=%d %v", len(res.Body), err)
	}
	if _, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "slow"}); !errors.Is(err, ErrUpstreamTimeout) {
		t.Fatalf("slow upstream: %v", err)
	}
	if _, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "redirect"}); !errors.Is(err, netguard.ErrRedirectBlocked) {
		t.Fatalf("redirect followed: %v", err)
	}
	// Private upstream without an allow-list is refused.
	ex2 := *ex
	ex2.Guard = netguard.New(nil)
	if _, err := ex2.Call(ctx, stockTool(), nil); err == nil {
		t.Fatal("loopback upstream reached without allow-list")
	}
	// The secret never shows in formatting or JSON.
	for _, s := range []string{fmt.Sprint(cred), fmt.Sprintf("%+v %#v", cred, ex), mustJSON(cred)} {
		if strings.Contains(s, "s3cret") {
			t.Fatalf("credential leaked: %s", s)
		}
	}
}

// Plan check: an upstream answering after 11 s fails with the DEFAULT 10 s timeout.
func TestExecutor_DefaultTimeoutIs10s(t *testing.T) {
	if testing.Short() {
		t.Skip("takes 10 s")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(11 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	ex := &Executor{BaseURL: srv.URL, Guard: netguard.New([]string{"127.0.0.1/32"})}
	start := time.Now()
	_, err := ex.Call(ctx, stockTool(), nil)
	if !errors.Is(err, ErrUpstreamTimeout) {
		t.Fatalf("err = %v", err)
	}
	if el := time.Since(start); el < 9*time.Second || el > 11*time.Second {
		t.Fatalf("timed out after %s, want ~10s", el)
	}
}

func TestTimeoutParsing(t *testing.T) {
	for in, want := range map[string]time.Duration{"": 10 * time.Second, "5s": 5 * time.Second, "15": 15 * time.Second,
		"2m": MaxTimeout, "0": DefaultTimeout} {
		got, err := ParseTimeout(in)
		if err != nil || got != want {
			t.Errorf("ParseTimeout(%q) = %s, %v; want %s", in, got, err, want)
		}
	}
	if _, err := ParseTimeout("soon"); err == nil {
		t.Error("bad timeout accepted")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestCredentialStore_SealedWithKeyring(t *testing.T) {
	dir := t.TempDir()
	v := keyring.Open(filepath.Join(dir, "keyring.seal"))
	if err := v.Create(ctx, []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	st, err := OpenCredentialStore(dir, KeyringCredentialKey(v))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put(ctx, "wms", NewCredential("X-Api-Key", "plain-secret-123")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, credentialFile))
	if len(raw) == 0 || bytes.Contains(raw, []byte("plain-secret-123")) {
		t.Fatal("credential on disk in plain text")
	}
	got, err := st.Get(ctx, "wms")
	if err != nil || got.Header != "X-Api-Key" || got.value != "plain-secret-123" {
		t.Fatalf("roundtrip: %v %v", got, err)
	}
	v.Lock()
	if _, err := st.Get(ctx, "wms"); !errors.Is(err, ErrNoCredentialKey) {
		t.Fatalf("locked vault still opens credentials: %v", err)
	}
	if _, err := (&CredentialStore{store: st.store}).Get(ctx, "wms"); !errors.Is(err, ErrNoCredentialKey) {
		t.Fatalf("no key: %v", err)
	}
}

// F-MCP-04: the executor sends the vault-sealed credential, and fails closed
// (no request, no env fallback) while the vault is locked.
func TestExecutor_UsesVaultCredentialAndFailsClosed(t *testing.T) {
	var calls atomic.Int32
	var gotKey atomic.Value
	gotKey.Store("")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		gotKey.Store(r.Header.Get("X-Api-Key") + "|" + r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	v := keyring.Open(filepath.Join(dir, "keyring.vault"))
	if err := v.Create(ctx, []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	st, _ := OpenCredentialStore(dir, KeyringCredentialKey(v))
	ex := &Executor{BaseURL: srv.URL, Guard: netguard.New([]string{"127.0.0.1/32"}), Timeout: time.Second,
		Credential: Bearer("env-fallback"), Credentials: st.Source("upstream")}
	// Nothing stored: the static (env) credential is used.
	if _, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "ok"}); err != nil || gotKey.Load() != "|Bearer env-fallback" {
		t.Fatalf("no stored credential: %v %q", err, gotKey.Load())
	}
	_ = st.Put(ctx, "upstream", NewCredential("X-Api-Key", "vault-secret"))
	if _, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "ok"}); err != nil || gotKey.Load() != "vault-secret|" {
		t.Fatalf("stored credential: %v %q", err, gotKey.Load())
	}
	v.Lock()
	before := calls.Load()
	if _, err := ex.Call(ctx, stockTool(), map[string]any{"sku": "ok"}); !errors.Is(err, ErrNoCredentialKey) || calls.Load() != before {
		t.Fatalf("locked vault: err=%v, upstream called=%v", err, calls.Load() != before)
	}
}

// ── F-MCP-05 test preview ──────────────────────────────────────────────────

func TestMask(t *testing.T) {
	in := `{"email":"ayse.yilmaz@example.com","phone":"+90 532 123 45 67","tckn":"12345678950",` +
		`"iban":"TR33 0006 1005 1978 6457 8413 26","card":"4111 1111 1111 1111","sku":"SKU-1001","qty":42}`
	out, n := Mask(in)
	for _, leak := range []string{"ayse.yilmaz", "532 123", "12345678950", "TR33", "4111"} {
		if strings.Contains(out, leak) {
			t.Errorf("%q not masked: %s", leak, out)
		}
	}
	if n < 5 || !strings.Contains(out, "SKU-1001") || !strings.Contains(out, `"qty":42`) {
		t.Fatalf("over/under masking (%d): %s", n, out)
	}
}

func TestTestTool_PreviewMaskedTruncatedNotPersisted(t *testing.T) {
	const sentinel = "sentinel-7f3a@leak.example"
	body := `{"rows":[` + strings.Repeat(`{"consignee":"`+sentinel+`","phone":"+90 532 123 45 67"},`, 200) + `{}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer srv.Close()

	c, a, dir := newCatalog(t)
	doc := &openapi.Doc{Tools: []openapi.Tool{
		stockTool(),
		{Name: "list_consignees", HTTPMethod: "GET", PathTemplate: "/consignees",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"consignee_id": map[string]any{"type": "string"}}}},
	}}
	_, _ = c.Sync(ctx, doc, "op")
	ex := &Executor{BaseURL: srv.URL, Guard: netguard.New([]string{"127.0.0.1/32"})}
	var recorded []string
	record := func(r TestRecord) {
		recorded = append(recorded, fmt.Sprintf("%s|%v|%d|%d|%s", r.Tool, r.OK, r.Bytes, r.Status, r.ArgHash))
	}

	if _, err := TestTool(ctx, c, ex, "list_consignees", nil, false, record); !errors.Is(err, ErrConfirmConfidential) {
		t.Fatalf("confidential without confirm: %v", err)
	}
	p, err := TestTool(ctx, c, ex, "list_consignees", nil, true, record)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Preview) > PreviewBytes || !p.Truncated || p.Masked == 0 || strings.Contains(p.Preview, sentinel) {
		t.Fatalf("preview: len=%d truncated=%v masked=%d", len(p.Preview), p.Truncated, p.Masked)
	}
	if !p.Called || p.Status != 200 || p.LatencyMs < 0 {
		t.Fatalf("preview meta: %+v", p)
	}
	if len(recorded) != 1 || recorded[0] != fmt.Sprintf("list_consignees|true|%d|200|%s", len(body), ArgHash(nil)) {
		t.Fatalf("record = %v", recorded)
	}
	// Nothing on disk and nothing in the audit carries the sentinel.
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			if raw, _ := os.ReadFile(path); bytes.Contains(raw, []byte("sentinel-7f3a")) {
				t.Errorf("sentinel persisted in %s", path)
			}
		}
		return nil
	})
	if strings.Contains(fmt.Sprintf("%+v", a.recs), "sentinel") {
		t.Fatal("sentinel in audit")
	}
	if _, err := TestTool(ctx, c, ex, "nope", nil, true, record); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown: %v", err)
	}
}
