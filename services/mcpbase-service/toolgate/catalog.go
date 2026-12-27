// Catalogue of services and tools: data class, agent access and pending
// changes.

package toolgate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/embassyports"
)

// DataClass is a tool's sensitivity (F-MCP-03, FR-M4).
type DataClass string

const (
	ClassPublic       DataClass = "public"
	ClassInternal     DataClass = "internal"
	ClassConfidential DataClass = "confidential"
)

// Valid reports whether c is one of the three classes.
func (c DataClass) Valid() bool {
	return c == ClassPublic || c == ClassInternal || c == ClassConfidential
}

// portError keeps a toolgate error text while matching (errors.Is) the
// typed SDD error the gateway maps to its catalogue (Tables 16–17).
type portError struct {
	msg  string
	port error
}

func (e *portError) Error() string { return e.msg }
func (e *portError) Unwrap() error { return e.port }

func newPortError(msg string, port error) error { return &portError{msg: msg, port: port} }

var (
	// ErrConfidentialAgent: a Confidential tool can never be enabled for an agent.
	ErrConfidentialAgent = newPortError("toolgate: a confidential tool cannot be enabled for agents", embassyports.ErrToolNotAllowed)
	// ErrUnknownTool: no such tool in the live catalogue.
	ErrUnknownTool = newPortError("toolgate: unknown tool", embassyports.ErrToolNotFound)
	// ErrToolDisabled: the tool exists but is not enabled for agents.
	ErrToolDisabled = newPortError("toolgate: tool is not enabled for agents", embassyports.ErrToolDenied)
	// ErrNoPendingDiff / ErrDiffMismatch guard the resync approval.
	ErrNoPendingDiff = newPortError("toolgate: no pending resync", embassyports.ErrNotFound)
	ErrDiffMismatch  = newPortError("toolgate: the pending resync changed; review it again", embassyports.ErrConflict)
	// ErrBadClass: not public / internal / confidential.
	ErrBadClass = errors.New("toolgate: data class must be public, internal or confidential")
	// ErrUnknownService: no service with that id in the catalogue.
	ErrUnknownService = newPortError("toolgate: unknown service", embassyports.ErrNotFound)
	// ErrServiceExists: an import names a service that is already imported
	// (a changed spec of an existing service is a resync).
	ErrServiceExists = newPortError("toolgate: service already imported; resync it instead", embassyports.ErrConflict)
	// ErrBadServiceID: ids are 1–32 of [a-z0-9_-], starting alphanumeric.
	ErrBadServiceID = errors.New("toolgate: service id must be 1-32 characters of a-z, 0-9, '_' or '-'")
	// ErrToolNameTaken: an imported tool would shadow another service's tool.
	ErrToolNameTaken = newPortError("toolgate: tool name already used by another service", embassyports.ErrConflict)
)

// DefaultService is the id of the service the node starts with
// (UPSTREAM_BASE_URL). Its tools keep their bare operation names so MCP
// clients that knew the single-service node see the same names.
const DefaultService = "upstream"

var serviceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// ValidServiceID reports whether id is a usable service id.
func ValidServiceID(id string) bool { return serviceIDPattern.MatchString(id) }

// Service is one upstream API the node exposes as tools (NFR-E5: several
// services, each with its own base URL and static credential).
type Service struct {
	ID      string `json:"id"`
	Title   string `json:"title,omitempty"`
	BaseURI string `json:"base_uri"`
	// SpecURL is where a resync re-reads the spec ("" = imported from a
	// file or inline text: a resync needs a new import).
	SpecURL  string `json:"spec_url,omitempty"`
	SpecHash string `json:"spec_hash"`
	// Prefixed: tool names are "<id>__<operation>". The default service is
	// not prefixed.
	Prefixed bool `json:"prefixed"`
	// Auth names how the node authenticates; the secret itself is sealed in
	// the CredentialStore under the service id.
	Auth       embassyports.ServiceAuth `json:"auth"`
	ImportedAt int64                    `json:"imported_at"`
	ImportedBy string                   `json:"imported_by"`
}

// ToolName is the catalogue name of operation op of this service.
func (s Service) ToolName(op string) string {
	if !s.Prefixed {
		return op
	}
	return s.ID + "__" + op
}

// Entry is one tool in the catalogue. Def is the approved definition the
// executor uses; a resync never replaces it until the operator approves.
type Entry struct {
	Name         string       `json:"name"`
	Service      string       `json:"service"`
	DataClass    DataClass    `json:"data_class"`
	ClassSource  string       `json:"class_source"` // "auto" | "operator"
	AgentEnabled bool         `json:"agent_enabled"`
	SchemaHash   string       `json:"schema_hash"`
	Def          openapi.Tool `json:"def"`
	UpdatedAt    int64        `json:"updated_at"` // unix ms
	UpdatedBy    string       `json:"updated_by"`
}

// ToolChange is one line of a resync diff.
type ToolChange struct {
	Name      string    `json:"name"`
	Kind      string    `json:"kind"` // added | removed | changed
	OldHash   string    `json:"old_hash,omitempty"`
	NewHash   string    `json:"new_hash,omitempty"`
	DataClass DataClass `json:"data_class,omitempty"` // suggested class for added/changed
	// Fields says what changed: "schema", "description" (changed only).
	Fields []string `json:"fields,omitempty"`
}

// Diff is a resync waiting for operator approval (F-MCP-03: "onay olmadan
// uygulanmaz"), or an import preview.
type Diff struct {
	ID        string                  `json:"id"` // hash of the changes; approval must name it
	Service   string                  `json:"service"`
	SpecHash  string                  `json:"spec_hash,omitempty"`
	Changes   []ToolChange            `json:"changes"`
	CreatedAt int64                   `json:"created_at"`
	Defs      map[string]openapi.Tool `json:"defs"` // new definitions for added/changed
}

// Counts returns the number of added, changed and removed tools.
func (d *Diff) Counts() (added, changed, removed int) {
	for _, ch := range d.Changes {
		switch ch.Kind {
		case "added":
			added++
		case "changed":
			changed++
		case "removed":
			removed++
		}
	}
	return
}

// catalogVersion 2 adds services (multi-service, NFR-E5). A version-1 file
// is migrated on open: its tools and pending diff belong to DefaultService.
const catalogVersion = 2

type catalogFile struct {
	Version  int                `json:"version"`
	Services map[string]Service `json:"services"`
	Entries  map[string]Entry   `json:"entries"`
	Pending  map[string]*Diff   `json:"pending_by_service,omitempty"`
	// LegacyPending is the version-1 single pending diff (read only).
	LegacyPending *Diff `json:"pending,omitempty"`
}

// AuditFunc records a catalogue decision (class change, enable, resync).
type AuditFunc func(ctx context.Context, rec embassyports.AuditRecord)

// Audit event types of the tool layer (RAD UC-03 / UC-04 post-conditions).
const (
	EventToolsImported      = "TOOLS_IMPORTED"
	EventToolsResyncPending = "TOOLS_RESYNC_PENDING"
	EventToolsResynced      = "TOOLS_RESYNCED"
	EventToolClassified     = "TOOL_CLASSIFIED"
	EventToolTested         = "TOOL_TESTED"
	EventToolCalled         = "TOOL_CALLED"
	EventServiceAuthSet     = "SERVICE_AUTH_SET"
)

// Catalog is the node's tool catalogue, persisted crash-safely (atomicfs) as
// one JSON file. Safe for concurrent use.
type Catalog struct {
	store        *atomicfs.Store
	name         string
	audit        AuditFunc
	defaultClass DataClass
	now          func() time.Time

	mu   sync.RWMutex
	file catalogFile
}

const catalogFileName = "tool-catalog.json"

// OpenCatalog loads (or starts) the catalogue under dir.
func OpenCatalog(dir string, audit AuditFunc) (*Catalog, error) {
	return OpenCatalogWithDefault(dir, audit, "")
}

// OpenCatalogWithDefault gives automatically classified tools a minimum sensitivity.
func OpenCatalogWithDefault(dir string, audit AuditFunc, defaultClass DataClass) (*Catalog, error) {
	st, err := atomicfs.New(dir)
	if err != nil {
		return nil, err
	}
	c := &Catalog{store: st, name: catalogFileName, audit: audit, now: time.Now, defaultClass: defaultClass,
		file: catalogFile{Version: catalogVersion}}
	raw, err := st.Read(context.Background(), c.name)
	switch {
	case errors.Is(err, embassyports.ErrNotFound):
		c.normalize()
		return c, nil
	case err != nil:
		return nil, err
	}
	if err := json.Unmarshal(raw, &c.file); err != nil {
		return nil, fmt.Errorf("toolgate: corrupt catalogue %s: %w", c.name, err)
	}
	c.normalize()
	return c, nil
}

// normalize fills empty maps and migrates a version-1 file in memory; the
// next write persists version 2.
func (c *Catalog) normalize() {
	f := &c.file
	if f.Entries == nil {
		f.Entries = map[string]Entry{}
	}
	if f.Services == nil {
		f.Services = map[string]Service{}
	}
	if f.Pending == nil {
		f.Pending = map[string]*Diff{}
	}
	legacy := false
	for name, e := range f.Entries {
		if e.Service == "" {
			e.Service = DefaultService
			f.Entries[name] = e
			legacy = true
		}
	}
	if f.LegacyPending != nil {
		p := f.LegacyPending
		p.Service = DefaultService
		f.Pending[DefaultService] = p
		f.LegacyPending = nil
		legacy = true
	}
	if _, ok := f.Services[DefaultService]; legacy && !ok {
		f.Services[DefaultService] = Service{ID: DefaultService}
	}
	f.Version = catalogVersion
}

func (c *Catalog) saveLocked() error {
	raw, err := json.MarshalIndent(c.file, "", "  ")
	if err != nil {
		return err
	}
	return c.store.Write(context.Background(), c.name, raw)
}

func (c *Catalog) record(ctx context.Context, event, actor string, refs map[string]string) {
	if c.audit != nil {
		c.audit(ctx, embassyports.AuditRecord{EventType: event, Actor: actor, PayloadRefs: refs})
	}
}

// SchemaHash identifies a tool definition: method, path and input schema.
func SchemaHash(t openapi.Tool) string {
	b, _ := json.Marshal(struct {
		M, P string
		S    map[string]any
	}{t.HTTPMethod, t.PathTemplate, t.InputSchema})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// SpecHash is the SHA-256 of the spec bytes (audit TOOLS_IMPORTED).
func SpecHash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// sensitiveNames are field names that make a tool Confidential by default.
// The operator can lower the class afterwards (audited), never silently.
var sensitiveNames = []string{
	"consignee", "recipient", "email", "e_mail", "mail", "phone", "telefon", "gsm", "mobile",
	"tckn", "tc_kimlik", "kimlik", "national_id", "nationalid", "ssn", "passport", "pasaport",
	"iban", "account_number", "card_number", "cardnumber", "address", "adres", "birth", "dogum",
	"full_name", "fullname", "first_name", "last_name", "surname", "soyad", "salary", "maas",
}

// Classify suggests a class from the input schema's field names: anything
// that looks like personal data is Confidential, the rest Internal. Public is
// never automatic.
func Classify(t openapi.Tool) DataClass {
	var names []string
	collectNames(t.InputSchema, &names)
	hay := append(names, strings.ToLower(t.PathTemplate), strings.ToLower(t.Name))
	for _, n := range hay {
		n = strings.ToLower(n)
		for _, s := range sensitiveNames {
			if strings.Contains(n, s) {
				return ClassConfidential
			}
		}
	}
	return ClassInternal
}

func collectNames(v any, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		if props, ok := x["properties"].(map[string]any); ok {
			for k, sub := range props {
				*out = append(*out, k)
				collectNames(sub, out)
			}
		}
		for _, key := range []string{"items", "additionalProperties"} {
			if sub, ok := x[key]; ok {
				collectNames(sub, out)
			}
		}
		for _, key := range []string{"allOf", "anyOf", "oneOf"} {
			if arr, ok := x[key].([]any); ok {
				for _, sub := range arr {
					collectNames(sub, out)
				}
			}
		}
	case []any:
		for _, sub := range x {
			collectNames(sub, out)
		}
	}
}

// renamed returns doc's tools under svc's catalogue names.
func renamed(svc Service, doc *openapi.Doc) []openapi.Tool {
	out := make([]openapi.Tool, 0, len(doc.Tools))
	for _, t := range doc.Tools {
		t.Name = svc.ToolName(t.Name)
		out = append(out, t)
	}
	return out
}

// classify suggests a data class, never below the configured default.
func (c *Catalog) classify(t openapi.Tool) DataClass {
	class := Classify(t)
	switch {
	case c.defaultClass == ClassConfidential:
		return ClassConfidential
	case c.defaultClass == ClassInternal && class == ClassPublic:
		return ClassInternal
	default:
		return class
	}
}

// Sync compares doc with the tools of the default service (SyncService with
// DefaultService).
func (c *Catalog) Sync(ctx context.Context, doc *openapi.Doc, actor string) (*Diff, error) {
	return c.SyncService(ctx, Service{ID: DefaultService}, doc, actor)
}

// SyncService compares doc with svc's tools. The FIRST sync of a service
// with no tools bootstraps it (the operator configured this spec at start):
// every tool is added with its suggested class and enabled for agents unless
// Confidential (default-deny). Afterwards a difference is only recorded as a
// pending Diff; nothing changes until ApproveServiceResync. A Diff identical
// to the pending one is kept as is.
func (c *Catalog) SyncService(ctx context.Context, svc Service, doc *openapi.Doc, actor string) (*Diff, error) {
	if !ValidServiceID(svc.ID) {
		return nil, ErrBadServiceID
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UnixMilli()
	tools := renamed(svc, doc)
	if c.countLocked(svc.ID) == 0 && c.file.Pending[svc.ID] == nil {
		for _, t := range tools {
			if e, ok := c.file.Entries[t.Name]; ok && e.Service != svc.ID {
				return nil, fmt.Errorf("%w: %s (%s)", ErrToolNameTaken, t.Name, e.Service)
			}
		}
		for _, t := range tools {
			class := c.classify(t)
			c.file.Entries[t.Name] = Entry{Name: t.Name, Service: svc.ID, DataClass: class, ClassSource: "auto",
				AgentEnabled: class != ClassConfidential, SchemaHash: SchemaHash(t), Def: t, UpdatedAt: now, UpdatedBy: actor}
		}
		svc.ImportedAt, svc.ImportedBy = now, actor
		c.file.Services[svc.ID] = mergeService(c.file.Services[svc.ID], svc)
		if err := c.saveLocked(); err != nil {
			return nil, err
		}
		c.record(ctx, EventToolsImported, actor, map[string]string{"service": svc.ID,
			"spec_hash": svc.SpecHash, "count": fmt.Sprint(len(tools)), "source": "start"})
		return nil, nil
	}
	if cur, ok := c.file.Services[svc.ID]; !ok || cur.BaseURI == "" {
		// A migrated version-1 catalogue learns its base URL from the start.
		c.file.Services[svc.ID] = mergeService(cur, svc)
	}
	d := c.diffLocked(svc.ID, tools)
	d.SpecHash = svc.SpecHash
	if len(d.Changes) == 0 {
		delete(c.file.Pending, svc.ID)
		return nil, c.saveLocked()
	}
	if p := c.file.Pending[svc.ID]; p != nil && p.ID == d.ID {
		cp := *p
		return &cp, nil
	}
	d.CreatedAt = now
	c.file.Pending[svc.ID] = d
	if err := c.saveLocked(); err != nil {
		return nil, err
	}
	a, ch, rm := d.Counts()
	c.record(ctx, EventToolsResyncPending, actor, map[string]string{"service": svc.ID, "diff_id": d.ID,
		"added": fmt.Sprint(a), "changed": fmt.Sprint(ch), "removed": fmt.Sprint(rm)})
	cp := *d
	return &cp, nil
}

// mergeService keeps the stored record and fills what it lacks from s.
func mergeService(cur, s Service) Service {
	if cur.ID == "" {
		return s
	}
	if cur.BaseURI == "" {
		cur.BaseURI = s.BaseURI
	}
	if cur.SpecURL == "" {
		cur.SpecURL = s.SpecURL
	}
	if cur.SpecHash == "" {
		cur.SpecHash = s.SpecHash
	}
	if cur.Title == "" {
		cur.Title = s.Title
	}
	if cur.ImportedAt == 0 {
		cur.ImportedAt, cur.ImportedBy = s.ImportedAt, s.ImportedBy
	}
	cur.Prefixed = cur.Prefixed || s.Prefixed
	return cur
}

func (c *Catalog) countLocked(service string) int {
	n := 0
	for _, e := range c.file.Entries {
		if e.Service == service {
			n++
		}
	}
	return n
}

// PreviewImport computes what importing doc as svc would change, without
// writing anything (UC-03 step 4: the operator sees the operations first).
func (c *Catalog) PreviewImport(svc Service, doc *openapi.Doc) *Diff {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d := c.diffLocked(svc.ID, renamed(svc, doc))
	d.SpecHash = svc.SpecHash
	d.CreatedAt = c.now().UnixMilli()
	return d
}

// ImportApplied is what ApplyImport wrote.
type ImportApplied struct {
	Service string   `json:"service"`
	Added   []string `json:"added"`
	Blocked []string `json:"blocked"` // imported Confidential: blocked for agents
}

// ApplyImport creates a NEW service from doc with only the selected tools
// (catalogue names; empty = all) and the operator's classes (missing = the
// suggested class). Confidential tools are always blocked for agents
// (UC-03 step 7).
func (c *Catalog) ApplyImport(ctx context.Context, svc Service, doc *openapi.Doc, selected []string,
	classes map[string]DataClass, actor string) (ImportApplied, error) {
	if !ValidServiceID(svc.ID) {
		return ImportApplied{}, ErrBadServiceID
	}
	for name, cl := range classes {
		if !cl.Valid() {
			return ImportApplied{}, fmt.Errorf("%w: %s", ErrBadClass, name)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.file.Services[svc.ID]; exists || c.countLocked(svc.ID) > 0 {
		return ImportApplied{}, ErrServiceExists
	}
	tools := renamed(svc, doc)
	want := map[string]bool{}
	for _, n := range selected {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	known := map[string]bool{}
	for _, t := range tools {
		known[t.Name] = true
	}
	for n := range want {
		if !known[n] {
			return ImportApplied{}, fmt.Errorf("%w: %s is not in the spec", ErrUnknownTool, n)
		}
	}
	now := c.now().UnixMilli()
	out := ImportApplied{Service: svc.ID}
	add := map[string]Entry{}
	for _, t := range tools {
		if len(want) > 0 && !want[t.Name] {
			continue
		}
		if e, ok := c.file.Entries[t.Name]; ok {
			return ImportApplied{}, fmt.Errorf("%w: %s (%s)", ErrToolNameTaken, t.Name, e.Service)
		}
		class, source := c.classify(t), "auto"
		if cl, ok := classes[t.Name]; ok {
			class, source = cl, "operator"
		}
		add[t.Name] = Entry{Name: t.Name, Service: svc.ID, DataClass: class, ClassSource: source,
			AgentEnabled: class != ClassConfidential, SchemaHash: SchemaHash(t), Def: t, UpdatedAt: now, UpdatedBy: actor}
		out.Added = append(out.Added, t.Name)
		if class == ClassConfidential {
			out.Blocked = append(out.Blocked, t.Name)
		}
	}
	if len(out.Added) == 0 {
		return ImportApplied{}, errors.New("toolgate: no operation selected")
	}
	for n, e := range add {
		c.file.Entries[n] = e
	}
	svc.ImportedAt, svc.ImportedBy = now, actor
	c.file.Services[svc.ID] = svc
	if err := c.saveLocked(); err != nil {
		return ImportApplied{}, err
	}
	sort.Strings(out.Added)
	sort.Strings(out.Blocked)
	c.record(ctx, EventToolsImported, actor, map[string]string{"service": svc.ID, "spec_hash": svc.SpecHash,
		"count": fmt.Sprint(len(out.Added)), "blocked": fmt.Sprint(len(out.Blocked)), "source": "import"})
	return out, nil
}

func (c *Catalog) diffLocked(service string, tools []openapi.Tool) *Diff {
	d := &Diff{Service: service, Defs: map[string]openapi.Tool{}}
	seen := map[string]bool{}
	for _, t := range tools {
		seen[t.Name] = true
		h := SchemaHash(t)
		old, ok := c.file.Entries[t.Name]
		if ok && old.Service != service {
			ok = false // another service's tool: reported as added, refused at apply
		}
		if !ok {
			d.Changes = append(d.Changes, ToolChange{Name: t.Name, Kind: "added", NewHash: h, DataClass: c.classify(t)})
			d.Defs[t.Name] = t
			continue
		}
		var fields []string
		if old.SchemaHash != h {
			fields = append(fields, "schema")
		}
		if old.Def.Description != t.Description {
			fields = append(fields, "description")
		}
		if len(fields) > 0 {
			d.Changes = append(d.Changes, ToolChange{Name: t.Name, Kind: "changed", OldHash: old.SchemaHash,
				NewHash: h, DataClass: c.classify(t), Fields: fields})
			d.Defs[t.Name] = t
		}
	}
	for name, e := range c.file.Entries {
		if e.Service == service && !seen[name] {
			d.Changes = append(d.Changes, ToolChange{Name: name, Kind: "removed", OldHash: e.SchemaHash})
		}
	}
	sort.Slice(d.Changes, func(i, j int) bool {
		if d.Changes[i].Name != d.Changes[j].Name {
			return d.Changes[i].Name < d.Changes[j].Name
		}
		return d.Changes[i].Kind < d.Changes[j].Kind
	})
	b, _ := json.Marshal(struct {
		S string
		C []ToolChange
	}{service, d.Changes})
	sum := sha256.Sum256(b)
	d.ID = hex.EncodeToString(sum[:8])
	return d
}

// Pending returns the default service's resync waiting for approval.
func (c *Catalog) Pending() *Diff { return c.PendingFor(DefaultService) }

// PendingFor returns service's resync waiting for approval (nil if none).
func (c *Catalog) PendingFor(service string) *Diff {
	c.mu.RLock()
	defer c.mu.RUnlock()
	p := c.file.Pending[service]
	if p == nil {
		return nil
	}
	cp := *p
	return &cp
}

// PendingAll returns every pending resync, sorted by service.
func (c *Catalog) PendingAll() []*Diff {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*Diff, 0, len(c.file.Pending))
	for _, p := range c.file.Pending {
		cp := *p
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Service < out[j].Service })
	return out
}

// ApproveResync applies the default service's pending diff named id.
func (c *Catalog) ApproveResync(ctx context.Context, id, actor string) error {
	return c.ApproveServiceResync(ctx, DefaultService, id, actor)
}

// ApproveServiceResync applies service's pending diff named id. Added tools
// come in DISABLED for agents (the operator enables them one by one);
// changed tools keep their flag unless the new schema makes them
// Confidential; removed tools disappear, so every assignment that listed
// them is refused at its next call (UC-03 3.2 step 3).
func (c *Catalog) ApproveServiceResync(ctx context.Context, service, id, actor string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.file.Pending[service]
	if p == nil {
		return ErrNoPendingDiff
	}
	if p.ID != id {
		return ErrDiffMismatch
	}
	now := c.now().UnixMilli()
	for _, ch := range p.Changes {
		if ch.Kind == "added" {
			if e, ok := c.file.Entries[ch.Name]; ok && e.Service != service {
				return fmt.Errorf("%w: %s (%s)", ErrToolNameTaken, ch.Name, e.Service)
			}
		}
	}
	for _, ch := range p.Changes {
		switch ch.Kind {
		case "removed":
			delete(c.file.Entries, ch.Name)
		case "added":
			def := p.Defs[ch.Name]
			c.file.Entries[ch.Name] = Entry{Name: ch.Name, Service: service, DataClass: ch.DataClass, ClassSource: "auto",
				SchemaHash: ch.NewHash, Def: def, UpdatedAt: now, UpdatedBy: actor}
		case "changed":
			e := c.file.Entries[ch.Name]
			e.Def, e.SchemaHash, e.UpdatedAt, e.UpdatedBy = p.Defs[ch.Name], ch.NewHash, now, actor
			if ch.DataClass == ClassConfidential && e.DataClass != ClassConfidential {
				e.DataClass, e.ClassSource = ClassConfidential, "auto"
			}
			if e.DataClass == ClassConfidential {
				e.AgentEnabled = false
			}
			c.file.Entries[ch.Name] = e
		}
	}
	if s, ok := c.file.Services[service]; ok && p.SpecHash != "" {
		s.SpecHash = p.SpecHash
		c.file.Services[service] = s
	}
	delete(c.file.Pending, service)
	if err := c.saveLocked(); err != nil {
		return err
	}
	a, ch, rm := p.Counts()
	c.record(ctx, EventToolsResynced, actor, map[string]string{"service": service, "diff_id": id,
		"spec_hash": p.SpecHash, "added": fmt.Sprint(a), "changed": fmt.Sprint(ch), "removed": fmt.Sprint(rm)})
	return nil
}

// Update changes a tool's class and/or agent flag. Enabling a Confidential
// tool, or lowering a tool to Confidential while enabling it, fails.
func (c *Catalog) Update(ctx context.Context, name, actor string, class *DataClass, agentEnabled *bool) (Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.file.Entries[name]
	if !ok {
		return Entry{}, ErrUnknownTool
	}
	before := e
	if class != nil {
		if !class.Valid() {
			return Entry{}, ErrBadClass
		}
		e.DataClass, e.ClassSource = *class, "operator"
		if e.DataClass == ClassConfidential {
			e.AgentEnabled = false
		}
	}
	if agentEnabled != nil {
		if *agentEnabled && e.DataClass == ClassConfidential {
			return Entry{}, ErrConfidentialAgent
		}
		e.AgentEnabled = *agentEnabled
	}
	e.UpdatedAt, e.UpdatedBy = c.now().UnixMilli(), actor
	c.file.Entries[name] = e
	if err := c.saveLocked(); err != nil {
		return Entry{}, err
	}
	c.record(ctx, EventToolClassified, actor, map[string]string{"tool": name, "service": e.Service,
		"class": fmt.Sprintf("%s->%s", before.DataClass, e.DataClass),
		"agent": fmt.Sprintf("%v->%v", before.AgentEnabled, e.AgentEnabled)})
	return e, nil
}

// SetServiceAuth records how service authenticates (the secret itself is
// sealed by the caller in the CredentialStore).
func (c *Catalog) SetServiceAuth(ctx context.Context, service string, auth embassyports.ServiceAuth, actor string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.file.Services[service]
	if !ok {
		return ErrUnknownService
	}
	s.Auth = auth
	c.file.Services[service] = s
	if err := c.saveLocked(); err != nil {
		return err
	}
	c.record(ctx, EventServiceAuthSet, actor, map[string]string{"service": service, "kind": auth.Kind})
	return nil
}

// Services returns the imported services sorted by id.
func (c *Catalog) Services() []Service {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Service, 0, len(c.file.Services))
	for _, s := range c.file.Services {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Service returns one service record.
func (c *Catalog) Service(id string) (Service, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.file.Services[id]
	return s, ok
}

// Entries returns the live catalogue sorted by name, optionally filtered by
// class ("" = all) and agent flag (nil = all).
func (c *Catalog) Entries(class DataClass, agent *bool) []Entry {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Entry, 0, len(c.file.Entries))
	for _, e := range c.file.Entries {
		if class != "" && e.DataClass != class {
			continue
		}
		if agent != nil && e.AgentEnabled != *agent {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get returns one entry.
func (c *Catalog) Get(name string) (Entry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.file.Entries[name]
	return e, ok
}

// AgentTool returns the approved definition if name is enabled for agents.
func (c *Catalog) AgentTool(name string) (openapi.Tool, error) {
	e, err := c.AgentEntry(name)
	return e.Def, err
}

// AgentEntry returns the entry if name is enabled for agents.
func (c *Catalog) AgentEntry(name string) (Entry, error) {
	e, ok := c.Get(name)
	switch {
	case !ok:
		return Entry{}, ErrUnknownTool
	case !e.AgentEnabled || e.DataClass == ClassConfidential:
		return Entry{}, ErrToolDisabled
	}
	return e, nil
}

// AgentAllowed implements the F-EXE-02 check: true only for enabled,
// non-Confidential tools. Callers that build an agent's allow-list use it.
func (c *Catalog) AgentAllowed(name string) bool {
	_, err := c.AgentTool(name)
	return err == nil
}
