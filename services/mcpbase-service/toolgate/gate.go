// Joins catalogue, credentials and executor: import, approve, resync and
// call.

package toolgate

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
)

// DiscoverRequest is what the operator asks the pathfinder to scan
// (IMCPAdminService.DiscoverServices): ranges inside ALLOWED_TOOL_CIDRS and,
// optionally, the local container runtime. Empty CIDRs = the configured ones.
type DiscoverRequest struct {
	CIDRs  []string
	Docker bool
}

// Gate is the node's tool layer wired together: the catalogue decides what
// agents may call, one executor per service makes the call, Import/Resync
// feed the catalogue.
type Gate struct {
	// ServiceID is the service the node starts with (UPSTREAM_BASE_URL).
	ServiceID string
	Catalog   *Catalog
	// Exec is the start service's executor and the template (guard, timeout,
	// body cap) for the executors of imported services.
	Exec  *Executor
	Guard *netguard.Guard
	// Creds seals per-service credentials (F-MCP-04); nil = env only.
	Creds *CredentialStore
	// SpecSource re-reads the start service's spec for a resync.
	SpecSource func(ctx context.Context) ([]byte, error)
	// Discover backs DiscoverServices (pathfinder); nil = not available here.
	Discover func(ctx context.Context, req DiscoverRequest) ([]embassyports.CandidateSpec, error)
	// Audit records tool-layer events (TOOL_TESTED, TOOL_CALLED,
	// SERVICE_AUTH_SET) with value-free refs.
	Audit AuditFunc

	mu       sync.Mutex
	lastRep  *ImportReport
	previews map[string]*importPreview
	execs    map[string]*Executor
}

type importPreview struct {
	svc     Service
	doc     *openapi.Doc
	report  ImportReport
	diff    *Diff
	created time.Time
}

const (
	previewTTL = 30 * time.Minute
	maxPreview = 16
)

// ErrPreviewNotFound: the import preview expired or never existed.
var ErrPreviewNotFound = newPortError("toolgate: import preview not found or expired; import the spec again", embassyports.ErrNotFound)

// ErrNoSpecSource: a resync needs a spec URL (the service was imported from
// a file or inline text: import the new file instead).
var ErrNoSpecSource = errors.New("toolgate: this service has no spec URL; import the new spec with its service_id")

func (g *Gate) record(ctx context.Context, event, actor string, refs map[string]string) {
	if g.Audit != nil {
		g.Audit(ctx, embassyports.AuditRecord{EventType: event, Actor: actor, PayloadRefs: refs})
	}
}

func (g *Gate) startService(specHash string) Service {
	base := ""
	if g.Exec != nil {
		base = g.Exec.BaseURL
	}
	return Service{ID: g.ServiceID, BaseURI: base, SpecHash: specHash}
}

// Bootstrap imports raw (the spec the node started with) into the catalogue:
// the first run fills it, later runs record a pending diff when the spec changed.
func (g *Gate) Bootstrap(ctx context.Context, raw []byte, actor string) (ImportReport, *Diff, error) {
	doc, rep, err := Import(raw)
	if err != nil {
		return ImportReport{}, nil, err
	}
	d, err := g.Catalog.SyncService(ctx, g.startService(SpecHash(raw)), doc, actor)
	g.mu.Lock()
	g.lastRep = &rep
	g.mu.Unlock()
	return rep, d, err
}

// ExecutorFor returns the executor of service: the start service's own, or
// one built from the service record (base URL, sealed credential) on the
// start executor's guard, timeout and body cap.
func (g *Gate) ExecutorFor(service string) (*Executor, error) {
	if service == g.ServiceID || service == "" {
		if g.Exec == nil {
			return nil, ErrUnknownService
		}
		return g.Exec, nil
	}
	svc, ok := g.Catalog.Service(service)
	if !ok || svc.BaseURI == "" {
		return nil, fmt.Errorf("%w: %s", ErrUnknownService, service)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if ex, ok := g.execs[service]; ok && ex.BaseURL == svc.BaseURI {
		return ex, nil
	}
	ex := &Executor{BaseURL: svc.BaseURI, Guard: g.Guard}
	if g.Exec != nil {
		ex.Guard, ex.Timeout, ex.MaxBody, ex.Client = g.Exec.Guard, g.Exec.Timeout, g.Exec.MaxBody, g.Exec.Client
	}
	if g.Creds != nil {
		ex.Credentials = g.Creds.Source(service)
	}
	if g.execs == nil {
		g.execs = map[string]*Executor{}
	}
	g.execs[service] = ex
	return ex, nil
}

// AgentTools are the MCP tools agents see: enabled, non-Confidential entries.
func (g *Gate) AgentTools() []mcp.Tool {
	enabled := true
	entries := g.Catalog.Entries("", &enabled)
	out := make([]mcp.Tool, 0, len(entries))
	for _, e := range entries {
		if e.DataClass == ClassConfidential {
			continue
		}
		out = append(out, mcpTool(e))
	}
	return out
}

func mcpTool(e Entry) mcp.Tool {
	schema, err := json.Marshal(e.Def.InputSchema)
	if err != nil || len(e.Def.InputSchema) == 0 {
		schema = json.RawMessage(`{"type":"object","properties":{}}`)
	}
	desc := e.Def.Description
	if desc == "" {
		desc = e.Def.HTTPMethod + " " + e.Def.PathTemplate
	}
	return mcp.Tool{Name: e.Name, Description: desc, InputSchema: schema}
}

// Execute runs one agent-enabled tool on its service's executor. Errors are
// typed: ErrUnknownTool, ErrToolDisabled, ErrSSRFBlocked,
// ErrUpstreamTimeout, ErrUpstreamFailed.
func (g *Gate) Execute(ctx context.Context, name string, args map[string]any) (Result, error) {
	e, err := g.Catalog.AgentEntry(name)
	if err != nil {
		return Result{}, err
	}
	ex, err := g.ExecutorFor(e.Service)
	if err != nil {
		return Result{}, err
	}
	return ex.Call(ctx, e.Def, args)
}

// ResultText renders a Result as the tool_result text agents see.
func ResultText(res Result) string {
	text := string(res.Body)
	if res.IsError() {
		text = fmt.Sprintf("HTTP %d\n%s", res.Status, text)
	}
	if res.Truncated {
		text += "\n[truncated]"
	}
	return text
}

// Call runs a tool call that arrives on /mcp (generic MCP clients): only
// enabled, non-Confidential tools. With no run around it, the call's trace
// goes to the audit log as TOOL_CALLED — digests only, never values (FR-M7).
func (g *Gate) Call(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	start := time.Now()
	res, err := g.Execute(ctx, name, args)
	var (
		text  string
		isErr bool
	)
	switch {
	case errors.Is(err, ErrUnknownTool):
		text, isErr = "unknown tool: "+name, true
	case errors.Is(err, ErrToolDisabled):
		text, isErr = "tool "+name+" is not enabled for agents on this node", true
	case err != nil:
		text, isErr = err.Error(), true
	default:
		text, isErr = ResultText(res), res.IsError()
	}
	tr := Trace(name, ArgHash(args), text, time.Since(start), err, res)
	g.record(ctx, EventToolCalled, "mcp", map[string]string{"tool": name, "arg_hash": tr.ArgHash,
		"result_digest": tr.ResultDigest, "bytes": fmt.Sprint(tr.Bytes), "ms": fmt.Sprint(tr.Ms), "err": tr.Err})
	return mcp.TextResult(text, isErr), nil
}

// ── gateway.MCPAdminPort (dashboard /api/v1/mcp/*) ─────────────────────────

// ImportService handles "Import OpenAPI spec" (UC-03). The source is
// {spec} (inline text), {spec_base64} (an uploaded file) or {spec_url}
// (fetched through the SSRF guard), ≤ 10 MiB.
//
//   - A NEW service ({service_id?, base_uri}) is only previewed: the
//     answer lists the operations with their suggested class and a
//     preview_id; nothing changes until ConfirmImport.
//   - An EXISTING service id (or no base_uri: the start service) is a
//     resync: the difference is recorded as a pending diff for approval.
func (g *Gate) ImportService(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	raw, specURL, err := g.specFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	doc, rep, err := Import(raw)
	if err != nil {
		return nil, err
	}
	base := strings.TrimRight(strings.TrimSpace(str(req["base_uri"])), "/")
	id := strings.TrimSpace(str(req["service_id"]))
	if id == "" {
		if base == "" {
			id = g.ServiceID
		} else {
			id = slug(doc.Title)
		}
	}
	if !ValidServiceID(id) {
		return nil, ErrBadServiceID
	}
	specHash := SpecHash(raw)
	if cur, ok := g.Catalog.Service(id); ok || (id == g.ServiceID && len(g.Catalog.Entries("", nil)) > 0 && base == "") {
		if !ok {
			cur = g.startService(specHash)
		}
		if base != "" && cur.BaseURI != "" && base != cur.BaseURI {
			return nil, fmt.Errorf("%w: base_uri differs from the imported service (%s)", ErrServiceExists, cur.BaseURI)
		}
		cur.SpecHash = specHash
		if specURL != "" {
			cur.SpecURL = specURL
		}
		d, err := g.Catalog.SyncService(ctx, cur, doc, actor)
		if err != nil {
			return nil, err
		}
		g.setReport(rep)
		return map[string]any{"mode": "resync", "service_id": id, "report": rep, "pending": d}, nil
	}

	svc := Service{ID: id, Title: doc.Title, BaseURI: base, SpecURL: specURL, SpecHash: specHash, Prefixed: true}
	if id == g.ServiceID {
		svc.Prefixed = false
		if svc.BaseURI == "" {
			svc.BaseURI = g.startService("").BaseURI
		}
	}
	if svc.BaseURI == "" {
		return nil, errors.New("toolgate: base_uri is required for a new service")
	}
	if err := g.checkBase(svc.BaseURI); err != nil {
		return nil, err
	}
	d := g.Catalog.PreviewImport(svc, doc)
	pid := g.storePreview(&importPreview{svc: svc, doc: doc, report: rep, diff: d})
	g.setReport(rep)
	ops := make([]map[string]any, 0, len(d.Changes))
	for _, ch := range d.Changes {
		def := d.Defs[ch.Name]
		ops = append(ops, map[string]any{"name": ch.Name, "method": def.HTTPMethod, "path": def.PathTemplate,
			"description": def.Description, "input_schema": def.InputSchema, "suggested_class": ch.DataClass})
	}
	return map[string]any{"mode": "import", "service_id": id, "preview_id": pid, "base_uri": svc.BaseURI,
		"spec_hash": specHash, "report": rep, "operations": ops}, nil
}

// ConfirmImport either applies an import preview {preview_id, operations?,
// classes?, auth?} — only the selected operations, with the operator's
// classes; Confidential tools are blocked for agents — or approves a
// pending resync {diff_id, service_id?}.
func (g *Gate) ConfirmImport(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	if pid := strings.TrimSpace(str(req["preview_id"])); pid != "" {
		p, err := g.takePreview(pid)
		if err != nil {
			return nil, err
		}
		classes := map[string]DataClass{}
		if m, ok := req["classes"].(map[string]any); ok {
			for k, v := range m {
				classes[k] = DataClass(strings.ToLower(strings.TrimSpace(str(v))))
			}
		}
		applied, err := g.Catalog.ApplyImport(ctx, p.svc, p.doc, strSlice(req["operations"]), classes, actor)
		if err != nil {
			g.restorePreview(pid, p)
			return nil, err
		}
		out := map[string]any{"service_id": applied.Service, "applied": applied.Added, "blocked": applied.Blocked,
			"tools": len(g.Catalog.Entries("", nil))}
		if a, ok := req["auth"].(map[string]any); ok {
			if _, err := g.SetServiceAuth(ctx, actor, applied.Service, a); err != nil {
				out["auth_error"] = err.Error()
			}
		}
		return out, nil
	}
	id := strings.TrimSpace(str(req["diff_id"]))
	service := strings.TrimSpace(str(req["service_id"]))
	if service == "" {
		service = g.ServiceID
	}
	if err := g.Catalog.ApproveServiceResync(ctx, service, id, actor); err != nil {
		return nil, err
	}
	return map[string]any{"service_id": service, "applied": id, "tools": len(g.Catalog.Entries("", nil))}, nil
}

// DiscoverServices runs the pathfinder over {cidrs?, use_docker?}; it only
// proposes candidates (FR-M2), it never imports.
func (g *Gate) DiscoverServices(ctx context.Context, _ string, req map[string]any) (map[string]any, error) {
	if g.Discover == nil {
		return nil, errors.New("toolgate: discovery is not enabled on this node")
	}
	docker, _ := req["use_docker"].(bool)
	res, err := g.Discover(ctx, DiscoverRequest{CIDRs: strSlice(req["cidrs"]), Docker: docker})
	if err != nil {
		return nil, err
	}
	if res == nil {
		res = []embassyports.CandidateSpec{}
	}
	return map[string]any{"candidates": res}, nil
}

// ResyncService re-reads a service's spec and returns the pending diff
// (nil = no change): the start service from its configured source, an
// imported one from its spec URL.
func (g *Gate) ResyncService(ctx context.Context, actor, serviceID string) (map[string]any, error) {
	var (
		raw []byte
		err error
		svc Service
	)
	switch cur, ok := g.Catalog.Service(serviceID); {
	case serviceID == g.ServiceID:
		if g.SpecSource == nil {
			return nil, errors.New("toolgate: no spec source configured for resync")
		}
		if raw, err = g.SpecSource(ctx); err != nil {
			return nil, err
		}
		svc = g.startService(SpecHash(raw))
	case !ok:
		return nil, fmt.Errorf("%w: %s", ErrUnknownService, serviceID)
	case cur.SpecURL == "":
		return nil, ErrNoSpecSource
	default:
		if raw, err = Fetch(ctx, g.Guard, cur.SpecURL, 0); err != nil {
			return nil, err
		}
		svc = cur
		svc.SpecHash = SpecHash(raw)
	}
	doc, rep, err := Import(raw)
	if err != nil {
		return nil, err
	}
	d, err := g.Catalog.SyncService(ctx, svc, doc, actor)
	if err != nil {
		return nil, err
	}
	g.setReport(rep)
	return map[string]any{"service_id": serviceID, "report": rep, "pending": d}, nil
}

// ListTools lists the catalogue; class "" = all, agent "true"/"false"/"" =
// filter. The answer carries the services (no secrets) and pending resyncs.
func (g *Gate) ListTools(_ context.Context, dataClass, agentAllowed string) (map[string]any, error) {
	class := DataClass(strings.ToLower(strings.TrimSpace(dataClass)))
	if class != "" && !class.Valid() {
		return nil, ErrBadClass
	}
	var agent *bool
	switch strings.ToLower(strings.TrimSpace(agentAllowed)) {
	case "true", "1":
		v := true
		agent = &v
	case "false", "0":
		v := false
		agent = &v
	}
	entries := g.Catalog.Entries(class, agent)
	items := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		items = append(items, entryView(e))
	}
	services := make([]map[string]any, 0)
	for _, s := range g.Catalog.Services() {
		services = append(services, map[string]any{"id": s.ID, "title": s.Title, "base_uri": s.BaseURI,
			"spec_url": s.SpecURL, "spec_hash": s.SpecHash, "auth": s.Auth, "imported_at": s.ImportedAt})
	}
	return map[string]any{"service_id": g.ServiceID, "tools": items, "services": services,
		"pending": g.Catalog.PendingFor(g.ServiceID), "pending_all": g.Catalog.PendingAll()}, nil
}

// UpdateTool sets {data_class?, agent_enabled?}.
func (g *Gate) UpdateTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	var class *DataClass
	if v, ok := req["data_class"].(string); ok {
		c := DataClass(strings.ToLower(strings.TrimSpace(v)))
		class = &c
	}
	var agent *bool
	if v, ok := req["agent_enabled"].(bool); ok {
		agent = &v
	}
	if class == nil && agent == nil {
		return nil, errors.New("toolgate: nothing to update (data_class, agent_enabled)")
	}
	e, err := g.Catalog.Update(ctx, toolID, actor, class, agent)
	if err != nil {
		return nil, err
	}
	return entryView(e), nil
}

// TestTool runs {args, confirm_confidential} and returns the masked preview.
func (g *Gate) TestTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	p, err := g.testTool(ctx, actor, toolID, mapArg(req["args"]), boolArg(req["confirm_confidential"]))
	if err != nil {
		return nil, err
	}
	out := map[string]any{"tool": p.Tool, "ok": p.OK, "called": p.Called, "status": p.Status,
		"latency_ms": p.LatencyMs, "bytes": p.Bytes, "truncated": p.Truncated, "masked": p.Masked, "preview": p.Preview}
	if p.Error != "" {
		out["error"] = p.Error
	}
	if len(p.InvalidArgs) > 0 {
		out["invalid_args"] = p.InvalidArgs
	}
	return out, nil
}

func (g *Gate) testTool(ctx context.Context, actor, toolID string, args map[string]any, confirm bool) (Preview, error) {
	e, ok := g.Catalog.Get(toolID)
	if !ok {
		return Preview{}, ErrUnknownTool
	}
	ex, err := g.ExecutorFor(e.Service)
	if err != nil {
		return Preview{}, err
	}
	return TestTool(ctx, g.Catalog, ex, toolID, args, confirm, func(r TestRecord) {
		// F-MCP-05 / UC-04 POST-2: metadata only — never the preview.
		g.record(ctx, EventToolTested, actor, map[string]string{"tool": r.Tool, "service": e.Service,
			"arg_hash": r.ArgHash, "status": fmt.Sprint(r.Status), "latency_ms": fmt.Sprint(r.LatencyMs),
			"bytes": fmt.Sprint(r.Bytes), "ok": fmt.Sprint(r.OK), "error": r.Error})
	})
}

// SetServiceAuth seals a service's static credential {kind, header?, value}
// (kind none | bearer | header | basic; basic value is "user:password").
// The value is write-only: it never appears in an answer, a log or the
// audit (SERVICE_AUTH_SET carries the kind only).
func (g *Gate) SetServiceAuth(ctx context.Context, actor, serviceID string, req map[string]any) (map[string]any, error) {
	if _, ok := g.Catalog.Service(serviceID); !ok && serviceID != g.ServiceID {
		return nil, fmt.Errorf("%w: %s", ErrUnknownService, serviceID)
	}
	if g.Creds == nil {
		return nil, ErrNoCredentialKey
	}
	kind := strings.ToLower(strings.TrimSpace(str(req["kind"])))
	header := strings.TrimSpace(str(req["header"]))
	value := str(req["value"])
	var cred Credential
	switch kind {
	case "none", "":
		kind = "none"
	case "bearer":
		cred = Bearer(value)
	case "header":
		if header == "" || strings.EqualFold(header, "host") {
			return nil, errors.New("toolgate: header auth needs a header name")
		}
		cred = NewCredential(header, value)
	case "basic":
		if !strings.Contains(value, ":") {
			return nil, errors.New("toolgate: basic auth value is user:password")
		}
		cred = NewCredential("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(value)))
	default:
		return nil, errors.New("toolgate: auth kind must be none, bearer, header or basic")
	}
	if kind != "none" && value == "" {
		return nil, errors.New("toolgate: auth value is required")
	}
	if err := g.Creds.Put(ctx, serviceID, cred); err != nil {
		return nil, err
	}
	meta := embassyports.ServiceAuth{Kind: kind, Header: cred.Header, SecretRef: "keyring:tool-credentials/" + serviceID}
	if kind == "none" {
		meta = embassyports.ServiceAuth{Kind: "none"}
	}
	if _, ok := g.Catalog.Service(serviceID); !ok {
		// The start service of a node that has not synced a spec yet.
		g.record(ctx, EventServiceAuthSet, actor, map[string]string{"service": serviceID, "kind": kind})
	} else if err := g.Catalog.SetServiceAuth(ctx, serviceID, meta, actor); err != nil {
		return nil, err
	}
	return map[string]any{"service_id": serviceID, "auth": meta}, nil
}

func entryView(e Entry) map[string]any {
	return map[string]any{"id": e.Name, "name": e.Name, "service": e.Service, "method": e.Def.HTTPMethod,
		"path": e.Def.PathTemplate, "description": e.Def.Description, "data_class": e.DataClass,
		"class_source": e.ClassSource, "agent_enabled": e.AgentEnabled, "schema_hash": e.SchemaHash,
		"input_schema": e.Def.InputSchema, "updated_at": e.UpdatedAt}
}

func (g *Gate) checkBase(base string) error {
	if g.Guard == nil {
		return errors.New("toolgate: no SSRF guard")
	}
	if err := g.Guard.Check(base); err != nil {
		return fmt.Errorf("%w: %w", ErrSSRFBlocked, err)
	}
	return nil
}

func (g *Gate) specFromRequest(ctx context.Context, req map[string]any) ([]byte, string, error) {
	if s := str(req["spec"]); strings.TrimSpace(s) != "" {
		if len(s) > MaxSpecBytes {
			return nil, "", ErrSpecTooLarge
		}
		return []byte(s), "", nil
	}
	if s := strings.TrimSpace(str(req["spec_base64"])); s != "" {
		if base64.StdEncoding.DecodedLen(len(s)) > MaxSpecBytes+3 {
			return nil, "", ErrSpecTooLarge
		}
		raw, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, "", fmt.Errorf("%w: spec_base64 is not base64", ErrSpecInvalid)
		}
		if len(raw) > MaxSpecBytes {
			return nil, "", ErrSpecTooLarge
		}
		return raw, "", nil
	}
	if u := strings.TrimSpace(str(req["spec_url"])); u != "" {
		raw, err := Fetch(ctx, g.Guard, u, 0)
		if err != nil {
			return nil, "", err
		}
		return raw, u, nil
	}
	return nil, "", ErrSpecMissing
}

func (g *Gate) setReport(rep ImportReport) {
	g.mu.Lock()
	g.lastRep = &rep
	g.mu.Unlock()
}

func (g *Gate) storePreview(p *importPreview) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	p.created = time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.previews == nil {
		g.previews = map[string]*importPreview{}
	}
	g.prunePreviewsLocked()
	g.previews[id] = p
	return id
}

func (g *Gate) takePreview(id string) (*importPreview, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.prunePreviewsLocked()
	p, ok := g.previews[id]
	if !ok {
		return nil, ErrPreviewNotFound
	}
	delete(g.previews, id)
	return p, nil
}

func (g *Gate) restorePreview(id string, p *importPreview) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.previews == nil {
		g.previews = map[string]*importPreview{}
	}
	g.previews[id] = p
}

func (g *Gate) prunePreviewsLocked() {
	for id, p := range g.previews {
		if time.Since(p.created) > previewTTL {
			delete(g.previews, id)
		}
	}
	for len(g.previews) >= maxPreview {
		var oldest string
		for id, p := range g.previews {
			if oldest == "" || p.created.Before(g.previews[oldest].created) {
				oldest = id
			}
		}
		delete(g.previews, oldest)
	}
}

var slugStrip = regexp.MustCompile(`[^a-z0-9]+`)

// slug derives a service id from a spec title.
func slug(title string) string {
	s := strings.Trim(slugStrip.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(s) > 32 {
		s = strings.Trim(s[:32], "-")
	}
	if s == "" || !ValidServiceID(s) {
		return "service"
	}
	return s
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func boolArg(v any) bool {
	b, _ := v.(bool)
	return b
}

func mapArg(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func strSlice(v any) []string {
	var out []string
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case []string:
		out = append(out, x...)
	case string:
		for _, s := range strings.Split(x, ",") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ReadSpecFile reads a local spec with the 10 MiB cap.
func ReadSpecFile(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Size() > MaxSpecBytes {
		return nil, ErrSpecTooLarge
	}
	return os.ReadFile(path)
}
