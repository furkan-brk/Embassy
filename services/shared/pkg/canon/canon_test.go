package canon

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type vectorFile struct {
	About string `json:"about"`
	JCS   []struct {
		Name      string `json:"name"`
		Input     string `json:"input"`
		Canonical string `json:"canonical"`
	} `json:"jcs"`
	Numbers []struct {
		Input  string `json:"input"`
		Output string `json:"output"`
	} `json:"numbers"`
	Hashes []struct {
		Name   string          `json:"name"`
		Value  json.RawMessage `json:"value"`
		SHA256 string          `json:"sha256"`
	} `json:"hashes"`
	ReportContent []struct {
		Name   string `json:"name"`
		Format string `json:"format"`
		Body   string `json:"body"`
		Hash   string `json:"hash"`
	} `json:"report_content"`
	AuditChain []struct {
		Meta        AuditMeta       `json:"meta"`
		PayloadRefs json.RawMessage `json:"payload_refs"`
		EntryHash   string          `json:"entry_hash"`
	} `json:"audit_chain"`
}

// vectorPath is the one vector file Go, Hardhat and Dart read (F-FND-05):
// contracts/test/vectors/canon.json, next to the other contract vectors.
var vectorPath = filepath.Join("..", "..", "..", "..", "contracts", "test", "vectors", "canon.json")

func loadVectors(t *testing.T) vectorFile {
	t.Helper()
	raw, err := os.ReadFile(vectorPath)
	if err != nil {
		t.Fatal(err)
	}
	var v vectorFile
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("parse %s: %v", vectorPath, err)
	}
	return v
}

// TestVectors checks every vector; with EMBASSY_WRITE_CANON_VECTORS=1 it
// first fills in the hash fields (the JCS and number expectations are RFC
// 8785's and are never generated).
func TestVectors(t *testing.T) {
	v := loadVectors(t)
	write := os.Getenv("EMBASSY_WRITE_CANON_VECTORS") == "1"

	for _, tc := range v.JCS {
		got, err := Canonicalize([]byte(tc.Input))
		if err != nil {
			t.Errorf("%s: %v", tc.Name, err)
			continue
		}
		if string(got) != tc.Canonical {
			t.Errorf("%s:\n got %s\nwant %s", tc.Name, got, tc.Canonical)
		}
	}

	for _, tc := range v.Numbers {
		got, err := Canonicalize([]byte(tc.Input))
		if err != nil {
			t.Errorf("number %s: %v", tc.Input, err)
			continue
		}
		if string(got) != tc.Output {
			t.Errorf("number %s = %s, want %s", tc.Input, got, tc.Output)
		}
	}

	for i, tc := range v.Hashes {
		h, err := Hash(tc.Value)
		if err != nil {
			t.Fatalf("%s: %v", tc.Name, err)
		}
		got := hex.EncodeToString(h[:])
		if write {
			v.Hashes[i].SHA256 = got
		} else if got != tc.SHA256 {
			t.Errorf("%s: sha256 %s, want %s", tc.Name, got, tc.SHA256)
		}
	}

	for i, tc := range v.ReportContent {
		got, err := ReportContentHash(tc.Format, []byte(tc.Body))
		if err != nil {
			t.Fatalf("%s: %v", tc.Name, err)
		}
		if write {
			v.ReportContent[i].Hash = got
		} else if got != tc.Hash {
			t.Errorf("%s: content hash %s, want %s", tc.Name, got, tc.Hash)
		}
	}

	prev := GenesisPrevHash
	for i, tc := range v.AuditChain {
		var refs any
		if err := json.Unmarshal(tc.PayloadRefs, &refs); err != nil {
			t.Fatal(err)
		}
		h, err := AuditEntryHash(prev, tc.Meta, refs)
		if err != nil {
			t.Fatal(err)
		}
		got := hex.EncodeToString(h[:])
		if write {
			v.AuditChain[i].EntryHash = got
		} else if got != tc.EntryHash {
			t.Errorf("audit entry %d: %s, want %s", tc.Meta.Idx, got, tc.EntryHash)
		}
		prev = h
	}

	if write {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(vectorPath, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Log("rewrote", vectorPath)
	}
}

func TestCanonicalizeStructUsesJSONTagsAndSortsKeys(t *testing.T) {
	type s struct {
		Zeta  int    `json:"zeta"`
		Alpha string `json:"alpha"`
		Skip  string `json:"-"`
	}
	got, err := Canonicalize(s{Zeta: 1, Alpha: "a", Skip: "x"})
	if err != nil || string(got) != `{"alpha":"a","zeta":1}` {
		t.Fatalf("got %s, %v", got, err)
	}
}

func TestCanonicalizeRejects(t *testing.T) {
	for name, in := range map[string][]byte{
		"invalid json":    []byte(`{"a":`),
		"trailing data":   []byte(`{} {}`),
		"invalid utf-8":   {'"', 0xff, '"'},
		"overflow to inf": []byte(`1e400`),
	} {
		if _, err := Canonicalize(in); !errors.Is(err, ErrNotCanonicalizable) {
			t.Errorf("%s: err = %v, want ErrNotCanonicalizable", name, err)
		}
	}
}

func TestFormatNumberMatchesShortestRoundTrip(t *testing.T) {
	// Every output must parse back to the same double (ES6 guarantees it).
	for _, f := range []float64{1, 0.1, 1.0 / 3, 123456789.125, 1e-6, 1e-7, 1e20, 1e21, 2.5e-300, 6.02214076e23} {
		s, err := FormatNumber(f)
		if err != nil {
			t.Fatal(err)
		}
		back, err := strconv.ParseFloat(s, 64)
		if err != nil || back != f {
			t.Errorf("FormatNumber(%v) = %s, parses back to %v", f, s, back)
		}
	}
}

func TestScopeHashDedupesAndSortsByUTF16(t *testing.T) {
	a, err := ScopeHash([]string{"b", "a", "b", "\U0001F600", "\uFB33"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Hash([]string{"a", "b", "\U0001F600", "\uFB33"})
	if a != b {
		t.Fatal("ScopeHash must hash the deduplicated, UTF-16 sorted list")
	}
	if _, err := ScopeHash([]string{string([]byte{0xff})}); !errors.Is(err, ErrNotCanonicalizable) {
		t.Fatalf("invalid UTF-8 tool err = %v", err)
	}
}

func TestTermsHashNormalisesDefaults(t *testing.T) {
	base := Terms{AgreementID: "ag-1", RequesterNode: "0xa", ProviderNode: "0xb", TemplateHash: "0x01", ValidFrom: 1, ValidUntil: 2, MaxRuns: 3, Schedule: "0 6 * * *"}
	h1, err := TermsHash(base)
	if err != nil {
		t.Fatal(err)
	}
	explicit := base
	explicit.Version = 1
	explicit.Conditions = map[string]any{}
	h2, _ := TermsHash(explicit)
	if h1 != h2 {
		t.Fatal("zero Version / nil Conditions must hash like version 1 / {}")
	}
	base.MaxRuns = 4
	if h3, _ := TermsHash(base); h3 == h1 {
		t.Fatal("changing a term must change the hash")
	}
	if _, err := TermsHash(Terms{Version: 2}); err == nil {
		t.Fatal("unknown terms version accepted")
	}
}

func TestAuditChainDependsOnPrev(t *testing.T) {
	meta := AuditMeta{Idx: 1, Ts: 1, Type: "X", Actor: "a", FormatVersion: 1}
	h1, _ := AuditEntryHash(GenesisPrevHash, meta, nil)
	var other [32]byte
	other[0] = 1
	h2, _ := AuditEntryHash(other, meta, nil)
	if h1 == h2 {
		t.Fatal("entry hash must depend on prevHash")
	}
	h3, _ := AuditEntryHash(GenesisPrevHash, meta, map[string]string{"k": "v"})
	if h1 == h3 {
		t.Fatal("entry hash must depend on payload_refs")
	}
}
