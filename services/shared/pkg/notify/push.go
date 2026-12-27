// Whether and when a notification also goes to the browser.

package notify

// push.go — deciding which inbox rows also go out as a browser Web Push
// message, and recording that decision in the transactional outbox.
//
// The rule (v3.183). A row written by Send/SendTx is pushed when ALL hold:
//
//  1. Push is configured for the deployment (WEBPUSH_VAPID_PUBLIC_KEY and
//     WEBPUSH_VAPID_PRIVATE_KEY set; see PushEnabled). Unset → no outbox row
//     is ever written, the feature does not exist.
//  2. The row was actually inserted. Push mirrors the inbox: the web
//     preference for the category being off, or dedup swallowing the event,
//     means no push either.
//  3. The wallet has at least one stored browser subscription.
//  4. The wallet's push preference for the category allows it:
//     - a NotificationPref{channel: "push", type: <category>} row exists →
//       its Enabled decides, for every priority (on = all of the category's
//       notifications, off = none);
//     - no row → only priority=high notifications are pushed.
//
// So by default a device that turned browser notifications on gets the
// urgent ones (approvals waiting, security, failed documents, low credit),
// and a category toggle widens that to everything in the category or turns
// it off entirely.
//
// The push itself is not sent here. A notification.push outbox event (the
// row ID only) is written in the same transaction as the inbox row: Send
// wraps insert + event in one transaction, SendTx writes it in the caller's.
// A rolled-back business write therefore never pushes, and a process dying
// right after commit cannot lose the push — agent-service's relay delivers it
// (agent/push.go).
//
// The decision and the event write run inside a nested transaction
// (SAVEPOINT). On PostgreSQL a failed statement aborts the whole
// transaction; without the savepoint a missing table or a bad read here
// would roll back the inbox row and the caller's business write with it.
// Push is secondary: on any error it is skipped and logged, the inbox row
// stays.

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// ChannelPush is the preference channel for browser push, per category. Like
// ChannelPanelActions it is not in Channels() and ListPrefs does not seed it:
// a missing row means "priority=high only" (see the rule above).
const ChannelPush = "push"

// Environment variables that turn the feature on. Both keys must be set.
const (
	EnvVAPIDPublicKey  = "WEBPUSH_VAPID_PUBLIC_KEY"
	EnvVAPIDPrivateKey = "WEBPUSH_VAPID_PRIVATE_KEY"
)

var pushOn atomic.Bool

func init() { pushOn.Store(PushConfiguredFromEnv()) }

// PushConfiguredFromEnv reports whether both VAPID keys are set in the
// environment. Every service that writes notifications reads the same .env,
// so they agree with agent-service, which runs the relay.
func PushConfiguredFromEnv() bool {
	return strings.TrimSpace(os.Getenv(EnvVAPIDPublicKey)) != "" &&
		strings.TrimSpace(os.Getenv(EnvVAPIDPrivateKey)) != ""
}

// PushEnabled reports whether notify writes notification.push events. It is
// read from the environment at start-up.
func PushEnabled() bool { return pushOn.Load() }

// SetPushEnabled overrides PushEnabled (tests; or a binary that decides
// otherwise at boot).
func SetPushEnabled(on bool) { pushOn.Store(on) }

// PushAllowed reports whether a row of category/priority for wallet should
// be pushed under the wallet's preferences (rule steps 3 and 4). It does not
// look at PushEnabled.
func PushAllowed(db *gorm.DB, wallet, category, priority string) (bool, error) {
	wallet = normWallet(wallet)
	var n int64
	if err := db.Model(&models.WebPushSubscription{}).
		Where("wallet = ?", wallet).Limit(1).Count(&n).Error; err != nil {
		return false, fmt.Errorf("count subscriptions: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	var pref models.NotificationPref
	err := db.Where("wallet = ? AND channel = ? AND type = ?", wallet, ChannelPush, category).
		First(&pref).Error
	switch {
	case err == nil:
		return pref.Enabled, nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return priority == PriorityHigh, nil
	default:
		return false, fmt.Errorf("read push preference: %w", err)
	}
}

// emitPush records a notification.push outbox event for row when the rule
// says so. Errors are contained in a savepoint and logged; they never fail
// the caller.
func emitPush(db *gorm.DB, row *models.NotificationEvent) {
	if row == nil || row.ID == 0 || !PushEnabled() {
		return
	}
	err := db.Transaction(func(sp *gorm.DB) error {
		ok, err := PushAllowed(sp, row.Wallet, row.Type, row.Priority)
		if err != nil || !ok {
			return err
		}
		id := strconv.FormatUint(uint64(row.ID), 10)
		// Same row shape as outbox.Emit. notify does not import package
		// outbox: that would pull the Temporal SDK into every module that
		// sends notifications (lore-service has none).
		ev := models.OutboxEvent{
			Topic:         models.TopicNotificationPush,
			AggregateID:   id,
			Payload:       fmt.Sprintf(`{"notification_id":%d}`, row.ID),
			State:         models.OutboxStatePending,
			NextAttemptAt: time.Now().UTC(),
		}
		return sp.Create(&ev).Error
	})
	if err != nil {
		log.Printf("notify: push for event %d skipped: %v", row.ID, err)
	}
}
