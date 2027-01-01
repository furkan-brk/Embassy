// Reads CSV text and Excel workbooks into one plain table.

package templatefile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

func isOLE(b []byte) bool { return bytes.HasPrefix(b, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")) }

// oleReason: a password puts a new workbook into the old container format.
func oleReason(b []byte) error {
	name := []byte("E\x00n\x00c\x00r\x00y\x00p\x00t\x00e\x00d\x00P\x00a\x00c\x00k\x00a\x00g\x00e\x00")
	if bytes.Contains(b, name) {
		return ErrEncrypted
	}
	return ErrOldExcel
}

// decode returns UTF-8. Turkish Excel saves plain "CSV" as Windows-1254.
func decode(b []byte) (string, error) {
	var err error
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}), bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		b, err = unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(b)
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		b = b[3:]
	case !utf8.Valid(b):
		b, err = charmap.Windows1254.NewDecoder().Bytes(b)
	}
	if err != nil || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return "", ErrUnreadable
	}
	return string(b), nil
}

func readCSV(data []byte) (table, error) {
	s, err := decode(data)
	if err != nil {
		return table{}, err
	}
	if strings.Trim(s, ";,|\t\r\n \"") == "" { // an exported empty sheet
		return table{}, ErrEmpty
	}
	skipped := 0
	delimiter := rune(0)
	// Excel's own first line naming the delimiter.
	if line, rest, ok := strings.Cut(s, "\n"); ok && strings.HasPrefix(strings.ToLower(line), "sep=") {
		if d := strings.TrimRight(line[4:], "\r"); len(d) == 1 && strings.Contains(",;\t|", d) {
			delimiter, s, skipped = rune(d[0]), rest, 1
		}
	}
	if delimiter == 0 {
		delimiter = findDelimiter(s)
	}
	t := table{delimiter: delimiter}
	r := newReader(s, delimiter)
	cells := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return t, nil
		}
		if err != nil {
			return table{}, ErrUnreadable
		}
		line, _ := r.FieldPos(0)
		out := row{number: line + skipped, cells: make([]cell, len(rec))}
		for i, v := range rec {
			if v = strings.TrimSpace(v); v != "" {
				out.cells[i] = cell{text, v}
			}
		}
		if out.filled() == 0 {
			continue
		}
		t.rows = append(t.rows, out)
		if cells += len(rec); len(t.rows) > maxRows || cells > maxCells {
			return table{}, ErrTooLarge
		}
	}
}

func newReader(s string, delimiter rune) *csv.Reader {
	r := csv.NewReader(strings.NewReader(s))
	r.Comma = delimiter
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r
}

// findDelimiter takes the one that splits most early lines into the same
// number of fields; between equals, the one that gives more fields.
func findDelimiter(s string) rune {
	best, bestShare, bestFields := ',', 0.0, 1
	for _, d := range []rune{';', '\t', ',', '|'} {
		r := newReader(s, d)
		counts, lines := map[int]int{}, 0
		for lines < 50 {
			rec, err := r.Read()
			if err != nil {
				break
			}
			if strings.TrimSpace(strings.Join(rec, "")) == "" {
				continue
			}
			lines++
			if len(rec) > 1 {
				counts[len(rec)]++
			}
		}
		for fields, n := range counts {
			share := float64(n) / float64(lines)
			if share > bestShare || share == bestShare && fields > bestFields {
				best, bestShare, bestFields = d, share, fields
			}
		}
	}
	return best
}

func readWorkbook(data []byte, want string) (table, error) {
	if !bytes.HasPrefix(data, []byte("PK")) {
		return table{}, ErrUnreadable
	}
	// Equal limits keep every sheet in memory: excelize writes larger ones to
	// a temporary file.
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: maxUnzip, UnzipXMLSizeLimit: maxUnzip})
	if err != nil {
		if strings.Contains(err.Error(), "unzip size exceeds") {
			return table{}, ErrTooLarge
		}
		return table{}, ErrUnreadable
	}
	defer f.Close()
	if _, ok := f.Pkg.Load("xl/vbaProject.bin"); ok {
		return table{}, ErrMacros
	}
	var t table
	for _, name := range f.GetSheetList() {
		visible, err := f.GetSheetVisible(name)
		if err == nil && visible && hasData(f, name) {
			t.sheets = append(t.sheets, name)
		}
	}
	if len(t.sheets) == 0 {
		return table{}, ErrEmpty
	}
	t.sheet = t.sheets[0]
	if want != "" {
		t.sheet = ""
		for _, name := range t.sheets {
			if name == want {
				t.sheet = name
			}
		}
		if t.sheet == "" {
			return table{}, ErrSheet
		}
	}
	return t, t.readSheet(f)
}

func hasData(f *excelize.File, name string) bool {
	rows, err := f.Rows(name)
	if err != nil { // a chart sheet
		return false
	}
	defer rows.Close()
	for n := 0; n < maxRows && rows.Next(); n++ {
		cols, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return false
		}
		if strings.TrimSpace(strings.Join(cols, "")) != "" {
			return true
		}
	}
	return false
}

func (t *table) readSheet(f *excelize.File) error {
	rows, err := f.Rows(t.sheet)
	if err != nil {
		return ErrUnreadable
	}
	defer rows.Close()
	// Plain values first: this pass streams, so a sheet that is too large is
	// refused before anything loads it whole.
	var raw [][]string
	cells := 0
	for rows.Next() {
		cols, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return ErrUnreadable
		}
		for len(cols) > 0 && strings.TrimSpace(cols[len(cols)-1]) == "" {
			cols = cols[:len(cols)-1]
		}
		raw = append(raw, append([]string(nil), cols...))
		if cells += len(cols); len(raw) > maxRows || cells > maxCells || len(cols) > maxColumns {
			return ErrTooLarge
		}
	}
	if rows.Error() != nil {
		return ErrUnreadable
	}

	props, err := f.GetWorkbookProps()
	if err != nil {
		return ErrUnreadable
	}
	kinds := styleKinds{file: f, seen: map[int]kind{}, old: props.Date1904 != nil && *props.Date1904}
	all := make([]row, len(raw))
	for r, cols := range raw {
		all[r] = row{number: r + 1, cells: make([]cell, len(cols))}
		for c, v := range cols {
			if v = strings.TrimSpace(v); v == "" {
				continue
			}
			if all[r].cells[c], err = kinds.cell(t.sheet, c+1, r+1, v); err != nil {
				return ErrUnreadable
			}
		}
	}
	if err := t.spread(f, all); err != nil {
		return err
	}
	for _, r := range all {
		if r.filled() > 0 {
			t.rows = append(t.rows, r)
		}
	}
	return nil
}

// spread repeats a value merged over several rows in each of them, and
// remembers the merges across columns for the header.
func (t *table) spread(f *excelize.File, all []row) error {
	merged, err := f.GetMergeCells(t.sheet, true)
	if err != nil {
		return ErrUnreadable
	}
	t.spans = map[int][]span{}
	for _, m := range merged {
		c1, r1, err1 := excelize.CellNameToCoordinates(m.GetStartAxis())
		c2, r2, err2 := excelize.CellNameToCoordinates(m.GetEndAxis())
		if err := errors.Join(err1, err2); err != nil {
			return ErrUnreadable
		}
		if r1 > len(all) || c1 > maxColumns {
			continue
		}
		t.spans[r1] = append(t.spans[r1], span{c1 - 1, min(c2, maxColumns) - 1})
		value := all[r1-1].at(c1 - 1)
		if c1 != c2 || value.kind == empty {
			continue
		}
		for r := r1; r < min(r2, len(all)); r++ {
			for len(all[r].cells) < c1 {
				all[r].cells = append(all[r].cells, cell{})
			}
			all[r].cells[c1-1] = value
		}
	}
	return nil
}

// styleKinds tells dates from numbers: a workbook stores both as numbers.
type styleKinds struct {
	file *excelize.File
	seen map[int]kind
	old  bool // the workbook counts days from 1904
}

func (s styleKinds) cell(sheet string, col, line int, v string) (cell, error) {
	at, err := excelize.CoordinatesToCellName(col, line)
	if err != nil {
		return cell{}, err
	}
	typ, err := s.file.GetCellType(sheet, at)
	if err != nil {
		return cell{}, err
	}
	switch typ {
	case excelize.CellTypeError:
		return cell{}, nil
	case excelize.CellTypeBool:
		return cell{boolean, strconv.FormatBool(v == "1" || strings.EqualFold(v, "true"))}, nil
	case excelize.CellTypeUnset, excelize.CellTypeNumber:
	default:
		return cell{text, v}, nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return cell{text, v}, nil
	}
	id, err := s.file.GetCellStyle(sheet, at)
	if err != nil {
		return cell{}, err
	}
	k, ok := s.seen[id]
	if !ok {
		k = number
		if style, err := s.file.GetStyle(id); err == nil {
			k = formatKind(style)
		}
		s.seen[id] = k
	}
	if k == number {
		return cell{number, strconv.FormatFloat(n, 'f', -1, 64)}, nil
	}
	when, err := excelize.ExcelDateToTime(n, s.old)
	if err != nil {
		return cell{number, strconv.FormatFloat(n, 'f', -1, 64)}, nil
	}
	switch {
	case k == text:
		return cell{text, when.Format("15:04")}, nil
	case n != math.Trunc(n):
		return cell{dateTime, when.Format("2006-01-02 15:04")}, nil
	}
	return cell{date, when.Format("2006-01-02")}, nil
}

var reFormatNoise = regexp.MustCompile(`"[^"]*"|\[[^\]]*\]|\\.|_.|\*.`)

// formatKind is date, text (a time of day) or number.
func formatKind(s *excelize.Style) kind {
	if s.CustomNumFmt != nil {
		code := strings.ToLower(reFormatNoise.ReplaceAllString(*s.CustomNumFmt, ""))
		switch {
		case strings.Contains(code, "general"):
			return number
		case strings.ContainsAny(code, "yd"):
			return date
		case strings.Contains(code, "h") || strings.Contains(code, "ss"):
			return text
		}
		return number
	}
	switch n := s.NumFmt; {
	case n >= 14 && n <= 17, n == 22, n >= 27 && n <= 31, n == 36, n >= 50 && n <= 54, n == 57, n == 58:
		return date
	case n >= 18 && n <= 21, n >= 32 && n <= 35, n >= 45 && n <= 47, n == 55, n == 56:
		return text
	}
	return number
}
