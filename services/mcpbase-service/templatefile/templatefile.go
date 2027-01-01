// Package templatefile turns an example CSV or Excel file into a draft of a
// report template: its columns, their types and what the Officer should check.
// It works by fixed rules, so one file always gives one draft, and it keeps
// nothing of the file.
package templatefile

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"unicode"

	"github.com/agenttale/shared/pkg/egress"
	"github.com/agenttale/shared/pkg/llm"
)

// Limits of one file.
const (
	MaxBytes   = 5 << 20
	maxUnzip   = 48 << 20
	maxRows    = 50_000
	maxCells   = 500_000
	maxColumns = 200

	sampleRunes     = 60
	headerChoices   = 12
	headerScan      = 40
	longestIntegers = 15 // digits a spreadsheet keeps exactly
)

// Reasons a file is refused.
var (
	ErrUnsupported = errors.New("only .csv and .xlsx files are read")
	ErrOldExcel    = errors.New("old .xls workbook")
	ErrMacros      = errors.New("workbook has macros")
	ErrEncrypted   = errors.New("workbook is password protected")
	ErrUnreadable  = errors.New("file cannot be read")
	ErrEmpty       = errors.New("file has no table")
	ErrTooLarge    = errors.New("file is too large")
	ErrSheet       = errors.New("no such sheet")
	ErrHeaderRow   = errors.New("no such header row")
)

// Notes on a column or on the whole draft. The panel words them.
const (
	NoteCode       = "code"             // digits kept as text: leading zero or too long
	NoteDateFormat = "date_format"      // dates were not written YYYY-MM-DD
	NoteDateTime   = "date_time"        // dates carry a time, so the column is text
	NoteBoolWords  = "bool_words"       // yes/no words become true/false
	NoteEmpty      = "empty"            // no value in any row
	NoteMixed      = "mixed"            // several kinds of value, so text
	NoteAmbiguous  = "ambiguous_number" // 1.234 may be 1234 or 1,234
	NoteUnnamed    = "unnamed"          // the header cell was empty
	NoteDuplicate  = "duplicate"        // the name was used before
	NotePersonal   = "personal"         // values look like personal data

	NoteTotalRow  = "total_row"        // closing total or note rows were left out
	NoteNoRows    = "no_rows"          // only a header, so every type is a guess
	NoteHeader    = "header_uncertain" // the header row may not be a header
	NoteTwoHeader = "two_row_header"   // a merged header was joined with the row below
)

// Input is the uploaded file and what the Officer chose on screen.
type Input struct {
	Filename  string
	Data      []byte
	Sheet     string // empty: the first sheet with data
	HeaderRow int    // row number as the spreadsheet shows it; 0: find it
}

// Column is one proposed column.
type Column struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Sample   string   `json:"sample,omitempty"` // for the screen only, personal data masked
	Notes    []string `json:"notes,omitempty"`
}

// HeaderChoice is a row that could be the header.
type HeaderChoice struct {
	Row  int    `json:"row"`
	Text string `json:"text"`
}

// Draft is what the panel fills its form with. Nothing in it is stored.
type Draft struct {
	TemplateID       string         `json:"templateId"`
	Name             string         `json:"name"`
	Sheet            string         `json:"sheet,omitempty"`
	Sheets           []string       `json:"sheets,omitempty"`
	HeaderRow        int            `json:"headerRow"`
	HeaderChoices    []HeaderChoice `json:"headerChoices"`
	Rows             int            `json:"rows"`
	Delimiter        string         `json:"delimiter,omitempty"`
	DecimalSeparator string         `json:"decimalSeparator,omitempty"`
	Columns          []Column       `json:"columns"`
	Notes            []string       `json:"notes,omitempty"`
}

// Spec is the CSV template the draft stands for.
func (d Draft) Spec() llm.CSVSpec {
	s := llm.CSVSpec{Delimiter: d.Delimiter, DecimalSeparator: d.DecimalSeparator}
	for _, c := range d.Columns {
		s.Columns = append(s.Columns, llm.CSVColumn{Name: c.Name, Type: c.Type, Required: c.Required})
	}
	return s
}

type kind int

const (
	empty kind = iota
	text
	number
	date
	dateTime
	boolean
)

type cell struct {
	kind kind
	text string // numbers as 12.5, dates as 2026-12-18, text as written
}

type row struct {
	number int // as the spreadsheet or text editor shows it
	cells  []cell
}

func (r row) at(i int) cell {
	if i < len(r.cells) {
		return r.cells[i]
	}
	return cell{}
}

func (r row) filled() int {
	n := 0
	for _, c := range r.cells {
		if c.kind != empty {
			n++
		}
	}
	return n
}

type table struct {
	rows      []row // blank rows are left out
	spans     map[int][]span
	sheet     string
	sheets    []string
	delimiter rune // 0 for a workbook
}

// span is a merged block in the row it starts in; columns are zero based.
type span struct{ first, last int }

// Convert reads the file and proposes a template.
func Convert(in Input) (Draft, error) {
	d, _, err := convert(in)
	return d, err
}

// convert also returns the data rows written the way the draft asks for.
func convert(in Input) (Draft, [][]string, error) {
	if len(in.Data) == 0 {
		return Draft{}, nil, ErrEmpty
	}
	if len(in.Data) > MaxBytes {
		return Draft{}, nil, ErrTooLarge
	}
	var (
		t   table
		err error
	)
	switch ext := strings.ToLower(path.Ext(in.Filename)); {
	case isOLE(in.Data):
		return Draft{}, nil, oleReason(in.Data)
	case ext == ".xls":
		return Draft{}, nil, ErrOldExcel
	case ext == ".xlsm", ext == ".xltm", ext == ".xlsb":
		return Draft{}, nil, ErrMacros
	case ext == ".xlsx":
		t, err = readWorkbook(in.Data, in.Sheet)
	case ext == ".csv":
		t, err = readCSV(in.Data)
	default:
		return Draft{}, nil, ErrUnsupported
	}
	if err != nil {
		return Draft{}, nil, err
	}
	if len(t.rows) == 0 {
		return Draft{}, nil, ErrEmpty
	}
	return t.draft(in)
}

func (t table) draft(in Input) (Draft, [][]string, error) {
	d := Draft{Sheet: t.sheet, Sheets: t.sheets}
	d.Name, d.TemplateID = names(in.Filename)
	for _, r := range t.rows[:min(len(t.rows), headerChoices)] {
		d.HeaderChoices = append(d.HeaderChoices, HeaderChoice{r.number, rowText(r)})
	}

	at, sure := t.findHeader()
	if in.HeaderRow > 0 {
		at, sure = -1, true
		for i, r := range t.rows {
			if r.number == in.HeaderRow {
				at = i
			}
		}
		if at < 0 {
			return Draft{}, nil, ErrHeaderRow
		}
	}
	d.HeaderRow = t.rows[at].number
	if !sure {
		d.Notes = append(d.Notes, NoteHeader)
	}
	if !choiceHas(d.HeaderChoices, d.HeaderRow) {
		d.HeaderChoices = append(d.HeaderChoices, HeaderChoice{d.HeaderRow, rowText(t.rows[at])})
	}

	header, two := t.headerNames(at)
	data := t.rows[at+1:]
	if two {
		data = data[1:]
		d.Notes = append(d.Notes, NoteTwoHeader)
	}
	width := 0
	for _, r := range append([]row{{cells: header}}, data...) {
		for i := len(r.cells) - 1; i >= width; i-- {
			if r.cells[i].kind != empty {
				width = i + 1
			}
		}
	}
	if width == 0 {
		return Draft{}, nil, ErrEmpty
	}
	if width > maxColumns {
		return Draft{}, nil, ErrTooLarge
	}
	kept := dropClosing(data, width)
	if len(kept) < len(data) {
		d.Notes = append(d.Notes, NoteTotalRow)
	}
	if len(kept) == 0 {
		d.Notes = append(d.Notes, NoteNoRows)
	}
	d.Rows = len(kept)

	comma, known := decimalComma(kept, t.delimiter)
	out := make([][]string, len(kept))
	for i := range out {
		out[i] = make([]string, 0, width)
	}
	used := map[string]bool{}
	anyComma := false
	for c := range width {
		values := make([]cell, len(kept))
		blank := true
		for i, r := range kept {
			values[i] = r.at(c)
			blank = blank && values[i].kind == empty
		}
		name := ""
		if c < len(header) {
			name = header[c].text
		}
		if name == "" && blank { // a spacer column
			continue
		}
		col, written := inferColumn(values, comma, known)
		col.Name, col.Notes = columnName(name, c, used, col.Notes)
		if col.Type == llm.CSVNumber && comma && t.delimiter != 0 && t.delimiter != ',' {
			// The file's own decimal comma is kept; next to a comma delimiter
			// every such cell would need quotes, so there it becomes a point.
			col.Type, anyComma = llm.CSVDecimal, true
			for i := range written {
				written[i] = strings.Replace(written[i], ".", ",", 1)
			}
		}
		col.Sample = sample(values, written)
		d.Columns = append(d.Columns, col)
		for i := range out {
			out[i] = append(out[i], written[i])
		}
	}
	if t.delimiter != 0 && t.delimiter != ',' {
		d.Delimiter = string(t.delimiter)
	}
	if anyComma {
		d.DecimalSeparator = ","
	}
	return d, out, nil
}

// findHeader is the first row that fills most of the table's width with text.
// sure is false when no such row exists and the widest early row stands in.
func (t table) findHeader() (at int, sure bool) {
	scan := t.rows[:min(len(t.rows), headerScan)]
	width := 0
	for _, r := range scan {
		width = max(width, r.filled())
	}
	need := int(math.Ceil(float64(width) * 0.6))
	fallback := -1
	for i, r := range scan {
		if r.filled() < need {
			continue
		}
		if fallback < 0 {
			fallback = i
		}
		words := true
		for _, c := range r.cells {
			words = words && (c.kind == empty || c.kind == text && !looksLikeValue(c.text))
		}
		if words {
			return i, true
		}
	}
	return fallback, false
}

// headerNames joins a header whose merged cells group the row below, such as
// "Stok" over "mevcut" and "rezerve".
func (t table) headerNames(at int) ([]cell, bool) {
	top := t.rows[at]
	names := make([]cell, len(top.cells))
	for i, c := range top.cells {
		names[i] = cell{c.kind, clean(c.text)}
	}
	var groups []span
	for _, s := range t.spans[top.number] {
		if s.last > s.first {
			groups = append(groups, s)
		}
	}
	if len(groups) == 0 || at+1 >= len(t.rows) || t.rows[at+1].number != top.number+1 {
		return names, false
	}
	below := t.rows[at+1]
	for _, c := range below.cells {
		if c.kind != empty && (c.kind != text || looksLikeValue(c.text)) {
			return names, false
		}
	}
	joined := false
	for _, g := range groups {
		for c := g.first; c <= g.last; c++ {
			sub := clean(below.at(c).text)
			if sub == "" {
				continue
			}
			for len(names) <= c {
				names = append(names, cell{})
			}
			names[c] = cell{text, strings.TrimSpace(clean(top.at(g.first).text) + " " + sub)}
			joined = true
		}
	}
	if !joined {
		return names, false
	}
	for c := range below.cells {
		for len(names) <= c {
			names = append(names, cell{})
		}
		if names[c].text == "" {
			names[c] = cell{below.cells[c].kind, clean(below.cells[c].text)}
		}
	}
	return names, true
}

var totals = []string{"toplam", "genel toplam", "ara toplam", "total", "grand total", "subtotal", "sum"}

// dropClosing leaves out the total and remark rows under the table.
func dropClosing(rows []row, width int) []row {
	for len(rows) > 0 {
		last := rows[len(rows)-1]
		first := ""
		for _, c := range last.cells {
			if c.kind != empty {
				first = strings.TrimRight(foldTurkish(strings.ToLower(clean(c.text))), " :")
				break
			}
		}
		closing := width >= 3 && last.filled() == 1
		for _, w := range totals {
			closing = closing || first == w
		}
		if !closing {
			break
		}
		rows = rows[:len(rows)-1]
	}
	return rows
}

func columnName(name string, at int, used map[string]bool, notes []string) (string, []string) {
	if name == "" {
		name = fmt.Sprintf("column_%d", at+1)
		notes = append(notes, NoteUnnamed)
	}
	base := name
	for n := 2; used[strings.ToLower(name)]; n++ {
		name = fmt.Sprintf("%s_%d", base, n)
	}
	if name != base {
		notes = append(notes, NoteDuplicate)
	}
	used[strings.ToLower(name)] = true
	return name, notes
}

// sample is the first value as the report will write it.
func sample(values []cell, written []string) string {
	for i, v := range values {
		if v.kind != empty && written[i] != "" {
			return shorten(written[i])
		}
	}
	return ""
}

func shorten(s string) string {
	s, _ = egress.Mask(clean(s))
	if r := []rune(s); len(r) > sampleRunes {
		return string(r[:sampleRunes-1]) + "…"
	}
	return s
}

func rowText(r row) string {
	var parts []string
	for _, c := range r.cells {
		if c.kind != empty {
			parts = append(parts, clean(c.text))
		}
	}
	return shorten(strings.Join(parts, " · "))
}

func choiceHas(choices []HeaderChoice, number int) bool {
	for _, c := range choices {
		if c.Row == number {
			return true
		}
	}
	return false
}

// clean puts a value on one line without control or invisible characters.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

var turkish = strings.NewReplacer("ı", "i", "İ", "i", "i̇", "i", "ş", "s", "Ş", "s", "ğ", "g", "Ğ", "g",
	"ü", "u", "Ü", "u", "ö", "o", "Ö", "o", "ç", "c", "Ç", "c")

func foldTurkish(s string) string { return turkish.Replace(s) }

// names makes the template's name and id from the file name.
func names(filename string) (name, id string) {
	base := path.Base(strings.ReplaceAll(filename, `\`, "/"))
	base = strings.TrimSuffix(base, path.Ext(base))
	name = clean(strings.NewReplacer("_", " ", "-", " ").Replace(base))
	var b strings.Builder
	for _, r := range strings.ToLower(foldTurkish(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	id = b.String()
	if len(id) > 60 {
		id = id[:60]
	}
	return name, strings.Trim(id, "-")
}
