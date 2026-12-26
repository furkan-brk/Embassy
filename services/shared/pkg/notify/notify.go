// Package notify is the one place an in-app notification is written.
//
// Every service that tells a wallet something ("your agent was sold", "a
// Legend run is waiting for your approval") builds an Event and calls Send.
// Send owns the rules that used to be copied into each service: the category
// must be one of a closed set, the wallet's web preference for that category
// is honoured, text is trimmed and clamped to the column sizes, and dedup is
// enforced by the database (unique dedup_key + ON CONFLICT DO NOTHING), so two
// parallel triggers cannot both insert.
//
// Category vs kind: Category is the closed set the user toggles in Settings
// (stored in notification_events.type and notification_prefs.type). Kind is an
// open, dotted event name inside it ("legend.run_failed", "market.agent_sold")
// for clients that want to render specific events differently. Adding a kind
// needs no change here; adding a category does (and a Settings toggle).
//
// A row that qualifies for browser push also gets a notification.push outbox
// event in the same transaction (push.go); agent-service delivers it.
//
// After a row is inserted Send hands it to the Publisher installed with
// SetPublisher, if any. That is the seam for live delivery (SSE fan-out, push);
// with no publisher the inbox row is the whole effect. A publisher that also
// implements ReadPublisher receives read-state changes (PublishRead) so other
// open clients keep their unread count in step. ssevents.NotificationPublisher
// is the Redis implementation.
package notify

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Categories. The string values are stored in the database and sent to
// clients; never rename one.
const (
	CategoryApprovals = "approvals"
	CategoryRuns      = "runs"
	CategorySystem    = "system"
	CategoryGuild     = "guild"
	CategoryMarket    = "market"
	CategorySocial    = "social"
	CategoryCredit    = "credit"
	CategorySecurity  = "security"
	CategoryProduct   = "product"
)

// Channels a preference can be set for. Only ChannelWeb (the in-app inbox) is
// delivered today; ChannelEmail is stored for the Settings toggle.
const (
	ChannelWeb   = "web"
	ChannelEmail = "email"
)

// Priorities.
const (
	PriorityNormal = models.NotificationPriorityNormal
	PriorityHigh   = models.NotificationPriorityHigh
)

var (
	categories = []string{
		CategoryApprovals, CategoryRuns, CategorySystem, CategoryGuild,
		CategoryMarket, CategorySocial, CategoryCredit, CategorySecurity,
		CategoryProduct,
	}
	channels = []string{ChannelWeb, ChannelEmail}
)

// Categories returns the closed category set (a copy; callers may modify it).
func Categories() []string { return slices.Clone(categories) }

// Channels returns the preference channels (a copy).
func Channels() []string { return slices.Clone(channels) }

// ValidCategory reports whether c is a known category.
func ValidCategory(c string) bool { return slices.Contains(categories, c) }

// ValidChannel reports whether c is a known channel.
func ValidChannel(c string) bool { return slices.Contains(channels, c) }

// Column limits from models.NotificationEvent. Text over the limit is clamped
// (by characters, which is what varchar(n) counts on PostgreSQL) rather than
// rejected: a long agent title should shorten the notification, not drop it.
const (
	maxWalletLen     = 64
	maxKindLen       = 64
	maxTitleLen      = 200
	maxBodyLen       = 500
	maxLinkLen       = 200
	maxSourceRefLen  = 128
	maxActions       = 4
	maxActionIDLen   = 64
	maxActionLblLen  = 64
	maxActionStyLen  = 16
	maxExplicitKeyIn = 512
)

// Errors returned by Send / SendTx for an event that can never be written.
var (
	ErrNilDB           = errors.New("notify: nil database")
	ErrWalletRequired  = errors.New("notify: wallet required")
	ErrTitleRequired   = errors.New("notify: title required")
	ErrInvalidCategory = errors.New("notify: invalid category")
	ErrInvalidPriority = errors.New("notify: invalid priority")
	ErrInvalidAction   = errors.New("notify: invalid action")
	ErrInvalidDedup    = errors.New("notify: invalid dedup policy")
)

// Action is a button shown with the notification. Display only: it grants
// nothing, and whatever endpoint handles it must authorise the caller itself.
type Action = models.NotificationAction

// dedupMode selects how the dedup key is derived.
type dedupMode uint8

const (
	dedupHourly dedupMode = iota // zero value: the historical behaviour
	dedupNone
	dedupExplicit
)

// Dedup is a dedup policy. The zero value is DedupHourly(), which is what
// every sender used before this package existed.
type Dedup struct {
	mode dedupMode
	key  string
}

// DedupHourly collapses events with the same (wallet, category, link) inside
// one UTC clock hour into the first one. Two calls a moment apart on either
// side of the hour boundary both land; this is a polish-level dedup, not a
// security boundary.
func DedupHourly() Dedup { return Dedup{mode: dedupHourly} }

// DedupNone writes every event (dedup_key is NULL).
func DedupNone() Dedup { return Dedup{mode: dedupNone} }

// DedupKey collapses every event carrying the same key for the same wallet,
// forever (until the row is deleted). Use it for "notify once per X", e.g.
// DedupKey("approval:exec:42"). The key is scoped to the wallet, so the same
// key sent to two wallets lands twice.
func DedupKey(key string) Dedup { return Dedup{mode: dedupExplicit, key: key} }

// Event is one notification to send.
type Event struct {
	// Wallet receives the notification. Lower-cased and trimmed.
	Wallet string
	// Category is one of the Category* constants; anything else is rejected.
	Category string
	// Kind is an open dotted event name (e.g. "legend.run_completed").
	Kind  string
	Title string
	Body  string
	// Link is an in-app route the notification opens.
	Link string
	// Priority is PriorityNormal (default when empty) or PriorityHigh.
	Priority string
	// Actions are display-only buttons; at most 4.
	Actions []Action
	// SourceRef names the record the notification is about
	// (e.g. "legend_execution:42").
	SourceRef string
	// ActorWallet is the wallet whose action caused this, if any.
	ActorWallet string
	// Dedup is the dedup policy; the zero value is DedupHourly().
	Dedup Dedup
}

// Publisher receives every row Send inserted, after the insert. Implementations
// must not block for long (the caller's request is waiting) and must not
// assume delivery: the inbox row is the source of truth.
type Publisher interface {
	Published(ctx context.Context, ev models.NotificationEvent)
}

var (
	pubMu     sync.RWMutex
	publisher Publisher
)

// SetPublisher installs the post-insert hook; nil removes it. Call at boot.
func SetPublisher(p Publisher) {
	pubMu.Lock()
	publisher = p
	pubMu.Unlock()
}

// Publish hands a row to the installed publisher, if any. Send does this
// itself; callers of SendTx call it after their transaction commits. A
// panicking publisher is logged, never propagated: live delivery is best
// effort and must not fail the write that triggered it.
func Publish(ctx context.Context, ev models.NotificationEvent) {
	pubMu.RLock()
	p := publisher
	pubMu.RUnlock()
	if p == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("notify: publisher panicked for event %d: %v", ev.ID, r)
		}
	}()
	p.Published(ctx, ev)
}

// ReadEvent says that some of a wallet's notifications were marked read: the
// listed IDs, or every unread one when All is set. It exists so other open
// clients of the same wallet can update their unread count; Wallet routes the
// event and is not part of its JSON.
type ReadEvent struct {
	Wallet string `json:"-"`
	IDs    []uint `json:"ids,omitempty"`
	All    bool   `json:"all,omitempty"`
}

// ReadPublisher is the optional half of a Publisher that also announces read
// state changes. PublishRead uses it when the installed Publisher has it.
type ReadPublisher interface {
	PublishedRead(ctx context.Context, ev ReadEvent)
}

// PublishRead hands a read-state change to the installed publisher when it
// implements ReadPublisher. Call it after the update committed and only when
// it changed rows. Same contract as Publish: best effort, panics contained.
func PublishRead(ctx context.Context, ev ReadEvent) {
	ev.Wallet = normWallet(ev.Wallet)
	if ev.Wallet == "" || (!ev.All && len(ev.IDs) == 0) {
		return
	}
	pubMu.RLock()
	p := publisher
	pubMu.RUnlock()
	rp, ok := p.(ReadPublisher)
	if !ok {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("notify: read publisher panicked for %s: %v", ev.Wallet, r)
		}
	}()
	rp.PublishedRead(ctx, ev)
}

// Send validates ev, checks the wallet's web preference for its category, and
// inserts it. sent is false (with a nil error) when the preference is off or
// dedup swallowed the event. A non-nil error means the event was invalid or
// the insert failed. On success the row is handed to the Publisher.
func Send(ctx context.Context, db *gorm.DB, ev Event) (sent bool, err error) {
	if db == nil {
		return false, ErrNilDB
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var row *models.NotificationEvent
	if PushEnabled() {
		// The inbox row and its notification.push outbox event commit
		// together (push.go), so a crash between them cannot lose the push.
		err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var e error
			row, e = insert(tx, ev, time.Now())
			return e
		})
		if err != nil {
			row = nil
		}
	} else {
		row, err = insert(db.WithContext(ctx), ev, time.Now())
	}
	if err != nil || row == nil {
		return false, err
	}
	Publish(ctx, *row)
	return true, nil
}

// SendTx is Send inside the caller's transaction: the notification commits or
// rolls back with the business write. It does NOT call the Publisher — a live
// push for a row that may still roll back would announce something that never
// happened. It returns the inserted row (nil when skipped by preference or
// dedup) so the caller can pass it to Publish after commit.
func SendTx(tx *gorm.DB, ev Event) (*models.NotificationEvent, error) {
	if tx == nil {
		return nil, ErrNilDB
	}
	return insert(tx, ev, time.Now())
}

// PrefEnabled reports whether the wallet allows notifications of category on
// channel. A missing row, or a failed read, counts as enabled: the seeded
// default is enabled, and over-notifying beats silently dropping.
func PrefEnabled(db *gorm.DB, wallet, channel, category string) bool {
	if db == nil {
		return true
	}
	wallet = normWallet(wallet)
	var pref models.NotificationPref
	err := db.Where("wallet = ? AND channel = ? AND type = ?", wallet, channel, category).
		First(&pref).Error
	if err != nil {
		return true
	}
	return pref.Enabled
}

// HourlyDedupKey is the key DedupHourly stores for (wallet, category, link) at
// t. The format is unchanged from the pre-package senders (32 hex chars), so a
// deploy does not reset windows that are already open.
func HourlyDedupKey(wallet, category, link string, t time.Time) string {
	raw := strings.Join([]string{normWallet(wallet), category, link, t.UTC().Format("2006010215")}, "|")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16])
}

// explicitDedupKey derives the stored key for DedupKey. The "k:" prefix keeps
// it disjoint from the hourly hex keys and from legacy "raw-..." keys.
func explicitDedupKey(wallet, key string) string {
	sum := sha256.Sum256([]byte(normWallet(wallet) + "|" + key))
	return "k:" + hex.EncodeToString(sum[:16])
}

// build validates and normalises ev into a row. It does not touch the DB.
func build(ev Event, now time.Time) (*models.NotificationEvent, error) {
	wallet := normWallet(ev.Wallet)
	if wallet == "" {
		return nil, ErrWalletRequired
	}
	if utf8.RuneCountInString(wallet) > maxWalletLen {
		return nil, fmt.Errorf("%w: wallet longer than %d", ErrWalletRequired, maxWalletLen)
	}
	category := strings.TrimSpace(ev.Category)
	if !ValidCategory(category) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidCategory, ev.Category)
	}
	title := clamp(ev.Title, maxTitleLen)
	if title == "" {
		return nil, ErrTitleRequired
	}
	priority := strings.TrimSpace(ev.Priority)
	switch priority {
	case "":
		priority = PriorityNormal
	case PriorityNormal, PriorityHigh:
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidPriority, ev.Priority)
	}
	if len(ev.Actions) > maxActions {
		return nil, fmt.Errorf("%w: more than %d actions", ErrInvalidAction, maxActions)
	}
	var actions models.NotificationActions
	for _, a := range ev.Actions {
		id := clamp(a.ID, maxActionIDLen)
		label := clamp(a.Label, maxActionLblLen)
		if id == "" || label == "" {
			return nil, fmt.Errorf("%w: id and label required", ErrInvalidAction)
		}
		actions = append(actions, Action{ID: id, Label: label, Style: clamp(a.Style, maxActionStyLen)})
	}
	link := clamp(ev.Link, maxLinkLen)

	var dedup *string
	switch ev.Dedup.mode {
	case dedupHourly:
		k := HourlyDedupKey(wallet, category, link, now)
		dedup = &k
	case dedupNone:
	case dedupExplicit:
		key := strings.TrimSpace(ev.Dedup.key)
		if key == "" || len(key) > maxExplicitKeyIn {
			return nil, fmt.Errorf("%w: explicit key must be 1-%d bytes", ErrInvalidDedup, maxExplicitKeyIn)
		}
		k := explicitDedupKey(wallet, key)
		dedup = &k
	default:
		return nil, ErrInvalidDedup
	}

	return &models.NotificationEvent{
		Wallet:      wallet,
		Type:        category,
		Kind:        clamp(ev.Kind, maxKindLen),
		Priority:    priority,
		Title:       title,
		Body:        clamp(ev.Body, maxBodyLen),
		Link:        link,
		Actions:     actions,
		SourceRef:   clamp(ev.SourceRef, maxSourceRefLen),
		ActorWallet: clamp(normWallet(ev.ActorWallet), maxWalletLen),
		DedupKey:    dedup,
	}, nil
}

// insert runs the preference check and the deduplicating insert on db. It
// returns the inserted row, or nil when nothing was written.
func insert(db *gorm.DB, ev Event, now time.Time) (*models.NotificationEvent, error) {
	row, err := build(ev, now)
	if err != nil {
		return nil, err
	}
	if !PrefEnabled(db, row.Wallet, ChannelWeb, row.Type) {
		return nil, nil
	}
	res := db.Clauses(clause.OnConflict{DoNothing: true}).Create(row)
	if res.Error != nil {
		return nil, fmt.Errorf("notify: insert: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, nil // dedup: an identical event is already in the inbox
	}
	emitPush(db, row)
	return row, nil
}

func normWallet(w string) string { return strings.ToLower(strings.TrimSpace(w)) }

// clamp trims s and cuts it to at most n characters.
func clamp(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n]))
}
