// Test call from the panel, with personal data masked in the answer.

package toolgate

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agenttale/shared/pkg/egress"
	"github.com/agenttale/shared/pkg/llm"
)

// Test previews (F-MCP-05, FR-M5, UC-04): the operator calls a tool with real
// data and sees the status, the latency and at most 2 KiB, with personal
// data masked. The preview is returned to the caller ONLY — it is never
// written to the catalogue, a call log, the audit log or any file; the audit
// gets TOOL_TESTED {tool, arg_hash, status, latency_ms, bytes, error}.

// PreviewBytes is the preview size.
const PreviewBytes = 2 << 10

// ErrConfirmConfidential: testing a Confidential tool needs an explicit confirmation.
var ErrConfirmConfidential = errors.New("toolgate: testing a confidential tool needs confirm_confidential=true")

// ArgViolation is one place where test arguments break the tool's input
// schema (UC-04 4.0.E1): a path and a kind, never the value.
type ArgViolation = llm.Violation

// Preview is a test call's answer.
type Preview struct {
	Tool      string `json:"tool"`
	OK        bool   `json:"ok"`
	Called    bool   `json:"called"` // false: the arguments failed the schema, nothing was sent
	Status    int    `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
	Bytes     int    `json:"bytes"`     // upstream body size seen (pre-truncation cap applies)
	Truncated bool   `json:"truncated"` // preview shorter than the body
	Masked    int    `json:"masked"`    // how many values were masked
	Preview   string `json:"preview"`
	// Error is "timeout" or the technical error text (UC-04 4.0.E2).
	Error       string         `json:"error,omitempty"`
	InvalidArgs []ArgViolation `json:"invalid_args,omitempty"`
}

// TestRecord is the audit metadata of one test call — no preview, no values.
type TestRecord struct {
	Tool      string
	ArgHash   string
	Status    int
	LatencyMs int64
	Bytes     int
	OK        bool
	Error     string
}

// Mask replaces personal data in s with [MASKED:<kind>] and counts the hits.
// The rules are shared with the report egress policy (shared/pkg/egress,
// F-EXE-06): e-mail, TR phone, and TCKN / IBAN / card only when their
// checksum is valid.
func Mask(s string) (string, int) { return egress.Mask(s) }

// ValidateArgs checks args against the tool's input schema (JSON Schema
// 2020-12, the validator the report checks use). nil = valid.
func ValidateArgs(schema map[string]any, args map[string]any) []ArgViolation {
	if len(schema) == 0 {
		return nil
	}
	if args == nil {
		args = map[string]any{}
	}
	rawSchema, err := json.Marshal(schema)
	if err != nil {
		return nil
	}
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return []ArgViolation{{Path: "$", Kind: "syntax"}}
	}
	res := llm.ValidateReportJSON(rawArgs, rawSchema)
	if res.OK {
		return nil
	}
	return res.Violations
}

// TestTool runs one call for the operator and returns the masked preview.
// Confidential tools need confirm=true. Arguments that break the input
// schema are reported and the upstream is not called. An upstream failure
// or timeout is a Preview with Error set (the operator sees it), not an
// error; an SSRF refusal is an error. record receives only metadata.
func TestTool(ctx context.Context, cat *Catalog, exec *Executor, name string, args map[string]any, confirm bool,
	record func(TestRecord)) (Preview, error) {
	e, ok := cat.Get(name)
	if !ok {
		return Preview{}, ErrUnknownTool
	}
	if e.DataClass == ClassConfidential && !confirm {
		return Preview{}, ErrConfirmConfidential
	}
	if bad := ValidateArgs(e.Def.InputSchema, args); len(bad) > 0 {
		return Preview{Tool: name, InvalidArgs: bad}, nil
	}
	argHash := ArgHash(args)
	start := time.Now()
	res, err := exec.Call(ctx, e.Def, args)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		if errors.Is(err, ErrSSRFBlocked) {
			return Preview{}, err
		}
		msg := err.Error()
		if errors.Is(err, ErrUpstreamTimeout) {
			msg = "timeout"
		}
		if record != nil {
			record(TestRecord{Tool: name, ArgHash: argHash, LatencyMs: latency, Error: msg})
		}
		return Preview{Tool: name, Called: true, LatencyMs: latency, Error: msg}, nil
	}
	p := buildPreview(name, res)
	p.Called, p.LatencyMs = true, latency
	if record != nil {
		record(TestRecord{Tool: name, ArgHash: argHash, Status: p.Status, LatencyMs: latency, Bytes: p.Bytes, OK: p.OK})
	}
	return p, nil
}

func buildPreview(name string, res Result) Preview {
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
	return Preview{Tool: name, OK: !res.IsError(), Status: res.Status, Bytes: len(res.Body),
		Truncated: truncated, Masked: hits, Preview: strings.ToValidUTF8(cut, "")}
}
