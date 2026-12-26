package notify

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func withPush(t *testing.T, on bool) {
	t.Helper()
	prev := PushEnabled()
	SetPushEnabled(on)
	t.Cleanup(func() { SetPushEnabled(prev) })
}

func subscribe(t *testing.T, db *gorm.DB, wallet string) {
	t.Helper()
	require.NoError(t, db.Create(&models.WebPushSubscription{
		Wallet: wallet, Endpoint: "https://push.example/" + wallet + "/" + t.Name(),
		P256dh: "k", Auth: "a",
	}).Error)
}

func setPushPref(t *testing.T, db *gorm.DB, wallet, category string, enabled bool) {
	t.Helper()
	require.NoError(t, db.Model(&models.NotificationPref{}).Create(map[string]any{
		"wallet": wallet, "channel": ChannelPush, "type": category, "enabled": enabled,
	}).Error)
}

func pushEvents(t *testing.T, db *gorm.DB) []models.OutboxEvent {
	t.Helper()
	var rows []models.OutboxEvent
	require.NoError(t, db.Where("topic = ?", models.TopicNotificationPush).Order("id").Find(&rows).Error)
	return rows
}

func TestPushConfiguredFromEnv(t *testing.T) {
	t.Setenv(EnvVAPIDPublicKey, "")
	t.Setenv(EnvVAPIDPrivateKey, "")
	assert.False(t, PushConfiguredFromEnv())
	t.Setenv(EnvVAPIDPublicKey, "pub")
	assert.False(t, PushConfiguredFromEnv(), "public key alone is not enough")
	t.Setenv(EnvVAPIDPrivateKey, "priv")
	assert.True(t, PushConfiguredFromEnv())
}

// The preference rule, case by case.
func TestPush_RuleMatrix(t *testing.T) {
	cases := []struct {
		name     string
		sub      bool
		pref     *bool // nil = no push row for the category
		priority string
		want     bool
	}{
		{"no subscription, high", false, nil, PriorityHigh, false},
		{"no subscription, category on", false, ptr(true), PriorityNormal, false},
		{"default, high", true, nil, PriorityHigh, true},
		{"default, normal", true, nil, PriorityNormal, false},
		{"category on, normal", true, ptr(true), PriorityNormal, true},
		{"category on, high", true, ptr(true), PriorityHigh, true},
		{"category off, high", true, ptr(false), PriorityHigh, false},
		{"category off, normal", true, ptr(false), PriorityNormal, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withPush(t, true)
			db := testutil.NewTestDB(t)
			const w = "0xabc"
			if tc.sub {
				subscribe(t, db, w)
			}
			if tc.pref != nil {
				setPushPref(t, db, w, CategoryApprovals, *tc.pref)
			}
			// Another category's row must not leak into this one.
			setPushPref(t, db, w, CategorySocial, !boolOr(tc.pref, false))

			ok, err := PushAllowed(db, "0xABC", CategoryApprovals, tc.priority)
			require.NoError(t, err)
			assert.Equal(t, tc.want, ok)

			sent, err := Send(context.Background(), db, Event{
				Wallet: w, Category: CategoryApprovals, Title: "t", Priority: tc.priority, Dedup: DedupNone(),
			})
			require.NoError(t, err)
			require.True(t, sent)
			evs := pushEvents(t, db)
			if !tc.want {
				assert.Empty(t, evs)
				return
			}
			require.Len(t, evs, 1)
			row := inbox(t, db, w)[0]
			assert.Equal(t, strconv.FormatUint(uint64(row.ID), 10), evs[0].AggregateID)
			assert.JSONEq(t, fmt.Sprintf(`{"notification_id":%d}`, row.ID), evs[0].Payload)
			assert.Equal(t, models.OutboxStatePending, evs[0].State)
		})
	}
}

func ptr(b bool) *bool { return &b }

func boolOr(p *bool, d bool) bool {
	if p == nil {
		return d
	}
	return *p
}

func TestPush_DisabledWritesNoEvents(t *testing.T) {
	withPush(t, false)
	db := testutil.NewTestDB(t)
	subscribe(t, db, "0xabc")
	setPushPref(t, db, "0xabc", CategoryRuns, true)
	sent, err := Send(context.Background(), db, Event{Wallet: "0xabc", Category: CategoryRuns, Title: "t", Priority: PriorityHigh})
	require.NoError(t, err)
	require.True(t, sent)
	assert.Empty(t, pushEvents(t, db))
}

func TestPush_WebPrefOffOrDedupMeansNoPush(t *testing.T) {
	withPush(t, true)
	db := testutil.NewTestDB(t)
	subscribe(t, db, "0xabc")
	disablePref(t, db, "0xabc", ChannelWeb, CategorySecurity)
	sent, err := Send(context.Background(), db, Event{Wallet: "0xabc", Category: CategorySecurity, Title: "t", Priority: PriorityHigh})
	require.NoError(t, err)
	assert.False(t, sent)
	assert.Empty(t, pushEvents(t, db))

	ev := Event{Wallet: "0xabc", Category: CategoryApprovals, Title: "t", Priority: PriorityHigh, Dedup: DedupKey("gate:1")}
	_, err = Send(context.Background(), db, ev)
	require.NoError(t, err)
	sent, err = Send(context.Background(), db, ev)
	require.NoError(t, err)
	assert.False(t, sent)
	assert.Len(t, pushEvents(t, db), 1, "a deduplicated event is not pushed twice")
}

func TestPush_SendTxRollbackLeavesNoEvent(t *testing.T) {
	withPush(t, true)
	db := testutil.NewTestDB(t)
	subscribe(t, db, "0xabc")
	boom := errors.New("business write failed")
	err := db.Transaction(func(tx *gorm.DB) error {
		row, err := SendTx(tx, Event{Wallet: "0xabc", Category: CategoryApprovals, Title: "t", Priority: PriorityHigh})
		require.NoError(t, err)
		require.NotNil(t, row)
		assert.Len(t, pushEvents(t, tx), 1, "visible inside the transaction")
		return boom
	})
	require.ErrorIs(t, err, boom)
	assert.Empty(t, inbox(t, db, "0xabc"))
	assert.Empty(t, pushEvents(t, db), "a rolled-back row never pushes")

	// The committed case writes both.
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		_, err := SendTx(tx, Event{Wallet: "0xabc", Category: CategoryApprovals, Title: "t2", Priority: PriorityHigh})
		return err
	}))
	assert.Len(t, inbox(t, db, "0xabc"), 1)
	assert.Len(t, pushEvents(t, db), 1)
}

// A push failure (here: the subscriptions table is missing, as on a service
// that booted before agent-service migrated) must not take the inbox row or
// the caller's write down with it.
func TestPush_FailureIsContained(t *testing.T) {
	withPush(t, true)
	db := testutil.NewTestDB(t)
	require.NoError(t, db.Migrator().DropTable(&models.WebPushSubscription{}))

	sent, err := Send(context.Background(), db, Event{Wallet: "0xabc", Category: CategoryApprovals, Title: "t", Priority: PriorityHigh})
	require.NoError(t, err)
	assert.True(t, sent)

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		_, err := SendTx(tx, Event{Wallet: "0xabc", Category: CategoryRuns, Title: "t2", Priority: PriorityHigh})
		return err
	}))
	assert.Len(t, inbox(t, db, "0xabc"), 2)
	assert.Empty(t, pushEvents(t, db))
}

func TestChannelPushIsNotADeliveryChannel(t *testing.T) {
	assert.False(t, ValidChannel(ChannelPush), "ListPrefs must not seed push rows (missing row = high only)")
}
