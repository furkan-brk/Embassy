// Typed data as the JSON a wallet shows and signs.

package eip712

import (
	"encoding/hex"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// TypedData is the eth_signTypedData_v4 payload of one flat struct plus its
// digest, so a browser wallet can sign what the node will verify and the
// dashboard can re-hash it before asking (F-UI-03). Values are rendered
// JSON-safe: addresses and bytes32 as lowercase 0x hex, unsigned integers
// as decimal strings.
func TypedData(d Domain, t Type, values ...interface{}) (map[string]any, error) {
	if len(values) != len(t.Fields) {
		return nil, ErrBadValue
	}
	digest, err := Digest(d, t, values...)
	if err != nil {
		return nil, err
	}
	fields := func(fs []Field) []map[string]string {
		out := make([]map[string]string, len(fs))
		for i, f := range fs {
			out[i] = map[string]string{"name": f.Name, "type": f.Type}
		}
		return out
	}
	msg := make(map[string]any, len(values))
	for i, f := range t.Fields {
		msg[f.Name] = jsonValue(values[i])
	}
	return map[string]any{
		"primaryType": t.Name,
		"domain": map[string]any{
			"name":              d.Name,
			"version":           d.Version,
			"chainId":           d.ChainID.Uint64(),
			"verifyingContract": strings.ToLower(d.VerifyingContract.Hex()),
		},
		"types": map[string]any{
			"EIP712Domain": fields(domainType.Fields),
			t.Name:         fields(t.Fields),
		},
		"message": msg,
		"digest":  digest.Hex(),
	}, nil
}

func jsonValue(v interface{}) interface{} {
	switch x := v.(type) {
	case common.Address:
		return strings.ToLower(x.Hex())
	case [32]byte:
		return "0x" + hex.EncodeToString(x[:])
	case common.Hash:
		return x.Hex()
	case bool, string:
		return x
	}
	if n, err := toBig(v); err == nil {
		return n.String()
	}
	return v
}
