// Which notifications a wallet has read or cleared.

package embassydb

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// NotificationReads keeps the per-wallet read and cleared state of node
// notifications.
// The notifications themselves are read from the audit log.
type NotificationReads struct{ db *gorm.DB }

// NewNotificationReads wraps db. The schema must already be migrated.
func NewNotificationReads(db *gorm.DB) *NotificationReads { return &NotificationReads{db: db} }

// notificationMarks is one cursor table plus the single rows above it.
type notificationMarks struct{ cursorTable, cursorCol, rowTable string }

var (
	readMarks    = notificationMarks{"embassy_notification_cursors", "read_through", "embassy_notification_reads"}
	dismissMarks = notificationMarks{"embassy_notification_dismiss_cursors", "dismissed_through", "embassy_notification_dismissals"}
)

func (n *NotificationReads) state(ctx context.Context, m notificationMarks, wallet string) (int64, map[int64]bool, error) {
	w := strings.ToLower(wallet)
	var through []int64
	if err := n.db.WithContext(ctx).Raw("SELECT "+m.cursorCol+" FROM "+m.cursorTable+" WHERE wallet = ?", w).Scan(&through).Error; err != nil {
		return 0, nil, err
	}
	var cursor int64
	if len(through) > 0 {
		cursor = through[0]
	}
	var rows []int64
	if err := n.db.WithContext(ctx).Raw("SELECT audit_idx FROM "+m.rowTable+" WHERE wallet = ? AND audit_idx > ?", w, cursor).Scan(&rows).Error; err != nil {
		return 0, nil, err
	}
	marked := make(map[int64]bool, len(rows))
	for _, idx := range rows {
		marked[idx] = true
	}
	return cursor, marked, nil
}

func (n *NotificationReads) mark(ctx context.Context, m notificationMarks, wallet string, idx int64) error {
	return n.db.WithContext(ctx).Exec("INSERT INTO "+m.rowTable+" (wallet, audit_idx) VALUES (?, ?) ON CONFLICT (wallet, audit_idx) DO NOTHING",
		strings.ToLower(wallet), idx).Error
}

// markThrough moves the cursor forward to through (never back) and drops the
// single rows it now covers.
func (n *NotificationReads) markThrough(ctx context.Context, m notificationMarks, wallet string, through int64) error {
	w := strings.ToLower(wallet)
	return n.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("INSERT INTO "+m.cursorTable+" (wallet, "+m.cursorCol+") VALUES (?, ?) ON CONFLICT (wallet) DO UPDATE SET "+
			m.cursorCol+" = excluded."+m.cursorCol+" WHERE "+m.cursorTable+"."+m.cursorCol+" < excluded."+m.cursorCol, w, through).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM "+m.rowTable+" WHERE wallet = ? AND audit_idx <= ?", w, through).Error
	})
}

// ReadState returns the wallet's cursor (every index up to it is read) and
// the individually read indexes above it.
func (n *NotificationReads) ReadState(ctx context.Context, wallet string) (int64, map[int64]bool, error) {
	return n.state(ctx, readMarks, wallet)
}

// MarkRead marks one notification read (idempotent).
func (n *NotificationReads) MarkRead(ctx context.Context, wallet string, idx int64) error {
	return n.mark(ctx, readMarks, wallet, idx)
}

// MarkAllRead marks every notification up to through read.
func (n *NotificationReads) MarkAllRead(ctx context.Context, wallet string, through int64) error {
	return n.markThrough(ctx, readMarks, wallet, through)
}

// DismissState is ReadState for cleared notifications.
func (n *NotificationReads) DismissState(ctx context.Context, wallet string) (int64, map[int64]bool, error) {
	return n.state(ctx, dismissMarks, wallet)
}

// Dismiss clears one notification for the wallet (idempotent).
func (n *NotificationReads) Dismiss(ctx context.Context, wallet string, idx int64) error {
	return n.mark(ctx, dismissMarks, wallet, idx)
}

// DismissAll clears every notification up to through.
func (n *NotificationReads) DismissAll(ctx context.Context, wallet string, through int64) error {
	return n.markThrough(ctx, dismissMarks, wallet, through)
}
