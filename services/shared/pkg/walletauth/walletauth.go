// Package walletauth provides shared Ethereum wallet authentication primitives
// (cryptographic nonce generation, EIP-191 personal_sign message formatting,
// digest calculation, and secp256k1 signature recovery) reused by both the
// platform auth-service and the on-prem Embassy node gateway (F-GW-02).
package walletauth

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var walletRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// ErrInvalidSignature indicates a malformed or unrecoverable 65-byte secp256k1
// signature.
var ErrInvalidSignature = errors.New("walletauth: invalid signature")

// IsValidWalletAddress reports whether addr is a 0x-prefixed 40-hex-character
// Ethereum address.
func IsValidWalletAddress(addr string) bool {
	return walletRegex.MatchString(strings.TrimSpace(addr))
}

// NormalizeWallet lowercases and trims an Ethereum wallet address.
func NormalizeWallet(addr string) string {
	return strings.ToLower(strings.TrimSpace(addr))
}

// GenerateNonce returns a cryptographically random 16-byte (32-hex-char) nonce.
func GenerateNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// FormatPlatformLoginMessage formats the platform's personal_sign challenge.
func FormatPlatformLoginMessage(nonce string) string {
	return fmt.Sprintf("Sign in to Agent Tale\n\nNonce: %s", nonce)
}

// FormatEmbassyLoginMessage formats the node-bound EIP-191 personal_sign login
// message defined in Plan §7 & §8 F-GW-02:
//
//	Agent Tale Embassy login
//	Node: {nodeAddr}
//	Wallet: {addr}
//	Nonce: {nonce}
//	Issued: {iso8601}
//
// Including the node address prevents cross-node replay attacks.
func FormatEmbassyLoginMessage(nodeAddr, walletAddr, nonce, issuedISO8601 string) string {
	return fmt.Sprintf(
		"Agent Tale Embassy login\nNode: %s\nWallet: %s\nNonce: %s\nIssued: %s",
		strings.TrimSpace(nodeAddr),
		NormalizeWallet(walletAddr),
		strings.TrimSpace(nonce),
		strings.TrimSpace(issuedISO8601),
	)
}

// PersonalSignFramed returns the EIP-191 (0x45) prefixed byte slice for message:
// "\x19Ethereum Signed Message:\n" + decimal(len(message)) + message.
func PersonalSignFramed(message string) []byte {
	return []byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message))
}

// PersonalSignDigest computes keccak256("\x19Ethereum Signed Message:\n" + len + message).
func PersonalSignDigest(message string) common.Hash {
	return crypto.Keccak256Hash(PersonalSignFramed(message))
}

// RecoverPersonalSign recovers the Ethereum address that signed message using
// EIP-191 personal_sign. Accepts recovery ID v in either [0, 1] or [27, 28].
func RecoverPersonalSign(message, signatureHex string) (common.Address, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(signatureHex), "0x")
	raw = strings.TrimPrefix(raw, "0X")
	sigBytes, err := hex.DecodeString(raw)
	if err != nil || len(sigBytes) != 65 {
		return common.Address{}, ErrInvalidSignature
	}
	v := sigBytes[64]
	if v >= 27 {
		v -= 27
	}
	if v > 1 {
		return common.Address{}, ErrInvalidSignature
	}
	sigCopy := make([]byte, 65)
	copy(sigCopy, sigBytes)
	sigCopy[64] = v

	hash := PersonalSignDigest(message)
	pubKey, err := crypto.SigToPub(hash.Bytes(), sigCopy)
	if err != nil {
		return common.Address{}, err
	}
	return crypto.PubkeyToAddress(*pubKey), nil
}

// VerifyPersonalSign verifies that signatureHex is a valid EIP-191 personal_sign
// signature over message produced by expectedWallet.
func VerifyPersonalSign(message, signatureHex, expectedWallet string) (bool, error) {
	recovered, err := RecoverPersonalSign(message, signatureHex)
	if err != nil {
		return false, err
	}
	expected := common.HexToAddress(expectedWallet)
	return strings.EqualFold(recovered.Hex(), expected.Hex()), nil
}

// SignPersonalMessage signs message using EIP-191 personal_sign and returns a
// 0x-prefixed 65-byte hex signature with v in [27, 28].
func SignPersonalMessage(priv *ecdsa.PrivateKey, message string) (string, error) {
	digest := PersonalSignDigest(message)
	sig, err := crypto.Sign(digest.Bytes(), priv)
	if err != nil {
		return "", err
	}
	if len(sig) != 65 {
		return "", ErrInvalidSignature
	}
	sig[64] += 27
	return "0x" + hex.EncodeToString(sig), nil
}
