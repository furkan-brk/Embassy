// The signature a node makes to fetch a blob.

package embassyblob

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/agenttale/shared/pkg/eip712"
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
)

var (
	// ErrBadSignature: the signature is malformed, high-s or unrecoverable.
	ErrBadSignature = errors.New("embassyblob: invalid signature")
	errBadUint256   = errors.New("embassyblob: value is not a uint256")
)

// Domain is the EIP-712 domain of one EmbassyJobs deployment.
type Domain struct {
	ChainID *big.Int
	Jobs    common.Address // verifyingContract
}

func (d Domain) typed() eip712.Domain { return eip712.BlobDomain(d.ChainID, d.Jobs) }

// Separator is the EIP-712 domain separator.
func (d Domain) Separator() ([32]byte, error) {
	if d.ChainID == nil || d.ChainID.Sign() < 0 || d.ChainID.BitLen() > 256 {
		return [32]byte{}, errBadUint256
	}
	return d.typed().Separator()
}

// BlobFetchDigest is keccak256(0x19 0x01 ‖ domainSeparator ‖ hashStruct(BlobFetch)),
// computed by the shared eip712 package (contracts/test/vectors/eip712.json).
func BlobFetchDigest(d Domain, jobID *big.Int, blobID [32]byte, kind Kind, ts uint64) ([32]byte, error) {
	if _, err := d.Separator(); err != nil {
		return [32]byte{}, err
	}
	if jobID == nil || jobID.Sign() < 0 || jobID.BitLen() > 256 {
		return [32]byte{}, errBadUint256
	}
	return eip712.BlobFetchDigest(d.typed(), jobID, blobID, uint8(kind), ts)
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

// NewKeySigner returns a signer for key.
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
	sig, err := eip712.ParseSignature(sigHex)
	if err != nil {
		return common.Address{}, ErrBadSignature
	}
	digest, err := BlobFetchDigest(d, jobID, blobID, kind, ts)
	if err != nil {
		return common.Address{}, err
	}
	signer, err := eip712.Recover(digest, sig)
	if err != nil {
		return common.Address{}, ErrBadSignature
	}
	return signer, nil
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
