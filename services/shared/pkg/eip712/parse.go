// Reads a typed-data request back into the Embassy types this package knows,
// so a signer can refuse everything else.

package eip712

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// ErrNotEmbassy marks a request that is not one of the known messages of the
// known contracts.
var ErrNotEmbassy = errors.New("eip712: not an Embassy message")

// Contracts are the only verifying contracts ParseEmbassy accepts. A zero
// address refuses that contract's messages.
type Contracts struct {
	ChainID    *big.Int
	Registry   common.Address
	Agreements common.Address
	Jobs       common.Address
}

// Request is a typed-data message rebuilt from the types in embassy.go.
type Request struct {
	Domain Domain
	Type   Type
	Values []interface{}
	Digest common.Hash
}

// Value returns the named field, nil when the type has none.
func (r *Request) Value(name string) interface{} {
	for i, f := range r.Type.Fields {
		if f.Name == name {
			return r.Values[i]
		}
	}
	return nil
}

// WalletJSON is the eth_signTypedData_v4 payload of the rebuilt message. The
// caller's own JSON is never forwarded.
func (r *Request) WalletJSON() ([]byte, error) {
	td, err := TypedData(r.Domain, r.Type, r.Values...)
	if err != nil {
		return nil, err
	}
	delete(td, "digest")
	return json.Marshal(td)
}

// ParseEmbassy accepts only the messages people sign on an Embassy panel, for
// the given contracts. BlobFetch is left out: nodes sign that one themselves.
func ParseEmbassy(raw []byte, c Contracts) (*Request, error) {
	var in struct {
		PrimaryType string `json:"primaryType"`
		Domain      struct {
			Name              string `json:"name"`
			Version           string `json:"version"`
			ChainID           any    `json:"chainId"`
			VerifyingContract string `json:"verifyingContract"`
		} `json:"domain"`
		Message map[string]any `json:"message"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&in); err != nil || c.ChainID == nil {
		return nil, ErrNotEmbassy
	}

	var t Type
	var d Domain
	switch in.PrimaryType {
	case RegisterNodeType.Name, SetOfficerType.Name, FreezeNodeType.Name:
		d = RegistryDomain(c.ChainID, c.Registry)
	case ProposeAgreementType.Name, AgreementDecisionType.Name, ReportApprovalType.Name,
		ReportDecisionType.Name, ManualDisputeType.Name:
		d = AgreementsDomain(c.ChainID, c.Agreements)
	case JobDecisionType.Name:
		d = BlobDomain(c.ChainID, c.Jobs)
	default:
		return nil, ErrNotEmbassy
	}
	for _, known := range []Type{
		RegisterNodeType, SetOfficerType, FreezeNodeType, ProposeAgreementType, AgreementDecisionType,
		ReportApprovalType, ReportDecisionType, ManualDisputeType, JobDecisionType,
	} {
		if known.Name == in.PrimaryType {
			t = known
		}
	}

	chain, err := parseUint(in.Domain.ChainID)
	if err != nil || chain.Cmp(c.ChainID) != 0 ||
		in.Domain.Name != d.Name || in.Domain.Version != d.Version ||
		d.VerifyingContract == (common.Address{}) ||
		!common.IsHexAddress(in.Domain.VerifyingContract) ||
		common.HexToAddress(in.Domain.VerifyingContract) != d.VerifyingContract ||
		len(in.Message) != len(t.Fields) {
		return nil, ErrNotEmbassy
	}

	values := make([]interface{}, len(t.Fields))
	for i, f := range t.Fields {
		if values[i], err = parseValue(f.Type, in.Message[f.Name]); err != nil {
			return nil, ErrNotEmbassy
		}
	}
	digest, err := Digest(d, t, values...)
	if err != nil {
		return nil, ErrNotEmbassy
	}
	return &Request{Domain: d, Type: t, Values: values, Digest: digest}, nil
}

func parseValue(typ string, v any) (interface{}, error) {
	switch typ {
	case "address":
		s, ok := v.(string)
		if !ok || !common.IsHexAddress(s) {
			return nil, ErrBadValue
		}
		return common.HexToAddress(s), nil
	case "bytes32":
		s, _ := v.(string)
		b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
		if err != nil || len(b) != 32 {
			return nil, ErrBadValue
		}
		return [32]byte(b), nil
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return nil, ErrBadValue
		}
		return b, nil
	}
	return parseUint(v)
}

// parseUint reads a decimal JSON number or string; range is checked when the
// value is encoded.
func parseUint(v any) (*big.Int, error) {
	var s string
	switch x := v.(type) {
	case json.Number:
		s = x.String()
	case string:
		s = x
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() < 0 {
		return nil, ErrBadValue
	}
	return n, nil
}
