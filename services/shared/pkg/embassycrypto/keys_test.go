package embassycrypto

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestPrivateKey_NeverPrints(t *testing.T) {
	var k PrivateKey
	for i := range k {
		k[i] = 0xab
	}
	for _, verb := range []string{"%v", "%s", "%x", "%X", "%q", "%#v", "%+v", "%d"} {
		out := fmt.Sprintf(verb, k)
		if strings.Contains(strings.ToLower(out), "abab") || strings.Contains(out, "171") {
			t.Errorf("%s leaked key material: %s", verb, out)
		}
	}
	if s := fmt.Sprint(struct{ K PrivateKey }{k}); strings.Contains(s, "abab") || strings.Contains(s, "171") {
		t.Errorf("nested struct leaked: %s", s)
	}
}

func TestSealPrivateKey_RoundTripAndBinding(t *testing.T) {
	priv, _ := mustKey(t)
	sealed, err := SealPrivateKey(priv, 3, "kek-from-secret")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sealed, fmt.Sprintf("%x", priv[:])) {
		t.Fatal("sealed record contains the raw key")
	}
	got, err := OpenPrivateKey(sealed, 3, "kek-from-secret")
	if err != nil || got != priv {
		t.Fatalf("round trip: %v", err)
	}
	if _, err := OpenPrivateKey(sealed, 4, "kek-from-secret"); !errors.Is(err, ErrKeyRecord) {
		t.Errorf("version swap: %v", err)
	}
	if _, err := OpenPrivateKey(sealed, 3, "other-kek"); err == nil {
		t.Error("wrong KEK must fail")
	}
	if _, err := SealPrivateKey(priv, 3, ""); err == nil {
		t.Error("empty KEK must fail (never store plaintext)")
	}
}

func TestParsePublicKey(t *testing.T) {
	_, pub := mustKey(t)
	got, err := ParsePublicKey(pub.Hex())
	if err != nil || got != pub {
		t.Fatalf("parse %s: %v", pub.Hex(), err)
	}
	if _, err := ParsePublicKey("0x1234"); err == nil {
		t.Error("short key accepted")
	}
}

func TestKeyring_NormalRotationKeepsOldKeyForGracePlusTTL(t *testing.T) {
	grace, ttl := 24*time.Hour, 7*24*time.Hour
	kr := NewKeyring(grace, ttl)
	t0 := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	k1, pub1 := mustKey(t)
	k2, pub2 := mustKey(t)
	if err := kr.Rotate(1, k1, false, t0); err != nil {
		t.Fatal(err)
	}
	if v, p, _ := kr.Current(); v != 1 || p != pub1 {
		t.Fatal("first key not current")
	}
	rot := t0.Add(time.Hour)
	if err := kr.Rotate(2, k2, false, rot); err != nil {
		t.Fatal(err)
	}
	if v, p, _ := kr.Current(); v != 2 || p != pub2 {
		t.Fatal("rotated key not current")
	}
	if _, err := kr.Key(1, rot.Add(grace+ttl-time.Second)); err != nil {
		t.Fatalf("old key gone before grace+ttl: %v", err)
	}
	if gone := kr.Prune(rot.Add(grace + ttl - time.Second)); len(gone) != 0 {
		t.Fatalf("pruned early: %v", gone)
	}
	if _, err := kr.Key(1, rot.Add(grace+ttl)); !errors.Is(err, ErrKeyUnavailable) {
		t.Fatalf("old key still served after grace+ttl: %v", err)
	}
	if gone := kr.Prune(rot.Add(grace + ttl)); len(gone) != 1 || gone[0] != 1 {
		t.Fatalf("prune: %v", gone)
	}
	if _, err := kr.Key(2, rot.Add(365*24*time.Hour)); err != nil {
		t.Fatal("current key must never expire")
	}
	if kr.IsCompromised(1) {
		t.Fatal("normal rotation is not compromise")
	}
}

func TestKeyring_EmergencyRotationDestroysImmediately(t *testing.T) {
	kr := NewKeyring(time.Hour, time.Hour)
	now := time.Now()
	k1, _ := mustKey(t)
	k2, _ := mustKey(t)
	_ = kr.Rotate(1, k1, false, now)
	if err := kr.Rotate(2, k2, true, now); err != nil {
		t.Fatal(err)
	}
	if _, err := kr.Key(1, now); !errors.Is(err, ErrKeyUnavailable) {
		t.Fatalf("compromised key still served: %v", err)
	}
	if !kr.IsCompromised(1) || kr.IsCompromised(2) {
		t.Fatal("compromised set wrong")
	}
	for _, r := range kr.Snapshot() {
		if r.Version == 1 {
			t.Fatal("compromised key still in snapshot")
		}
	}
}

func TestKeyring_VersionMustIncrease(t *testing.T) {
	kr := NewKeyring(0, 0)
	k, _ := mustKey(t)
	_ = kr.Rotate(3, k, false, time.Now())
	for _, v := range []uint32{0, 2, 3} {
		if err := kr.Rotate(v, k, false, time.Now()); !errors.Is(err, ErrKeyVersionOrder) {
			t.Errorf("version %d: %v", v, err)
		}
	}
}

func TestKeyring_CheckOnChainAlarm(t *testing.T) {
	kr := NewKeyring(0, 0)
	if err := kr.CheckOnChain(PublicKey{}, 1); !errors.Is(err, ErrKeyMismatch) {
		t.Fatalf("empty ring: %v", err)
	}
	k, pub := mustKey(t)
	_ = kr.Rotate(4, k, false, time.Now())
	if err := kr.CheckOnChain(pub, 4); err != nil {
		t.Fatal(err)
	}
	_, other := mustKey(t)
	if err := kr.CheckOnChain(other, 4); !errors.Is(err, ErrKeyMismatch) {
		t.Errorf("foreign key on-chain: %v", err)
	}
	if err := kr.CheckOnChain(pub, 5); !errors.Is(err, ErrKeyMismatch) {
		t.Errorf("version drift: %v", err)
	}
}

func TestKeyring_Restore(t *testing.T) {
	k1, _ := mustKey(t)
	k2, pub2 := mustKey(t)
	rot := time.Now()
	kr := NewKeyring(time.Hour, time.Hour)
	kr.Restore([]KeyRecord{{Version: 1, Priv: k1, RotatedOutAt: rot}, {Version: 2, Priv: k2}}, []uint32{0})
	if v, p, err := kr.Current(); err != nil || v != 2 || p != pub2 {
		t.Fatalf("current after restore: v%d %v", v, err)
	}
	if _, err := kr.Key(1, rot.Add(time.Hour)); err != nil {
		t.Fatal("retired key within retention must be served")
	}
	if !kr.IsCompromised(0) {
		t.Fatal("compromised list not restored")
	}
}
