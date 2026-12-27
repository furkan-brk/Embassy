// Report templates and their versions: validate, hash and store.

package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/llm"
	"gorm.io/gorm"
)

// Report templates (F-FED-04, FR-A1, UC-06): a JSON Schema 2020-12 or a
// CSV column spec, checked against an example record, immutable once
// stored. templateHash = SHA256(JCS(definition)); a new version is a new
// row and a new hash, so an agreement stays bound to the version it named.

// TemplateDef is the hashed definition (the example is not part of it).
type TemplateDef struct {
	TemplateID string          `json:"templateId"`
	Version    int             `json:"version"`
	Name       string          `json:"name"`
	Purpose    string          `json:"purpose,omitempty"`
	Format     string          `json:"format"` // json | csv
	Schema     json.RawMessage `json:"schema,omitempty"`
	CSV        *llm.CSVSpec    `json:"csv,omitempty"`
	MaxBytes   int             `json:"maxBytes"`
}

type templateRow struct {
	TemplateID   string  `gorm:"column:template_id;primaryKey"`
	Version      int     `gorm:"column:version;primaryKey"`
	Name         string  `gorm:"column:name"`
	Purpose      string  `gorm:"column:purpose"`
	Format       string  `gorm:"column:format"`
	Schema       *string `gorm:"column:schema"`
	CSVColumns   *string `gorm:"column:csv_columns"`
	MaxBytes     int     `gorm:"column:max_bytes"`
	TemplateHash string  `gorm:"column:template_hash"`
	CreatedAt    int64   `gorm:"column:created_at"`
}

func (templateRow) TableName() string { return "embassy_report_templates" }

// Template is a stored template with its hash.
type Template struct {
	TemplateDef
	TemplateHash string `json:"templateHash"` // lowercase hex, no 0x
	CreatedAt    int64  `json:"createdAt"`
	// RowSchema is the JSON Schema 2020-12 of one CSV row, derived from the
	// column spec (ADR-K06). It is not hashed: the column spec it is built
	// from is, so the same spec always gives the same row schema.
	RowSchema json.RawMessage `json:"rowSchema,omitempty"`
}

// SchemaDraft is the only JSON Schema dialect templates accept (FR-A1).
const SchemaDraft = "https://json-schema.org/draft/2020-12/schema"

// CSVRowSchema turns a CSV column spec into the JSON Schema 2020-12 of one
// row: an object with one property per column, typed as the column, the
// required columns required and nothing else allowed.
func CSVRowSchema(spec llm.CSVSpec) json.RawMessage {
	props := map[string]any{}
	required := []string{}
	for _, c := range spec.Columns {
		p := map[string]any{}
		switch c.Type {
		case llm.CSVInt:
			p["type"] = "integer"
		case llm.CSVNumber, llm.CSVDecimal:
			p["type"] = "number"
		case llm.CSVBool:
			p["type"] = "boolean"
		case llm.CSVDate:
			p["type"], p["format"] = "string", "date"
		default:
			p["type"] = "string"
		}
		props[c.Name] = p
		if c.Required {
			required = append(required, c.Name)
		}
	}
	raw, _ := json.Marshal(map[string]any{"$schema": SchemaDraft, "type": "object", "properties": props,
		"required": required, "additionalProperties": false})
	return raw
}

func (r templateRow) template() (Template, error) {
	t := Template{TemplateDef: TemplateDef{TemplateID: r.TemplateID, Version: r.Version, Name: r.Name, Purpose: r.Purpose,
		Format: r.Format, MaxBytes: r.MaxBytes}, TemplateHash: r.TemplateHash, CreatedAt: r.CreatedAt}
	if r.Schema != nil && *r.Schema != "" && *r.Schema != "null" {
		t.Schema = json.RawMessage(*r.Schema)
	}
	if r.CSVColumns != nil && *r.CSVColumns != "" && *r.CSVColumns != "null" {
		var spec llm.CSVSpec
		if err := json.Unmarshal([]byte(*r.CSVColumns), &spec); err != nil {
			return t, err
		}
		t.CSV = &spec
		t.RowSchema = CSVRowSchema(spec)
	}
	return t, nil
}

// HashTemplate is the template hash (lowercase hex, no 0x).
func HashTemplate(def TemplateDef) (string, error) {
	h, err := canon.TemplateHash(def)
	if err != nil {
		return "", err
	}
	return hexNo0x(h), nil
}

// ValidateTemplate checks the definition and that example satisfies it.
func ValidateTemplate(def TemplateDef, example []byte) error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: "+format, append([]any{ErrTemplateInvalid}, a...)...)
	}
	if strings.TrimSpace(def.TemplateID) == "" || strings.TrimSpace(def.Name) == "" {
		return bad("templateId and name are required")
	}
	if def.MaxBytes <= 0 || def.MaxBytes > 10<<20 {
		return bad("maxBytes must be 1..10 MiB")
	}
	if len(example) == 0 {
		return bad("an example record is required")
	}
	switch def.Format {
	case "json":
		if len(def.Schema) == 0 || def.CSV != nil {
			return bad("a json template needs schema and no csv spec")
		}
		var head struct {
			Schema *string `json:"$schema"`
		}
		if err := json.Unmarshal(def.Schema, &head); err != nil {
			return bad("schema is not a JSON object")
		}
		if head.Schema != nil && strings.TrimSuffix(*head.Schema, "#") != SchemaDraft {
			return bad("schema must be JSON Schema Draft 2020-12 ($schema %q)", *head.Schema)
		}
		v, err := llm.ValidateStructuredJSON(example, def.Schema)
		if err != nil {
			if len(v) > 0 {
				return bad("example does not match the schema: %s", strings.Join(v, "; "))
			}
			return bad("%v", err)
		}
	case "csv":
		if def.CSV == nil || len(def.Schema) > 0 {
			return bad("a csv template needs a csv spec and no schema")
		}
		if v, err := llm.ValidateCSV(example, *def.CSV); err != nil || len(v) > 0 {
			if err != nil {
				return bad("%v", err)
			}
			return bad("example does not match the columns: %s", strings.Join(v, "; "))
		}
	default:
		return bad("format must be json or csv")
	}
	if len(example) > def.MaxBytes {
		return bad("example is larger than maxBytes")
	}
	return nil
}

// CreateTemplate stores a new version of def.TemplateID (version is set
// here: last + 1). Nothing is ever updated or deleted.
func (s *Service) CreateTemplate(ctx context.Context, actor string, def TemplateDef, example []byte) (Template, error) {
	var out Template
	err := s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var last int
		if err := tx.Raw("SELECT COALESCE(MAX(version), 0) FROM embassy_report_templates WHERE template_id = ?", def.TemplateID).
			Scan(&last).Error; err != nil {
			return err
		}
		def.Version = last + 1
		if err := ValidateTemplate(def, example); err != nil {
			return err
		}
		h, err := HashTemplate(def)
		if err != nil {
			return err
		}
		row := templateRow{TemplateID: def.TemplateID, Version: def.Version, Name: def.Name, Purpose: def.Purpose,
			Format: def.Format, MaxBytes: def.MaxBytes, TemplateHash: h, CreatedAt: s.now().UnixMilli()}
		if len(def.Schema) > 0 {
			v := string(def.Schema)
			row.Schema = &v
		}
		if def.CSV != nil {
			raw, _ := json.Marshal(def.CSV)
			v := string(raw)
			row.CSVColumns = &v
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM embassy_template_workspace WHERE template_id = ?", def.TemplateID).Error; err != nil {
			return err
		}
		out, err = row.template()
		return err
	})
	if err != nil {
		return Template{}, err
	}
	s.audit(ctx, EvTemplateCreated, actor, map[string]string{"template": out.TemplateID, "version": fmt.Sprint(out.Version), "hash": out.TemplateHash})
	return out, nil
}

// foreignSuffix marks a partner template stored under a local id clash.
func foreignSuffix(hash string) string { return "@" + hash[:8] }

// hashedDef is the definition the template hash was computed over: the
// partner's own id, without the local clash suffix.
func (t Template) hashedDef() TemplateDef {
	def := t.TemplateDef
	def.TemplateID = strings.TrimSuffix(def.TemplateID, foreignSuffix(t.TemplateHash))
	return def
}

// storeTemplate keeps a template received with an agreement (provider side);
// its hash is recomputed, never trusted.
func storeTemplate(ctx context.Context, tx *gorm.DB, def TemplateDef, now int64) (string, error) {
	h, err := HashTemplate(def)
	if err != nil {
		return "", err
	}
	var n int64
	if err := tx.WithContext(ctx).Model(&templateRow{}).Where("template_hash = ?", h).Count(&n).Error; err != nil || n > 0 {
		return h, err
	}
	// Template ids are only unique within one node. A partner's template whose
	// id is already used here is kept under an id of its own, so it neither
	// fails the agreement nor becomes the newest version of the local one.
	id := def.TemplateID
	if err := tx.WithContext(ctx).Model(&templateRow{}).Where("template_id = ? AND version = ?", id, def.Version).Count(&n).Error; err != nil {
		return h, err
	}
	if n > 0 {
		id += foreignSuffix(h)
	}
	row := templateRow{TemplateID: id, Version: def.Version, Name: def.Name, Purpose: def.Purpose,
		Format: def.Format, MaxBytes: def.MaxBytes, TemplateHash: h, CreatedAt: now}
	if len(def.Schema) > 0 {
		v := string(def.Schema)
		row.Schema = &v
	}
	if def.CSV != nil {
		raw, _ := json.Marshal(def.CSV)
		v := string(raw)
		row.CSVColumns = &v
	}
	return h, tx.WithContext(ctx).Create(&row).Error
}

// Templates lists the newest version of every template.
func (s *Service) Templates(ctx context.Context) ([]Template, error) {
	var rows []templateRow
	err := s.cfg.DB.WithContext(ctx).Raw(`SELECT t.* FROM embassy_report_templates t
		WHERE NOT EXISTS (SELECT 1 FROM embassy_template_workspace w WHERE w.template_id=t.template_id AND w.state='archived')
 AND t.version = (SELECT MAX(version) FROM embassy_report_templates WHERE template_id = t.template_id)
		ORDER BY t.template_id`).Scan(&rows).Error
	return toTemplates(rows, err)
}

// TemplateVersions lists every version of one template, oldest first.
func (s *Service) TemplateVersions(ctx context.Context, templateID string) ([]Template, error) {
	var rows []templateRow
	err := s.cfg.DB.WithContext(ctx).Where("template_id = ?", templateID).Order("version").Find(&rows).Error
	return toTemplates(rows, err)
}

// TemplateByHash returns one template version.
func (s *Service) TemplateByHash(ctx context.Context, hash string) (Template, error) {
	var r templateRow
	err := s.cfg.DB.WithContext(ctx).Where("template_hash = ?", strings.TrimPrefix(strings.ToLower(hash), "0x")).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Template{}, ErrTemplateNotFound
	}
	if err != nil {
		return Template{}, err
	}
	return r.template()
}

func toTemplates(rows []templateRow, err error) ([]Template, error) {
	if err != nil {
		return nil, err
	}
	out := make([]Template, 0, len(rows))
	for _, r := range rows {
		t, err := r.template()
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// TemplateWorkspace stores only typed template definitions, never sample
// report content. Published rows and agreements are immutable.
func (s *Service) TemplateWorkspace(ctx context.Context, actor, op string, def TemplateDef, example []byte) (map[string]any, error) {
	db := s.cfg.DB.WithContext(ctx)
	if op == "" {
		var rows []struct {
			State      string
			Definition string
		}
		if err := db.Raw("SELECT state,definition FROM embassy_template_workspace ORDER BY template_id").Scan(&rows).Error; err != nil {
			return nil, err
		}
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, map[string]any{"state": r.State, "definition": json.RawMessage(r.Definition)})
		}
		return map[string]any{"items": items}, nil
	}
	if strings.TrimSpace(def.TemplateID) == "" {
		return nil, ErrTemplateInvalid
	}
	var body []byte
	var err error
	switch op {
	case "preview":
		var last int
		if err := db.Raw("SELECT COALESCE(MAX(version),0) FROM embassy_report_templates WHERE template_id=?", def.TemplateID).Scan(&last).Error; err != nil {
			return nil, err
		}
		def.Version = last + 1
		if err := ValidateTemplate(def, example); err != nil {
			return nil, err
		}
		h, err := HashTemplate(def)
		return map[string]any{"version": def.Version, "templateHash": h}, err
	case "restore":
		err = db.Exec("DELETE FROM embassy_template_workspace WHERE template_id=? AND state='archived'", def.TemplateID).Error
	case "draft":
		body, err = json.Marshal(def)
	case "archived":
		versions, e := s.TemplateVersions(ctx, def.TemplateID)
		if e != nil {
			return nil, e
		}
		if len(versions) == 0 || versions[len(versions)-1].Version != def.Version {
			return nil, ErrTemplateInvalid
		}
		body, err = json.Marshal(versions[len(versions)-1])
	default:
		return nil, ErrTemplateInvalid
	}
	if err != nil {
		return nil, err
	}
	if body != nil {
		err = db.Exec("INSERT INTO embassy_template_workspace (template_id,state,definition) VALUES (?,?,?) ON CONFLICT(template_id,state) DO UPDATE SET definition=excluded.definition", def.TemplateID, op, string(body)).Error
	}
	if err != nil {
		return nil, err
	}
	s.audit(ctx, "TEMPLATE_WORKSPACE", actor, map[string]string{"template": def.TemplateID, "operation": op})
	return map[string]any{"ok": true}, nil
}
