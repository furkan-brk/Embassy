// Template proposals of the Dungeon Master's Work, checked with the node's
// own rules before the user sees them.

package gateway

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/llm"
)

const gmTemplateBytes = 1 << 20 // when the model names no size

var (
	gmIDBreaks = regexp.MustCompile(`[^a-z0-9]+`)
	gmASCII    = strings.NewReplacer("ç", "c", "ğ", "g", "ı", "i", "i̇", "i", "ö", "o", "ş", "s", "ü", "u")
)

func gmSlug(s string) string {
	return strings.Trim(gmIDBreaks.ReplaceAllString(gmASCII.Replace(strings.ToLower(s)), "-"), "-")
}

// gmFixTemplate completes a saveTemplate proposal with what a small model
// leaves out and returns why the node would still refuse it, or "".
// known is everything the member has seen; an id in it is kept as it is.
func gmFixTemplate(args map[string]any, known string) string {
	if id, _ := args["templateId"].(string); !strings.Contains(known, `"`+id+`"`) {
		args["templateId"] = gmSlug(id)
	}
	if n, _ := args["maxBytes"].(float64); n <= 0 {
		args["maxBytes"] = float64(gmTemplateBytes)
	}
	var def embassyfed.TemplateDef
	decode := func() error {
		raw, _ := json.Marshal(args)
		return json.Unmarshal(raw, &def)
	}
	if args["format"] == "csv" {
		delete(args, "schema")
	} else {
		delete(args, "csv")
	}
	if err := decode(); err != nil {
		return err.Error()
	}
	example := gmExample(args["example"])
	err := embassyfed.ValidateTemplate(def, example)
	if err != nil && def.CSV != nil && len(def.CSV.Columns) > 0 {
		// The columns decide; a wrong or missing sample row can be made from them.
		sample := gmCSVSample(*def.CSV)
		if err = embassyfed.ValidateTemplate(def, []byte(sample)); err == nil {
			args["example"] = sample
		}
	}
	if err != nil {
		return strings.TrimPrefix(err.Error(), embassyfed.ErrTemplateInvalid.Error()+": ")
	}
	return ""
}

func gmExample(v any) []byte {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok {
		return []byte(s)
	}
	raw, _ := json.Marshal(v)
	return raw
}

// gmCSVSample is the header and one row that fits the columns.
func gmCSVSample(spec llm.CSVSpec) string {
	delim := spec.Delimiter
	if delim == "" {
		delim = ","
	}
	names, cells := []string{}, []string{}
	for _, c := range spec.Columns {
		names = append(names, c.Name)
		cell := "ornek"
		switch c.Type {
		case llm.CSVInt, llm.CSVNumber, llm.CSVDecimal:
			cell = "1"
		case llm.CSVBool:
			cell = "true"
		case llm.CSVDate:
			cell = "2026-01-05"
		}
		cells = append(cells, cell)
	}
	return strings.Join(names, delim) + "\n" + strings.Join(cells, delim) + "\n"
}

// gmAlreadyMade reports whether an earlier step made the same change. Two
// templates are the same when their columns are, whatever they are called.
func gmAlreadyMade(plan []gmStep, a chatAction) bool {
	key := gmChangeKey(a)
	return slices.ContainsFunc(plan, func(s gmStep) bool {
		return slices.ContainsFunc(s.Proposals, func(p gmProposal) bool {
			return p.State == "applied" && gmChangeKey(p.chatAction) == key
		})
	})
}

func gmChangeKey(a chatAction) string {
	raw, _ := json.Marshal(a.Args["csv"])
	var spec llm.CSVSpec
	if a.Name == "saveTemplate" && json.Unmarshal(raw, &spec) == nil && len(spec.Columns) > 0 {
		key := a.Name
		for _, c := range spec.Columns {
			key += " " + gmSlug(c.Name)
		}
		return key
	}
	raw, _ = json.Marshal(a)
	return string(raw)
}
