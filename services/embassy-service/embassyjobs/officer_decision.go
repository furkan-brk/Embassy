// Checks that a job decision is signed by an active Officer.

package embassyjobs

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var ErrOfficerRequired = errors.New("embassyjobs: finalized recipient Officer signature required")

// ErrAdminCannotApprove: the caller is an admin (node operator) but not an
// Officer. Admins never approve or reject inbound jobs (ADR-K01 / K-14).
var ErrAdminCannotApprove = errors.New("embassyjobs: admin or operator cannot decide inbound jobs")

// OfficerReader reads Officers from the Registry's finalized state.
type OfficerReader interface {
	IsOfficerFinalized(context.Context, common.Address, common.Address) (bool, error)
}

// OfficerDecisions checks job decisions signed by an Officer of Recipient.
type OfficerDecisions struct {
	Registry  OfficerReader
	Recipient common.Address
	Domain    eip712.Domain
}

// OfficerDecisionRequest is the decision a panel sends. Without a signature
// it asks for the message to sign.
type OfficerDecisionRequest struct {
	ReasonCode uint8  `json:"reason_code"`
	Note       string `json:"note"`
	Deadline   int64  `json:"deadline"`
	Signature  string `json:"signature"`
}

// OfficerChallenge is the message an Officer has to sign.
type OfficerChallenge struct {
	Digest    string         `json:"digest"`
	Deadline  int64          `json:"deadline"`
	TypedData map[string]any `json:"typed_data"`
}

var jobDecisionType = eip712.JobDecisionType

// IsOfficer reports whether actor is an Officer of this node on-chain.
func (d *OfficerDecisions) IsOfficer(ctx context.Context, actor string) (bool, error) {
	if d == nil || d.Registry == nil || d.Recipient == (common.Address{}) {
		return false, ErrUnavailable
	}
	if !common.IsHexAddress(actor) {
		return false, nil
	}
	return d.Registry.IsOfficerFinalized(ctx, d.Recipient, common.HexToAddress(actor))
}

// Verify returns a challenge without a signature and verifies a submitted decision otherwise.
func (d *OfficerDecisions) Verify(ctx context.Context, actor string, row *models.EmbassyJob, approve bool, req OfficerDecisionRequest) (*OfficerChallenge, error) {
	if row.Direction != models.EmbassyJobIn || row.State != models.EmbassyJobWaitingApproval || row.JobID == nil {
		return nil, ErrConflict
	}
	jobID, ok := new(big.Int).SetString(*row.JobID, 10)
	if !ok || jobID.Sign() < 0 {
		return nil, ErrConflict
	}
	if req.ReasonCode > 8 || len(req.Note) > 500 {
		return nil, ErrBadRequest
	}
	allowed, err := d.IsOfficer(ctx, actor)
	if err != nil {
		return nil, ErrUnavailable
	}
	if !allowed {
		return nil, ErrOfficerRequired
	}
	if d.Domain.ChainID == nil || d.Domain.VerifyingContract == (common.Address{}) {
		return nil, ErrUnavailable
	}
	now := time.Now()
	deadline := req.Deadline
	if req.Signature == "" {
		deadline = now.Add(15 * time.Minute).Unix()
	}
	if deadline <= now.Unix() || deadline > now.Add(15*time.Minute).Unix() {
		return nil, ErrOfficerRequired
	}
	reason := req.ReasonCode
	if approve {
		reason = 0
	} else if reason == 0 {
		reason = 5
	}
	reasonHash := crypto.Keccak256Hash([]byte(strings.TrimSpace(req.Note)))
	digest, err := eip712.Digest(d.Domain, jobDecisionType, d.Recipient, jobID, approve, reason, reasonHash, big.NewInt(deadline))
	if err != nil {
		return nil, err
	}
	if req.Signature != "" {
		sig, err := eip712.ParseSignature(req.Signature)
		if err != nil {
			return nil, ErrOfficerRequired
		}
		signer, err := eip712.Recover(digest, sig)
		if err != nil || signer != common.HexToAddress(actor) {
			return nil, ErrOfficerRequired
		}
		return nil, nil
	}
	fields := make([]map[string]string, 0, len(jobDecisionType.Fields))
	for _, field := range jobDecisionType.Fields {
		fields = append(fields, map[string]string{"name": field.Name, "type": field.Type})
	}
	return &OfficerChallenge{Digest: digest.Hex(), Deadline: deadline, TypedData: map[string]any{
		"primaryType": jobDecisionType.Name,
		"types":       map[string]any{"JobDecision": fields, "EIP712Domain": []map[string]string{{"name": "name", "type": "string"}, {"name": "version", "type": "string"}, {"name": "chainId", "type": "uint256"}, {"name": "verifyingContract", "type": "address"}}},
		"domain":      map[string]string{"name": d.Domain.Name, "version": d.Domain.Version, "chainId": d.Domain.ChainID.String(), "verifyingContract": d.Domain.VerifyingContract.Hex()},
		"message":     map[string]any{"recipient": d.Recipient.Hex(), "jobId": jobID.String(), "approve": approve, "reasonCode": reason, "reasonHash": reasonHash.Hex(), "deadline": deadline},
	}}, nil
}
