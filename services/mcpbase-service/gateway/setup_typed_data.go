// The RegisterNode message the owner wallet signs during setup (EIP-712):
// digest, signing and signature verification.

package gateway

import (
	"crypto/ecdsa"
	"encoding/hex"
	"math/big"
	"strings"

	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// RegisterNodeDomain defines the EIP-712 domain for EmbassyRegistry v2
// (Plan §5, §7, ADR-K01/K02).
type RegisterNodeDomain struct {
	ChainID           int64
	VerifyingContract common.Address
}

// Separator computes the EIP-712 domain separator for EmbassyRegistry v2.
func (d RegisterNodeDomain) Separator() [32]byte {
	chainID := d.ChainID
	if chainID <= 0 {
		chainID = DefaultMonadChainID
	}
	buf := make([]byte, 0, 5*32)
	buf = append(buf, eip712DomainTypeHash[:]...)
	buf = append(buf, crypto.Keccak256([]byte(registryDomainName))...)
	buf = append(buf, crypto.Keccak256([]byte(registryDomainVersion))...)
	buf = append(buf, common.LeftPadBytes(big.NewInt(chainID).Bytes(), 32)...)
	buf = append(buf, common.LeftPadBytes(d.VerifyingContract.Bytes(), 32)...)

	var out [32]byte
	copy(out[:], crypto.Keccak256(buf))
	return out
}

// RegisterNodeTypedDigest computes the EIP-712 digest
// keccak256("\x19\x01" ‖ domainSeparator ‖ structHash) for:
//
//	RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)
func RegisterNodeTypedDigest(
	domain RegisterNodeDomain,
	nodeAddr, ownerAddr common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
) [32]byte {
	sep := domain.Separator()

	st := make([]byte, 0, 6*32)
	st = append(st, registerNodeTypeHash[:]...)
	st = append(st, common.LeftPadBytes(nodeAddr.Bytes(), 32)...)
	st = append(st, common.LeftPadBytes(ownerAddr.Bytes(), 32)...)
	st = append(st, encPubKey[:]...)
	st = append(st, common.LeftPadBytes(new(big.Int).SetUint64(nonce).Bytes(), 32)...)
	st = append(st, common.LeftPadBytes(new(big.Int).SetUint64(deadline).Bytes(), 32)...)
	structHash := crypto.Keccak256(st)

	msg := make([]byte, 0, 2+32+32)
	msg = append(msg, 0x19, 0x01)
	msg = append(msg, sep[:]...)
	msg = append(msg, structHash...)

	var out [32]byte
	copy(out[:], crypto.Keccak256(msg))
	return out
}

// SignRegisterNodeTypedData signs the RegisterNode EIP-712 digest with ownerPriv
// and returns a 0x-prefixed 65-byte hex signature (v in [27, 28]).
func SignRegisterNodeTypedData(
	ownerPriv *ecdsa.PrivateKey,
	domain RegisterNodeDomain,
	nodeAddr, ownerAddr common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
) (string, error) {
	digest := RegisterNodeTypedDigest(domain, nodeAddr, ownerAddr, encPubKey, nonce, deadline)
	sig, err := crypto.Sign(digest[:], ownerPriv)
	if err != nil {
		return "", err
	}
	sig[64] += 27
	return "0x" + hex.EncodeToString(sig), nil
}

// VerifyRegisterNodeOwnerSignature verifies that signatureHex was produced by
// expectedOwner over the EIP-712 RegisterNode typed data (ADR-K01 §2).
func VerifyRegisterNodeOwnerSignature(
	domain RegisterNodeDomain,
	nodeAddr, expectedOwner common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
	signatureHex string,
) (bool, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(signatureHex), "0x")
	raw = strings.TrimPrefix(raw, "0X")
	sigBytes, err := hex.DecodeString(raw)
	if err != nil || len(sigBytes) != 65 {
		return false, walletauth.ErrInvalidSignature
	}
	v := sigBytes[64]
	if v >= 27 {
		v -= 27
	}
	if v > 1 {
		return false, walletauth.ErrInvalidSignature
	}
	sigCopy := make([]byte, 65)
	copy(sigCopy, sigBytes)
	sigCopy[64] = v

	digest := RegisterNodeTypedDigest(domain, nodeAddr, expectedOwner, encPubKey, nonce, deadline)
	pub, err := crypto.SigToPub(digest[:], sigCopy)
	if err != nil {
		return false, err
	}
	recovered := crypto.PubkeyToAddress(*pub)
	return strings.EqualFold(recovered.Hex(), expectedOwner.Hex()), nil
}
