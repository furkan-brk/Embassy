// Package embassyjobs runs the cross-node Embassy jobs of the chain
// federation (E9 #17, docs/mimari/rfc/zincir-federasyonu.md §5): the embassy-jobs-tq
// Temporal workflows that send a tool call to another node (outbound, A) and
// execute one received from another node (inbound, B), plus the jobs HTTP API
// and the node's signed blob endpoint.
//
// Hard rules this package keeps:
//
//   - Decrypted payloads and results never enter Temporal history or logs:
//     workflows pass DB row ids and on-chain references only, and every
//     decrypt/encrypt/tool run happens inside one activity (Claim-Check, ADR §10).
//   - No key material in history: the X25519 keyring lives in this process,
//     sealed at rest with EMBASSY_KEY_ENCRYPTION_KEY; the node WALLET key lives
//     only in the chain worker, which signs createJob … completeJob and the
//     BlobFetch requests on chain-tq.
//   - The inbound tool runs only after the FINALIZED JobAccepted (§5.3).
package embassyjobs

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	sharedcrypto "github.com/agenttale/shared/pkg/crypto"
)

// Call is the plaintext inside an outbound payload envelope (ADR §5.2 step 2):
// tool name + arguments + the sender's per-request nonce.
type Call struct {
	V            int            `json:"v"`
	Tool         string         `json:"tool"` // "<toolsetSlug>/<toolName>"
	Args         map[string]any `json:"args"`
	RequestNonce string         `json:"request_nonce"`
}

// Result is the plaintext inside a result envelope.
type Result struct {
	V      int             `json:"v"`
	OK     bool            `json:"ok"`
	Output json.RawMessage `json:"output,omitempty"`
	Error  string          `json:"error,omitempty"` // content-free failure note
}

const callVersion = 1

// SplitTool splits "<slug>/<tool>". Both parts must be non-empty and the slug
// may not contain '/'.
func SplitTool(tool string) (slug, name string, ok bool) {
	slug, name, ok = strings.Cut(tool, "/")
	if !ok || slug == "" || name == "" || len(tool) > 255 {
		return "", "", false
	}
	return slug, name, true
}

func newNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// ErrNoKEK: the node has no EMBASSY_KEY_ENCRYPTION_KEY, so it cannot keep any
// decrypted content at rest.
var ErrNoKEK = errors.New("embassyjobs: EMBASSY_KEY_ENCRYPTION_KEY is not set")

// sealContent encrypts plaintext under a fresh per-row data key and wraps
// that key with the node KEK. Shredding = dropping keyEnc (ADR §10
// crypto-shredding): without it the ciphertext is noise even in a backup.
func sealContent(kek string, plaintext []byte) (contentEnc, keyEnc string, err error) {
	if kek == "" {
		return "", "", ErrNoKEK
	}
	var dek [32]byte
	if _, err := rand.Read(dek[:]); err != nil {
		return "", "", err
	}
	dekHex := hex.EncodeToString(dek[:])
	clear(dek[:])
	if contentEnc, err = sharedcrypto.Encrypt(string(plaintext), dekHex); err != nil {
		return "", "", fmt.Errorf("embassyjobs: seal content: %w", err)
	}
	if keyEnc, err = sharedcrypto.Encrypt(dekHex, kek); err != nil {
		return "", "", fmt.Errorf("embassyjobs: wrap content key: %w", err)
	}
	return contentEnc, keyEnc, nil
}

// ErrShredded: the row's content was crypto-shredded (TTL) or never stored.
var ErrShredded = errors.New("embassyjobs: content no longer available")

func openContent(kek, contentEnc, keyEnc string) ([]byte, error) {
	if contentEnc == "" || keyEnc == "" {
		return nil, ErrShredded
	}
	if kek == "" {
		return nil, ErrNoKEK
	}
	dek, err := sharedcrypto.Decrypt(keyEnc, kek)
	if err != nil {
		return nil, errors.New("embassyjobs: content key unwrap failed")
	}
	plain, err := sharedcrypto.Decrypt(contentEnc, dek)
	if err != nil {
		return nil, errors.New("embassyjobs: content decrypt failed")
	}
	return []byte(plain), nil
}
