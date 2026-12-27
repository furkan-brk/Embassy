// Marks a notification's request as handled on every device.

package notify

// resolve.go — closing actionable notifications.
//
// An actionable notification (today: a Legend run waiting for approval) is
// "resolved" once the thing it asks about has been decided, wherever that
// happened: from the notification panel, from the target's own page, or via
// the API. The target service calls Resolve after the decision; the row gets
// resolved_at + resolution (and is marked read), so no client keeps showing a
// stale Approve button, and open clients are told over the live channel.

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Resolutions stored in notification_events.resolution. Never rename one.
const (
	ResolutionApproved = "approved"
	ResolutionRejected = "rejected"
	// ResolutionExpired: the request ended without a decision (e.g. the
	// approval timed out or the run failed while it waited).
	ResolutionExpired = "expired"
)

// ChannelPanelActions is the preference channel for "act on notifications
// from the panel" (Settings → Notifications → approve from the panel). It is
// not a delivery channel: Channels() does not list it and ListPrefs does not
// seed it. A missing row means enabled, like every other preference.
const ChannelPanelActions = "panel_actions"

// PanelActionsEnabled reports whether the wallet lets the panel act on
// notifications of category (missing row or read error: enabled).
func PanelActionsEnabled(db *gorm.DB, wallet, category string) bool {
	return PrefEnabled(db, wallet, ChannelPanelActions, category)
}

const maxResolutionLen = 32

// Errors returned by Resolve.
var (
	ErrSourceRefRequired  = errors.New("notify: source_ref required")
	ErrResolutionRequired = errors.New("notify: resolution required")
)

// ResolvedEvent says some of a wallet's notifications were resolved (and
// therefore also read). Wallet routes the event and is not part of its JSON.
type ResolvedEvent struct {
	Wallet     string `json:"-"`
	IDs        []uint `json:"ids"`
	Resolution string `json:"resolution"`
}

// ResolvePublisher is the optional half of a Publisher that announces
// resolutions. PublishResolved uses it when the installed Publisher has it.
type ResolvePublisher interface {
	PublishedResolved(ctx context.Context, ev ResolvedEvent)
}

// PublishResolved hands a resolution to the installed publisher when it
// implements ResolvePublisher. Best effort, panics contained (same contract
// as Publish).
func PublishResolved(ctx context.Context, ev ResolvedEvent) {
	ev.Wallet = normWallet(ev.Wallet)
	if ev.Wallet == "" || len(ev.IDs) == 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	pubMu.RLock()
	p := publisher
	pubMu.RUnlock()
	rp, ok := p.(ResolvePublisher)
	if !ok {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("notify: resolve publisher panicked for %s: %v", ev.Wallet, r)
		}
	}()
	rp.PublishedResolved(ctx, ev)
}

// Resolve marks every unresolved notification of wallet about sourceRef (and,
// when kind is not empty, of that kind) as resolved with resolution, stamps
// read_at on the ones still unread, and publishes the change. It returns the
// IDs it resolved; nil (and no publish) when there was nothing to resolve, so
// calling it twice is harmless and the first resolution wins.
func Resolve(ctx context.Context, db *gorm.DB, wallet, sourceRef, kind, resolution string) ([]uint, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	if ctx == nil {
		ctx = context.Background()
	}
	wallet = normWallet(wallet)
	if wallet == "" {
		return nil, ErrWalletRequired
	}
	sourceRef = strings.TrimSpace(sourceRef)
	if sourceRef == "" {
		return nil, ErrSourceRefRequired
	}
	resolution = clamp(resolution, maxResolutionLen)
	if resolution == "" {
		return nil, ErrResolutionRequired
	}
	kind = strings.TrimSpace(kind)

	q := db.WithContext(ctx).Model(&models.NotificationEvent{}).
		Where("wallet = ? AND source_ref = ? AND resolved_at IS NULL", wallet, sourceRef)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	var ids []uint
	if err := q.Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	now := time.Now()
	res := db.WithContext(ctx).Model(&models.NotificationEvent{}).
		Where("id IN ? AND resolved_at IS NULL", ids).
		Updates(map[string]any{
			"resolved_at": now,
			"resolution":  resolution,
			"read_at":     gorm.Expr("COALESCE(read_at, ?)", now),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil // a concurrent Resolve got there first
	}
	PublishResolved(ctx, ResolvedEvent{Wallet: wallet, IDs: ids, Resolution: resolution})
	return ids, nil
}
