// Pairing with another node: request, confirm, revoke and expire.

package embassyfed

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// Pairing (F-FED-03, UC-05): requested → trusted → revoked. The registry
// proves who a node is; trust is a local decision of each side's Admin.

const (
	kindPairRequest = "pair.request"
	kindPairAccept  = "pair.accept"
	kindPairReject  = "pair.reject"
	kindPairRevoke  = "pair.revoke"

	dirOutbound = "outbound" // we asked
	dirInbound  = "inbound"  // they asked
)

type pairRequestBody struct {
	Endpoint    string `json:"endpoint"` // the requester's /peer base URL
	DisplayName string `json:"display_name,omitempty"`
}

// pairRevokeBody says when trust ended, so a notice that arrives late cannot
// end a pairing made after it. Older nodes send an empty body.
type pairRevokeBody struct {
	RevokedAt int64 `json:"revoked_at,omitempty"` // unix ms, sender's clock
}

// dropStalePairing removes pairing messages to peer that were never delivered.
// A newer pairing step replaces them: a revoke retried days later would
// otherwise end the pairing made in between.
func dropStalePairing(tx *gorm.DB, peer string) error {
	var events []models.OutboxEvent
	if err := tx.Where("topic = ? AND aggregate_id = ? AND state <> ?", TopicPeerSend, addr(peer), models.OutboxStateDelivered).
		Find(&events).Error; err != nil {
		return err
	}
	for _, ev := range events {
		kind, _ := peerSubject(ev.Payload)
		if !strings.HasPrefix(kind, "pair.") {
			continue
		}
		if err := tx.Delete(&models.OutboxEvent{}, ev.ID).Error; err != nil {
			return err
		}
	}
	return nil
}

func validEndpoint(e string) bool {
	u, err := url.Parse(strings.TrimSpace(e))
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// registryLink fills a link row from the registry (the chain is the source
// of the peer's keys and endpoint, not the peer's own claim).
func (s *Service) registryLink(ctx context.Context, wallet string) (*PeerLink, error) {
	if !common.IsHexAddress(wallet) {
		return nil, fmt.Errorf("%w: peer wallet", ErrBadInput)
	}
	a := common.HexToAddress(wallet)
	if a == s.cfg.Self {
		return nil, fmt.Errorf("%w: a node cannot pair with itself", ErrBadInput)
	}
	rec, err := s.cfg.Registry.Node(ctx, a)
	if err != nil {
		return nil, err
	}
	frozen, err := s.cfg.Registry.FrozenFinalized(ctx, a)
	if err != nil {
		return nil, err
	}
	if !rec.Active || rec.KeyVersion == 0 || frozen {
		return nil, ErrNotRegistered
	}
	return &PeerLink{PeerWallet: addr(wallet), PeerNodeID: addr(wallet), X25519Pub: hexNo0x(rec.EncPubKey),
		KeyVersion: int(rec.KeyVersion), BlobEndpoint: rec.BlobEndpoint, DisplayName: rec.DisplayName}, nil
}

// Pair asks peer `wallet` (reachable at endpoint) to pair.
func (s *Service) Pair(ctx context.Context, actor, wallet, endpoint string) (*PeerLink, error) {
	if !validEndpoint(endpoint) {
		return nil, fmt.Errorf("%w: endpoint must be an http(s) URL", ErrBadInput)
	}
	link, err := s.registryLink(ctx, wallet)
	if err != nil {
		return nil, err
	}
	prev, err := GetPeer(ctx, s.cfg.DB, wallet)
	if err != nil {
		return nil, err
	}
	if prev != nil && prev.TrustState == TrustTrusted {
		return prev, nil
	}
	link.Endpoint, link.TrustState, link.PairDirection, link.UpdatedAt = strings.TrimRight(endpoint, "/"), TrustPending, dirOutbound, s.now().UnixMilli()
	link.PairRequestedAt = link.UpdatedAt
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := SavePeer(ctx, tx, link); err != nil {
			return err
		}
		if err := dropStalePairing(tx, link.PeerWallet); err != nil {
			return err
		}
		_, err := Enqueue(tx, link.PeerWallet, link.Endpoint, kindPairRequest, pairRequestBody{Endpoint: s.cfg.PublicEndpoint})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.notify()
	s.audit(ctx, EvPeerPairRequested, actor, map[string]string{"peer": link.PeerWallet, "direction": dirOutbound})
	return link, nil
}

func (s *Service) onPairRequest(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	var b pairRequestBody
	if err := decodeBody(m, &b); err != nil || !validEndpoint(b.Endpoint) {
		return "pair request needs the requester's endpoint", nil
	}
	prev, err := GetPeer(ctx, s.cfg.DB, m.FromNode)
	if err != nil {
		return "", err
	}
	if prev != nil && prev.TrustState == TrustTrusted {
		// We still trust the sender, but it asks again: it revoked us and the
		// notice never arrived. Answer, or its request stays pending forever.
		err := s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := dropStalePairing(tx, prev.PeerWallet); err != nil {
				return err
			}
			_, err := Enqueue(tx, prev.PeerWallet, prev.Endpoint, kindPairAccept, struct{}{})
			return err
		})
		if err != nil {
			return "", err
		}
		s.notify()
		return "", nil
	}
	link, err := s.registryLink(ctx, m.FromNode)
	if err != nil {
		return "sender is not an active registered node", nil
	}
	// Both sides asked at the same time: the incoming request completes ours.
	if prev != nil && prev.TrustState == TrustPending && prev.PairDirection == dirOutbound {
		link.PairDirection = dirOutbound
	} else {
		link.PairDirection = dirInbound
	}
	link.Endpoint, link.TrustState, link.UpdatedAt = strings.TrimRight(b.Endpoint, "/"), TrustPending, s.now().UnixMilli()
	link.PairRequestedAt = link.UpdatedAt
	if err := SavePeer(ctx, s.cfg.DB, link); err != nil {
		return "", err
	}
	s.audit(ctx, EvPeerPairRequested, link.PeerWallet, map[string]string{"peer": link.PeerWallet, "direction": dirInbound})
	return "", nil
}

// ConfirmPeer is the Admin's answer to an inbound request (accept or reject).
func (s *Service) ConfirmPeer(ctx context.Context, actor, wallet string, accept bool) (*PeerLink, error) {
	p, err := GetPeer(ctx, s.cfg.DB, wallet)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrPeerNotFound
	}
	if p.TrustState != TrustPending {
		return nil, fmt.Errorf("%w: peer is %s", ErrBadState, p.TrustState)
	}
	kind, ev := kindPairReject, EvPeerRejected
	p.TrustState = TrustRejected
	if accept {
		kind, ev = kindPairAccept, EvPeerPaired
		p.TrustState = TrustTrusted
		t := s.now().UnixMilli()
		p.PairedAt = &t
	}
	p.UpdatedAt = s.now().UnixMilli()
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := SavePeer(ctx, tx, p); err != nil {
			return err
		}
		if err := dropStalePairing(tx, p.PeerWallet); err != nil {
			return err
		}
		if accept {
			if err := s.resumeAgreements(ctx, tx, p.PeerWallet, actor); err != nil {
				return err
			}
		}
		_, err := Enqueue(tx, p.PeerWallet, p.Endpoint, kind, struct{}{})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.notify()
	s.audit(ctx, ev, actor, map[string]string{"peer": p.PeerWallet})
	return p, nil
}

func (s *Service) onPairAnswer(ctx context.Context, m embassyports.PeerMessage, accepted bool) (string, error) {
	p, err := GetPeer(ctx, s.cfg.DB, m.FromNode)
	if err != nil {
		return "", err
	}
	if p == nil || p.PairDirection != dirOutbound || (p.TrustState != TrustPending && !(accepted && p.TrustState == TrustTrusted)) {
		return "no pairing request is pending for this peer", nil
	}
	ev := EvPeerRejected
	p.TrustState = TrustRejected
	if accepted {
		ev = EvPeerPaired
		p.TrustState = TrustTrusted
		t := s.now().UnixMilli()
		p.PairedAt = &t
	}
	p.UpdatedAt = s.now().UnixMilli()
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := SavePeer(ctx, tx, p); err != nil {
			return err
		}
		if !accepted {
			return nil
		}
		return s.resumeAgreements(ctx, tx, p.PeerWallet, p.PeerWallet)
	})
	if err != nil {
		return "", err
	}
	s.audit(ctx, ev, p.PeerWallet, map[string]string{"peer": p.PeerWallet})
	return "", nil
}

// suspendAgreements marks every agreement with peer suspended (revocation).
func (s *Service) suspendAgreements(ctx context.Context, tx *gorm.DB, peer, actor string) error {
	var ids []string
	if err := tx.Raw(`SELECT agreement_id FROM embassy_report_agreements WHERE counterparty_wallet = ? AND suspended = ?
		AND status IN ('proposed','active')`, addr(peer), false).Scan(&ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Exec(`UPDATE embassy_report_agreements SET suspended = ?, version = version + 1
		WHERE agreement_id IN ?`, true, ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		s.audit(ctx, EvAgreementSuspended, actor, map[string]string{"agreement": id, "peer": addr(peer), "reason": "peer revoked"})
	}
	return nil
}

// resumeAgreements lifts the suspension once both nodes trust each other
// again. Only agreements still active on chain and not expired continue;
// a proposal nobody accepted stays suspended.
func (s *Service) resumeAgreements(ctx context.Context, tx *gorm.DB, peer, actor string) error {
	var ids []string
	if err := tx.Raw(`SELECT agreement_id FROM embassy_report_agreements WHERE counterparty_wallet = ? AND suspended = ?
		AND status = 'active' AND chain_status = 'active' AND valid_until > ?`, addr(peer), true, s.now().UnixMilli()).Scan(&ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Exec(`UPDATE embassy_report_agreements SET suspended = ?, version = version + 1
		WHERE agreement_id IN ?`, false, ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		s.audit(ctx, EvAgreementResumed, actor, map[string]string{"agreement": id, "peer": addr(peer), "reason": "peer paired again"})
	}
	return nil
}

// RevokePeer ends trust in peer at once (one-sided) and suspends every open
// agreement with it; the peer is told (best effort, via the outbox).
func (s *Service) RevokePeer(ctx context.Context, actor, wallet string) error {
	p, err := GetPeer(ctx, s.cfg.DB, wallet)
	if err != nil {
		return err
	}
	if p == nil {
		return ErrPeerNotFound
	}
	if p.TrustState == TrustRevoked {
		return nil
	}
	notify := p.TrustState == TrustTrusted
	p.TrustState, p.UpdatedAt = TrustRevoked, s.now().UnixMilli()
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := SavePeer(ctx, tx, p); err != nil {
			return err
		}
		if err := s.suspendAgreements(ctx, tx, p.PeerWallet, actor); err != nil {
			return err
		}
		if err := dropStalePairing(tx, p.PeerWallet); err != nil {
			return err
		}
		if notify {
			_, err := Enqueue(tx, p.PeerWallet, p.Endpoint, kindPairRevoke, pairRevokeBody{RevokedAt: p.UpdatedAt})
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.notify()
	s.audit(ctx, EvPeerRevoked, actor, map[string]string{"peer": p.PeerWallet})
	return nil
}

func (s *Service) onPairRevoke(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	p, err := GetPeer(ctx, s.cfg.DB, m.FromNode)
	if err != nil {
		return "", err
	}
	if p == nil {
		return "", nil
	}
	// An undated or unreadable body still revokes: ending trust is the safe side.
	var b pairRevokeBody
	_ = decodeBody(m, &b)
	// The margin covers the clock difference between the two nodes.
	if b.RevokedAt > 0 && p.PairedAt != nil && b.RevokedAt+revokeClockSkew.Milliseconds() < *p.PairedAt {
		return "a newer pairing replaced this revoke", nil
	}
	p.TrustState, p.UpdatedAt = TrustRevoked, s.now().UnixMilli()
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := SavePeer(ctx, tx, p); err != nil {
			return err
		}
		return s.suspendAgreements(ctx, tx, p.PeerWallet, p.PeerWallet)
	})
	if err != nil {
		return "", err
	}
	s.audit(ctx, EvPeerRevoked, p.PeerWallet, map[string]string{"peer": p.PeerWallet, "by": "peer"})
	return "", nil
}

// revokeClockSkew is how far two nodes' clocks may differ before a revoke
// counts as older than the pairing.
const revokeClockSkew = 5 * time.Minute

// PairTTL is how long an outbound pairing request waits for the peer's
// answer before it expires (UC-05 E2: 24 h with retries).
const PairTTL = 24 * time.Hour

// ExpirePairings ends outbound pairing requests older than PairTTL: the row
// becomes rejected (the 0001 CHECK has no "expired") and PEER_PAIR_EXPIRED
// is audited. The Admin can pair again.
func (s *Service) ExpirePairings(ctx context.Context) error {
	cutoff := s.now().Add(-PairTTL).UnixMilli()
	var stale []PeerLink
	if err := s.cfg.DB.WithContext(ctx).Where("trust_state = ? AND pair_direction = ? AND pair_requested_at > 0 AND pair_requested_at < ?",
		TrustPending, dirOutbound, cutoff).Find(&stale).Error; err != nil {
		return err
	}
	for _, p := range stale {
		res := s.cfg.DB.WithContext(ctx).Model(&PeerLink{}).Where("peer_wallet = ? AND trust_state = ? AND version = ?",
			p.PeerWallet, TrustPending, p.Version).Updates(map[string]any{"trust_state": TrustRejected,
			"updated_at": s.now().UnixMilli(), "version": p.Version + 1})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 1 {
			s.audit(ctx, EvPeerPairExpired, "system", map[string]string{"peer": p.PeerWallet,
				"requested_at": fmt.Sprint(p.PairRequestedAt)})
		}
	}
	return nil
}

// Peers lists the link rows.
func (s *Service) Peers(ctx context.Context) ([]PeerLink, error) { return ListPeers(ctx, s.cfg.DB) }

// Peer returns one link row.
func (s *Service) Peer(ctx context.Context, wallet string) (*PeerLink, error) {
	p, err := GetPeer(ctx, s.cfg.DB, wallet)
	if err == nil && p == nil {
		err = ErrPeerNotFound
	}
	return p, err
}
