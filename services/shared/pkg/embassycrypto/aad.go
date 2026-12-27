// Data bound to a ciphertext, so an envelope cannot be reused for another
// job.

package embassycrypto

import (
	"encoding/binary"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// AAD is the additional authenticated data of one envelope. The recipient
// builds it from on-chain data (the JobCreated / JobCompleted event in its
// listener index), never from the envelope (ADR §6.1).
type AAD interface {
	// Bytes is the exact AAD byte string.
	Bytes() ([]byte, error)
	// KeyVersion is the recipient key version the envelope must carry.
	KeyVersion() uint32
}

// ErrAADField: a numeric AAD field is nil, negative or wider than 256 bits.
var ErrAADField = errors.New("embassycrypto: invalid AAD field")

const (
	tagPayload = "payload"
	tagResult  = "result"
)

// PayloadAAD binds a job input envelope (A → B):
//
//	v ‖ chainId ‖ jobsContract ‖ from ‖ to ‖ blobId ‖ toKeyVersion ‖ "payload"
//
// jobId is not known when the payload is sealed; replay of a blob is stopped
// by B's UNIQUE(from, payloadBlobId) instead (ADR §6.1, reject(8)).
type PayloadAAD struct {
	ChainID      *big.Int
	Jobs         common.Address // EmbassyJobs contract
	From, To     common.Address // job.from (A, sender) and job.to (B, recipient)
	BlobID       [32]byte       // JobCreated.payloadBlobId
	ToKeyVersion uint32         // JobCreated.toKeyVersion
}

// ResultAAD binds a job result envelope (B → A), encrypted to A's key:
//
//	v ‖ chainId ‖ jobsContract ‖ from ‖ to ‖ resultBlobId ‖ fromKeyVersion ‖ jobId ‖ payloadHash ‖ "result"
//
// From/To keep the job's roles (from = A, to = B), they are not swapped.
type ResultAAD struct {
	ChainID        *big.Int
	Jobs           common.Address
	From, To       common.Address
	ResultBlobID   [32]byte
	FromKeyVersion uint32 // A's EmbassyRegistry keyVersion the result is sealed to
	JobID          *big.Int
	PayloadHash    [32]byte
}

// Field encoding: v uint8 (1 byte) · chainId/jobId uint256 (32 bytes BE) ·
// addresses 20 bytes · blob ids and hashes 32 bytes · key versions uint32
// (4 bytes BE) · the ASCII tag last. Every field before the tag has a fixed
// width, so the encoding is unambiguous; the two kinds also differ in length.

func (a PayloadAAD) KeyVersion() uint32 { return a.ToKeyVersion }

func (a PayloadAAD) Bytes() ([]byte, error) {
	b := make([]byte, 0, 1+32+20*3+32+4+len(tagPayload))
	b = append(b, Version)
	b, err := appendUint256(b, a.ChainID)
	if err != nil {
		return nil, err
	}
	b = append(b, a.Jobs.Bytes()...)
	b = append(b, a.From.Bytes()...)
	b = append(b, a.To.Bytes()...)
	b = append(b, a.BlobID[:]...)
	b = binary.BigEndian.AppendUint32(b, a.ToKeyVersion)
	return append(b, tagPayload...), nil
}

func (a ResultAAD) KeyVersion() uint32 { return a.FromKeyVersion }

func (a ResultAAD) Bytes() ([]byte, error) {
	b := make([]byte, 0, 1+32+20*3+32+4+32+32+len(tagResult))
	b = append(b, Version)
	b, err := appendUint256(b, a.ChainID)
	if err != nil {
		return nil, err
	}
	b = append(b, a.Jobs.Bytes()...)
	b = append(b, a.From.Bytes()...)
	b = append(b, a.To.Bytes()...)
	b = append(b, a.ResultBlobID[:]...)
	b = binary.BigEndian.AppendUint32(b, a.FromKeyVersion)
	if b, err = appendUint256(b, a.JobID); err != nil {
		return nil, err
	}
	b = append(b, a.PayloadHash[:]...)
	return append(b, tagResult...), nil
}

func appendUint256(b []byte, v *big.Int) ([]byte, error) {
	if v == nil || v.Sign() < 0 || v.BitLen() > 256 {
		return nil, ErrAADField
	}
	var w [32]byte
	v.FillBytes(w[:])
	return append(b, w[:]...), nil
}
