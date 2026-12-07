// Package egress is the outbound data policy (F-EXE-06, FR-E7, NFR-L1): it
// finds personal data and policy breaches in a report before it leaves the
// organisation, and masks the same patterns in tool previews (F-MCP-05).
//
// Detectors with a checksum (TCKN, IBAN mod-97, card Luhn) only fire on
// valid numbers, so ordinary 11-digit or 16-digit values are not flagged.
// A Finding carries the path and the kind — never the value — so findings
// can be logged, audited and shown to the model in a repair turn.
package egress

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Finding kinds.
const (
	KindEmail          = "email"
	KindPhone          = "phone_tr"
	KindTCKN           = "tckn"
	KindIBAN           = "iban"
	KindCard           = "card"
	KindSentinel       = "sentinel"
	KindForbiddenField = "forbidden_field"
	KindGroupTooSmall  = "group_too_small"
	KindTooLarge       = "too_large"
	KindUnreadable     = "unreadable"
)

// Finding is one policy breach. It never holds the offending value.
type Finding struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

func (f Finding) String() string { return f.Path + ": " + f.Kind }

var (
	reEmail    = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	reSentinel = regexp.MustCompile(`(?i)SNTL-[a-f0-9]{16}`) // WMS privacy probe marker
	// IBAN: country + check digits + 11..30 alphanumerics, spaces allowed.
	reIBAN = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?:\s?[A-Z0-9]{4}){2,7}(?:\s?[A-Z0-9]{1,4})?\b`)
	reCard = regexp.MustCompile(`\b(?:\d[ -]?){12,18}\d\b`)
	reTCKN = regexp.MustCompile(`\b[1-9]\d{10}\b`)
	// Turkish phone: optional +90 / 0090 / 0, area or mobile prefix 2xx–5xx, 7 digits.
	rePhone = regexp.MustCompile(`(?:\+90[\s.\-]?|\b0090[\s.\-]?|\b0[\s.\-]?|\b)\(?[2-5]\d{2}\)?[\s.\-]?\d{3}[\s.\-]?\d{2}[\s.\-]?\d{2}\b`)
)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidTCKN checks the Turkish identity number checksum.
func ValidTCKN(s string) bool {
	if len(s) != 11 || s[0] == '0' {
		return false
	}
	d := make([]int, 11)
	for i, r := range s {
		if r < '0' || r > '9' {
			return false
		}
		d[i] = int(r - '0')
	}
	odd := d[0] + d[2] + d[4] + d[6] + d[8]
	even := d[1] + d[3] + d[5] + d[7]
	if ((odd*7-even)%10+10)%10 != d[9] {
		return false
	}
	sum := 0
	for _, v := range d[:10] {
		sum += v
	}
	return sum%10 == d[10]
}

// ValidIBAN checks the ISO 13616 mod-97 checksum (TR IBANs are 26 chars).
func ValidIBAN(s string) bool {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	if strings.HasPrefix(s, "TR") && len(s) != 26 {
		return false
	}
	re := s[4:] + s[:4]
	rem := 0
	for _, r := range re {
		var v int
		switch {
		case r >= '0' && r <= '9':
			v = int(r - '0')
		case r >= 'A' && r <= 'Z':
			v = int(r-'A') + 10
		default:
			return false
		}
		if v >= 10 {
			rem = (rem*100 + v) % 97
		} else {
			rem = (rem*10 + v) % 97
		}
	}
	return rem == 1
}

// ValidLuhn checks a card number (13–19 digits).
func ValidLuhn(s string) bool {
	s = digitsOnly(s)
	if len(s) < 13 || len(s) > 19 {
		return false
	}
	sum, alt := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		n := int(s[i] - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

type detector struct {
	kind  string
	re    *regexp.Regexp
	valid func(string) bool
}

// Order matters: IBAN before card before TCKN before phone, so one value is
// reported once, as its most specific kind.
var detectors = []detector{
	{KindSentinel, reSentinel, nil},
	{KindEmail, reEmail, nil},
	{KindIBAN, reIBAN, ValidIBAN},
	{KindCard, reCard, ValidLuhn},
	{KindTCKN, reTCKN, ValidTCKN},
	{KindPhone, rePhone, func(s string) bool { n := len(digitsOnly(s)); return n == 10 || n == 11 || n == 12 || n == 14 }},
}

// MaskSentinels removes WMS privacy probe markers from diagnostic text.
func MaskSentinels(s string) string { return reSentinel.ReplaceAllString(s, "[MASKED:sentinel]") }

// DetectText returns the kinds of personal data found in s (each kind once).
func DetectText(s string) []string {
	var kinds []string
	for _, d := range detectors {
		hit := false
		s = d.re.ReplaceAllStringFunc(s, func(m string) string {
			if d.valid == nil || d.valid(m) {
				hit = true
				return " "
			}
			return m
		})
		if hit {
			kinds = append(kinds, d.kind)
		}
	}
	return kinds
}

// Mask replaces personal data in s with [MASKED:<kind>] and counts the hits
// (tool previews, F-MCP-05).
func Mask(s string) (string, int) {
	n := 0
	for _, d := range detectors {
		s = d.re.ReplaceAllStringFunc(s, func(m string) string {
			if d.valid != nil && !d.valid(m) {
				return m
			}
			n++
			return "[MASKED:" + d.kind + "]"
		})
	}
	return s, n
}

// Rules are the per-template limits (embassy_report_templates).
type Rules struct {
	ForbiddenFields []string // field / column names that may not appear (case-insensitive)
	MinGroupSize    int      // aggregated rows: GroupCountField must be >= this
	GroupCountField string   // default "count"
	MaxBytes        int      // 0 = no limit
}

func (r Rules) forbidden() map[string]bool {
	m := map[string]bool{}
	for _, f := range r.ForbiddenFields {
		if f = strings.ToLower(strings.TrimSpace(f)); f != "" {
			m[f] = true
		}
	}
	return m
}

func (r Rules) countField() string {
	if r.GroupCountField == "" {
		return "count"
	}
	return strings.ToLower(r.GroupCountField)
}

func sorted(f []Finding) []Finding {
	sort.SliceStable(f, func(i, j int) bool {
		if f[i].Path != f[j].Path {
			return f[i].Path < f[j].Path
		}
		return f[i].Kind < f[j].Kind
	})
	return f
}

// ScanJSON checks a JSON report.
func ScanJSON(data []byte, r Rules) []Finding {
	var out []Finding
	if r.MaxBytes > 0 && len(data) > r.MaxBytes {
		out = append(out, Finding{"$", KindTooLarge})
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return append(out, Finding{"$", KindUnreadable})
	}
	forb, cf := r.forbidden(), r.countField()
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				p := path + "." + MaskSentinels(k)
				if reSentinel.MatchString(k) {
					out = append(out, Finding{p, KindSentinel})
				}
				if forb[strings.ToLower(k)] {
					out = append(out, Finding{p, KindForbiddenField})
				}
				if r.MinGroupSize > 0 && strings.ToLower(k) == cf {
					if n, err := strconv.ParseFloat(fmt.Sprint(x[k]), 64); err == nil && n < float64(r.MinGroupSize) {
						out = append(out, Finding{p, KindGroupTooSmall})
					}
				}
				walk(p, x[k])
			}
		case []any:
			for i, e := range x {
				walk(fmt.Sprintf("%s[%d]", path, i), e)
			}
		case string:
			for _, k := range DetectText(x) {
				out = append(out, Finding{path, k})
			}
		case json.Number:
			for _, k := range DetectText(x.String()) {
				out = append(out, Finding{path, k})
			}
		}
	}
	walk("$", v)
	return sorted(out)
}

// ScanCSV checks a CSV report (header row first).
func ScanCSV(data []byte, delimiter rune, r Rules) []Finding {
	var out []Finding
	if r.MaxBytes > 0 && len(data) > r.MaxBytes {
		out = append(out, Finding{"$", KindTooLarge})
	}
	cr := csv.NewReader(bytes.NewReader(data))
	if delimiter != 0 {
		cr.Comma = delimiter
	}
	cr.FieldsPerRecord = -1
	recs, err := cr.ReadAll()
	if err != nil || len(recs) == 0 {
		return append(out, Finding{"$", KindUnreadable})
	}
	head := recs[0]
	forb, cf := r.forbidden(), r.countField()
	countCol := -1
	for i, h := range head {
		name := strings.ToLower(strings.TrimSpace(h))
		path := "header." + MaskSentinels(h)
		if reSentinel.MatchString(h) {
			out = append(out, Finding{path, KindSentinel})
		}
		if forb[name] {
			out = append(out, Finding{path, KindForbiddenField})
		}
		if name == cf {
			countCol = i
		}
	}
	for ri, row := range recs[1:] {
		for ci, cell := range row {
			col := strconv.Itoa(ci)
			if ci < len(head) {
				col = MaskSentinels(head[ci])
			}
			p := fmt.Sprintf("row[%d].%s", ri+1, col)
			for _, k := range DetectText(cell) {
				out = append(out, Finding{p, k})
			}
			if ci == countCol && r.MinGroupSize > 0 {
				if n, err := strconv.ParseFloat(strings.TrimSpace(cell), 64); err == nil && n < float64(r.MinGroupSize) {
					out = append(out, Finding{p, KindGroupTooSmall})
				}
			}
		}
	}
	return sorted(out)
}
