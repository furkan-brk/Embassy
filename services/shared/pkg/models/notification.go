// Notifications and their preferences.

package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// NotificationPref captures a single per-channel preference for a wallet.
//
// The (wallet, channel, type) tuple is the natural unique key — enforced via a
// composite unique index so upserts can rely on ON CONFLICT semantics. Type
// holds a notification category (shared/pkg/notify.Categories). Defaults are
// seeded lazily per category when ListPrefs runs for a wallet (category ×
// channel rows, all enabled); a missing row means enabled.
type NotificationPref struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet    string    `gorm:"column:wallet;not null;size:64;uniqueIndex:idx_notif_pref_unique,priority:1" json:"wallet"`
	Channel   string    `gorm:"column:channel;not null;size:16;uniqueIndex:idx_notif_pref_unique,priority:2" json:"channel"`
	Type      string    `gorm:"column:type;not null;size:32;uniqueIndex:idx_notif_pref_unique,priority:3" json:"type"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// NotificationAction is a button shown next to a notification. It is display
// only: it carries no authority, and the handler behind ID must re-check that
// the caller may perform the action.
type NotificationAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Style is a rendering hint ("primary", "secondary", "danger", ...).
	Style string `json:"style,omitempty"`
}

// NotificationActions is stored as a JSON array in a text column. The column
// is text, not jsonb, so the sqlite test path and the PostgreSQL prod path are
// the same; the zero value is still written as "[]" so the stored value is
// always valid JSON.
type NotificationActions []NotificationAction

// Value implements driver.Valuer.
func (a NotificationActions) Value() (driver.Value, error) {
	if len(a) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal([]NotificationAction(a))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner. NULL and "" (rows written before the column
// existed) scan as an empty list.
func (a *NotificationActions) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*a = nil
		return nil
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("notification actions: unsupported type %T", src)
	}
	if len(raw) == 0 {
		*a = nil
		return nil
	}
	var out []NotificationAction
	if err := json.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("notification actions: %w", err)
	}
	*a = out
	return nil
}

// Notification priorities.
const (
	NotificationPriorityNormal = "normal"
	NotificationPriorityHigh   = "high"
)

// NotificationEvent is one inbox row for a wallet. ReadAt being nil means the
// row is unread; setting it via MarkRead/MarkAllRead transitions to read state.
// Rows are written through shared/pkg/notify, which owns validation,
// preference checks and dedup.
//
// Category vs type: the `type` column holds the notification category
// (approvals, runs, system, guild, market, social, credit, security, product
// — the same values the Settings toggles in NotificationPref.Type use). There
// is deliberately no separate `category` column: it would duplicate `type`
// row for row. The JSON exposes the value as both "type" (what existing
// clients read) and "category". Kind is the open-ended event name inside a
// category (e.g. "legend.run_failed").
//
// Composite (wallet, id DESC) index supports the cursor-pagination query in
// ListInbox (newest first, before_id < cursor); (wallet, read_at) supports
// unread counts.
//
// DedupKey is NULL for rows sent without dedup. Otherwise it is a hashed key
// (see notify.Dedup) enforced at the DB level by the unique index + ON
// CONFLICT DO NOTHING, so parallel triggers cannot both insert. Unique
// indexes allow any number of NULLs on both sqlite and PostgreSQL. Rows
// written before v3.179 may hold "" or a "raw-..." key; both keep working.
type NotificationEvent struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet   string `gorm:"column:wallet;not null;size:64;index:idx_notif_event_wallet_id,priority:1;index:idx_notif_event_wallet_read,priority:1" json:"wallet"`
	Type     string `gorm:"column:type;not null;size:32" json:"type"`
	Kind     string `gorm:"column:kind;size:64;not null;default:''" json:"kind"`
	Priority string `gorm:"column:priority;size:16;not null;default:'normal'" json:"priority"`
	Title    string `gorm:"column:title;not null;size:200" json:"title"`
	Body     string `gorm:"column:body;size:500" json:"body"`
	Link     string `gorm:"column:link;size:200" json:"link,omitempty"`
	// Actions is a JSON array in a text column; see NotificationActions.
	Actions NotificationActions `gorm:"column:actions;type:text" json:"actions"`
	// SourceRef names the record the notification is about
	// (e.g. "legend_execution:42"). Free-form, for grouping and resolution.
	SourceRef string `gorm:"column:source_ref;size:128;not null;default:''" json:"source_ref,omitempty"`
	// ActorWallet is the wallet whose action caused the notification, if any.
	ActorWallet string     `gorm:"column:actor_wallet;size:64;not null;default:''" json:"actor_wallet,omitempty"`
	DedupKey    *string    `gorm:"column:dedup_key;size:96;uniqueIndex:idx_notif_event_dedup" json:"-"`
	ReadAt      *time.Time `gorm:"column:read_at;index:idx_notif_event_wallet_read,priority:2" json:"read_at,omitempty"`
	// DismissedAt is set when the wallet cleared the row from its inbox. The
	// row stays so DedupKey keeps blocking a repeat.
	DismissedAt *time.Time `gorm:"column:dismissed_at" json:"-"`
	// ResolvedAt/Resolution record that an actionable notification (e.g. an
	// approval request) has been dealt with, and how ("approved", ...).
	ResolvedAt *time.Time `gorm:"column:resolved_at" json:"resolved_at,omitempty"`
	Resolution string     `gorm:"column:resolution;size:32;not null;default:''" json:"resolution,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// MarshalJSON adds "category" (the same value as "type") to the inbox JSON.
// "type" stays for existing clients; new clients can read either.
func (e NotificationEvent) MarshalJSON() ([]byte, error) {
	type plain NotificationEvent
	if e.Actions == nil {
		e.Actions = NotificationActions{} // "actions": [] rather than null
	}
	return json.Marshal(struct {
		plain
		Category string `json:"category"`
	}{plain(e), e.Type})
}
