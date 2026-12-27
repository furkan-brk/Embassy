// Tables for partners, used nonces and seen messages.

package embassyfed

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Store is the federation tables (embassydb migrations 0001 + 0005).

func addr(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// PeerLink is a row of embassy_peer_links.
type PeerLink struct {
	PeerWallet    string `gorm:"column:peer_wallet;primaryKey" json:"wallet"`
	PeerNodeID    string `gorm:"column:peer_node_id" json:"node_id"`
	X25519Pub     string `gorm:"column:x25519_pub" json:"x25519_pub"`
	Ed25519Pub    string `gorm:"column:ed25519_pub" json:"-"`
	KeyVersion    int    `gorm:"column:key_version" json:"key_version"`
	Endpoint      string `gorm:"column:endpoint" json:"endpoint"`
	BlobEndpoint  string `gorm:"column:blob_endpoint" json:"blob_endpoint"`
	TrustState    string `gorm:"column:trust_state" json:"trust_state"`
	PairedAt      *int64 `gorm:"column:paired_at" json:"paired_at,omitempty"`
	PairDirection string `gorm:"column:pair_direction" json:"pair_direction"`
	DisplayName   string `gorm:"column:display_name" json:"display_name"`
	UpdatedAt     int64  `gorm:"column:updated_at" json:"updated_at"`
	// PairRequestedAt is when a pending pairing started (unix ms); an
	// outbound request expires after PairTTL (UC-05 E2).
	PairRequestedAt int64 `gorm:"column:pair_requested_at" json:"pair_requested_at,omitempty"`
	Version         int64 `gorm:"column:version" json:"-"`
}

func (PeerLink) TableName() string { return "embassy_peer_links" }

// Trust states (0001 CHECK).
const (
	TrustPending  = "pending"
	TrustTrusted  = "trusted"
	TrustRevoked  = "revoked"
	TrustRejected = "rejected"
)

type peerMessageRow struct {
	PeerWallet string `gorm:"column:peer_wallet;primaryKey"`
	MessageID  string `gorm:"column:message_id;primaryKey"`
	Kind       string `gorm:"column:kind"`
	ReceivedAt int64  `gorm:"column:received_at"`
	Ack        string `gorm:"column:ack"`
}

func (peerMessageRow) TableName() string { return "embassy_peer_messages" }

// ErrReplay: the nonce was already used by this peer.
var ErrReplay = errors.New("embassyfed: nonce already used")

// UseNonce records (peer, nonce) once; a second use inside NonceTTL is
// ErrReplay. Expired nonces are swept on the way.
func UseNonce(ctx context.Context, db *gorm.DB, peer, nonce string, now time.Time) error {
	db = db.WithContext(ctx)
	db.Exec("DELETE FROM embassy_peer_nonces WHERE expires_at < ?", now.UnixMilli())
	res := db.Exec(`INSERT INTO embassy_peer_nonces (peer_wallet, nonce, expires_at) VALUES (?, ?, ?)
		ON CONFLICT DO NOTHING`, addr(peer), nonce, now.Add(NonceTTL).UnixMilli())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrReplay
	}
	return nil
}

// GetPeer returns the link row (nil, nil when unknown).
func GetPeer(ctx context.Context, db *gorm.DB, wallet string) (*PeerLink, error) {
	var p PeerLink
	err := db.WithContext(ctx).Where("peer_wallet = ?", addr(wallet)).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// SavePeer upserts a link row.
func SavePeer(ctx context.Context, db *gorm.DB, p *PeerLink) error {
	p.PeerWallet = addr(p.PeerWallet)
	return db.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(p).Error
}

// ListPeers returns every link row, newest change first.
func ListPeers(ctx context.Context, db *gorm.DB) ([]PeerLink, error) {
	var out []PeerLink
	return out, db.WithContext(ctx).Order("updated_at DESC").Find(&out).Error
}

// rememberMessage stores the ACK for (peer, message id); a second call for
// the same id returns the first ACK (idempotent delivery, F-FED-02).
func rememberMessage(ctx context.Context, db *gorm.DB, peer, id, kind string, now time.Time, ack string) (string, bool, error) {
	var prev peerMessageRow
	err := db.WithContext(ctx).Where("peer_wallet = ? AND message_id = ?", addr(peer), id).Take(&prev).Error
	if err == nil {
		return prev.Ack, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, err
	}
	err = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&peerMessageRow{
		PeerWallet: addr(peer), MessageID: id, Kind: kind, ReceivedAt: now.UnixMilli(), Ack: ack}).Error
	return ack, false, err
}

func seenMessage(ctx context.Context, db *gorm.DB, peer, id string) (string, bool, error) {
	var prev peerMessageRow
	err := db.WithContext(ctx).Where("peer_wallet = ? AND message_id = ?", addr(peer), id).Take(&prev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	return prev.Ack, err == nil, err
}
