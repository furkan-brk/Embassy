package crypto

import "testing"

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	t.Parallel()
	const master = "test-master-key"
	cases := []string{"", "hello", "agst_secret_token_1234567890", "çok gizli 🔐"}
	for _, plain := range cases {
		enc, err := Encrypt(plain, master)
		if err != nil {
			t.Fatalf("Encrypt(%q): %v", plain, err)
		}
		if enc == "" {
			t.Fatalf("Encrypt(%q): empty output", plain)
		}
		got, err := Decrypt(enc, master)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if got != plain {
			t.Fatalf("round trip: got %q want %q", got, plain)
		}
	}
}

func TestEncrypt_NonceUniqueness(t *testing.T) {
	t.Parallel()
	a, _ := Encrypt("same", "k")
	b, _ := Encrypt("same", "k")
	if a == b {
		t.Fatal("two encryptions of the same plaintext produced identical ciphertext (nonce reuse?)")
	}
}

func TestDecrypt_WrongKey(t *testing.T) {
	t.Parallel()
	enc, _ := Encrypt("secret", "right-key")
	if _, err := Decrypt(enc, "wrong-key"); err == nil {
		t.Fatal("expected error decrypting with wrong key")
	}
}

func TestEmptyKey_Errors(t *testing.T) {
	t.Parallel()
	if _, err := Encrypt("x", ""); err != ErrNoKey {
		t.Fatalf("Encrypt empty key: got %v want ErrNoKey", err)
	}
	if _, err := Decrypt("x", ""); err != ErrNoKey {
		t.Fatalf("Decrypt empty key: got %v want ErrNoKey", err)
	}
}

func TestDecrypt_Malformed(t *testing.T) {
	t.Parallel()
	if _, err := Decrypt("not!base64!", "k"); err != ErrMalformed {
		t.Fatalf("got %v want ErrMalformed", err)
	}
	if _, err := Decrypt("c2hvcnQ=", "k"); err == nil { // "short" decoded < nonce size
		t.Fatal("expected error for too-short ciphertext")
	}
}

func TestDecryptWithKeys(t *testing.T) {
	t.Parallel()
	enc, err := Encrypt("sır", "old-key")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("opens with the first key that authenticates and says which", func(t *testing.T) {
		got, idx, err := DecryptWithKeys(enc, "new-key", "old-key")
		if err != nil || got != "sır" || idx != 1 {
			t.Fatalf("got %q idx %d err %v, want sır / 1 / nil", got, idx, err)
		}
	})

	t.Run("prefers the current key", func(t *testing.T) {
		cur, _ := Encrypt("now", "new-key")
		got, idx, err := DecryptWithKeys(cur, "new-key", "old-key")
		if err != nil || got != "now" || idx != 0 {
			t.Fatalf("got %q idx %d err %v", got, idx, err)
		}
	})

	t.Run("skips empty keys but keeps their positions", func(t *testing.T) {
		_, idx, err := DecryptWithKeys(enc, "", "old-key")
		if err != nil || idx != 1 {
			t.Fatalf("idx %d err %v", idx, err)
		}
	})

	t.Run("fails when no key opens it, without echoing anything", func(t *testing.T) {
		_, idx, err := DecryptWithKeys(enc, "wrong-1", "wrong-2")
		if err == nil || idx != -1 {
			t.Fatalf("idx %d err %v, want an error", idx, err)
		}
		if msg := err.Error(); msg == "" || contains(msg, "wrong-1") || contains(msg, enc) {
			t.Fatalf("error leaks input: %q", msg)
		}
	})

	t.Run("no usable key is ErrNoKey", func(t *testing.T) {
		if _, _, err := DecryptWithKeys(enc); err != ErrNoKey {
			t.Fatalf("err = %v, want ErrNoKey", err)
		}
		if _, _, err := DecryptWithKeys(enc, "", ""); err != ErrNoKey {
			t.Fatalf("err = %v, want ErrNoKey", err)
		}
	})

	t.Run("a malformed blob is ErrMalformed, not a panic", func(t *testing.T) {
		if _, _, err := DecryptWithKeys("%%%not-base64", "k"); err != ErrMalformed {
			t.Fatalf("err = %v, want ErrMalformed", err)
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
