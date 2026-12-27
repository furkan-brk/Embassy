// Copies finalized Registry and agreement events into local tables.

package chaintq

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"gorm.io/gorm"
)

// Projector turns finalized EmbassyRegistry v2 / EmbassyAgreements logs into
// the read model of embassydb migration 0002 (F-CHN-04, NFR-E3). Handle is a
// LogHandler: the Listener guarantees finalized blocks, in-order delivery and
// at-least-once; the Projector adds exactly-once EFFECTS by recording every
// log in embassy_chain_events in the same transaction as its effect (primary
// key chain_id/tx_hash/log_index — a replayed log changes nothing). Each
// projected row also keeps the (block, log index) of its last change, so an
// older event can never overwrite a newer one.
//
// Logs from other addresses, removed logs and logs whose shape does not match
// are dropped (they can never become valid, retrying would stall the cursor).
type Projector struct {
	DB         *gorm.DB
	ChainID    uint64
	Registry   common.Address
	Agreements common.Address
	// Self, when set, also mirrors this node's own audit-head anchors into
	// embassy_audit_anchors.
	Self common.Address
	// Bus, when set, receives each newly projected event after commit.
	Bus *EventBus
	// OnRoles is called after a committed owner/officer/freeze change (e.g. to
	// invalidate a role cache). Optional.
	OnRoles func()
	// OnGovernance reports finalized changes for Self only, after commit and deduplication.
	OnGovernance func(ctx context.Context, name, txHash string)
	Now          func() time.Time
}

// Addresses and Topics configure the Listener for this projector.
func (p *Projector) Addresses() []common.Address {
	var out []common.Address
	for _, a := range []common.Address{p.Registry, p.Agreements} {
		if a != (common.Address{}) {
			out = append(out, a)
		}
	}
	return out
}

// Topics returns the events the projector handles.
func (p *Projector) Topics() []common.Hash {
	return append(chain.RegistryTopics(), chain.AgreementTopics()...)
}

// Handle implements LogHandler.
func (p *Projector) Handle(ctx context.Context, l types.Log) error {
	if l.Removed {
		return nil
	}
	var (
		ev  interface{}
		err error
	)
	switch {
	case l.Address == p.Registry && p.Registry != (common.Address{}):
		ev, err = chain.ParseRegistryLog(l)
	case l.Address == p.Agreements && p.Agreements != (common.Address{}):
		ev, err = chain.ParseAgreementsLog(l)
	default:
		return nil
	}
	if err != nil {
		if errors.Is(err, chain.ErrUnexpectedLog) {
			return nil
		}
		return err
	}
	name := eventName(ev)
	payload, err := json.Marshal(eventPayload(ev))
	if err != nil {
		return fmt.Errorf("projection: encode %s: %w", name, err)
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	contract := strings.ToLower(l.Address.Hex())
	fresh := false
	roles := false
	err = p.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`INSERT INTO embassy_chain_events
			(chain_id, tx_hash, log_index, block_number, contract, event_name, payload, processed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
			p.ChainID, strings.ToLower(l.TxHash.Hex()), l.Index, l.BlockNumber, contract, name, string(payload), now().UnixMilli())
		if res.Error != nil {
			return fmt.Errorf("record event: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return nil // already projected: exactly-once effects
		}
		fresh = true
		var applyErr error
		roles, applyErr = p.apply(tx, ev, l)
		return applyErr
	})
	if err != nil {
		return fmt.Errorf("projection: %s tx %s log %d: %w", name, l.TxHash.Hex(), l.Index, err)
	}
	if fresh {
		if roles && p.OnRoles != nil {
			p.OnRoles()
		}
		if roles && p.OnGovernance != nil && p.Self != (common.Address{}) {
			switch e := ev.(type) {
			case *chain.OfficerSetEvent:
				if e.Node == p.Self {
					p.OnGovernance(ctx, name, l.TxHash.Hex())
				}
			case *chain.NodeFrozenEvent:
				if e.Node == p.Self {
					p.OnGovernance(ctx, name, l.TxHash.Hex())
				}
			}
		}
		if p.Bus != nil {
			p.Bus.Publish(embassyports.ChainEvent{ChainID: p.ChainID, TxHash: strings.ToLower(l.TxHash.Hex()),
				LogIndex: l.Index, BlockNumber: l.BlockNumber, Contract: contract, Event: name, Payload: payload})
		}
	}
	return nil
}

// newer is the ordering guard: the stored row was last changed by an event
// strictly before (block, log).
const newer = `(%[1]s.block_number < ? OR (%[1]s.block_number = ? AND %[1]s.log_index < ?))`

func guard(table string) string { return fmt.Sprintf(newer, table) }

func addr(a common.Address) string { return strings.ToLower(a.Hex()) }
func h32(b [32]byte) string        { return hex.EncodeToString(b[:]) }

// apply runs the event's effect inside tx; it reports whether roles changed.
func (p *Projector) apply(tx *gorm.DB, ev interface{}, l types.Log) (bool, error) {
	blk, idx := l.BlockNumber, l.Index
	txh := strings.ToLower(l.TxHash.Hex())
	exec := func(q string, args ...interface{}) error { return tx.Exec(q, args...).Error }
	const agr = "embassy_chain_agreements"
	const nodes = "embassy_chain_nodes"
	switch e := ev.(type) {
	case *chain.NodeRegisteredEvent:
		// Directory (F-FED-11). A re-registration after deregister makes the
		// node active again with the new key and endpoint.
		return false, exec(`INSERT INTO `+nodes+` (node_addr, enc_pub_key, key_version, compromised, blob_endpoint, display_name,
			active, registered_tx, block_number, log_index) VALUES (?, ?, ?, FALSE, ?, ?, TRUE, ?, ?, ?)
			ON CONFLICT (node_addr) DO UPDATE SET enc_pub_key = excluded.enc_pub_key, key_version = excluded.key_version,
			compromised = FALSE, blob_endpoint = excluded.blob_endpoint, display_name = excluded.display_name, active = TRUE,
			registered_tx = excluded.registered_tx, block_number = excluded.block_number, log_index = excluded.log_index
			WHERE `+guard(nodes),
			addr(e.Node), h32(e.EncPubKey), e.KeyVersion, e.BlobEndpoint, e.DisplayName, txh, blk, idx, blk, blk, idx)
	case *chain.NodeKeyRotatedEvent:
		return false, exec(`UPDATE `+nodes+` SET enc_pub_key = ?, key_version = ?, compromised = ?, block_number = ?, log_index = ?
			WHERE node_addr = ? AND `+guard(nodes), h32(e.EncPubKey), e.KeyVersion, e.Compromised, blk, idx, addr(e.Node), blk, blk, idx)
	case *chain.NodeUpdatedEvent:
		return false, exec(`UPDATE `+nodes+` SET blob_endpoint = ?, display_name = ?, block_number = ?, log_index = ?
			WHERE node_addr = ? AND `+guard(nodes), e.BlobEndpoint, e.DisplayName, blk, idx, addr(e.Node), blk, blk, idx)
	case *chain.NodeDeregisteredEvent:
		return false, exec(`UPDATE `+nodes+` SET active = FALSE, block_number = ?, log_index = ?
			WHERE node_addr = ? AND `+guard(nodes), blk, idx, addr(e.Node), blk, blk, idx)
	case *chain.NodeOwnerBoundEvent:
		return true, exec(`INSERT INTO embassy_chain_node_owners (node_addr, owner_addr, frozen, block_number, log_index)
			VALUES (?, ?, FALSE, ?, ?)
			ON CONFLICT (node_addr) DO UPDATE SET owner_addr = excluded.owner_addr, block_number = excluded.block_number,
			log_index = excluded.log_index WHERE `+guard("embassy_chain_node_owners"),
			addr(e.Node), addr(e.Owner), blk, idx, blk, blk, idx)
	case *chain.NodeFrozenEvent:
		return true, exec(`INSERT INTO embassy_chain_node_owners (node_addr, owner_addr, frozen, block_number, log_index)
			VALUES (?, ?, TRUE, ?, ?)
			ON CONFLICT (node_addr) DO UPDATE SET frozen = TRUE, block_number = excluded.block_number,
			log_index = excluded.log_index WHERE `+guard("embassy_chain_node_owners"),
			addr(e.Node), addr(e.Owner), blk, idx, blk, blk, idx)
	case *chain.OfficerSetEvent:
		if err := exec(`INSERT INTO embassy_chain_officers (node_addr, officer_addr, active, block_number, log_index)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (node_addr, officer_addr) DO UPDATE SET active = excluded.active, block_number = excluded.block_number,
			log_index = excluded.log_index WHERE `+guard("embassy_chain_officers"),
			addr(e.Node), addr(e.Officer), e.Active, blk, idx, blk, blk, idx); err != nil {
			return true, err
		}
		return true, p.mirrorOfficer(tx, e)
	case *chain.AgreementProposedEvent:
		return false, exec(`INSERT INTO embassy_chain_agreements (agreement_id, requester_addr, provider_addr, template_hash,
			terms_hash, valid_until, max_runs, status, proposer_officer, propose_tx, block_number, log_index)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'proposed', ?, ?, ?, ?)
			ON CONFLICT (agreement_id) DO UPDATE SET requester_addr = excluded.requester_addr,
			provider_addr = excluded.provider_addr, template_hash = excluded.template_hash, terms_hash = excluded.terms_hash,
			valid_until = excluded.valid_until, max_runs = excluded.max_runs, proposer_officer = excluded.proposer_officer,
			propose_tx = excluded.propose_tx`,
			h32(e.AgreementID), addr(e.Requester), addr(e.Provider), h32(e.TemplateHash), h32(e.TermsHash),
			e.ValidUntil, e.MaxRuns, addr(e.Officer), txh, blk, idx)
	case *chain.AgreementDecisionEvent:
		switch e.Name {
		case "AgreementAccepted":
			return false, p.setStatus(tx, e.AgreementID, "active", "decision_tx", txh, addr(e.Officer), blk, idx)
		case "AgreementRejected":
			return false, p.setStatus(tx, e.AgreementID, "rejected", "decision_tx", txh, addr(e.Officer), blk, idx)
		case "AgreementCancelled":
			return false, p.setStatus(tx, e.AgreementID, "cancelled", "cancel_tx", txh, "", blk, idx)
		}
		if e.Name == "CancellationRequested" {
			// Window display only; the contract enforces CANCEL_WINDOW.
			return false, exec(`INSERT INTO embassy_chain_cancel_requests (agreement_id, by_addr, requested_at, block_number, log_index)
				VALUES (?, ?, (SELECT COALESCE(MAX(finalized_block_time), 0) FROM embassy_chain_checkpoint), ?, ?)
				ON CONFLICT (agreement_id, by_addr) DO NOTHING`, h32(e.AgreementID), addr(e.By), blk, idx)
		}
		return false, nil
	case *chain.AgreementFulfilledEvent:
		return false, exec(`UPDATE `+agr+` SET status = 'fulfilled', confirmed = ?, block_number = ?, log_index = ?
			WHERE agreement_id = ? AND `+guard(agr), e.Confirmed, blk, idx, h32(e.AgreementID), blk, blk, idx)
	case *chain.ReportAnchoredEvent:
		return false, exec(`INSERT INTO embassy_chain_anchors (agreement_id, report_id, content_hash, officer_addr, state,
			anchor_tx, block_number, log_index) VALUES (?, ?, ?, ?, 'anchored', ?, ?, ?)
			ON CONFLICT (agreement_id, report_id) DO NOTHING`,
			h32(e.AgreementID), h32(e.ReportID), h32(e.ContentHash), addr(e.Officer), txh, blk, idx)
	case *chain.ReceiptConfirmedEvent:
		if err := exec(`UPDATE embassy_chain_anchors SET state = 'confirmed', receipt_tx = ?, block_number = ?, log_index = ?
			WHERE agreement_id = ? AND report_id = ? AND `+guard("embassy_chain_anchors"),
			txh, blk, idx, h32(e.AgreementID), h32(e.ReportID), blk, blk, idx); err != nil {
			return false, err
		}
		return false, exec(`UPDATE `+agr+` SET confirmed = ? WHERE agreement_id = ? AND confirmed < ?`,
			e.Confirmed, h32(e.AgreementID), e.Confirmed)
	case *chain.ReportManuallyDisputedEvent:
		return false, exec(`INSERT INTO embassy_manual_disputes (agreement_id, report_id, requester, officer, reason_hash, tx_hash)
			VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (agreement_id, report_id) DO NOTHING`,
			h32(e.AgreementID), h32(e.ReportID), addr(e.Requester), addr(e.Officer), h32(e.ReasonHash), txh)
	case *chain.ReportDisputedEvent:
		return false, exec(`UPDATE embassy_chain_anchors SET state = 'disputed', computed_hash = ?, dispute_tx = ?, block_number = ?, log_index = ?
			WHERE agreement_id = ? AND report_id = ? AND `+guard("embassy_chain_anchors"),
			h32(e.ComputedHash), txh, blk, idx, h32(e.AgreementID), h32(e.ReportID), blk, blk, idx)
	case *chain.AuditHeadAnchoredEvent:
		if p.Self == (common.Address{}) || e.Node != p.Self || e.Index > uint64(1<<62) {
			return false, nil
		}
		// Only for an audit entry this node holds (FK); the event row records the rest.
		return false, exec(`INSERT INTO embassy_audit_anchors (idx, head_hash, tx_hash, anchored_at)
			SELECT ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM embassy_audit_entries WHERE idx = ?)
			ON CONFLICT DO NOTHING`, int64(e.Index), h32(e.HeadHash), txh, time.Now().UnixMilli(), int64(e.Index))
	}
	return false, nil
}

// setStatus moves an agreement to status, creating a minimal row when the
// proposal was before the listener's start block.
func (p *Projector) setStatus(tx *gorm.DB, id [32]byte, status, txCol, txh, officer string, blk uint64, idx uint) error {
	const t = "embassy_chain_agreements"
	return tx.Exec(`INSERT INTO `+t+` (agreement_id, status, `+txCol+`, decision_officer, block_number, log_index)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (agreement_id) DO UPDATE SET status = excluded.status, `+txCol+` = excluded.`+txCol+`,
		decision_officer = CASE WHEN excluded.decision_officer = '' THEN `+t+`.decision_officer ELSE excluded.decision_officer END,
		block_number = excluded.block_number, log_index = excluded.log_index WHERE `+guard(t),
		h32(id), status, txh, officer, blk, idx, blk, blk, idx).Error
}

func eventName(ev interface{}) string {
	if d, ok := ev.(*chain.AgreementDecisionEvent); ok {
		return d.Name
	}
	return strings.TrimSuffix(reflect.TypeOf(ev).Elem().Name(), "Event")
}

// eventPayload renders an event's fields as JSON-friendly values (hex for
// hashes and addresses, decimal strings for big ints), without the raw log.
func eventPayload(ev interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	v := reflect.ValueOf(ev).Elem()
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		f := t.Field(i)
		if f.Name == "Raw" || f.Name == "Name" {
			continue
		}
		key := strings.ToLower(f.Name[:1]) + f.Name[1:]
		switch x := v.Field(i).Interface().(type) {
		case common.Address:
			out[key] = addr(x)
		case [32]byte:
			out[key] = h32(x)
		case *big.Int:
			if x != nil {
				out[key] = x.String()
			}
		default:
			out[key] = x
		}
	}
	return out
}

// mirrorOfficer copies this node's finalized officer state into the local
// role table (EPIC 2 §4.6, migration 0006): the chain owns officer rows
// (chain_synced), admin/auditor rows are never touched. The value comes from
// embassy_chain_officers after its ordering guard, so an older event can
// never flip a newer state.
func (p *Projector) mirrorOfficer(tx *gorm.DB, e *chain.OfficerSetEvent) error {
	if p.Self == (common.Address{}) || e.Node != p.Self {
		return nil
	}
	var active bool
	if err := tx.Raw(`SELECT active FROM embassy_chain_officers WHERE node_addr = ? AND officer_addr = ?`,
		addr(e.Node), addr(e.Officer)).Scan(&active).Error; err != nil {
		return err
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	return tx.Exec(`INSERT INTO embassy_officers_and_roles (wallet_addr, role, created_at, chain_synced, chain_active)
		VALUES (?, 'officer', ?, TRUE, ?)
		ON CONFLICT (wallet_addr) DO UPDATE SET chain_synced = TRUE, chain_active = excluded.chain_active,
		version = embassy_officers_and_roles.version + 1
		WHERE embassy_officers_and_roles.role = 'officer'`,
		addr(e.Officer), now().UnixMilli(), active).Error
}
