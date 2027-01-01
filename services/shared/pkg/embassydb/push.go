// Browser push subscriptions of a node and how far its audit log was pushed.

package embassydb

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

// maxPushDevices is how many browsers one wallet keeps; the least recently
// used beyond that are dropped.
const maxPushDevices = 10

// PushSubscription is one browser that gets a wallet's notifications.
type PushSubscription struct {
	Endpoint string
	Wallet   string
	P256dh   string
	Auth     string
	Lang     string
}

// Push stores the node's browser push subscriptions.
type Push struct{ db *gorm.DB }

// NewPush wraps db. The schema must already be migrated.
func NewPush(db *gorm.DB) *Push { return &Push{db: db} }

// Save upserts a browser by endpoint. A browser that signs in with another
// wallet moves to that wallet.
func (p *Push) Save(ctx context.Context, s PushSubscription) error {
	w := strings.ToLower(s.Wallet)
	return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO embassy_push_subscriptions (endpoint, wallet, p256dh, auth, lang, updated_at) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (endpoint) DO UPDATE SET wallet = excluded.wallet, p256dh = excluded.p256dh, auth = excluded.auth,
			lang = excluded.lang, updated_at = excluded.updated_at`,
			s.Endpoint, w, s.P256dh, s.Auth, s.Lang, time.Now().UnixMilli()).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM embassy_push_subscriptions WHERE wallet = ? AND endpoint NOT IN (
			SELECT endpoint FROM embassy_push_subscriptions WHERE wallet = ? ORDER BY updated_at DESC, endpoint LIMIT ?)`,
			w, w, maxPushDevices).Error
	})
}

// Delete removes the wallet's browser; another wallet's row is not touched.
func (p *Push) Delete(ctx context.Context, wallet, endpoint string) error {
	return p.db.WithContext(ctx).Exec("DELETE FROM embassy_push_subscriptions WHERE wallet = ? AND endpoint = ?",
		strings.ToLower(wallet), endpoint).Error
}

// Has reports whether endpoint is stored for wallet.
func (p *Push) Has(ctx context.Context, wallet, endpoint string) (bool, error) {
	var n int64
	err := p.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM embassy_push_subscriptions WHERE wallet = ? AND endpoint = ?",
		strings.ToLower(wallet), endpoint).Scan(&n).Error
	return n > 0, err
}

// All returns every subscription.
func (p *Push) All(ctx context.Context) ([]PushSubscription, error) {
	var out []PushSubscription
	err := p.db.WithContext(ctx).Raw("SELECT endpoint, wallet, p256dh, auth, lang FROM embassy_push_subscriptions ORDER BY wallet, endpoint").Scan(&out).Error
	return out, err
}

// Cursor returns the newest audit index already considered; ok is false
// before the first SetCursor.
func (p *Push) Cursor(ctx context.Context) (idx int64, ok bool, err error) {
	var rows []int64
	if err := p.db.WithContext(ctx).Raw("SELECT audit_idx FROM embassy_push_cursor WHERE id = 1").Scan(&rows).Error; err != nil || len(rows) == 0 {
		return 0, false, err
	}
	return rows[0], true, nil
}

// SetCursor stores the newest audit index considered.
func (p *Push) SetCursor(ctx context.Context, idx int64) error {
	return p.db.WithContext(ctx).Exec(`INSERT INTO embassy_push_cursor (id, audit_idx) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET audit_idx = excluded.audit_idx`, idx).Error
}
