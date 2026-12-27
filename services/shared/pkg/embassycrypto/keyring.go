// The node's encryption keys, with old versions kept until they expire.

package embassycrypto

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	// ErrKeyUnavailable: no private key is held for that version — never
	// held, destroyed after an emergency rotation, or past its retention.
	// A job sealed to such a version is closed with reject(6).
	ErrKeyUnavailable = errors.New("embassycrypto: no private key for this key version")
	// ErrKeyMismatch is the §6.3 alarm: the key the chain says this node has
	// is not the key the node holds — the node wallet may be compromised.
	ErrKeyMismatch = errors.New("embassycrypto: on-chain encryption key does not match the local key")
	// ErrKeyVersionOrder: a rotation must strictly increase keyVersion
	// (EmbassyRegistry never resets it).
	ErrKeyVersionOrder = errors.New("embassycrypto: key version must increase")
)

// KeyRecord is one held key, as persisted by the caller (seal Priv with
// SealPrivateKey before writing it anywhere).
type KeyRecord struct {
	Version uint32
	Priv    PrivateKey
	// RotatedOutAt is when a newer key replaced this one (zero = current).
	RotatedOutAt time.Time
}

// Keyring holds this node's X25519 private keys by keyVersion and applies the
// ADR §6.3 retention rules:
//
//   - normal rotation: the old key is kept for grace + blobTTL counted from
//     the rotation moment (not from its last use), then destroyed;
//   - emergency rotation (compromised): the old key is destroyed at once and
//     its version is remembered so jobs sealed to it are rejected with
//     reject(6).
//
// Keyring is safe for concurrent use. It does not persist anything.
type Keyring struct {
	mu          sync.Mutex
	grace       time.Duration
	blobTTL     time.Duration
	current     uint32
	keys        map[uint32]*KeyRecord
	compromised map[uint32]bool
}

// NewKeyring builds an empty keyring. grace is EMBASSY_KEY_GRACE (24 h by
// default), blobTTL is EMBASSY_BLOB_TTL (7 days by default).
func NewKeyring(grace, blobTTL time.Duration) *Keyring {
	return &Keyring{grace: grace, blobTTL: blobTTL, keys: map[uint32]*KeyRecord{}, compromised: map[uint32]bool{}}
}

// Restore loads persisted records (e.g. at startup). The record with a zero
// RotatedOutAt and the highest version becomes current. compromised lists
// versions retired by an emergency rotation.
func (k *Keyring) Restore(records []KeyRecord, compromised []uint32) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for i := range records {
		r := records[i]
		k.keys[r.Version] = &r
		if r.RotatedOutAt.IsZero() && r.Version > k.current {
			k.current = r.Version
		}
	}
	for _, v := range compromised {
		k.compromised[v] = true
	}
}

// Rotate installs priv as the current key under version (also used for the
// very first key, with compromised=false). The previous current key is either
// scheduled for retirement (normal) or destroyed immediately (compromised).
func (k *Keyring) Rotate(version uint32, priv PrivateKey, compromised bool, now time.Time) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if version <= k.current {
		return fmt.Errorf("%w: %d ≤ current %d", ErrKeyVersionOrder, version, k.current)
	}
	if old, ok := k.keys[k.current]; ok {
		if compromised {
			old.Priv.Destroy()
			delete(k.keys, k.current)
			k.compromised[k.current] = true
		} else {
			old.RotatedOutAt = now
		}
	}
	k.keys[version] = &KeyRecord{Version: version, Priv: priv}
	k.current = version
	return nil
}

// Current returns the current key version and its public key.
func (k *Keyring) Current() (uint32, PublicKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	r, ok := k.keys[k.current]
	if !ok {
		return 0, PublicKey{}, ErrKeyUnavailable
	}
	pub, err := r.Priv.Public()
	return r.Version, pub, err
}

// Key returns the private key for version if it is still retained at now.
func (k *Keyring) Key(version uint32, now time.Time) (PrivateKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	r, ok := k.keys[version]
	if !ok || k.expired(r, now) {
		return PrivateKey{}, ErrKeyUnavailable
	}
	return r.Priv, nil
}

// IsCompromised reports whether version was retired by an emergency rotation
// (jobs sealed to it are closed with reject(6)).
func (k *Keyring) IsCompromised(version uint32) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.compromised[version]
}

// Prune destroys every retired key past grace + blobTTL and returns the
// destroyed versions (ascending). Callers delete the sealed rows for them.
func (k *Keyring) Prune(now time.Time) []uint32 {
	k.mu.Lock()
	defer k.mu.Unlock()
	var gone []uint32
	for v, r := range k.keys {
		if k.expired(r, now) {
			r.Priv.Destroy()
			delete(k.keys, v)
			gone = append(gone, v)
		}
	}
	sort.Slice(gone, func(i, j int) bool { return gone[i] < gone[j] })
	return gone
}

// Snapshot returns copies of the held records for persistence.
func (k *Keyring) Snapshot() []KeyRecord {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]KeyRecord, 0, len(k.keys))
	for _, r := range k.keys {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out
}

// CheckOnChain compares the registry's view of this node (encPubKey,
// keyVersion — from EmbassyRegistry.nodes or a NodeKeyRotated event) with the
// local current key. A mismatch is the §6.3 operator alarm.
func (k *Keyring) CheckOnChain(onChainPub PublicKey, onChainVersion uint32) error {
	version, pub, err := k.Current()
	if err != nil {
		return fmt.Errorf("%w: no local key", ErrKeyMismatch)
	}
	if version != onChainVersion || pub != onChainPub {
		return fmt.Errorf("%w: chain v%d, local v%d", ErrKeyMismatch, onChainVersion, version)
	}
	return nil
}

func (k *Keyring) expired(r *KeyRecord, now time.Time) bool {
	return !r.RotatedOutAt.IsZero() && !now.Before(r.RotatedOutAt.Add(k.grace+k.blobTTL))
}
