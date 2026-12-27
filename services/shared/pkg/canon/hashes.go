// Hashes both organisations must compute alike: template, terms, scope,
// report and audit entry.

package canon

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// The hash definitions of plan §7. Every one is SHA-256 over the JCS form of
// its input, so any party (Go node, Hardhat test, Dart app) that canonicalises
// the same object gets the same 32 bytes.

// TemplateHash is SHA256(JCS(templateDefinition)).
func TemplateHash(definition any) ([32]byte, error) { return Hash(definition) }

// Terms is the agreement terms object whose hash both sides sign (plan §7).
// Field names are the JSON names in the plan; Conditions is free-form.
type Terms struct {
	AgreementID   string         `json:"agreementId"`
	RequesterNode string         `json:"requesterNode"`
	ProviderNode  string         `json:"providerNode"`
	TemplateHash  string         `json:"templateHash"` // 0x-prefixed hex
	ValidFrom     int64          `json:"validFrom"`    // unix seconds
	ValidUntil    int64          `json:"validUntil"`   // unix seconds
	MaxRuns       int64          `json:"maxRuns"`
	Schedule      string         `json:"schedule"`
	Conditions    map[string]any `json:"conditions"`
	Version       int            `json:"version"` // always 1 for this format
}

// TermsHash is SHA256(JCS(terms)). A zero Version is written as 1 and a nil
// Conditions as {}, so callers cannot accidentally hash two shapes of the same
// terms.
func TermsHash(t Terms) ([32]byte, error) {
	if t.Version == 0 {
		t.Version = 1
	}
	if t.Version != 1 {
		return [32]byte{}, fmt.Errorf("%w: terms version %d (only 1 is defined)", ErrNotCanonicalizable, t.Version)
	}
	if t.Conditions == nil {
		t.Conditions = map[string]any{}
	}
	return Hash(t)
}

// ContentHash is SHA256(JCS(report)).
func ContentHash(report any) ([32]byte, error) { return Hash(report) }

// ScopeHash is SHA256(JCS(sorted(toolList))) — the tool list deduplicated and
// sorted by UTF-16 code units, hashed as a JSON array. Tool names must be
// valid UTF-8.
//
// Not to be confused with chain.ScopeHash, the on-chain link/grant scope
// (keccak256 over {"tools":[…],"v":1}) that the EmbassyJobs contract checks.
func ScopeHash(tools []string) ([32]byte, error) {
	seen := make(map[string]struct{}, len(tools))
	uniq := make([]string, 0, len(tools))
	for _, t := range tools {
		if !utf8.ValidString(t) {
			return [32]byte{}, fmt.Errorf("%w: tool name %q is not valid UTF-8", ErrNotCanonicalizable, t)
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		uniq = append(uniq, t)
	}
	sort.Slice(uniq, func(i, j int) bool { return LessUTF16(uniq[i], uniq[j]) })
	return Hash(uniq)
}

// GenesisPrevHash is the prevHash of the first audit entry: 32 zero bytes.
var GenesisPrevHash [32]byte

// AuditMeta is the per-entry header that is hashed into the audit chain.
type AuditMeta struct {
	Idx           int64  `json:"idx"`
	Ts            int64  `json:"ts"` // UTC unix milliseconds
	Type          string `json:"type"`
	Actor         string `json:"actor"`
	FormatVersion int    `json:"format_version"`
}

// AuditEntryHash is the plan §7 audit chain link:
//
//	SHA256(prevHash ‖ payloadHash ‖ SHA256(JCS({idx,ts,type,actor,format_version})))
//	payloadHash = SHA256(JCS(payload_refs))
//
// Use GenesisPrevHash for the first entry. A nil payloadRefs hashes as {}.
func AuditEntryHash(prev [32]byte, meta AuditMeta, payloadRefs any) ([32]byte, error) {
	if payloadRefs == nil {
		payloadRefs = map[string]any{}
	}
	payloadHash, err := Hash(payloadRefs)
	if err != nil {
		return [32]byte{}, fmt.Errorf("audit payload: %w", err)
	}
	metaHash, err := Hash(meta)
	if err != nil {
		return [32]byte{}, fmt.Errorf("audit meta: %w", err)
	}
	buf := make([]byte, 0, 96)
	buf = append(buf, prev[:]...)
	buf = append(buf, payloadHash[:]...)
	buf = append(buf, metaHash[:]...)
	return sha256.Sum256(buf), nil
}

// ReportContentHash is the content hash of a report body (F-EXE-08), as
// "0x" + 64 lowercase hex:
//
//   - format "json": SHA256(JCS(body)), so whitespace and key order do not
//     change it;
//   - format "csv" (or "text"): SHA256 over the normalised text — valid
//     UTF-8, a leading BOM dropped, CRLF and CR turned into LF, trailing
//     newlines removed.
//
// Approval, anchoring and the receiving node all hash the same bytes.
func ReportContentHash(format string, body []byte) (string, error) {
	var sum [32]byte
	switch format {
	case "json":
		h, err := Hash(body)
		if err != nil {
			return "", err
		}
		sum = h
	case "csv", "text":
		n, err := NormalizeText(body)
		if err != nil {
			return "", err
		}
		sum = sha256.Sum256(n)
	default:
		return "", fmt.Errorf("%w: unknown report format %q", ErrNotCanonicalizable, format)
	}
	return fmt.Sprintf("0x%x", sum), nil
}

// NormalizeText is the CSV/text normal form of ReportContentHash.
func NormalizeText(body []byte) ([]byte, error) {
	if !utf8.Valid(body) {
		return nil, fmt.Errorf("%w: input is not valid UTF-8", ErrNotCanonicalizable)
	}
	s := strings.TrimPrefix(string(body), "\uFEFF")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return []byte(strings.TrimRight(s, "\n")), nil
}
