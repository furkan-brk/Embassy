package eip712

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestTypedData_DigestAndJSONSafeValues(t *testing.T) {
	d := AgreementsDomain(big.NewInt(10143), common.HexToAddress("0x2222222222222222222222222222222222222222"))
	var id, th [32]byte
	id[0], th[31] = 0xab, 0x01
	td, err := TypedData(d, AgreementDecisionType, id, th, uint8(DecisionAccept), big.NewInt(1798761600))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := AgreementDecisionDigest(d, id, th, DecisionAccept, big.NewInt(1798761600))
	if td["digest"] != want.Hex() {
		t.Fatalf("digest %v want %s", td["digest"], want.Hex())
	}
	raw, err := json.Marshal(td)
	if err != nil {
		t.Fatal(err)
	}
	var back struct {
		Message map[string]any `json:"message"`
		Types   map[string][]map[string]string
	}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Message["decision"] != "1" || back.Message["deadline"] != "1798761600" ||
		back.Message["agreementId"] != "0xab00000000000000000000000000000000000000000000000000000000000000" {
		t.Fatalf("message %v", back.Message)
	}
	if len(back.Types["EIP712Domain"]) != 4 || len(back.Types["AgreementDecision"]) != 4 {
		t.Fatalf("types %v", back.Types)
	}
	if _, err := TypedData(d, AgreementDecisionType, id); err == nil {
		t.Fatal("short values accepted")
	}
}
