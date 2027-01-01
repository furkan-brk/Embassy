// Decides the type of a column from all of its values.

package templatefile

import (
	"regexp"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/egress"
	"github.com/agenttale/shared/pkg/llm"
)

var (
	reDigits  = regexp.MustCompile(`^\d+$`)
	reInteger = regexp.MustCompile(`^-?(0|[1-9]\d*)$`)
	// 1234.5 and 1,234.5
	rePoint = regexp.MustCompile(`^-?((0|[1-9]\d*)(\.\d+)?|[1-9]\d{0,2}(,\d{3})+(\.\d+)?)$`)
	// 1234,5 and 1.234,5
	reComma = regexp.MustCompile(`^-?((0|[1-9]\d*)(,\d+)?|[1-9]\d{0,2}(\.\d{3})+(,\d+)?)$`)
)

var boolWords = map[string]string{
	"true": "true", "evet": "true", "yes": "true", "dogru": "true",
	"false": "false", "hayir": "false", "no": "false", "yanlis": "false",
}

var (
	isoDates      = []string{"2006-01-02"}
	dayFirstDates = []string{"2.1.2006", "2/1/2006", "2-1-2006", "2006.1.2", "2006/1/2"}
	monthFirst    = []string{"1/2/2006"}
	dateTimes     = []string{"2006-01-02 15:04", "2006-01-02 15:04:05", "2006-01-02T15:04:05", time.RFC3339,
		"2.1.2006 15:04", "2.1.2006 15:04:05", "2/1/2006 15:04", "2/1/2006 15:04:05", "1/2/2006 15:04", "1/2/2006 15:04:05"}
)

func parseDate(s string, layouts []string) (string, bool) {
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

func isDateTime(s string) bool {
	_, ok := parseDate(s, dateTimes)
	return ok
}

// looksLikeValue tells a data cell from a header cell.
func looksLikeValue(s string) bool {
	s = strings.TrimSpace(s)
	if rePoint.MatchString(s) || reComma.MatchString(s) || reDigits.MatchString(s) || isDateTime(s) {
		return true
	}
	_, a := parseDate(s, isoDates)
	_, b := parseDate(s, dayFirstDates)
	_, c := parseDate(s, monthFirst)
	return a || b || c
}

// decimalComma decides for the whole file whether 1,5 is one and a half.
// known is false when the file itself never shows it.
func decimalComma(rows []row, delimiter rune) (comma, known bool) {
	commas, points := 0, 0
	for _, r := range rows {
		for _, c := range r.cells {
			if c.kind != text {
				continue
			}
			switch p, k := rePoint.MatchString(c.text), reComma.MatchString(c.text); {
			case k && !p:
				commas++
			case p && !k:
				points++
			}
		}
	}
	if commas != points {
		return commas > points, true
	}
	return delimiter == ';', false
}

// inferColumn returns the column without its name and every value as the
// report has to write it (decimal point; the caller puts a comma back).
func inferColumn(values []cell, comma, known bool) (Column, []string) {
	out := make([]string, len(values))
	col := Column{Type: llm.CSVString, Required: len(values) > 0}
	filled, numbers, dates, times, bools, codes := 0, 0, 0, 0, 0, 0
	personal := false
	for i, v := range values {
		out[i] = v.text
		if v.kind == empty {
			col.Required = false
			continue
		}
		filled++
		personal = personal || len(egress.DetectText(v.text)) > 0
		switch v.kind {
		case number:
			if digitCount(v.text) > longestIntegers && !strings.ContainsAny(v.text, ".eE") {
				codes++
			} else {
				numbers++
			}
		case date:
			dates++
		case dateTime:
			times++
		case boolean:
			bools++
		case text:
			_, isBool := boolWords[foldTurkish(strings.ToLower(v.text))]
			switch {
			case isCode(v.text):
				codes++
			case numberPattern(comma).MatchString(v.text):
				numbers++
			case isBool:
				bools++
			case isDateTime(v.text):
				times++
			default:
				if _, ok := columnDate(v.text, false); ok {
					dates++
				} else if _, ok := columnDate(v.text, true); ok {
					dates++
				}
			}
		}
	}
	note := func(n string) { col.Notes = append(col.Notes, n) }
	switch {
	case filled == 0:
		if len(values) > 0 {
			note(NoteEmpty)
		}
	case numbers == filled:
		col.Type = llm.CSVInt
		ambiguous := false
		for i, v := range values {
			if v.kind == text {
				ambiguous = ambiguous || !known && !reInteger.MatchString(v.text) && rePoint.MatchString(v.text) && reComma.MatchString(v.text)
				out[i] = plainNumber(v.text, comma)
			}
			if out[i] != "" && !reInteger.MatchString(out[i]) {
				col.Type = llm.CSVNumber
			}
		}
		if ambiguous {
			note(NoteAmbiguous)
		}
	case dates == filled:
		if inferDates(values, out) {
			col.Type = llm.CSVDate
			for i, v := range values {
				if v.kind == text && v.text != out[i] {
					note(NoteDateFormat)
					break
				}
			}
		} else {
			note(NoteMixed)
		}
	case bools == filled:
		col.Type = llm.CSVBool
		words := false
		for i, v := range values {
			if v.kind == text {
				out[i] = boolWords[foldTurkish(strings.ToLower(v.text))]
				words = words || !strings.EqualFold(out[i], v.text)
			}
		}
		if words {
			note(NoteBoolWords)
		}
	case times > 0 && times+dates == filled:
		note(NoteDateTime)
	case codes > 0 && codes+numbers == filled:
		note(NoteCode)
	case numbers+dates+times+bools+codes > 0:
		note(NoteMixed)
	}
	if personal {
		note(NotePersonal)
	}
	return col, out
}

// inferDates writes every date as YYYY-MM-DD, reading 3/4/2026 day first
// unless some row proves the other order.
func inferDates(values []cell, out []string) bool {
	for _, month := range []bool{false, true} {
		ok := true
		for i, v := range values {
			if v.kind != text {
				continue
			}
			d, good := columnDate(v.text, month)
			ok = ok && good
			out[i] = d
		}
		if ok {
			return true
		}
	}
	for i, v := range values {
		out[i] = v.text
	}
	return false
}

func columnDate(s string, month bool) (string, bool) {
	if d, ok := parseDate(s, isoDates); ok {
		return d, true
	}
	if month {
		return parseDate(s, monthFirst)
	}
	return parseDate(s, dayFirstDates)
}

// isCode: digits whose meaning a number would lose, such as 007.
func isCode(s string) bool {
	return reDigits.MatchString(s) && (len(s) > 1 && s[0] == '0' || len(s) > longestIntegers)
}

func digitCount(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}

func numberPattern(comma bool) *regexp.Regexp {
	if comma {
		return reComma
	}
	return rePoint
}

func plainNumber(s string, comma bool) string {
	if comma {
		return strings.Replace(strings.ReplaceAll(s, ".", ""), ",", ".", 1)
	}
	return strings.ReplaceAll(s, ",", "")
}
