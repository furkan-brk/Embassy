// Node and Officer actions of the panel: identity, freeze, Officer list.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
)

type dashboardNodePort struct {
	node   *nodeAPI
	health *gateway.HealthMonitor
	config embassy.Config
}

var _ gateway.NodePort = (*dashboardNodePort)(nil)

// GetHealth returns the health of every component.
func (p *dashboardNodePort) GetHealth(context.Context) (map[string]any, error) {
	return toMap(p.health.Snapshot()), nil
}

func (p *dashboardNodePort) setupStatus() gateway.StatusResponse {
	if p.node.wizard == nil {
		return gateway.StatusResponse{State: gateway.SetupStateUninitialized}
	}
	return p.node.wizard.Status()
}

// GetNode returns the node's identity and its state on the Registry.
func (p *dashboardNodePort) GetNode(ctx context.Context) (map[string]any, error) {
	status := p.setupStatus()
	view := toMap(status)
	cs := p.node.chain
	if cs == nil {
		return view, nil
	}
	view["registryAddress"] = cs.registry
	view["chainId"] = cs.chainID
	if !common.IsHexAddress(status.OperatorAddr) {
		return view, nil
	}
	self := common.HexToAddress(status.OperatorAddr)
	record, err := cs.reader.NodeFinalized(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	frozen, err := cs.reader.FrozenFinalized(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	owner, err := cs.reader.OwnerOfFinalized(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	if owner != (common.Address{}) {
		view["ownerAddr"] = owner.Hex()
	}
	view["gas"] = p.gas(ctx, self, chain.EmbassyGasLimitDeregister)
	if p.node.wizard != nil {
		if v := p.node.wizard.Vault(); v != nil && v.Unlocked() {
			version, _ := v.Version()
			pub, _ := v.PublicKey(embassyports.PurposeEnvelope)
			view["localKeyVersion"] = version
			view["keyHealthy"] = bytes.Equal(pub, record.EncPubKey[:])
			view["rotationPending"] = version > record.KeyVersion && record.Active
		}
	}
	view["registered"] = record.Active
	view["frozen"] = frozen
	if frozen {
		view["state"] = "frozen"
	} else if record.Active {
		view["state"] = "registered"
	} else if status.Registered {
		view["state"] = "unregistered"
	}
	if record.KeyVersion > 0 {
		view["keyVersion"] = record.KeyVersion
		view["displayName"] = record.DisplayName
		view["blobEndpoint"] = record.BlobEndpoint
	}
	return view, nil
}

// RegisterNode registers the node with the Owner's signature.
func (p *dashboardNodePort) RegisterNode(ctx context.Context, _ string, body map[string]any) (map[string]any, error) {
	if p.node.wizard == nil {
		return nil, gateway.ErrChainWritesDisabled
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, gateway.ErrBadRequest
	}
	var req gateway.RegisterSetupRequest
	if json.Unmarshal(raw, &req) != nil {
		return nil, gateway.ErrBadRequest
	}
	status, catErr := p.node.wizard.Register(ctx, req, true)
	if catErr != nil {
		return nil, catErr
	}
	return toMap(status), nil
}

func (p *dashboardNodePort) registryClient() (*chain.EmbassyRegistryClient, error) {
	cs := p.node.chain
	if cs == nil || p.node.wizard == nil {
		return nil, gateway.ErrChainWritesDisabled
	}
	vault := p.node.wizard.Vault()
	if vault == nil || !vault.Unlocked() {
		return nil, gateway.ErrVaultLocked
	}
	address, err := vault.Address()
	if err != nil {
		return nil, gateway.ErrVaultLocked
	}
	client, err := chain.NewEmbassyRegistryClientWithSigner(cs.rpcURL, cs.registry, common.HexToAddress(address), vault.SignTransaction, cs.chainID)
	if err != nil {
		return nil, registryError(err)
	}
	return client, nil
}

// UpdateNode changes the node's name or address on the Registry.
func (p *dashboardNodePort) UpdateNode(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	name, hasName := body["displayName"].(string)
	endpoint, hasEndpoint := body["blobEndpoint"].(string)
	if hasName == hasEndpoint || len(body) != 1 {
		return nil, gateway.NewValidationError(gateway.ErrCodeBadRequest, "identity")
	}
	client, err := p.registryClient()
	if err != nil {
		return nil, err
	}
	var limit uint64 = chain.EmbassyGasLimitUpdateDisplayName
	if hasName {
		name, err = embassyjobs.ValidateDisplayName(name)
	} else {
		limit = chain.EmbassyGasLimitUpdateEndpoint
		endpoint, err = embassyjobs.ValidateBlobEndpoint(netguard.New(splitList(os.Getenv("EMBASSY_BLOB_ALLOW_CIDRS"))), endpoint)
	}
	if err != nil {
		return nil, gateway.ErrBadRequest
	}
	if err := p.checkGas(ctx, client.From(), limit); err != nil {
		return nil, err
	}
	if hasName {
		hash, err := client.UpdateDisplayName(ctx, strings.TrimSpace(name))
		return p.registryOutcome(ctx, actor, "NODE_UPDATE_SUBMITTED", hash, err)
	}
	hash, err := client.UpdateEndpoint(ctx, strings.TrimSpace(endpoint))
	return p.registryOutcome(ctx, actor, "NODE_UPDATE_SUBMITTED", hash, err)
}

// FreezeNode stops the node on-chain with the Owner's signature.
func (p *dashboardNodePort) FreezeNode(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	return p.ownerDecision(ctx, actor, body, eip712.FreezeNodeType)
}

// UpdateOfficers proposes, cancels or sends an Officer change; the Owner
// signs it.
func (p *dashboardNodePort) UpdateOfficers(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	if cancel, _ := body["cancelProposal"].(bool); cancel {
		wallet, _ := body["officer"].(string)
		if !common.IsHexAddress(wallet) {
			return nil, gateway.ErrBadRequest
		}
		officer := common.HexToAddress(wallet)
		if !p.node.proposals.cancel(officer.Hex()) {
			return nil, gateway.ErrNotFound
		}
		p.node.audit.RecordAudit(ctx, gateway.AuditEvent{
			EventType: gateway.AuditEventOfficerProposalCancelled,
			Actor:     actor,
			PayloadRefs: map[string]string{
				"officer": strings.ToLower(officer.Hex()),
			},
		})
		return map[string]any{"status": "cancelled", "officer": officer.Hex()}, nil
	}
	return p.ownerDecision(ctx, actor, body, eip712.SetOfficerType)
}

func (p *dashboardNodePort) ownerDecision(ctx context.Context, actor string, body map[string]any, action eip712.Type) (map[string]any, error) {
	cs := p.node.chain
	nodeAddress := p.setupStatus().OperatorAddr
	if cs == nil || !common.IsHexAddress(nodeAddress) {
		return nil, gateway.ErrChainWritesDisabled
	}
	self := common.HexToAddress(nodeAddress)
	owner, err := cs.reader.OwnerOfFinalized(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	if owner == (common.Address{}) {
		return nil, gateway.ErrSignatureInvalid
	}
	var officer common.Address
	var active bool
	if action.Name == eip712.SetOfficerType.Name {
		wallet, _ := body["officer"].(string)
		flag, ok := body["active"].(bool)
		officer = common.HexToAddress(wallet)
		if !ok || !common.IsHexAddress(wallet) || officer == (common.Address{}) || officer == self {
			return nil, gateway.ErrBadRequest
		}
		active = flag
	}
	now := time.Now().Unix()
	deadline := now + 900
	sigHex, _ := body["ownerSig"].(string)
	if _, present := body["ownerSig"]; present {
		deadline, err = ownerDeadline(body["deadline"])
		if sigHex == "" || err != nil || deadline <= now || deadline > now+900 {
			return nil, gateway.ErrSignatureInvalid
		}
	}

	nonce, err := cs.reader.OwnerNonce(ctx, self)
	if err != nil {
		return nil, registryError(err)
	}
	domain := eip712.RegistryDomain(big.NewInt(cs.chainID), cs.reader.RegistryAddress())
	expires := big.NewInt(deadline)
	fields := []any{self, nonce, expires}
	if action.Name == eip712.SetOfficerType.Name {
		fields = []any{self, officer, active, nonce, expires}
	}
	if sigHex == "" {
		typed, err := eip712.TypedData(domain, action, fields...)
		if err != nil {
			return nil, err
		}
		if action.Name == eip712.SetOfficerType.Name {
			p.node.proposals.recordProposed(officer.Hex(), active, actor)
			p.node.audit.RecordAudit(ctx, gateway.AuditEvent{
				EventType: gateway.AuditEventOfficerChangeProposed,
				Actor:     actor,
				PayloadRefs: map[string]string{
					"officer": strings.ToLower(officer.Hex()),
					"active":  strconv.FormatBool(active),
				},
			})
		}
		return map[string]any{"needsSignature": true, "owner": owner.Hex(), "typed_data": typed}, nil
	}
	digest, err := eip712.Digest(domain, action, fields...)
	if err != nil {
		return nil, err
	}
	sig, err := eip712.ParseSignature(sigHex)
	if err != nil {
		return nil, gateway.ErrSignatureInvalid
	}
	signer, err := eip712.Recover(digest, sig)
	if err != nil || signer != owner {
		return nil, gateway.ErrSignatureInvalid
	}
	client, err := p.registryClient()
	if err != nil {
		return nil, err
	}
	auth := chain.OwnerAuth{Deadline: expires, Signature: sig}
	if action.Name == eip712.SetOfficerType.Name {
		hash, err := client.SetOfficer(ctx, officer, active, auth)
		out, resErr := p.registryOutcome(ctx, actor, gateway.AuditEventOfficerChangeSubmitted, hash, err)
		if resErr == nil {
			txHash, _ := out["txHash"].(string)
			p.node.proposals.markSubmitted(officer.Hex(), active, actor, txHash)
		}
		return out, resErr
	}
	hash, err := client.FreezeNode(ctx, self, auth)
	return p.registryOutcome(ctx, actor, gateway.AuditEventNodeFreezeSubmitted, hash, err)
}

func ownerDeadline(v any) (int64, error) {
	switch x := v.(type) {
	case string:
		return strconv.ParseInt(x, 10, 64)
	case float64:
		if x > 0 && x < 1<<53 && x == float64(int64(x)) {
			return int64(x), nil
		}
	}
	return 0, gateway.ErrSignatureInvalid
}

// ListOfficers lists the Officers on-chain and the changes still waiting.
func (p *dashboardNodePort) ListOfficers(ctx context.Context) (map[string]any, error) {
	address := p.setupStatus().OperatorAddr
	if p.node.db == nil || p.node.checkpoints == nil || !common.IsHexAddress(address) {
		return nil, gateway.ErrServiceUnavailable
	}
	type officer struct {
		Wallet      string `json:"wallet"`
		Active      bool   `json:"active"`
		BlockNumber int64  `json:"blockNumber"`
	}
	rows := make([]officer, 0)
	err := p.node.db.WithContext(ctx).Table("embassy_chain_officers").
		Select("officer_addr AS wallet, active, block_number").
		Where("node_addr = ?", strings.ToLower(address)).Order("officer_addr").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	finalized := make(map[string]bool, len(rows))
	for _, r := range rows {
		finalized[strings.ToLower(strings.TrimSpace(r.Wallet))] = r.Active
	}
	pending := p.node.proposals.reconcileAndList(finalized)
	return map[string]any{"officers": rows, "pending": pending}, nil
}

func (p *dashboardNodePort) registryOutcome(ctx context.Context, actor, event, hash string, err error) (map[string]any, error) {
	var ambiguous *chain.ErrSendAmbiguous
	if err != nil {
		if !errors.As(err, &ambiguous) {
			return nil, registryError(err)
		}
		hash = ambiguous.TxHash.Hex()
	}
	p.node.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: event, Actor: actor,
		PayloadRefs: map[string]string{"tx_hash": hash}})
	return map[string]any{"status": "pending", "txHash": hash}, nil
}

func registryError(err error) error {
	if code, ok := gateway.CatalogCodeForChainError(err); ok {
		return gateway.NewCatalogError(code, "")
	}
	return gateway.ErrRPCUnreachable
}
