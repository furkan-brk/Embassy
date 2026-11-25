package toolgate

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Test previews (F-MCP-05, FR-M5, UC-04): the operator calls a tool with real
// data and sees at most 2 KiB, with personal data masked. The preview is
// returned to the caller ONLY — it is never written to the catalogue, a call
// log, the audit log or any file; the audit gets {tool, ok, bytes}.

// PreviewBytes is the preview size.
const PreviewBytes = 2 << 10

// ErrConfirmConfidential: testing a Confidential tool needs an explicit confirmation.
var ErrConfirmConfidential = errors.New("toolgate: testing a confidential tool needs confirm_confidential=true")

// Preview is a test call's answer.
type Preview struct {
	Tool      string `json:"tool"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status"`
	Bytes     int    `json:"bytes"`     // upstream body size seen (pre-truncation cap applies)
	Truncated bool   `json:"truncated"` // preview shorter than the body
	Masked    int    `json:"masked"`    // how many values were masked
	Preview   string `json:"preview"`
}

type maskRule struct {
	name string
	re   *regexp.Regexp
}

// maskRules cover the plan's list (e-posta, telefon, TCKN, IBAN) plus card
// numbers. Order matters: IBAN before phone, card before TCKN.
var maskRules = []maskRule{
	{"email", regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)},
	{"iban", regexp.MustCompile(`\b[A-Z]{2}\d{2}(?:\s?[A-Z0-9]{4}){3,7}(?:\s?[A-Z0-9]{1,3})?\b`)},
	{"card", regexp.MustCompile(`\b(?:\d[ -]?){15,18}\d\b`)},
	{"tckn", regexp.MustCompile(`\b[1-9]\d{10}\b`)},
	{"phone", regexp.MustCompile(`(?:\+|\b00)?\d{1,3}?[\s.\-]?\(?\d{3}\)?[\s.\-]?\d{3}[\s.\-]?\d{2}[\s.\-]?\d{2}\b`)},
}

// Mask replaces personal data in s with [MASKED:<kind>] and counts the hits.
func Mask(s string) (string, int) {
	n := 0
	for _, r := range maskRules {
		s = r.re.ReplaceAllStringFunc(s, func(string) string {
			n++
			return "[MASKED:" + r.name + "]"
		})
	}
	return s, n
}

// TestTool runs one call for the operator and returns the masked preview.
// Confidential tools need confirm=true. record receives only the metadata.
func TestTool(ctx context.Context, cat *Catalog, exec *Executor, name string, args map[string]any, confirm bool,
	record func(tool string, ok bool, bytes int)) (Preview, error) {
	e, ok := cat.Get(name)
	if !ok {
		return Preview{}, ErrUnknownTool
	}
	if e.DataClass == ClassConfidential && !confirm {
		return Preview{}, ErrConfirmConfidential
	}
	res, err := exec.Call(ctx, e.Def, args)
	if err != nil {
		if record != nil {
			record(name, false, 0)
		}
		return Preview{}, err
	}
	return buildPreview(name, res, record), nil
}

func buildPreview(name string, res Result, record func(string, bool, int)) Preview {
	// Mask the whole body first so a value straddling the 2 KiB cut is never
	// half-shown, then cut on a rune boundary.
	masked, hits := Mask(string(res.Body))
	cut, truncated := masked, res.Truncated
	if len(cut) > PreviewBytes {
		cut, truncated = cut[:PreviewBytes], true
		for !utf8.ValidString(cut) {
			cut = cut[:len(cut)-1]
		}
	}
	p := Preview{Tool: name, OK: !res.IsError(), Status: res.Status, Bytes: len(res.Body),
		Truncated: truncated, Masked: hits, Preview: strings.ToValidUTF8(cut, "")}
	if record != nil {
		record(name, p.OK, p.Bytes)
	}
	return p
}
