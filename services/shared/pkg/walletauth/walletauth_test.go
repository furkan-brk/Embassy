package walletauth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

type loginVector struct {
	Name            string `json:"name"`
	NodeAddr        string `json:"nodeAddr"`
	WalletAddr      string `json:"walletAddr"`
	Nonce           string `json:"nonce"`
	Issued          string `json:"issued"`
	ExpectedMessage string `json:"expectedMessage"`
}

func TestEmbassyLoginVectorsParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "embassy_login_vectors.json"))
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var vectors []loginVector
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatalf("unmarshal vectors: %v", err)
	}
	if len(vectors) == 0 {
		t.Fatal("expected non-empty test vectors")
	}

	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			got := FormatEmbassyLoginMessage(v.NodeAddr, v.WalletAddr, v.Nonce, v.Issued)
			if got != v.ExpectedMessage {
				t.Fatalf("FormatEmbassyLoginMessage mismatch:\ngot:  %q\nwant: %q", got, v.ExpectedMessage)
			}
		})
	}
}

func TestSignAndVerifyEmbassyLogin_CrossNodeReplayBlocked(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	wallet := crypto.PubkeyToAddress(priv.PublicKey).Hex()
	nonce, err := GenerateNonce()
	if err != nil {
		t.Fatalf("GenerateNonce: %v", err)
	}
	issued := "2026-11-23T19:00:00Z"
	nodeA := "0x1111111111111111111111111111111111111111"
	nodeB := "0x2222222222222222222222222222222222222222"

	msgA := FormatEmbassyLoginMessage(nodeA, wallet, nonce, issued)
	sig, err := SignPersonalMessage(priv, msgA)
	if err != nil {
		t.Fatalf("SignPersonalMessage: %v", err)
	}

	// Valid on Node A.
	okA, err := VerifyPersonalSign(msgA, sig, wallet)
	if err != nil || !okA {
		t.Fatalf("VerifyPersonalSign on Node A = (%v, %v), want (true, nil)", okA, err)
	}

	// Replay against Node B MUST fail because Node address is in the signed message.
	msgB := FormatEmbassyLoginMessage(nodeB, wallet, nonce, issued)
	okB, err := VerifyPersonalSign(msgB, sig, wallet)
	if err != nil {
		t.Fatalf("VerifyPersonalSign on Node B unexpected error: %v", err)
	}
	if okB {
		t.Fatal("expected cross-node signature replay on Node B to fail, but it matched")
	}
}
