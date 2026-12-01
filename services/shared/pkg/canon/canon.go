// Package canon is the single canonical form behind every Embassy hash and
// signature (plan §7, F-FND-05): RFC 8785 JSON Canonicalization Scheme (JCS)
// followed by SHA-256.
//
// JCS in short: UTF-8 output, object members sorted by their names' UTF-16
// code units, no insignificant whitespace, strings escaped exactly like
// ECMAScript JSON.stringify, and numbers printed with the ECMAScript
// Number.prototype.toString algorithm on IEEE-754 doubles. Arrays keep their
// order. Go, the Hardhat tests (JS) and Dart read the same vectors
// (contracts/test/vectors/canon.json) to prove they produce identical bytes.
//
// Every JSON value that is hashed or signed goes through this package:
// templateHash, termsHash, scope, report content, audit entries and the
// signed audit export (hashes.go). The one deliberate exception is the
// envelope AAD (shared/pkg/embassycrypto/aad.go): it is a fixed-width binary
// layout (version, chainId, addresses, ids, tag), not JSON, so it has no
// canonical-form ambiguity to remove. chain.ScopeCanonicalJSON builds the
// {"tools":…,"v":1} object by hand but escapes and sorts through this
// package, and hashes with keccak256 for the contract.
package canon

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ErrNotCanonicalizable is returned for input JCS cannot represent: invalid
// JSON, NaN/Infinity, or strings that are not valid UTF-8.
var ErrNotCanonicalizable = errors.New("canon: value cannot be canonicalized")

// Canonicalize returns the JCS form of v. v may be any value encoding/json can
// marshal (structs use their json tags), a json.RawMessage, or []byte holding
// JSON text.
func Canonicalize(v any) ([]byte, error) {
	var raw []byte
	switch x := v.(type) {
	case json.RawMessage:
		raw = x
	case []byte:
		raw = x
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrNotCanonicalizable, err)
		}
		raw = b
	}
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("%w: input is not valid UTF-8", ErrNotCanonicalizable)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var tree any
	if err := dec.Decode(&tree); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotCanonicalizable, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: trailing data after the JSON value", ErrNotCanonicalizable)
	}
	var b strings.Builder
	if err := write(&b, tree); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

// Hash is SHA-256 over Canonicalize(v).
func Hash(v any) ([32]byte, error) {
	c, err := Canonicalize(v)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(c), nil
}

func write(b *strings.Builder, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		WriteString(b, x)
	case json.Number:
		f, err := strconv.ParseFloat(string(x), 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return fmt.Errorf("%w: number %s: %v", ErrNotCanonicalizable, x, err)
		}
		s, err := FormatNumber(f)
		if err != nil {
			return err
		}
		b.WriteString(s)
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := write(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return LessUTF16(keys[i], keys[j]) })
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			WriteString(b, k)
			b.WriteByte(':')
			if err := write(b, x[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("%w: unexpected %T", ErrNotCanonicalizable, v)
	}
	return nil
}

// WriteString serialises s like ECMAScript JSON.stringify (RFC 8785
// §3.2.2.2): only '"', '\\' and C0 controls are escaped, with the short forms
// where they exist and lowercase \u00XX otherwise; everything else is literal
// UTF-8.
func WriteString(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(hex[r>>4])
				b.WriteByte(hex[r&0xf])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// LessUTF16 orders strings by UTF-16 code units, as JCS sorts member names
// and JavaScript's default Array.prototype.sort orders strings.
func LessUTF16(a, b string) bool {
	ua, ub := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

// FormatNumber prints f with the ECMAScript Number.prototype.toString
// algorithm (ECMA-262 Number::toString, radix 10), which RFC 8785 §3.2.2.3
// mandates. NaN and ±Infinity are not representable in JSON.
func FormatNumber(f float64) (string, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("%w: %v is not a JSON number", ErrNotCanonicalizable, f)
	}
	if f == 0 {
		return "0", nil // also -0
	}
	neg := f < 0
	if neg {
		f = -f
	}
	// Shortest round-tripping digits and exponent: d.ddd e±x.
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expPart, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	exp, _ := strconv.Atoi(expPart)
	k := len(digits) // number of significant digits
	n := exp + 1     // position of the decimal point relative to the digits

	var out string
	switch {
	case k <= n && n <= 21:
		out = digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		out = digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		out = "0." + strings.Repeat("0", -n) + digits
	default:
		sign := "+"
		if n-1 < 0 {
			sign = "-"
		}
		absExp := n - 1
		if absExp < 0 {
			absExp = -absExp
		}
		if k == 1 {
			out = digits + "e" + sign + strconv.Itoa(absExp)
		} else {
			out = digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(absExp)
		}
	}
	if neg {
		out = "-" + out
	}
	return out, nil
}
