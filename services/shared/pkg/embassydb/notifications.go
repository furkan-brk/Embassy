// Which notifications a wallet has read.

package embassydb

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// NotificationReads keeps the per-wallet read state of node notifications.
// The notifications themselves are read from the audit log.
type NotificationReads struct{ db *gorm.DB }

// NewNotificationReads wraps db. The schema must already be migrated.
func NewNotificationReads(db *gorm.DB) *NotificationReads { return &NotificationReads{db: db} }

// ReadState returns the wallet's cursor (every index up to it is read) and
// the individually read indexes above it.
func (n *NotificationReads) ReadState(ctx context.Context, wallet string) (int64, map[int64]bool, error) {
	w := strings.ToLower(wallet)
	var through []int64
	if err := n.db.WithContext(ctx).Raw("SELECT read_through FROM embassy_notification_cursors WHERE wallet = ?", w).Scan(&through).Error; err != nil {
		return 0, nil, err
	}
	var cursor int64
	if len(through) > 0 {
		cursor = through[0]
	}
	var rows []int64
	if err := n.db.WithContext(ctx).Raw("SELECT audit_idx FROM embassy_notification_reads WHERE wallet = ? AND audit_idx > ?", w, cursor).Scan(&rows).Error; err != nil {
		return 0, nil, err
	}
	read := make(map[int64]bool, len(rows))
	for _, idx := range rows {
		read[idx] = true
	}
	return cursor, read, nil
}

// MarkRead marks one notification read (idempotent).
func (n *NotificationReads) MarkRead(ctx context.Context, wallet string, idx int64) error {
	return n.db.WithContext(ctx).Exec("INSERT INTO embassy_notification_reads (wallet, audit_idx) VALUES (?, ?) ON CONFLICT (wallet, audit_idx) DO NOTHING",
		strings.ToLower(wallet), idx).Error
}

// MarkAllRead moves the cursor forward to through (never back) and drops the
// single rows it now covers.
func (n *NotificationReads) MarkAllRead(ctx context.Context, wallet string, through int64) error {
	w := strings.ToLower(wallet)
	return n.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO embassy_notification_cursors (wallet, read_through) VALUES (?, ?)
			ON CONFLICT (wallet) DO UPDATE SET read_through = excluded.read_through
			WHERE embassy_notification_cursors.read_through < excluded.read_through`, w, through).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM embassy_notification_reads WHERE wallet = ? AND audit_idx <= ?", w, through).Error
	})
}
