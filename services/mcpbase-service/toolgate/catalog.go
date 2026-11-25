package toolgate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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

var (
	// ErrConfidentialAgent: a Confidential tool can never be enabled for an agent.
	ErrConfidentialAgent = errors.New("toolgate: a confidential tool cannot be enabled for agents")
	// ErrUnknownTool: no such tool in the live catalogue.
	ErrUnknownTool = errors.New("toolgate: unknown tool")
	// ErrToolDisabled: the tool exists but is not enabled for agents.
	ErrToolDisabled = errors.New("toolgate: tool is not enabled for agents")
	// ErrNoPendingDiff / ErrDiffMismatch guard the resync approval.
	ErrNoPendingDiff = errors.New("toolgate: no pending resync")
	ErrDiffMismatch  = errors.New("toolgate: the pending resync changed; review it again")
	// ErrBadClass: not public / internal / confidential.
	ErrBadClass = errors.New("toolgate: data class must be public, internal or confidential")
)

// Entry is one tool in the catalogue. Def is the approved definition the
// executor uses; a resync never replaces it until the operator approves.
type Entry struct {
	Name         string       `json:"name"`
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
}

// Diff is a resync waiting for operator approval (F-MCP-03: "onay olmadan uygulanmaz").
type Diff struct {
	ID        string                  `json:"id"` // hash of the changes; approval must name it
	Changes   []ToolChange            `json:"changes"`
	CreatedAt int64                   `json:"created_at"`
	Defs      map[string]openapi.Tool `json:"defs"` // new definitions for added/changed
}

type catalogFile struct {
	Version int              `json:"version"`
	Entries map[string]Entry `json:"entries"`
	Pending *Diff            `json:"pending,omitempty"`
}

// AuditFunc records a catalogue decision (class change, enable, resync).
type AuditFunc func(ctx context.Context, rec embassyports.AuditRecord)

// Catalog is the node's tool catalogue, persisted crash-safely (atomicfs) as
// one JSON file. Safe for concurrent use.
type Catalog struct {
	store *atomicfs.Store
	name  string
	audit AuditFunc
	now   func() time.Time

	mu   sync.RWMutex
	file catalogFile
}

const catalogFileName = "tool-catalog.json"

// OpenCatalog loads (or starts) the catalogue under dir.
func OpenCatalog(dir string, audit AuditFunc) (*Catalog, error) {
	st, err := atomicfs.New(dir)
	if err != nil {
		return nil, err
	}
	c := &Catalog{store: st, name: catalogFileName, audit: audit, now: time.Now,
		file: catalogFile{Version: 1, Entries: map[string]Entry{}}}
	raw, err := st.Read(context.Background(), c.name)
	switch {
	case errors.Is(err, embassyports.ErrNotFound):
		return c, nil
	case err != nil:
		return nil, err
	}
	if err := json.Unmarshal(raw, &c.file); err != nil {
		return nil, fmt.Errorf("toolgate: corrupt catalogue %s: %w", c.name, err)
	}
	if c.file.Entries == nil {
		c.file.Entries = map[string]Entry{}
	}
	return c, nil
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

// Sync compares doc with the live catalogue. The FIRST sync of an empty
// catalogue bootstraps it: every tool is added with its suggested class and
// enabled for agents unless Confidential (default-deny). Afterwards a
// difference is only recorded as a pending Diff; nothing changes until
// ApproveResync. A Diff identical to the pending one is kept as is.
func (c *Catalog) Sync(ctx context.Context, doc *openapi.Doc, actor string) (*Diff, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UnixMilli()
	if len(c.file.Entries) == 0 && c.file.Pending == nil {
		for _, t := range doc.Tools {
			class := Classify(t)
			c.file.Entries[t.Name] = Entry{Name: t.Name, DataClass: class, ClassSource: "auto",
				AgentEnabled: class != ClassConfidential, SchemaHash: SchemaHash(t), Def: t, UpdatedAt: now, UpdatedBy: actor}
		}
		if err := c.saveLocked(); err != nil {
			return nil, err
		}
		c.record(ctx, "tool.catalog_bootstrap", actor, map[string]string{"tools": fmt.Sprint(len(doc.Tools))})
		return nil, nil
	}
	d := c.diffLocked(doc)
	if len(d.Changes) == 0 {
		if c.file.Pending != nil {
			c.file.Pending = nil
			return nil, c.saveLocked()
		}
		return nil, nil
	}
	if c.file.Pending != nil && c.file.Pending.ID == d.ID {
		p := *c.file.Pending
		return &p, nil
	}
	d.CreatedAt = now
	c.file.Pending = d
	if err := c.saveLocked(); err != nil {
		return nil, err
	}
	c.record(ctx, "tool.resync_pending", actor, map[string]string{"diff_id": d.ID, "changes": fmt.Sprint(len(d.Changes))})
	cp := *d
	return &cp, nil
}

func (c *Catalog) diffLocked(doc *openapi.Doc) *Diff {
	d := &Diff{Defs: map[string]openapi.Tool{}}
	seen := map[string]bool{}
	for _, t := range doc.Tools {
		seen[t.Name] = true
		h := SchemaHash(t)
		old, ok := c.file.Entries[t.Name]
		switch {
		case !ok:
			d.Changes = append(d.Changes, ToolChange{Name: t.Name, Kind: "added", NewHash: h, DataClass: Classify(t)})
			d.Defs[t.Name] = t
		case old.SchemaHash != h:
			d.Changes = append(d.Changes, ToolChange{Name: t.Name, Kind: "changed", OldHash: old.SchemaHash, NewHash: h, DataClass: Classify(t)})
			d.Defs[t.Name] = t
		}
	}
	for name, e := range c.file.Entries {
		if !seen[name] {
			d.Changes = append(d.Changes, ToolChange{Name: name, Kind: "removed", OldHash: e.SchemaHash})
		}
	}
	sort.Slice(d.Changes, func(i, j int) bool {
		if d.Changes[i].Name != d.Changes[j].Name {
			return d.Changes[i].Name < d.Changes[j].Name
		}
		return d.Changes[i].Kind < d.Changes[j].Kind
	})
	b, _ := json.Marshal(d.Changes)
	sum := sha256.Sum256(b)
	d.ID = hex.EncodeToString(sum[:8])
	return d
}

// Pending returns the resync waiting for approval (nil if none).
func (c *Catalog) Pending() *Diff {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.file.Pending == nil {
		return nil
	}
	p := *c.file.Pending
	return &p
}

// ApproveResync applies the pending diff named id. Added tools come in
// DISABLED for agents (the operator enables them one by one); changed tools
// keep their flag unless the new schema makes them Confidential; removed
// tools disappear.
func (c *Catalog) ApproveResync(ctx context.Context, id, actor string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.file.Pending
	if p == nil {
		return ErrNoPendingDiff
	}
	if p.ID != id {
		return ErrDiffMismatch
	}
	now := c.now().UnixMilli()
	for _, ch := range p.Changes {
		switch ch.Kind {
		case "removed":
			delete(c.file.Entries, ch.Name)
		case "added":
			def := p.Defs[ch.Name]
			c.file.Entries[ch.Name] = Entry{Name: ch.Name, DataClass: ch.DataClass, ClassSource: "auto",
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
	c.file.Pending = nil
	if err := c.saveLocked(); err != nil {
		return err
	}
	c.record(ctx, "tool.resync_approved", actor, map[string]string{"diff_id": id, "changes": fmt.Sprint(len(p.Changes))})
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
	c.record(ctx, "tool.updated", actor, map[string]string{"tool": name,
		"class": fmt.Sprintf("%s->%s", before.DataClass, e.DataClass),
		"agent": fmt.Sprintf("%v->%v", before.AgentEnabled, e.AgentEnabled)})
	return e, nil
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
	e, ok := c.Get(name)
	switch {
	case !ok:
		return openapi.Tool{}, ErrUnknownTool
	case !e.AgentEnabled || e.DataClass == ClassConfidential:
		return openapi.Tool{}, ErrToolDisabled
	}
	return e.Def, nil
}

// AgentAllowed implements the F-EXE-02 check: true only for enabled,
// non-Confidential tools. Callers that build an agent's allow-list use it.
func (c *Catalog) AgentAllowed(name string) bool {
	_, err := c.AgentTool(name)
	return err == nil
}
