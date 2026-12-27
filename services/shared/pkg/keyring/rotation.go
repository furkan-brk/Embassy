// Key rotation, with old keys kept in the same vault file.

package keyring

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/cryptox"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Additional named records fit the original vault format. Metadata is sealed
// with the keys. The session holds the wrapping key, never the passphrase.
const (
	archive  embassyports.KeyPurpose = "report-archive"
	metadata embassyports.KeyPurpose = "envelope-version"
)

type records = map[embassyports.KeyPurpose][]byte

func (v *Vault) save(next records) error {
	if len(next) > 255 {
		return errors.New("vault: too many unexpired keys")
	}
	plain := encode(next)
	defer wipe(plain)
	header := v.header
	data, err := cryptox.SealWithKey(v.wrapping, plain, aad)
	if err != nil {
		return err
	}
	header.Data = data
	blob, err := json.Marshal(header)
	if err != nil {
		return err
	}
	if err = atomicfs.WriteFile(v.path, blob, 0600); err != nil {
		return err
	}
	for name, key := range v.keys {
		if len(next[name]) == 0 || &next[name][0] != &key[0] {
			wipe(key)
		}
	}
	v.keys = next
	return nil
}

func (v *Vault) retained(now time.Time) records {
	next := records{}
	for name, key := range v.keys {
		if strings.HasPrefix(string(name), "retired/") {
			var ver uint32
			var until int64
			if _, err := fmt.Sscanf(string(name), "retired/%d/%d", &ver, &until); err != nil || now.Unix() >= until {
				continue
			}
		}
		next[name] = key
	}
	return next
}

// EnsureArchive creates the key that protects archived reports, once.
func (v *Vault) EnsureArchive() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.keys == nil {
		return embassyports.ErrSealed
	}
	next := v.retained(time.Now())
	if next[archive] != nil {
		if len(next) == len(v.keys) {
			return nil
		}
		return v.save(next)
	}
	key, err := v.newKey(archive)
	if err != nil {
		return err
	}
	next[archive] = key
	if err = v.save(next); err != nil {
		wipe(key)
	}
	return err
}

// Archive seals body for local storage, or opens it when open is true.
func (v *Vault) Archive(body, binding []byte, open bool) (out []byte, err error) {
	err = v.withKey(archive, func(key []byte) error {
		if open {
			out, err = cryptox.OpenWithKey(key, body, binding)
		} else {
			out, err = cryptox.SealWithKey(key, body, binding)
		}
		return err
	})
	return
}

// Version returns the key version, and whether the last rotation was an
// emergency.
func (v *Vault) Version() (version uint32, emergency bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if m := v.keys[metadata]; m != nil {
		return binary.BigEndian.Uint32(m), m[4] == 1
	}
	return 1, false
}

// RotateKeys replaces the encryption key and returns the new version.
func (v *Vault) RotateKeys(ctx context.Context, reason embassyports.RotationReason) (int, error) {
	version, _ := v.Version()
	if reason != embassyports.RotationScheduled && reason != embassyports.RotationCompromised {
		return 0, ErrWrongPurpose
	}
	err := v.RotateEnvelope(ctx, version, reason == embassyports.RotationCompromised, 8*24*time.Hour)
	if err != nil {
		return 0, err
	}
	return int(version + 1), nil
}

// RotateEnvelope installs chainVersion+1 atomically before publishing it.
func (v *Vault) RotateEnvelope(ctx context.Context, chainVersion uint32, emergency bool, retain time.Duration) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.keys == nil {
		return embassyports.ErrSealed
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	m := v.keys[metadata]
	if chainVersion == 0 || chainVersion == ^uint32(0) || m != nil && binary.BigEndian.Uint32(m) > chainVersion {
		return errors.New("vault: rotation already pending")
	}
	key, err := v.newKey(embassyports.PurposeEnvelope)
	if err != nil {
		return err
	}
	now := time.Now()
	next := v.retained(now)
	meta := make([]byte, 32)
	binary.BigEndian.PutUint32(meta, chainVersion+1)
	if emergency {
		meta[4] = 1
	} else {
		name := fmt.Sprintf("retired/%d/%d", chainVersion, now.Add(retain).Unix())
		next[embassyports.KeyPurpose(name)] = append([]byte(nil), v.keys[embassyports.PurposeEnvelope]...)
	}
	next[metadata] = meta
	next[embassyports.PurposeEnvelope] = key
	if err = v.save(next); err != nil {
		wipe(key)
	}
	return err
}

// Envelope selects a live version and performs ECDH without exporting secrets.
// A legacy vault has only the original key, bound to the registry by its caller.
func (v *Vault) Envelope(version uint32, peer []byte) ([]byte, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if v.keys == nil {
		return nil, embassyports.ErrSealed
	}
	key := v.keys[embassyports.PurposeEnvelope]
	if m := v.keys[metadata]; m != nil && binary.BigEndian.Uint32(m) != version {
		key = nil
		for name, k := range v.keys {
			var ver uint32
			var until int64
			if strings.HasPrefix(string(name), "retired/") {
				if _, err := fmt.Sscanf(string(name), "retired/%d/%d", &ver, &until); err == nil && ver == version && time.Now().Unix() < until {
					key = k
					break
				}
			}
		}
	}
	if key == nil || version == 0 {
		return nil, embassyports.ErrKeyNotFound
	}
	if peer == nil {
		return cryptox.X25519PublicKey(key)
	}
	return cryptox.X25519(key, peer)
}
