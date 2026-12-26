package notify

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func inbox(t *testing.T, db *gorm.DB, wallet string) []models.NotificationEvent {
	t.Helper()
	var rows []models.NotificationEvent
	require.NoError(t, db.Where("wallet = ?", wallet).Order("id ASC").Find(&rows).Error)
	return rows
}

func disablePref(t *testing.T, db *gorm.DB, wallet, channel, category string) {
	t.Helper()
	// Map insert: a struct would let GORM swap Enabled=false for the default.
	require.NoError(t, db.Model(&models.NotificationPref{}).Create(map[string]any{
		"wallet": wallet, "channel": channel, "type": category, "enabled": false,
	}).Error)
}

type recPublisher struct {
	mu   sync.Mutex
	rows []models.NotificationEvent
}

func (p *recPublisher) Published(_ context.Context, ev models.NotificationEvent) {
	p.mu.Lock()
	p.rows = append(p.rows, ev)
	p.mu.Unlock()
}

func TestSend_WritesNormalisedRow(t *testing.T) {
	db := testutil.NewTestDB(t)

	sent, err := Send(context.Background(), db, Event{
		Wallet:      "  0xABC ",
		Category:    CategoryRuns,
		Kind:        "legend.run_completed",
		Title:       "  Done  ",
		Body:        "body",
		Link:        "/legend?execution=1",
		Priority:    PriorityHigh,
		Actions:     []Action{{ID: "open", Label: "Open", Style: "primary"}},
		SourceRef:   "legend_execution:1",
		ActorWallet: "0xACTOR",
	})
	require.NoError(t, err)
	require.True(t, sent)

	rows := inbox(t, db, "0xabc")
	require.Len(t, rows, 1)
	r := rows[0]
	assert.Equal(t, "runs", r.Type)
	assert.Equal(t, "legend.run_completed", r.Kind)
	assert.Equal(t, "Done", r.Title)
	assert.Equal(t, "high", r.Priority)
	assert.Equal(t, "legend_execution:1", r.SourceRef)
	assert.Equal(t, "0xactor", r.ActorWallet)
	require.Len(t, r.Actions, 1)
	assert.Equal(t, "open", r.Actions[0].ID)
	require.NotNil(t, r.DedupKey)
	assert.Equal(t, HourlyDedupKey("0xabc", "runs", "/legend?execution=1", time.Now()), *r.DedupKey)
	assert.Nil(t, r.ResolvedAt)
}

func TestSend_DefaultsPriorityAndStoresEmptyActionsAsJSON(t *testing.T) {
	db := testutil.NewTestDB(t)
	_, err := Send(context.Background(), db, Event{Wallet: "0xa", Category: CategorySystem, Title: "T"})
	require.NoError(t, err)

	r := inbox(t, db, "0xa")[0]
	assert.Equal(t, PriorityNormal, r.Priority)

	var raw string
	require.NoError(t, db.Raw("SELECT actions FROM notification_events WHERE id = ?", r.ID).Scan(&raw).Error)
	assert.Equal(t, "[]", raw, "stored actions must be valid JSON even when empty")
	assert.True(t, json.Valid([]byte(raw)))
}

func TestSend_RejectsInvalidEvents(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	base := Event{Wallet: "0xa", Category: CategorySystem, Title: "T"}

	cases := map[string]struct {
		mut  func(*Event)
		want error
	}{
		"empty wallet":      {func(e *Event) { e.Wallet = "  " }, ErrWalletRequired},
		"long wallet":       {func(e *Event) { e.Wallet = strings.Repeat("a", 65) }, ErrWalletRequired},
		"unknown category":  {func(e *Event) { e.Category = "marketing" }, ErrInvalidCategory},
		"category casing":   {func(e *Event) { e.Category = "Runs" }, ErrInvalidCategory},
		"empty category":    {func(e *Event) { e.Category = "" }, ErrInvalidCategory},
		"empty title":       {func(e *Event) { e.Title = " \t" }, ErrTitleRequired},
		"bad priority":      {func(e *Event) { e.Priority = "urgent" }, ErrInvalidPriority},
		"action no id":      {func(e *Event) { e.Actions = []Action{{Label: "x"}} }, ErrInvalidAction},
		"action no label":   {func(e *Event) { e.Actions = []Action{{ID: "x"}} }, ErrInvalidAction},
		"too many actions":  {func(e *Event) { e.Actions = make([]Action, 5) }, ErrInvalidAction},
		"empty explicit":    {func(e *Event) { e.Dedup = DedupKey(" ") }, ErrInvalidDedup},
		"huge explicit key": {func(e *Event) { e.Dedup = DedupKey(strings.Repeat("k", 513)) }, ErrInvalidDedup},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ev := base
			tc.mut(&ev)
			sent, err := Send(ctx, db, ev)
			assert.ErrorIs(t, err, tc.want)
			assert.False(t, sent)
		})
	}
	var n int64
	require.NoError(t, db.Model(&models.NotificationEvent{}).Count(&n).Error)
	assert.Zero(t, n, "no invalid event may be written")

	_, err := Send(ctx, nil, base)
	assert.ErrorIs(t, err, ErrNilDB)
	_, err = SendTx(nil, base)
	assert.ErrorIs(t, err, ErrNilDB)
}

func TestSend_ClampsToColumnSizes(t *testing.T) {
	db := testutil.NewTestDB(t)
	// Multi-byte runes: clamping counts characters, not bytes.
	_, err := Send(context.Background(), db, Event{
		Wallet:    "0xa",
		Category:  CategorySocial,
		Kind:      strings.Repeat("k", 100),
		Title:     strings.Repeat("ş", 300),
		Body:      strings.Repeat("b", 900),
		Link:      "/" + strings.Repeat("l", 300),
		SourceRef: strings.Repeat("s", 200),
	})
	require.NoError(t, err)
	r := inbox(t, db, "0xa")[0]
	assert.Equal(t, 200, len([]rune(r.Title)))
	assert.Len(t, r.Body, 500)
	assert.Len(t, r.Link, 200)
	assert.Len(t, r.Kind, 64)
	assert.Len(t, r.SourceRef, 128)
}

func TestSend_HonoursWebPreferencePerCategory(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	disablePref(t, db, "0xa", ChannelWeb, CategoryRuns)
	disablePref(t, db, "0xa", ChannelEmail, CategorySocial) // email off must not mute web

	sent, err := Send(ctx, db, Event{Wallet: "0xA", Category: CategoryRuns, Title: "muted"})
	require.NoError(t, err)
	assert.False(t, sent)

	sent, err = Send(ctx, db, Event{Wallet: "0xa", Category: CategorySocial, Title: "kept"})
	require.NoError(t, err)
	assert.True(t, sent)

	rows := inbox(t, db, "0xa")
	require.Len(t, rows, 1)
	assert.Equal(t, "kept", rows[0].Title)
}

func TestPrefEnabled_MissingRowIsEnabled(t *testing.T) {
	db := testutil.NewTestDB(t)
	assert.True(t, PrefEnabled(db, "0xnew", ChannelWeb, CategoryGuild))
	assert.True(t, PrefEnabled(nil, "0xnew", ChannelWeb, CategoryGuild))
	disablePref(t, db, "0xnew", ChannelWeb, CategoryGuild)
	assert.False(t, PrefEnabled(db, "0XNEW", ChannelWeb, CategoryGuild), "wallet lookup is case-insensitive")
}

func TestSend_HourlyDedup(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ev := Event{Wallet: "0xa", Category: CategorySocial, Title: "T", Link: "/agent/1"}

	sent, err := Send(ctx, db, ev)
	require.NoError(t, err)
	require.True(t, sent)

	sent, err = Send(ctx, db, ev)
	require.NoError(t, err)
	assert.False(t, sent, "same wallet+category+link inside the hour is dropped")

	other := ev
	other.Link = "/agent/2"
	sent, _ = Send(ctx, db, other)
	assert.True(t, sent, "a different link is a different event")

	otherCat := ev
	otherCat.Category = CategoryMarket
	sent, _ = Send(ctx, db, otherCat)
	assert.True(t, sent, "a different category is a different event")

	assert.Len(t, inbox(t, db, "0xa"), 3)
}

func TestHourlyDedupKey_MatchesLegacyFormat(t *testing.T) {
	now := time.Date(2026, 5, 5, 12, 30, 0, 0, time.UTC)
	a := HourlyDedupKey("0xabc", "social", "/x", now)
	assert.Equal(t, a, HourlyDedupKey("0xABC ", "social", "/x", now.Add(29*time.Minute)))
	assert.NotEqual(t, a, HourlyDedupKey("0xabc", "social", "/x", now.Add(31*time.Minute)))
	// Pinned value (sha256sum of "0xabc|social|/x|2026050512", first 16 bytes): senders before this package stored exactly this key, so
	// changing the scheme would re-open windows across a deploy.
	assert.Equal(t, "0e4cfc28ad43cc2b8381b094230f5db6", a)
}

func TestSend_DedupNoneStoresNullAndAllowsRepeats(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ev := Event{Wallet: "0xa", Category: CategorySystem, Title: "T", Dedup: DedupNone()}
	for range 3 {
		sent, err := Send(ctx, db, ev)
		require.NoError(t, err)
		require.True(t, sent)
	}
	rows := inbox(t, db, "0xa")
	require.Len(t, rows, 3)
	for _, r := range rows {
		assert.Nil(t, r.DedupKey, "no-dedup rows store NULL, which the unique index allows repeatedly")
	}
}

func TestSend_ExplicitDedupIsPerWallet(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx := context.Background()
	ev := Event{Wallet: "0xa", Category: CategoryApprovals, Title: "T", Dedup: DedupKey("approval:exec:42")}

	sent, _ := Send(ctx, db, ev)
	assert.True(t, sent)
	ev.Link = "/somewhere-else" // link does not matter for an explicit key
	sent, _ = Send(ctx, db, ev)
	assert.False(t, sent)

	ev.Wallet = "0xb"
	sent, _ = Send(ctx, db, ev)
	assert.True(t, sent, "the same key for another wallet is independent")

	r := inbox(t, db, "0xa")[0]
	require.NotNil(t, r.DedupKey)
	assert.True(t, strings.HasPrefix(*r.DedupKey, "k:"))
}

// Rows from before v3.179 carry "" or "raw-..." dedup keys. New writes must
// not collide with them.
func TestSend_CoexistsWithLegacyDedupKeys(t *testing.T) {
	db := testutil.NewTestDB(t)
	empty, raw := "", "raw-1-1"
	require.NoError(t, db.Create(&models.NotificationEvent{Wallet: "0xa", Type: "system", Title: "old1", DedupKey: &empty}).Error)
	require.NoError(t, db.Create(&models.NotificationEvent{Wallet: "0xa", Type: "system", Title: "old2", DedupKey: &raw}).Error)

	for _, d := range []Dedup{DedupNone(), DedupHourly(), DedupKey("x")} {
		sent, err := Send(context.Background(), db, Event{Wallet: "0xa", Category: CategorySystem, Title: "new", Dedup: d})
		require.NoError(t, err)
		assert.True(t, sent)
	}
	assert.Len(t, inbox(t, db, "0xa"), 5)
}

func TestSend_ConcurrentDuplicatesInsertOnce(t *testing.T) {
	db := testutil.NewTestDB(t)
	ev := Event{Wallet: "0xa", Category: CategorySocial, Title: "T", Link: "/x"}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = Send(context.Background(), db, ev)
		}()
	}
	wg.Wait()
	assert.Len(t, inbox(t, db, "0xa"), 1)
}

func TestSend_PublishesInsertedRowsOnly(t *testing.T) {
	db := testutil.NewTestDB(t)
	pub := &recPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })
	ctx := context.Background()

	ev := Event{Wallet: "0xa", Category: CategorySocial, Title: "T", Link: "/x"}
	_, err := Send(ctx, db, ev)
	require.NoError(t, err)
	_, err = Send(ctx, db, ev) // deduped → not published
	require.NoError(t, err)
	disablePref(t, db, "0xa", ChannelWeb, CategoryRuns)
	_, err = Send(ctx, db, Event{Wallet: "0xa", Category: CategoryRuns, Title: "muted"})
	require.NoError(t, err)

	require.Len(t, pub.rows, 1)
	assert.NotZero(t, pub.rows[0].ID, "publisher gets the stored row with its ID")
	assert.Equal(t, "T", pub.rows[0].Title)
}

type panicPublisher struct{}

func (panicPublisher) Published(context.Context, models.NotificationEvent) { panic("boom") }

func TestSend_PublisherPanicDoesNotFailSend(t *testing.T) {
	db := testutil.NewTestDB(t)
	SetPublisher(panicPublisher{})
	t.Cleanup(func() { SetPublisher(nil) })

	sent, err := Send(context.Background(), db, Event{Wallet: "0xa", Category: CategorySystem, Title: "T"})
	require.NoError(t, err)
	assert.True(t, sent)
	assert.Len(t, inbox(t, db, "0xa"), 1)
}

func TestSendTx_RollsBackWithCallerAndDoesNotPublish(t *testing.T) {
	db := testutil.NewTestDB(t)
	pub := &recPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })

	// Rolled back: the notification disappears with the business write.
	_ = db.Transaction(func(tx *gorm.DB) error {
		row, err := SendTx(tx, Event{Wallet: "0xa", Category: CategoryMarket, Title: "rolled back", Link: "/1"})
		require.NoError(t, err)
		require.NotNil(t, row)
		return assert.AnError
	})
	assert.Empty(t, inbox(t, db, "0xa"))

	// Committed: present, and the caller publishes after commit.
	var row *models.NotificationEvent
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		var err error
		row, err = SendTx(tx, Event{Wallet: "0xa", Category: CategoryMarket, Title: "kept", Link: "/2"})
		return err
	}))
	require.NotNil(t, row)
	assert.Empty(t, pub.rows, "SendTx must not publish before commit")
	Publish(context.Background(), *row)
	require.Len(t, pub.rows, 1)
	assert.Len(t, inbox(t, db, "0xa"), 1)
}

func TestCategoriesAndChannels(t *testing.T) {
	assert.Equal(t, []string{"approvals", "runs", "system", "guild", "market", "social", "credit", "security", "product"}, Categories())
	c := Categories()
	c[0] = "mutated"
	assert.True(t, ValidCategory("approvals"), "Categories returns a copy")
	assert.False(t, ValidCategory("mutated"))
	assert.True(t, ValidChannel("web"))
	assert.True(t, ValidChannel("email"))
	assert.False(t, ValidChannel("sms"))
}

func TestNotificationEventJSON_BackwardCompatible(t *testing.T) {
	db := testutil.NewTestDB(t)
	_, err := Send(context.Background(), db, Event{Wallet: "0xa", Category: CategoryRuns, Kind: "legend.run_failed", Title: "T", Link: "/l"})
	require.NoError(t, err)

	b, err := json.Marshal(inbox(t, db, "0xa"))
	require.NoError(t, err)
	var out []map[string]any
	require.NoError(t, json.Unmarshal(b, &out))
	require.Len(t, out, 1)
	m := out[0]
	for _, k := range []string{"id", "type", "title", "body", "link", "created_at"} {
		assert.Contains(t, m, k)
	}
	assert.Equal(t, "runs", m["type"])
	assert.Equal(t, "runs", m["category"])
	assert.Equal(t, "legend.run_failed", m["kind"])
	assert.Equal(t, []any{}, m["actions"])
	assert.NotContains(t, m, "dedup_key")
	assert.NotContains(t, m, "read_at", "unread rows omit read_at as before")
}

// readRecPublisher records both inserted rows and read events.
type readRecPublisher struct {
	recPublisher
	reads []ReadEvent
}

func (p *readRecPublisher) PublishedRead(_ context.Context, ev ReadEvent) {
	p.mu.Lock()
	p.reads = append(p.reads, ev)
	p.mu.Unlock()
}

func TestPublishRead_ReachesReadPublisherOnly(t *testing.T) {
	// A publisher without PublishedRead is skipped silently.
	SetPublisher(&recPublisher{})
	PublishRead(context.Background(), ReadEvent{Wallet: "0xA", IDs: []uint{1}})

	pub := &readRecPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })

	PublishRead(context.Background(), ReadEvent{Wallet: " 0xAbC ", IDs: []uint{4, 2}})
	PublishRead(context.Background(), ReadEvent{Wallet: "0xabc", All: true})
	// Nothing to announce: no wallet, or neither ids nor all.
	PublishRead(context.Background(), ReadEvent{Wallet: "", All: true})
	PublishRead(context.Background(), ReadEvent{Wallet: "0xabc"})

	require.Len(t, pub.reads, 2)
	assert.Equal(t, ReadEvent{Wallet: "0xabc", IDs: []uint{4, 2}}, pub.reads[0])
	assert.Equal(t, ReadEvent{Wallet: "0xabc", All: true}, pub.reads[1])

	b, err := json.Marshal(pub.reads[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{"ids":[4,2]}`, string(b), "wallet is routing, not payload")
	b, err = json.Marshal(pub.reads[1])
	require.NoError(t, err)
	assert.JSONEq(t, `{"all":true}`, string(b))
}

type panicReadPublisher struct{ panicPublisher }

func (panicReadPublisher) PublishedRead(context.Context, ReadEvent) { panic("boom") }

func TestPublishRead_PanicIsContained(t *testing.T) {
	SetPublisher(panicReadPublisher{})
	t.Cleanup(func() { SetPublisher(nil) })
	assert.NotPanics(t, func() {
		PublishRead(context.Background(), ReadEvent{Wallet: "0xa", All: true})
	})
}
