package toolgate

import (
	"bytes"
	"context"
	"encoding/base64"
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

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/netguard"
)

// crmSpec is a second internal service (NFR-E5) with one personal-data
// operation and one plain one.
const crmSpec = `{"openapi":"3.0.3","info":{"title":"Nova CRM","version":"1"},
 "paths":{
  "/customers":{"get":{"operationId":"list_customers","description":"List customers",
    "parameters":[{"name":"email","in":"query","schema":{"type":"string"}}],
    "responses":{"200":{"description":"ok"}}}},
  "/segments":{"get":{"operationId":"list_segments","description":"List segments",
    "parameters":[{"name":"region","in":"query","required":true,"schema":{"type":"string"}}],
    "responses":{"200":{"description":"ok"}}}}}}`

type twoServices struct {
	g        *Gate
	audit    *auditLog
	dir      string
	crm      *httptest.Server
	crmCalls atomic.Int32
	crmAuth  atomic.Value
}

func newTwoServices(t *testing.T) *twoServices {
	t.Helper()
	ts := &twoServices{}
	ts.crm = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ts.crmCalls.Add(1)
		ts.crmAuth.Store(r.Header.Get("X-Api-Key"))
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `","region":"` + r.URL.Query().Get("region") + `"}`))
	}))
	t.Cleanup(ts.crm.Close)
	wms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"wms":"` + r.URL.Path + `"}`))
	}))
	t.Cleanup(wms.Close)

	c, a, dir := newCatalog(t)
	ts.audit, ts.dir = a, dir
	v := keyring.Open(filepath.Join(dir, "keyring.seal"))
	if err := v.Create(ctx, []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	creds, err := OpenCredentialStore(dir, KeyringCredentialKey(v))
	if err != nil {
		t.Fatal(err)
	}
	guard := netguard.New([]string{"127.0.0.1/32"}).WithStrictAllowList().WithoutRedirects()
	ts.g = &Gate{ServiceID: DefaultService, Catalog: c, Guard: guard, Creds: creds, Audit: a.fn,
		Exec: &Executor{BaseURL: wms.URL, Guard: guard}}
	if _, _, err := ts.g.Bootstrap(ctx, wmsSpec(t), "node-start"); err != nil {
		t.Fatal(err)
	}
	return ts
}

func (ts *twoServices) preview(t *testing.T, extra map[string]any) map[string]any {
	t.Helper()
	req := map[string]any{"spec": crmSpec, "base_uri": ts.crm.URL, "service_id": "crm"}
	for k, v := range extra {
		req[k] = v
	}
	out, err := ts.g.ImportService(ctx, "op", req)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// UC-03: a new service is previewed (nothing written), then only the
// selected operations are imported with the operator's classes; the start
// service is untouched and Confidential stays blocked.
func TestGate_ImportPreviewThenSelectiveConfirm(t *testing.T) {
	ts := newTwoServices(t)
	before := len(ts.g.Catalog.Entries("", nil))
	raw0, _ := os.ReadFile(filepath.Join(ts.dir, catalogFileName))

	out := ts.preview(t, nil)
	if out["mode"] != "import" || out["preview_id"] == "" {
		t.Fatalf("preview = %+v", out)
	}
	ops := out["operations"].([]map[string]any)
	if len(ops) != 2 || ops[0]["name"] != "crm__list_customers" || ops[0]["suggested_class"] != ClassConfidential {
		t.Fatalf("operations = %+v", ops)
	}
	raw1, _ := os.ReadFile(filepath.Join(ts.dir, catalogFileName))
	if !bytes.Equal(raw0, raw1) || len(ts.g.Catalog.Entries("", nil)) != before {
		t.Fatal("the preview changed the catalogue")
	}
	if _, ok := ts.g.Catalog.Service("crm"); ok {
		t.Fatal("the preview registered the service")
	}

	// Selecting an operation that is not in the spec fails and keeps the preview.
	pid := out["preview_id"]
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": pid,
		"operations": []any{"crm__nope"}}); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown op: %v", err)
	}
	res, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": pid,
		"operations": []any{"crm__list_customers"},
		"classes":    map[string]any{"crm__list_customers": "confidential"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(res["applied"]); got != "[crm__list_customers]" || fmt.Sprint(res["blocked"]) != "[crm__list_customers]" {
		t.Fatalf("confirm = %+v", res)
	}
	if _, ok := ts.g.Catalog.Get("crm__list_segments"); ok {
		t.Fatal("unselected operation imported")
	}
	e, _ := ts.g.Catalog.Get("crm__list_customers")
	if e.Service != "crm" || e.AgentEnabled || e.ClassSource != "operator" {
		t.Fatalf("entry = %+v", e)
	}
	if len(ts.g.Catalog.Entries("", nil)) != before+1 {
		t.Fatal("start service changed by the import")
	}
	// The preview is single-use.
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": pid}); !errors.Is(err, ErrPreviewNotFound) {
		t.Fatalf("reused preview: %v", err)
	}
	// TOOLS_IMPORTED with spec hash and count (UC-03 POST-3).
	found := false
	for _, r := range ts.audit.recs {
		if r.EventType == EventToolsImported && r.PayloadRefs["service"] == "crm" {
			found = r.PayloadRefs["count"] == "1" && strings.HasPrefix(r.PayloadRefs["spec_hash"], "sha256:")
		}
	}
	if !found {
		t.Fatalf("TOOLS_IMPORTED missing: %+v", ts.audit.recs)
	}
	// Importing the same id again is a resync (pending diff), not a second import.
	again, err := ts.g.ImportService(ctx, "op", map[string]any{"spec": crmSpec, "service_id": "crm"})
	if err != nil || again["mode"] != "resync" {
		t.Fatalf("re-import = %+v, %v", again, err)
	}
}

// NFR-E5: resyncing one service never reports the other's tools as removed,
// a description change is a change, and the diff is approved per service.
func TestGate_ResyncIsPerServiceAndSeesDescriptions(t *testing.T) {
	ts := newTwoServices(t)
	out := ts.preview(t, nil)
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": out["preview_id"]}); err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(crmSpec, `"List segments"`, `"List customer segments"`, 1)
	res, err := ts.g.ImportService(ctx, "op", map[string]any{"spec": changed, "service_id": "crm"})
	if err != nil {
		t.Fatal(err)
	}
	d := res["pending"].(*Diff)
	if d == nil || d.Service != "crm" || len(d.Changes) != 1 || d.Changes[0].Kind != "changed" ||
		fmt.Sprint(d.Changes[0].Fields) != "[description]" {
		t.Fatalf("diff = %+v", d)
	}
	if ts.g.Catalog.PendingFor(DefaultService) != nil {
		t.Fatal("the start service got a pending diff")
	}
	// Approving under the wrong service fails; under its own it applies.
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"diff_id": d.ID}); !errors.Is(err, ErrNoPendingDiff) {
		t.Fatalf("approve as start service: %v", err)
	}
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"diff_id": d.ID, "service_id": "crm"}); err != nil {
		t.Fatal(err)
	}
	if e, _ := ts.g.Catalog.Get("crm__list_segments"); e.Def.Description != "List customer segments" {
		t.Fatalf("description not applied: %+v", e.Def)
	}
	var resynced bool
	for _, r := range ts.audit.recs {
		resynced = resynced || (r.EventType == EventToolsResynced && r.PayloadRefs["service"] == "crm" && r.PayloadRefs["changed"] == "1")
	}
	if !resynced {
		t.Fatal("TOOLS_RESYNCED missing")
	}
	// A file-imported service has no spec URL to resync from.
	if _, err := ts.g.ResyncService(ctx, "op", "crm"); !errors.Is(err, ErrNoSpecSource) {
		t.Fatalf("resync without spec url: %v", err)
	}
	if _, err := ts.g.ResyncService(ctx, "op", "ghost"); !errors.Is(err, ErrUnknownService) {
		t.Fatalf("unknown service: %v", err)
	}
}

// UC-03 3.0.E1/E2/E3: too-large file, a base URL outside the allow-list and
// a parser error with its line.
func TestGate_ImportRefusals(t *testing.T) {
	ts := newTwoServices(t)
	big := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte(" "), MaxSpecBytes+1))
	if _, err := ts.g.ImportService(ctx, "op", map[string]any{"spec_base64": big, "base_uri": ts.crm.URL}); !errors.Is(err, ErrSpecTooLarge) {
		t.Fatalf("10 MiB + 1 file: %v", err)
	}
	for _, base := range []string{"http://169.254.169.254", "http://10.9.9.9:8080", "http://93.184.216.34"} {
		_, err := ts.g.ImportService(ctx, "op", map[string]any{"spec": crmSpec, "base_uri": base, "service_id": "x"})
		if !errors.Is(err, embassyports.ErrSSRFBlocked) {
			t.Errorf("base %s: %v", base, err)
		}
	}
	broken := "{\n  \"openapi\": \"3.0.0\",\n  \"paths\": {\n    \"/a\": oops\n  }\n}"
	_, err := ts.g.ImportService(ctx, "op", map[string]any{"spec": broken, "base_uri": ts.crm.URL})
	if !errors.Is(err, embassyports.ErrSpecParse) || !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("parse error: %v", err)
	}
	if _, err := ts.g.ImportService(ctx, "op", map[string]any{"base_uri": ts.crm.URL}); !errors.Is(err, ErrSpecMissing) {
		t.Fatalf("no spec: %v", err)
	}
	if _, err := ts.g.ImportService(ctx, "op", map[string]any{"spec": crmSpec, "base_uri": ts.crm.URL,
		"service_id": "Bad ID"}); !errors.Is(err, ErrBadServiceID) {
		t.Fatalf("bad id: %v", err)
	}
}

// F-MCP-04 per service: the sealed credential reaches only its service and
// never appears in an answer, the catalogue file or the audit.
func TestGate_ServiceAuthIsPerServiceAndWriteOnly(t *testing.T) {
	ts := newTwoServices(t)
	out := ts.preview(t, nil)
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": out["preview_id"],
		"auth": map[string]any{"kind": "header", "header": "X-Api-Key", "value": "crm-secret-42"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.g.Execute(ctx, "crm__list_segments", map[string]any{"region": "marmara"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ts.crmAuth.Load().(string); got != "crm-secret-42" {
		t.Fatalf("crm credential = %q", got)
	}
	// The start service does not get the crm credential.
	if c, _ := ts.g.Creds.Get(ctx, DefaultService); !c.Empty() {
		t.Fatal("credential leaked to the start service")
	}
	list, _ := ts.g.ListTools(ctx, "", "")
	raw, _ := json.Marshal(list)
	file, _ := os.ReadFile(filepath.Join(ts.dir, catalogFileName))
	for where, b := range map[string][]byte{"list": raw, "catalogue": file, "audit": []byte(fmt.Sprintf("%+v", ts.audit.recs))} {
		if bytes.Contains(b, []byte("crm-secret-42")) {
			t.Errorf("secret visible in %s", where)
		}
	}
	if !bytes.Contains(raw, []byte(`"kind":"header"`)) {
		t.Fatalf("auth kind missing from the service list: %s", raw)
	}
	for _, bad := range []map[string]any{{"kind": "header", "value": "v"}, {"kind": "basic", "value": "nocolon"},
		{"kind": "magic", "value": "v"}, {"kind": "bearer"}} {
		if _, err := ts.g.SetServiceAuth(ctx, "op", "crm", bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if _, err := ts.g.SetServiceAuth(ctx, "op", "ghost", map[string]any{"kind": "none"}); !errors.Is(err, ErrUnknownService) {
		t.Fatalf("unknown service: %v", err)
	}
}

// UC-04 4.0.E1: arguments that break the schema are reported and the
// upstream is never called; a good call reports status and latency.
func TestGate_TestToolValidatesArgsFirst(t *testing.T) {
	ts := newTwoServices(t)
	out := ts.preview(t, nil)
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": out["preview_id"]}); err != nil {
		t.Fatal(err)
	}
	res, err := ts.g.TestTool(ctx, "op", "crm__list_segments", map[string]any{"args": map[string]any{"region": 7}})
	if err != nil {
		t.Fatal(err)
	}
	if res["called"] != false || res["invalid_args"] == nil || ts.crmCalls.Load() != 0 {
		t.Fatalf("invalid args reached the upstream: %+v (calls=%d)", res, ts.crmCalls.Load())
	}
	if _, err := ts.g.TestTool(ctx, "op", "crm__list_segments", map[string]any{"args": map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if ts.crmCalls.Load() != 0 {
		t.Fatal("missing required argument reached the upstream")
	}
	res, err = ts.g.TestTool(ctx, "op", "crm__list_segments", map[string]any{"args": map[string]any{"region": "ege"}})
	if err != nil || res["status"] != 200 || res["called"] != true || ts.crmCalls.Load() != 1 {
		t.Fatalf("good call: %+v %v", res, err)
	}
	var tested *embassyports.AuditRecord
	for i := range ts.audit.recs {
		if ts.audit.recs[i].EventType == EventToolTested {
			tested = &ts.audit.recs[i]
		}
	}
	if tested == nil || tested.PayloadRefs["status"] != "200" || tested.PayloadRefs["arg_hash"] != ArgHash(map[string]any{"region": "ege"}) ||
		tested.PayloadRefs["latency_ms"] == "" {
		t.Fatalf("TOOL_TESTED = %+v", tested)
	}
	if strings.Contains(fmt.Sprint(tested.PayloadRefs), "ege") {
		t.Fatal("argument value in the audit")
	}
}

// Version-1 catalogue files belong to the start service after the upgrade.
func TestCatalog_MigratesVersion1(t *testing.T) {
	dir := t.TempDir()
	v1 := `{"version":1,"entries":{"get_stock":{"name":"get_stock","data_class":"internal","class_source":"auto",
	 "agent_enabled":true,"schema_hash":"h","def":{"Name":"get_stock","HTTPMethod":"GET","PathTemplate":"/stock"}}},
	 "pending":{"id":"abc","changes":[{"name":"x","kind":"added"}],"created_at":1,"defs":{}}}`
	if err := os.WriteFile(filepath.Join(dir, catalogFileName), []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := OpenCatalog(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := c.Get("get_stock"); !ok || e.Service != DefaultService || !c.AgentAllowed("get_stock") {
		t.Fatalf("entry = %+v", e)
	}
	if p := c.Pending(); p == nil || p.ID != "abc" || p.Service != DefaultService {
		t.Fatalf("pending = %+v", p)
	}
	if _, ok := c.Service(DefaultService); !ok {
		t.Fatal("start service record missing")
	}
}

// ── F-MCP-07 IMCPToolCaller ────────────────────────────────────────────────

type scopeFunc func(embassyports.CallerContext, string) embassyports.ScopeDecision

func (f scopeFunc) IsToolInScope(_ context.Context, c embassyports.CallerContext, tool string) (embassyports.ScopeDecision, error) {
	return f(c, tool), nil
}

func TestCaller_ScopeTraceAndAllowList(t *testing.T) {
	ts := newTwoServices(t)
	out := ts.preview(t, nil)
	if _, err := ts.g.ConfirmImport(ctx, "op", map[string]any{"preview_id": out["preview_id"]}); err != nil {
		t.Fatal(err)
	}
	c := &Caller{Gate: ts.g,
		Scope: scopeFunc(func(cc embassyports.CallerContext, tool string) embassyports.ScopeDecision {
			if cc.RunID == "run-1" && tool == "crm__list_segments" {
				return embassyports.ScopeDecision{InScope: true}
			}
			return embassyports.ScopeDecision{Reason: "not on the allow-list"}
		}),
		Assignments: func(_ context.Context, id string) ([]string, string, error) {
			switch id {
			case "1":
				return []string{"crm__list_segments", "crm__list_customers"}, "agr-1", nil
			case "2":
				return nil, "agr-2", nil
			}
			return nil, "", embassyports.ErrAssignmentNotFound
		}}

	// Out of scope: denied, nothing called.
	if _, err := c.CallTool(ctx, "run-2", "crm__list_segments", json.RawMessage(`{"region":"ege"}`)); !errors.Is(err, embassyports.ErrToolDenied) {
		t.Fatalf("out of scope: %v", err)
	}
	if ts.crmCalls.Load() != 0 {
		t.Fatal("denied call reached the upstream")
	}
	res, err := c.CallTool(ctx, "run-1", "crm__list_segments", json.RawMessage(`{"region":"ege"}`))
	if err != nil {
		t.Fatal(err)
	}
	text := ContentText(res)
	tr := res.Trace
	if res.IsError || !strings.Contains(text, "ege") || tr.Tool != "crm__list_segments" ||
		tr.ArgHash != digest([]byte(`{"region":"ege"}`)) || tr.ResultDigest != digest([]byte(text)) ||
		tr.Bytes != len(text) || tr.Ms < 0 || tr.Err != "" {
		t.Fatalf("result = %+v, text %q", res, text)
	}

	// ListAllowedTools: allow-list ∩ agent-enabled (Confidential excluded);
	// an agreement with an empty list gets nothing; unknown → typed error.
	tools, err := c.ListAllowedTools(ctx, "1")
	if err != nil || len(tools) != 1 || tools[0].Name != "crm__list_segments" {
		t.Fatalf("allowed(1) = %+v %v", tools, err)
	}
	if tools, _ := c.ListAllowedTools(ctx, "2"); len(tools) != 0 {
		t.Fatalf("empty allow-list got tools: %+v", tools)
	}
	if _, err := c.ListAllowedTools(ctx, "9"); !errors.Is(err, embassyports.ErrAssignmentNotFound) {
		t.Fatalf("unknown assignment: %v", err)
	}
	// No verifier: refuse, never fall open.
	if _, err := (&Caller{Gate: ts.g}).CallTool(ctx, "run-1", "crm__list_segments", nil); !errors.Is(err, embassyports.ErrToolDenied) {
		t.Fatalf("nil scope: %v", err)
	}
}

func TestCaller_TypedSSRFAndTimeout(t *testing.T) {
	c, _, _ := newCatalog(t)
	doc := &openapi.Doc{Tools: []openapi.Tool{stockTool()}}
	if _, err := c.Sync(ctx, doc, "op"); err != nil {
		t.Fatal(err)
	}
	g := &Gate{ServiceID: DefaultService, Catalog: c, Guard: netguard.New(nil).WithStrictAllowList(),
		Exec: &Executor{BaseURL: "http://169.254.169.254", Guard: netguard.New(nil).WithStrictAllowList()}}
	allow := scopeFunc(func(embassyports.CallerContext, string) embassyports.ScopeDecision {
		return embassyports.ScopeDecision{InScope: true}
	})
	res, err := (&Caller{Gate: g, Scope: allow}).CallTool(ctx, "r", "get_stock", nil)
	if !errors.Is(err, embassyports.ErrSSRFBlocked) || res.Trace.Err != "ssrf_blocked" {
		t.Fatalf("ssrf: %+v %v", res.Trace, err)
	}
}

// AdminPort is the typed IMCPAdminService over the same gate.
func TestAdminPort_ImportListClassify(t *testing.T) {
	ts := newTwoServices(t)
	p := &AdminPort{Gate: ts.g}
	res, err := p.ImportOpenAPISpec(ctx, embassyports.SpecSource{Body: []byte(crmSpec)}, ts.crm.URL,
		embassyports.ServiceAuth{Kind: "bearer", SecretRef: "keyring:tool-credentials/nova-crm"})
	if err != nil || len(res.Added) != 2 {
		t.Fatalf("import = %+v %v", res, err)
	}
	q := true
	list, err := p.ListTools(ctx, embassyports.ToolFilter{AgentAllowed: &q, Query: "segment"})
	if err != nil || len(list) != 1 || list[0].Name != "nova-crm__list_segments" {
		t.Fatalf("list = %+v %v", list, err)
	}
	if _, err := p.ClassifyTool(ctx, "nova-crm__list_customers", embassyports.DataConfidential, true); !errors.Is(err, embassyports.ErrToolNotAllowed) {
		t.Fatalf("confidential + agent: %v", err)
	}
	if _, err := p.ClassifyTool(ctx, "ghost", embassyports.DataInternal, false); !errors.Is(err, embassyports.ErrToolNotFound) {
		t.Fatalf("unknown tool: %v", err)
	}
	tr, err := p.TestTool(ctx, "nova-crm__list_segments", json.RawMessage(`{"region":"ege"}`))
	if err != nil || tr.Status != 200 || tr.Preview == "" {
		t.Fatalf("test = %+v %v", tr, err)
	}
	var ae *ArgsError
	if _, err := p.TestTool(ctx, "nova-crm__list_segments", json.RawMessage(`{}`)); !errors.As(err, &ae) {
		t.Fatalf("missing arg: %v", err)
	}
}

// FR-M7 for generic MCP clients: a /mcp call has no run, so its trace goes to
// the audit as TOOL_CALLED — digests only.
func TestGate_ExternalCallIsAuditedByDigest(t *testing.T) {
	ts := newTwoServices(t)
	res, err := ts.g.Call(ctx, "get_stock", map[string]any{"sku": "SKU-secret-1"})
	if err != nil || res.IsError {
		t.Fatalf("call: %+v %v", res, err)
	}
	var rec *embassyports.AuditRecord
	for i := range ts.audit.recs {
		if ts.audit.recs[i].EventType == EventToolCalled {
			rec = &ts.audit.recs[i]
		}
	}
	if rec == nil || rec.PayloadRefs["tool"] != "get_stock" || rec.PayloadRefs["arg_hash"] != ArgHash(map[string]any{"sku": "SKU-secret-1"}) ||
		rec.PayloadRefs["result_digest"] != digest([]byte(res.Content[0].Text)) {
		t.Fatalf("TOOL_CALLED = %+v", rec)
	}
	if strings.Contains(fmt.Sprint(ts.audit.recs), "SKU-secret-1") {
		t.Fatal("argument value in the audit")
	}
	if res, _ := ts.g.Call(ctx, "nope", nil); !res.IsError {
		t.Fatal("unknown tool answered")
	}
}
