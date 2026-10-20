package embassyblob

import (
	"context"
	"crypto/ecdsa"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Blob fetch authentication (ADR §6.2): an EIP-712 signature by the job
// counterparty's node wallet over
//
//	domain  {name:"AgentTaleEmbassy", version:"1", chainId, verifyingContract: EmbassyJobs}
//	message BlobFetch{uint256 jobId, bytes32 blobId, uint8 kind, uint64 ts}
//
// sent as GET {blobEndpoint}/v1/blobs/{blobId}?job={jobId} with headers
// X-Embassy-Ts (decimal unix seconds) and X-Embassy-Sig (0x + 65-byte r‖s‖v).
// The contract address is in the domain, so signatures die with a redeploy.
// BlobFetchDigest is the single definition both the handler and the Fetcher
// use.

const (
	HeaderTs  = "X-Embassy-Ts"
	HeaderSig = "X-Embassy-Sig"
	// PathPrefix is the blob route under a node's registered blobEndpoint.
	PathPrefix = "/v1/blobs/"

	domainName    = "AgentTaleEmbassy"
	domainVersion = "1"
)

var (
	domainTypeHash    = crypto.Keccak256Hash([]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)"))
	blobFetchTypeHash = crypto.Keccak256Hash([]byte("BlobFetch(uint256 jobId,bytes32 blobId,uint8 kind,uint64 ts)"))

	// ErrBadSignature: the signature is malformed, high-s or unrecoverable.
	ErrBadSignature = errors.New("embassyblob: invalid signature")
	errBadUint256   = errors.New("embassyblob: value is not a uint256")
)

// Domain is the EIP-712 domain of one EmbassyJobs deployment.
type Domain struct {
	ChainID *big.Int
	Jobs    common.Address // verifyingContract
}

// Separator is the EIP-712 domain separator.
func (d Domain) Separator() ([32]byte, error) {
	var out [32]byte
	if d.ChainID == nil || d.ChainID.Sign() < 0 || d.ChainID.BitLen() > 256 {
		return out, errBadUint256
	}
	buf := make([]byte, 0, 5*32)
	buf = append(buf, domainTypeHash[:]...)
	buf = append(buf, crypto.Keccak256([]byte(domainName))...)
	buf = append(buf, crypto.Keccak256([]byte(domainVersion))...)
	buf = append(buf, common.LeftPadBytes(d.ChainID.Bytes(), 32)...)
	buf = append(buf, common.LeftPadBytes(d.Jobs.Bytes(), 32)...)
	copy(out[:], crypto.Keccak256(buf))
	return out, nil
}

// BlobFetchDigest is keccak256(0x19 0x01 ‖ domainSeparator ‖ hashStruct(BlobFetch)).
func BlobFetchDigest(d Domain, jobID *big.Int, blobID [32]byte, kind Kind, ts uint64) ([32]byte, error) {
	var out [32]byte
	sep, err := d.Separator()
	if err != nil {
		return out, err
	}
	if jobID == nil || jobID.Sign() < 0 || jobID.BitLen() > 256 {
		return out, errBadUint256
	}
	st := make([]byte, 0, 5*32)
	st = append(st, blobFetchTypeHash[:]...)
	st = append(st, common.LeftPadBytes(jobID.Bytes(), 32)...)
	st = append(st, blobID[:]...)
	st = append(st, common.LeftPadBytes([]byte{byte(kind)}, 32)...)
	var tsw [32]byte
	binary.BigEndian.PutUint64(tsw[24:], ts)
	st = append(st, tsw[:]...)
	structHash := crypto.Keccak256(st)

	msg := make([]byte, 0, 2+32+32)
	msg = append(msg, 0x19, 0x01)
	msg = append(msg, sep[:]...)
	msg = append(msg, structHash...)
	copy(out[:], crypto.Keccak256(msg))
	return out, nil
}

// Signer signs EIP-712 digests with a node wallet. The node wallet key lives
// only in the chain worker (ADR §3.5), so production wiring implements this
// over that process; KeySigner is the in-process implementation.
type Signer interface {
	Address() common.Address
	// SignDigest returns a 65-byte r‖s‖v signature (v ∈ {0,1} or {27,28}).
	SignDigest(ctx context.Context, digest [32]byte) ([]byte, error)
}

// KeySigner signs with an in-memory secp256k1 key.
type KeySigner struct{ key *ecdsa.PrivateKey }

func NewKeySigner(key *ecdsa.PrivateKey) *KeySigner { return &KeySigner{key: key} }

func (s *KeySigner) Address() common.Address { return crypto.PubkeyToAddress(s.key.PublicKey) }

func (s *KeySigner) SignDigest(_ context.Context, digest [32]byte) ([]byte, error) {
	return crypto.Sign(digest[:], s.key)
}

// Format redacts the key.
func (s *KeySigner) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "embassyblob.KeySigner(%s)", s.Address().Hex())
}

// SignBlobFetch signs a BlobFetch and returns the X-Embassy-Sig header value.
func SignBlobFetch(ctx context.Context, s Signer, d Domain, jobID *big.Int, blobID [32]byte, kind Kind, ts uint64) (string, error) {
	digest, err := BlobFetchDigest(d, jobID, blobID, kind, ts)
	if err != nil {
		return "", err
	}
	sig, err := s.SignDigest(ctx, digest)
	if err != nil {
		return "", err
	}
	if len(sig) != 65 {
		return "", ErrBadSignature
	}
	out := append([]byte(nil), sig...)
	if out[64] < 27 {
		out[64] += 27
	}
	return "0x" + hex.EncodeToString(out), nil
}

// RecoverBlobFetchSigner returns the wallet that produced sigHex over the
// BlobFetch. High-s (malleable) signatures are rejected.
func RecoverBlobFetchSigner(d Domain, jobID *big.Int, blobID [32]byte, kind Kind, ts uint64, sigHex string) (common.Address, error) {
	sig, err := hex.DecodeString(strings.TrimPrefix(sigHex, "0x"))
	if err != nil || len(sig) != 65 {
		return common.Address{}, ErrBadSignature
	}
	v := sig[64]
	if v >= 27 {
		v -= 27
	}
	r, s := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:64])
	if v > 1 || !crypto.ValidateSignatureValues(v, r, s, true) {
		return common.Address{}, ErrBadSignature
	}
	digest, err := BlobFetchDigest(d, jobID, blobID, kind, ts)
	if err != nil {
		return common.Address{}, err
	}
	norm := append(append([]byte(nil), sig[:64]...), v)
	pub, err := crypto.SigToPub(digest[:], norm)
	if err != nil {
		return common.Address{}, ErrBadSignature
	}
	return crypto.PubkeyToAddress(*pub), nil
}

// FormatBlobID is the URL form of a blob id: 64 lower-case hex characters,
// no 0x prefix.
func FormatBlobID(id [32]byte) string { return hex.EncodeToString(id[:]) }

// ParseBlobID is the strict inverse of FormatBlobID.
func ParseBlobID(s string) ([32]byte, bool) {
	var id [32]byte
	if len(s) != 64 || strings.ToLower(s) != s {
		return id, false
	}
	if _, err := hex.Decode(id[:], []byte(s)); err != nil {
		return id, false
	}
	return id, true
}
