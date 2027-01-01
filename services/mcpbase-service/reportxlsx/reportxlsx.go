// Package reportxlsx turns a report into an Excel workbook for reading. The
// signed report stays the original: the workbook is derived from it on every
// request and never hashed, signed or stored.
package reportxlsx

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

var (
	// ErrNotTable: a plain text report has no rows or fields.
	ErrNotTable = errors.New("reportxlsx: a text report has no table form")
	// ErrTooLarge: the report does not fit in a sheet. Refused, because Excel
	// would otherwise cut it short without saying so.
	ErrTooLarge = errors.New("reportxlsx: the report does not fit in an Excel sheet")
)

// Meta goes on the verification sheet.
type Meta struct {
	ReportID, AgreementID, Sender, ContentHash string
	Turkish                                    bool
}

type labels struct {
	report, check, field, value, reportID, agreement, sender, hash, note, noteText string
}

var (
	english = labels{"Report", "Verification", "Field", "Value", "Report ID", "Agreement ID", "Sender", "Content hash", "Note",
		"This file is a copy for reading. The original record is the signed report; the content hash belongs to it, not to this file."}
	turkish = labels{"Rapor", "Doğrulama", "Alan", "Değer", "Rapor kimliği", "Anlaşma kimliği", "Gönderen", "İçerik özeti", "Not",
		"Bu dosya okumak için üretilmiş bir kopyadır. Asıl kayıt imzalı rapordur; içerik özeti bu dosyaya değil, o rapora aittir."}
)

// sheet is a header and its rows. Cells are string, float64, bool or nil.
type sheet struct {
	name    string
	header  []string
	rows    [][]any
	formats map[int]int // column -> decimals shown
}

// Build returns the workbook of a "json" or "csv" report.
func Build(format string, content []byte, m Meta) ([]byte, error) {
	l := english
	if m.Turkish {
		l = turkish
	}
	var sheets []sheet
	var err error
	switch format {
	case "json":
		sheets, err = fromJSON(content, l)
	case "csv":
		sheets, err = fromCSV(content, l)
	default:
		return nil, ErrNotTable
	}
	if err != nil {
		return nil, err
	}
	check := sheet{name: l.check, header: []string{l.field, l.value}}
	for _, r := range [][2]string{{l.reportID, m.ReportID}, {l.agreement, m.AgreementID}, {l.sender, m.Sender}, {l.hash, m.ContentHash}, {l.note, l.noteText}} {
		if r[1] != "" {
			check.rows = append(check.rows, []any{r[0], r[1]})
		}
	}
	return write(append(sheets, check))
}

// --- JSON -------------------------------------------------------------------

type member struct {
	key   string
	value any
}

// object keeps the order the report was written in, which a Go map loses.
type object []member

func decode(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t {
	case json.Delim('{'):
		o := object{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			v, err := decode(d)
			if err != nil {
				return nil, err
			}
			o = append(o, member{k.(string), v})
		}
		_, err = d.Token()
		return o, err
	case json.Delim('['):
		a := []any{}
		for d.More() {
			v, err := decode(d)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		_, err = d.Token()
		return a, err
	}
	return t, nil
}

func fromJSON(content []byte, l labels) ([]sheet, error) {
	// Also bounds the nesting that decode recurses into.
	if !json.Valid(content) {
		return nil, fmt.Errorf("reportxlsx: the report is not valid JSON")
	}
	d := json.NewDecoder(bytes.NewReader(content))
	d.UseNumber()
	root, err := decode(d)
	if err != nil {
		return nil, fmt.Errorf("reportxlsx: %w", err)
	}
	if list, ok := root.([]any); ok {
		return []sheet{listSheet(l.report, list, l)}, nil
	}
	facts := sheet{name: l.report, header: []string{l.field, l.value}}
	var lists []sheet
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case object:
			for _, m := range x {
				walk(join(path, m.key), m.value)
			}
			if len(x) > 0 {
				return
			}
		case []any:
			if nested(x) {
				lists = append(lists, listSheet(path, x, l))
				return
			}
		}
		facts.rows = append(facts.rows, []any{path, cell(v)})
	}
	walk("", root)
	if len(facts.rows) == 0 {
		return lists, nil
	}
	return append([]sheet{facts}, lists...), nil
}

// listSheet gives every item a row. An object inside an item becomes more
// columns; a list of objects inside an item stays in one cell as JSON.
func listSheet(name string, list []any, l labels) sheet {
	s := sheet{name: name}
	index := map[string]int{}
	for _, item := range list {
		row := make([]any, len(s.header))
		// The key keeps {"a.b":1} and {"a":{"b":1}} apart; the label may not.
		put := func(key, label string, v any) {
			i, ok := index[key]
			if !ok {
				i = len(s.header)
				index[key] = i
				s.header = append(s.header, label)
			}
			for len(row) <= i {
				row = append(row, nil)
			}
			row[i] = cell(v)
		}
		var walk func(key, label string, v any)
		walk = func(key, label string, v any) {
			if o, ok := v.(object); ok && len(o) > 0 {
				for _, m := range o {
					walk(key+"\x00"+m.key, join(label, m.key), m.value)
				}
				return
			}
			if label == "" {
				label = l.value
			}
			put(key, label, v)
		}
		walk("", "", item)
		s.rows = append(s.rows, row)
	}
	return s
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func nested(list []any) bool {
	for _, v := range list {
		switch v.(type) {
		case object, []any:
			return true
		}
	}
	return false
}

func cell(v any) any {
	switch x := v.(type) {
	case json.Number:
		return number(x.String())
	case []any:
		if nested(x) {
			return toJSON(x)
		}
		parts := make([]string, len(x))
		for i, e := range x {
			if e != nil {
				parts[i] = fmt.Sprint(e)
			}
		}
		return strings.Join(parts, ", ")
	case object:
		return nil // only empty objects get here
	}
	return v
}

func toJSON(v any) string {
	var b strings.Builder
	var enc func(v any)
	enc = func(v any) {
		switch x := v.(type) {
		case object:
			b.WriteByte('{')
			for i, m := range x {
				if i > 0 {
					b.WriteByte(',')
				}
				enc(m.key)
				b.WriteByte(':')
				enc(m.value)
			}
			b.WriteByte('}')
		case []any:
			b.WriteByte('[')
			for i, e := range x {
				if i > 0 {
					b.WriteByte(',')
				}
				enc(e)
			}
			b.WriteByte(']')
		default:
			var buf bytes.Buffer
			e := json.NewEncoder(&buf)
			e.SetEscapeHTML(false)
			_ = e.Encode(x) // a scalar always encodes
			b.WriteString(strings.TrimSuffix(buf.String(), "\n"))
		}
	}
	enc(v)
	return b.String()
}

// Excel keeps 15 significant digits; a longer number stays text so that no
// digit of an identifier is lost.
func number(s string) any {
	mantissa, _, _ := strings.Cut(strings.ToLower(s), "e")
	digits := strings.TrimLeft(strings.NewReplacer("-", "", ".", "").Replace(mantissa), "0")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || len(digits) > 15 {
		return s
	}
	return f
}

// --- CSV --------------------------------------------------------------------

func fromCSV(content []byte, l labels) ([]sheet, error) {
	content = bytes.TrimPrefix(content, []byte("\uFEFF"))
	records, err := readCSV(content)
	if err != nil {
		return nil, fmt.Errorf("reportxlsx: %w", err)
	}
	s := sheet{name: l.report, formats: map[int]int{}}
	if len(records) == 0 {
		return []sheet{s}, nil
	}
	s.header = records[0]
	for _, r := range records[1:] {
		row := make([]any, len(r))
		for i, v := range r {
			row[i] = v
		}
		s.rows = append(s.rows, row)
	}
	for col := range s.header {
		if decimals, ok := numericColumn(s.rows, col); ok {
			for _, row := range s.rows {
				if col < len(row) {
					if text := row[col].(string); text == "" {
						row[col] = nil
					} else {
						row[col] = number(text)
					}
				}
			}
			s.formats[col] = decimals
		}
	}
	return []sheet{s}, nil
}

// readCSV finds the delimiter: the agreement template sets it and the report
// does not repeat it.
func readCSV(content []byte) ([][]string, error) {
	read := func(comma rune, fields int) ([][]string, error) {
		r := csv.NewReader(bytes.NewReader(content))
		r.Comma, r.FieldsPerRecord = comma, fields
		return r.ReadAll()
	}
	for _, comma := range ",;\t|" {
		if rows, err := read(comma, 0); err == nil && len(rows) > 0 && len(rows[0]) > 1 {
			return rows, nil
		}
	}
	return read(',', -1)
}

// No leading zeros: 007 and 0532... are codes, not numbers.
var plainNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// numericColumn decides for the whole column, so that 12.5 and 12.50 do not
// end up as a number and a text that a sum would skip.
func numericColumn(rows [][]any, col int) (decimals int, ok bool) {
	for _, row := range rows {
		if col >= len(row) || row[col] == "" {
			continue
		}
		v := row[col].(string)
		if !plainNumber.MatchString(v) {
			return 0, false
		}
		if _, isText := number(v).(string); isText {
			return 0, false
		}
		if _, frac, found := strings.Cut(v, "."); found {
			decimals = max(decimals, len(frac))
		}
		ok = true
	}
	return decimals, ok
}

// --- Workbook ---------------------------------------------------------------

func write(sheets []sheet) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for i, s := range sheets {
		name := sheetName(s.name, used)
		if i == 0 {
			err = f.SetSheetName("Sheet1", name)
		} else {
			_, err = f.NewSheet(name)
		}
		if err == nil {
			err = writeSheet(f, name, s, bold)
		}
		if err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if _, err := f.WriteTo(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func writeSheet(f *excelize.File, name string, s sheet, bold int) error {
	header := make([]any, len(s.header))
	for i, h := range s.header {
		header[i] = h
	}
	columns := len(header)
	widths := map[int]int{}
	if len(s.rows) >= excelize.TotalRows {
		return ErrTooLarge
	}
	for i, row := range append([][]any{header}, s.rows...) {
		columns = max(columns, len(row))
		if columns > excelize.MaxColumns {
			return ErrTooLarge
		}
		for c, v := range row {
			text, isText := v.(string)
			if isText && len(utf16.Encode([]rune(text))) > excelize.TotalCellChars {
				return ErrTooLarge
			}
			if !isText && v != nil {
				text = fmt.Sprint(v)
			}
			widths[c] = max(widths[c], len([]rune(text)))
		}
		at, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			return err
		}
		// Strings are written as strings: "=1+1" stays text, not a formula.
		if err := f.SetSheetRow(name, at, &row); err != nil {
			return err
		}
	}
	if columns == 0 {
		return nil
	}
	for c := 0; c < columns; c++ {
		col, err := excelize.ColumnNumberToName(c + 1)
		if err != nil {
			return err
		}
		if err := f.SetColWidth(name, col, col, float64(min(max(widths[c]+4, 12), 60))); err != nil {
			return err
		}
		if d := s.formats[c]; d > 0 && len(s.rows) > 0 {
			custom := "0." + strings.Repeat("0", min(d, 15))
			style, err := f.NewStyle(&excelize.Style{CustomNumFmt: &custom})
			if err != nil {
				return err
			}
			if err := f.SetCellStyle(name, col+"2", fmt.Sprintf("%s%d", col, len(s.rows)+1), style); err != nil {
				return err
			}
		}
	}
	last, err := excelize.CoordinatesToCellName(columns, len(s.rows)+1)
	if err != nil {
		return err
	}
	lastHeader, err := excelize.CoordinatesToCellName(columns, 1)
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(name, "A1", lastHeader, bold); err != nil {
		return err
	}
	if err := f.AutoFilter(name, "A1:"+last, nil); err != nil {
		return err
	}
	return f.SetPanes(name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}

// sheetName fits a field name into Excel's rules: 31 UTF-16 units, no
// : \ / ? * [ ], no apostrophe at either end, unique without regard to case.
func sheetName(name string, used map[string]bool) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`:\/?*[]`, r) || r < ' ' {
			return '_'
		}
		return r
	}, name)
	fit := func(s string, n int) string {
		for len(utf16.Encode([]rune(s))) > n {
			r := []rune(s)
			s = string(r[:len(r)-1])
		}
		return strings.Trim(s, "' ")
	}
	base := fit(clean, 31)
	if base == "" {
		base = "_"
	}
	out := base
	for i := 2; used[strings.ToLower(out)]; i++ {
		suffix := fmt.Sprintf(" (%d)", i)
		out = fit(base, 31-len(suffix)) + suffix
	}
	used[strings.ToLower(out)] = true
	return out
}
