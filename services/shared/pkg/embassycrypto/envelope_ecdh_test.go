package embassycrypto

import (
	"bytes"
	"errors"
	"testing"
)

// A recipient whose key stays in a vault (only ECDH exposed) opens the same
// envelope as one holding the raw key, and fails the same way on a wrong key.
func TestOpenECDH_MatchesOpenWithRawKey(t *testing.T) {
	priv, err := GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := priv.Public()
	aad := samplePayloadAAD()
	msg := []byte(`{"tool":"wms.get_stock","args":{"sku":"A-1"}}`)
	env, err := Seal(nil, pub, aad, msg)
	if err != nil {
		t.Fatal(err)
	}
	got, err := OpenECDH(env, PrivateECDH(priv), pub, aad)
	if err != nil || !bytes.Equal(got, msg) {
		t.Fatalf("OpenECDH = %q, %v", got, err)
	}
	other, _ := GenerateKey(nil)
	if _, err := OpenECDH(env, PrivateECDH(other), pub, aad); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong key: %v", err)
	}
	if _, err := OpenECDH(env, nil, pub, aad); err == nil {
		t.Fatal("nil ECDH accepted")
	}
}
