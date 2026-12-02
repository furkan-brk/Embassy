// Package embassyfed is node-to-node federation (EPIC 5, F-FED-01..10):
// the signed /peer/v1 API, its client and outbox, pairing, report
// templates, agreements and the agreement state the runner and delivery ask.
//
// Identity (ADR-K16): a peer request is signed by the sending node's
// wallet — the only key EmbassyRegistry binds on chain — so the receiver
// recovers the signer from the signature and checks that this address is a
// registered, active, not frozen node. Plan §6.4 named Ed25519; the
// registry does not carry an Ed25519 key, so it could not be checked
// against the chain.
package embassyfed

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Request headers (plan §6.4).
const (
	HeaderNode  = "X-Peer-Node"
	HeaderTs    = "X-Peer-Ts"    // unix milliseconds
	HeaderNonce = "X-Peer-Nonce" // 16+ random bytes, hex
	HeaderSig   = "X-Peer-Sig"   // 65 bytes hex, secp256k1 [R‖S‖V]
)

// Window is the accepted clock skew; NonceTTL how long a nonce is remembered
// (it must outlive the window so a replay inside the window is caught).
const (
	Window   = 2 * time.Minute
	NonceTTL = 10 * time.Minute // plan §6.4
)

// SignFunc signs a 32-byte digest with the node wallet (Vault.SignTransaction).
type SignFunc func(digest [32]byte) ([]byte, error)

var (
	ErrUnsigned   = errors.New("embassyfed: request is not signed")
	ErrStale      = errors.New("embassyfed: request timestamp outside the ±2 min window")
	ErrBadSig     = errors.New("embassyfed: signature does not verify")
	ErrWrongNode  = errors.New("embassyfed: signature is not from the claimed node")
	ErrBadHeaders = errors.New("embassyfed: malformed peer headers")
)

// SigningString is what a request signature covers: method, path, ts,
// nonce and SHA256 of the body, newline separated. One function for client
// and server (F-FED-02 "ortak imza fonksiyonu").
func SigningString(method, path string, tsMs int64, nonce string, body []byte) string {
	sum := sha256.Sum256(body)
	return strings.Join([]string{strings.ToUpper(method), path, strconv.FormatInt(tsMs, 10), nonce, hex.EncodeToString(sum[:])}, "\n")
}

// Digest is the EIP-191 style digest of a signing string, domain-separated
// so a peer signature can never be replayed as a transaction or an EIP-712
// approval.
func Digest(signing string) [32]byte {
	inner := sha256.Sum256([]byte(signing))
	var out [32]byte
	copy(out[:], crypto.Keccak256([]byte("\x19Embassy Peer Request v1:\n32"), inner[:]))
	return out
}

// Sign returns the hex signature for a request.
func Sign(sign SignFunc, method, path string, tsMs int64, nonce string, body []byte) (string, error) {
	sig, err := sign(Digest(SigningString(method, path, tsMs, nonce, body)))
	if err != nil {
		return "", fmt.Errorf("embassyfed: sign request: %w", err)
	}
	return hex.EncodeToString(sig), nil
}

// Verified is a checked request identity.
type Verified struct {
	Node  common.Address
	Nonce string
	TsMs  int64
}

// Verify checks headers, clock window and signature; it does NOT check the
// nonce store or the registry (the server does both).
func Verify(method, path string, h func(string) string, body []byte, now time.Time) (Verified, error) {
	nodeH, tsH, nonce, sigH := h(HeaderNode), h(HeaderTs), h(HeaderNonce), h(HeaderSig)
	if nodeH == "" || tsH == "" || nonce == "" || sigH == "" {
		return Verified{}, ErrUnsigned
	}
	if !common.IsHexAddress(nodeH) || len(nonce) < 16 || len(nonce) > 128 {
		return Verified{}, ErrBadHeaders
	}
	ts, err := strconv.ParseInt(tsH, 10, 64)
	if err != nil {
		return Verified{}, ErrBadHeaders
	}
	if d := now.UnixMilli() - ts; d > Window.Milliseconds() || d < -Window.Milliseconds() {
		return Verified{}, ErrStale
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(sigH, "0x"))
	if err != nil || len(sig) != 65 {
		return Verified{}, ErrBadSig
	}
	if sig[64] >= 27 {
		sig = append([]byte(nil), sig...)
		sig[64] -= 27
	}
	d := Digest(SigningString(method, path, ts, nonce, body))
	pub, err := crypto.SigToPub(d[:], sig)
	if err != nil {
		return Verified{}, ErrBadSig
	}
	claimed := common.HexToAddress(nodeH)
	if crypto.PubkeyToAddress(*pub) != claimed {
		return Verified{}, ErrWrongNode
	}
	return Verified{Node: claimed, Nonce: nonce, TsMs: ts}, nil
}
