package egress

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestChecksumVectors(t *testing.T) {
	for s, want := range map[string]bool{
		"10000000146": true, "12345678950": true, "11111111110": true,
		"12345678951": false, "02345678950": false, "1234567895": false,
	} {
		if ValidTCKN(s) != want {
			t.Errorf("TCKN %s = %v, want %v", s, !want, want)
		}
	}
	for s, want := range map[string]bool{
		"TR330006100519786457841326": true, "TR33 0006 1005 1978 6457 8413 26": true, "GB82WEST12345698765432": true,
		"TR330006100519786457841327": false, "TR33000610051978645784132": false,
	} {
		if ValidIBAN(s) != want {
			t.Errorf("IBAN %s = %v, want %v", s, !want, want)
		}
	}
	for s, want := range map[string]bool{"4111 1111 1111 1111": true, "5500005555555559": true, "4111111111111112": false} {
		if ValidLuhn(s) != want {
			t.Errorf("Luhn %s = %v, want %v", s, !want, want)
		}
	}
}

func TestDetectAndMask(t *testing.T) {
	in := `mail ayse.yilmaz@example.com tel +90 532 123 45 67 tckn 12345678950 iban TR33 0006 1005 1978 6457 8413 26 card 4111 1111 1111 1111 sku SKU-1001 qty 42 order 12345678951`
	kinds := strings.Join(DetectText(in), ",")
	for _, k := range []string{KindEmail, KindPhone, KindTCKN, KindIBAN, KindCard} {
		if !strings.Contains(kinds, k) {
			t.Errorf("missed %s in %s", k, kinds)
		}
	}
	out, n := Mask(in)
	for _, leak := range []string{"ayse.yilmaz", "532 123", "12345678950", "TR33", "4111"} {
		if strings.Contains(out, leak) {
			t.Errorf("%q not masked: %s", leak, out)
		}
	}
	// An 11-digit number that fails the TCKN checksum stays (no false positive).
	if n != 5 || !strings.Contains(out, "12345678951") || !strings.Contains(out, "SKU-1001") {
		t.Fatalf("over/under masking (%d): %s", n, out)
	}
}

func TestWMSSentinelKeysAndValues(t *testing.T) {
	const marker = "SNTL-5f3c1e9a7b2d4c60"
	for name, findings := range map[string][]Finding{
		"json": ScanJSON([]byte(`{"`+marker+`":"`+marker+`"}`), Rules{}),
		"csv":  ScanCSV([]byte(marker+"\n"+marker+"\n"), ',', Rules{}),
	} {
		if len(findings) != 2 || findings[0].Kind != KindSentinel || findings[1].Kind != KindSentinel {
			t.Errorf("%s findings = %+v", name, findings)
		}
		for _, f := range findings {
			if strings.Contains(f.Path, marker) {
				t.Errorf("%s finding contains the marker: %+v", name, f)
			}
		}
	}
}

// F-EXE-06: every rule, and no finding ever carries the value.
func TestScanJSONAndCSV_NoValues(t *testing.T) {
	const sentinel = "sentinel-7f3a@leak.example"
	report := map[string]any{
		"regions": []any{
			map[string]any{"region": "Kadıköy", "count": 3, "contact": sentinel},
			map[string]any{"region": "Moda", "count": 25, "tckn": "12345678950"},
		},
		"customer_name": "x",
		"note":          "call 0532 123 45 67",
	}
	raw, _ := json.Marshal(report)
	rules := Rules{ForbiddenFields: []string{"customer_name", "TCKN"}, MinGroupSize: 5, MaxBytes: 100}
	f := ScanJSON(raw, rules)
	got := map[string]bool{}
	for _, x := range f {
		got[x.String()] = true
		if strings.Contains(x.Path+x.Kind, "sentinel") || strings.Contains(x.Path+x.Kind, "12345678950") {
			t.Fatalf("finding carries a value: %+v", x)
		}
	}
	for _, want := range []string{"$: too_large", "$.customer_name: forbidden_field", "$.note: phone_tr",
		"$.regions[0].contact: email", "$.regions[0].count: group_too_small", "$.regions[1].tckn: forbidden_field", "$.regions[1].tckn: tckn"} {
		if !got[want] {
			t.Errorf("missing %q in %v", want, f)
		}
	}
	if got["$.regions[1].count: group_too_small"] {
		t.Error("count 25 flagged")
	}
	if f := ScanJSON([]byte("{bad"), Rules{}); len(f) != 1 || f[0].Kind != KindUnreadable {
		t.Fatalf("unreadable: %v", f)
	}

	csvData := []byte("region;count;email\nKadıköy;2;" + sentinel + "\nModa;40;\n")
	cf := ScanCSV(csvData, ';', Rules{ForbiddenFields: []string{"email"}, MinGroupSize: 5})
	gotC := map[string]bool{}
	for _, x := range cf {
		gotC[x.String()] = true
		if strings.Contains(x.Path, "sentinel") {
			t.Fatalf("csv finding carries a value: %+v", x)
		}
	}
	for _, want := range []string{"header.email: forbidden_field", "row[1].count: group_too_small", "row[1].email: email"} {
		if !gotC[want] {
			t.Errorf("csv missing %q in %v", want, cf)
		}
	}
	if len(ScanJSON([]byte(`{"sku":"SKU-1","qty":12345678951}`), Rules{})) != 0 {
		t.Fatal("clean report flagged")
	}
}
