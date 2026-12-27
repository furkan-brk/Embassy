// Keeps the wizard's progress on disk so a restarted node continues where
// setup stopped.

package gateway

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/agenttale/shared/pkg/atomicfs"
)

// setupDisk is the wizard's non-secret progress record (StateDir/setup.json).
// Every key lives in the keyring vault (StateDir/keyring.vault, F-STO-05);
// nothing in this file is secret.
type setupDisk struct {
	State        SetupState `json:"state"`
	OperatorAddr string     `json:"operator_addr,omitempty"`
	OwnerAddr    string     `json:"owner_addr,omitempty"`
	X25519Pub    string     `json:"x25519_pub,omitempty"`
	Ed25519Pub   string     `json:"ed25519_pub,omitempty"`
	KeyVersion   uint32     `json:"key_version,omitempty"`
	OwnerNonce   uint64     `json:"owner_nonce,omitempty"`
	DisplayName  string     `json:"display_name,omitempty"`
	BlobEndpoint string     `json:"blob_endpoint,omitempty"`
	TxHash       string     `json:"tx_hash,omitempty"`
}

func (w *SetupWizard) setupFilePath() string {
	if w.stateDir == "" {
		return ""
	}
	return filepath.Join(w.stateDir, setupFileName)
}

func (w *SetupWizard) persistDiskLocked() error {
	target := w.setupFilePath()
	if target == "" {
		return nil
	}
	raw, err := json.MarshalIndent(setupDisk{
		State:        w.state,
		OperatorAddr: w.operatorAddr,
		OwnerAddr:    w.ownerAddr,
		X25519Pub:    w.x25519PubHex,
		Ed25519Pub:   w.ed25519PubHex,
		KeyVersion:   w.keyVersion,
		OwnerNonce:   w.ownerNonce,
		DisplayName:  w.displayName,
		BlobEndpoint: w.blobEndpoint,
		TxHash:       w.txHash,
	}, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(target, raw, 0o600)
}

// recoverFromDiskLocked restores progress from setup.json. A pre-vault
// keyring.seal (whose secrets the old wizard never read back) is not
// trusted: the node starts over at uninitialized with a log line.
func (w *SetupWizard) recoverFromDiskLocked() error {
	raw, err := os.ReadFile(w.setupFilePath())
	if errors.Is(err, os.ErrNotExist) {
		if _, lerr := os.Stat(filepath.Join(w.stateDir, legacySealedName)); lerr == nil {
			log.Printf("embassy setup: ignoring legacy %s (pre-keyring format); run node setup again", legacySealedName)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("setup: read %s: %w", setupFileName, err)
	}
	var rec setupDisk
	if err := json.Unmarshal(raw, &rec); err != nil {
		return fmt.Errorf("setup: %s is malformed: %w", setupFileName, err)
	}
	if rec.State != SetupStateUninitialized && rec.State != "" && !w.vault.Exists() {
		return fmt.Errorf("setup: %s says %q but %s is missing", setupFileName, rec.State, vaultFileName)
	}
	if rec.State != "" {
		w.state = rec.State
	}
	w.operatorAddr = rec.OperatorAddr
	w.ownerAddr = rec.OwnerAddr
	w.x25519PubHex = rec.X25519Pub
	if pubRaw, err := hex.DecodeString(strings.TrimPrefix(rec.X25519Pub, "0x")); err == nil && len(pubRaw) == 32 {
		copy(w.x25519PubBytes[:], pubRaw)
	}
	w.ed25519PubHex = rec.Ed25519Pub
	w.keyVersion = rec.KeyVersion
	w.ownerNonce = rec.OwnerNonce
	w.displayName = rec.DisplayName
	w.blobEndpoint = rec.BlobEndpoint
	w.txHash = rec.TxHash
	// A registration interrupted before its transaction was sent has nothing
	// to wait for: resume at keys_ready so the owner can sign again.
	if w.state == SetupStateRegistering && w.txHash == "" {
		w.state = SetupStateKeysReady
	}
	return nil
}
