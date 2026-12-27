// Destroys an old key at once.

package embassycrypto

// Revoke destroys the private key held for version (if any) and remembers the
// version as compromised, so jobs sealed to it are closed with reject(6). It
// never touches the current key. E9 #20 needs it for one recovery case: a
// normal rotation was installed locally but its rotateKey tx never landed, and
// the operator now re-runs the rotation as an EMERGENCY one — the previous key
// was only scheduled for retirement and must be destroyed at once (ADR §6.3).
// Returns false when version is the current key (use Rotate instead).
func (k *Keyring) Revoke(version uint32) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if version == k.current {
		return false
	}
	if r, ok := k.keys[version]; ok {
		r.Priv.Destroy()
		delete(k.keys, version)
	}
	k.compromised[version] = true
	return true
}
