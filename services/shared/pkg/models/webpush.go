// Browser push subscriptions.

package models

import "time"

// WebPushSubscription is one browser's Web Push subscription (the JSON a
// browser's PushManager.subscribe() returns) for a wallet. The endpoint is the
// push service URL the server POSTs encrypted payloads to; P256dh and Auth are
// the browser's public key and auth secret from that JSON (RFC 8291), stored
// base64url as the browser reports them. They let the server encrypt for that
// browser and nothing more: the browser keeps the matching private key.
//
// Endpoint is unique across wallets: a browser has one subscription per
// service-worker scope, so when another wallet signs in on the same browser
// and subscribes, the row moves to that wallet.
//
// Rows are written by agent-service (POST/DELETE
// /api/v1/user/notifications/push/subscriptions) and read by notify (does the
// wallet have any device?) and by the notification.push outbox handler.
type WebPushSubscription struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet    string    `gorm:"column:wallet;not null;size:64;index" json:"wallet"`
	Endpoint  string    `gorm:"column:endpoint;not null;size:1024;uniqueIndex" json:"endpoint"`
	P256dh    string    `gorm:"column:p256dh;not null;size:128" json:"-"`
	Auth      string    `gorm:"column:auth;not null;size:64" json:"-"`
	UserAgent string    `gorm:"column:user_agent;size:256" json:"user_agent,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	// LastSuccessAt is when the push service last accepted a message for it.
	LastSuccessAt *time.Time `gorm:"column:last_success_at" json:"last_success_at,omitempty"`
	// FailureCount counts consecutive failed sends; a success resets it.
	FailureCount int `gorm:"column:failure_count;not null;default:0" json:"failure_count"`
}

// TopicNotificationPush is emitted by shared/pkg/notify in the same
// transaction as an inbox row that should also reach the wallet's browsers
// as a Web Push message. agent-service's relay delivers it.
const TopicNotificationPush = "notification.push"

// NotificationPushPayload is the body of a notification.push event. It
// carries only the row ID: the handler reads the row's text when it sends, so
// nothing about the notification is copied into the outbox table.
type NotificationPushPayload struct {
	NotificationID uint `json:"notification_id"`
}
