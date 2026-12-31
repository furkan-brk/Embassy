package eip712

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

var parseContracts = Contracts{
	ChainID:    big.NewInt(10143),
	Registry:   common.HexToAddress("0x1000000000000000000000000000000000000001"),
	Agreements: common.HexToAddress("0x2000000000000000000000000000000000000002"),
	Jobs:       common.HexToAddress("0x3000000000000000000000000000000000000003"),
}

func sampleValues(t Type) []interface{} {
	out := make([]interface{}, len(t.Fields))
	for i, f := range t.Fields {
		switch f.Type {
		case "address":
			out[i] = common.HexToAddress("0xabc0000000000000000000000000000000000abc")
		case "bytes32":
			out[i] = [32]byte{1, 2, byte(i)}
		case "bool":
			out[i] = true
		case "uint8":
			out[i] = uint8(2)
		default:
			out[i] = big.NewInt(1893456000)
		}
	}
	return out
}

func typedJSON(t *testing.T, d Domain, typ Type, edit func(map[string]any)) []byte {
	t.Helper()
	td, err := TypedData(d, typ, sampleValues(typ)...)
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(td)
	}
	b, err := json.Marshal(td)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseEmbassy_RoundTripsEveryPanelMessage(t *testing.T) {
	c := parseContracts
	reg, agr, jobs := RegistryDomain(c.ChainID, c.Registry), AgreementsDomain(c.ChainID, c.Agreements), BlobDomain(c.ChainID, c.Jobs)
	for _, tc := range []struct {
		d Domain
		t Type
	}{
		{reg, RegisterNodeType}, {reg, SetOfficerType}, {reg, FreezeNodeType},
		{agr, ProposeAgreementType}, {agr, AgreementDecisionType}, {agr, ReportApprovalType},
		{agr, ReportDecisionType}, {agr, ManualDisputeType}, {jobs, JobDecisionType},
	} {
		want, err := Digest(tc.d, tc.t, sampleValues(tc.t)...)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseEmbassy(typedJSON(t, tc.d, tc.t, nil), c)
		if err != nil {
			t.Fatalf("%s: %v", tc.t.Name, err)
		}
		if got.Digest != want {
			t.Errorf("%s: digest changed", tc.t.Name)
		}
		again, err := got.WalletJSON()
		if err != nil {
			t.Fatal(err)
		}
		if r, err := ParseEmbassy(again, c); err != nil || r.Digest != want {
			t.Errorf("%s: wallet JSON does not hash to the same digest: %v", tc.t.Name, err)
		}
	}
}

func TestParseEmbassy_RefusesEverythingElse(t *testing.T) {
	c := parseContracts
	agr := AgreementsDomain(c.ChainID, c.Agreements)
	domain := func(k string, v any) func(map[string]any) {
		return func(m map[string]any) { m["domain"].(map[string]any)[k] = v }
	}
	message := func(k string, v any) func(map[string]any) {
		return func(m map[string]any) { m["message"].(map[string]any)[k] = v }
	}
	for name, raw := range map[string][]byte{
		"not json":       []byte("nope"),
		"blob fetch":     typedJSON(t, BlobDomain(c.ChainID, c.Jobs), BlobFetchType, nil),
		"unknown type":   typedJSON(t, agr, ReportApprovalType, func(m map[string]any) { m["primaryType"] = "Permit" }),
		"other chain":    typedJSON(t, agr, ReportApprovalType, domain("chainId", 1)),
		"other contract": typedJSON(t, agr, ReportApprovalType, domain("verifyingContract", c.Registry.Hex())),
		"other name":     typedJSON(t, agr, ReportApprovalType, domain("name", "USD Coin")),
		"extra field":    typedJSON(t, agr, ReportApprovalType, message("amount", "5")),
		"bad bytes32":    typedJSON(t, agr, ReportApprovalType, message("reportId", "0x01")),
		"negative":       typedJSON(t, agr, ReportApprovalType, message("deadline", "-1")),
		"uint8 overflow": typedJSON(t, agr, ReportDecisionType, message("decision", 300)),
	} {
		if _, err := ParseEmbassy(raw, c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	unset := c
	unset.Agreements = common.Address{}
	if _, err := ParseEmbassy(typedJSON(t, AgreementsDomain(c.ChainID, common.Address{}), ReportApprovalType, nil), unset); err == nil {
		t.Error("zero contract address accepted")
	}
}
