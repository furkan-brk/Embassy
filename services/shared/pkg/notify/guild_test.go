package notify

import (
	"context"
	"testing"
	"time"

	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuildMention_WritesHighPriorityGuildRow(t *testing.T) {
	db := testutil.NewTestDB(t)
	pub := &recPublisher{}
	SetPublisher(pub)
	t.Cleanup(func() { SetPublisher(nil) })

	sent, err := GuildMention(context.Background(), db, GuildMentionInput{
		Wallet:      "0xMENTIONED",
		ActorWallet: "0xAUTHOR",
		ActorName:   "Sedef",
		GuildID:     7,
		GuildName:   "Night Owls",
		Channel:     "general",
		MessageID:   "m-42",
	})
	require.NoError(t, err)
	require.True(t, sent)

	rows := inbox(t, db, "0xmentioned")
	require.Len(t, rows, 1)
	r := rows[0]
	assert.Equal(t, CategoryGuild, r.Type)
	assert.Equal(t, KindGuildMention, r.Kind)
	assert.Equal(t, PriorityHigh, r.Priority)
	assert.Equal(t, "Sedef mentioned you in #general", r.Title)
	assert.Equal(t, "In Night Owls", r.Body)
	assert.Equal(t, "/guild/7/room?channel=general&message=m-42", r.Link)
	assert.Equal(t, "guild_message:7:general:m-42", r.SourceRef)
	assert.Equal(t, "0xauthor", r.ActorWallet)
	require.NotNil(t, r.DedupKey)
	require.Len(t, pub.rows, 1, "Send publishes the row")
}

func TestGuildMention_OncePerMessage(t *testing.T) {
	db := testutil.NewTestDB(t)
	in := GuildMentionInput{Wallet: "0xm", ActorWallet: "0xa", GuildID: 1, Channel: "general", MessageID: "1"}

	sent, err := GuildMention(context.Background(), db, in)
	require.NoError(t, err)
	require.True(t, sent)
	// The same message (an edit, a retried delivery) does not notify twice.
	sent, err = GuildMention(context.Background(), db, in)
	require.NoError(t, err)
	assert.False(t, sent)
	// A different message does.
	in.MessageID = "2"
	sent, err = GuildMention(context.Background(), db, in)
	require.NoError(t, err)
	assert.True(t, sent)
	assert.Len(t, inbox(t, db, "0xm"), 2)
}

func TestGuildMention_SelfMentionAndPrefOff(t *testing.T) {
	db := testutil.NewTestDB(t)

	sent, err := GuildMention(context.Background(), db, GuildMentionInput{
		Wallet: "0xSAME", ActorWallet: "0xsame", GuildID: 1, Channel: "general", MessageID: "1",
	})
	require.NoError(t, err)
	assert.False(t, sent, "mentioning yourself is not a notification")

	disablePref(t, db, "0xoff", ChannelWeb, CategoryGuild)
	sent, err = GuildMention(context.Background(), db, GuildMentionInput{
		Wallet: "0xoff", ActorWallet: "0xa", GuildID: 1, Channel: "general", MessageID: "1",
	})
	require.NoError(t, err)
	assert.False(t, sent)
	assert.Empty(t, inbox(t, db, "0xoff"))
	assert.Empty(t, inbox(t, db, "0xsame"))
}

func TestGuildMention_Validation(t *testing.T) {
	db := testutil.NewTestDB(t)
	for name, in := range map[string]GuildMentionInput{
		"no guild":   {Wallet: "0xm", Channel: "general", MessageID: "1"},
		"no channel": {Wallet: "0xm", GuildID: 1, MessageID: "1"},
		"no message": {Wallet: "0xm", GuildID: 1, Channel: "general"},
		"no wallet":  {GuildID: 1, Channel: "general", MessageID: "1"},
	} {
		t.Run(name, func(t *testing.T) {
			sent, err := GuildMention(context.Background(), db, in)
			assert.Error(t, err)
			assert.False(t, sent)
		})
	}
}

func TestGuildMention_FallbacksAndEscaping(t *testing.T) {
	db := testutil.NewTestDB(t)
	sent, err := GuildMention(context.Background(), db, GuildMentionInput{
		Wallet: "0xm", ActorWallet: "0xa", GuildID: 3, Channel: "dev & ops", MessageID: "a/b",
	})
	require.NoError(t, err)
	require.True(t, sent)
	r := inbox(t, db, "0xm")[0]
	assert.Equal(t, "Someone mentioned you in #dev & ops", r.Title)
	assert.Equal(t, "In a guild", r.Body)
	assert.Equal(t, "/guild/3/room?channel=dev+%26+ops&message=a%2Fb", r.Link)
}

func TestGuildDigest_OnePerTenMinuteWindow(t *testing.T) {
	db := testutil.NewTestDB(t)
	base := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	in := GuildDigestInput{Wallet: "0xD", GuildID: 9, GuildName: "Owls", Channel: "general", Count: 3, Now: base}

	sent, err := GuildDigest(context.Background(), db, in)
	require.NoError(t, err)
	require.True(t, sent)

	// Same bucket (09:59 later is still 10:09:59): swallowed.
	in.Now = base.Add(9*time.Minute + 59*time.Second)
	in.Count = 8
	sent, err = GuildDigest(context.Background(), db, in)
	require.NoError(t, err)
	assert.False(t, sent)

	// Next bucket: lands.
	in.Now = base.Add(10 * time.Minute)
	sent, err = GuildDigest(context.Background(), db, in)
	require.NoError(t, err)
	assert.True(t, sent)

	// Another channel in the first bucket: its own window.
	sent, err = GuildDigest(context.Background(), db, GuildDigestInput{
		Wallet: "0xD", GuildID: 9, Channel: "random", Count: 1, Now: base,
	})
	require.NoError(t, err)
	assert.True(t, sent)

	rows := inbox(t, db, "0xd")
	require.Len(t, rows, 3)
	assert.Equal(t, "3 new messages in #general", rows[0].Title)
	assert.Equal(t, "In Owls", rows[0].Body)
	assert.Equal(t, CategoryGuild, rows[0].Type)
	assert.Equal(t, KindGuildDigest, rows[0].Kind)
	assert.Equal(t, PriorityNormal, rows[0].Priority)
	assert.Equal(t, "/guild/9/room?channel=general", rows[0].Link)
	assert.Equal(t, "guild_channel:9:general", rows[0].SourceRef)
	assert.Equal(t, "8 new messages in #general", rows[1].Title)
	assert.Equal(t, "1 new message in #random", rows[2].Title)
}

func TestGuildDigest_BucketIsPerWalletAndGuild(t *testing.T) {
	db := testutil.NewTestDB(t)
	now := time.Date(2026, 11, 2, 10, 3, 0, 0, time.UTC)
	for _, in := range []GuildDigestInput{
		{Wallet: "0xa", GuildID: 1, Channel: "general", Count: 1, Now: now},
		{Wallet: "0xb", GuildID: 1, Channel: "general", Count: 1, Now: now},
		{Wallet: "0xa", GuildID: 2, Channel: "general", Count: 1, Now: now},
	} {
		sent, err := GuildDigest(context.Background(), db, in)
		require.NoError(t, err)
		assert.True(t, sent, "%+v", in)
	}
}

func TestGuildDigest_NoopAndPrefOff(t *testing.T) {
	db := testutil.NewTestDB(t)
	sent, err := GuildDigest(context.Background(), db, GuildDigestInput{Wallet: "0xa", GuildID: 1, Channel: "general", Count: 0})
	require.NoError(t, err)
	assert.False(t, sent, "zero messages is not a digest")

	disablePref(t, db, "0xoff", ChannelWeb, CategoryGuild)
	sent, err = GuildDigest(context.Background(), db, GuildDigestInput{Wallet: "0xoff", GuildID: 1, Channel: "general", Count: 2})
	require.NoError(t, err)
	assert.False(t, sent)
	assert.Empty(t, inbox(t, db, "0xoff"))

	_, err = GuildDigest(context.Background(), db, GuildDigestInput{Wallet: "0xa", Channel: "general", Count: 2})
	assert.Error(t, err, "guild id required")
}

func TestGuildDigestKey_Buckets(t *testing.T) {
	t0 := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	assert.Equal(t, GuildDigestKey(1, "general", t0), GuildDigestKey(1, "general", t0.Add(DigestWindow-time.Second)))
	assert.NotEqual(t, GuildDigestKey(1, "general", t0), GuildDigestKey(1, "general", t0.Add(DigestWindow)))
	// Time zone does not move the bucket.
	ist := time.FixedZone("TRT", 3*3600)
	assert.Equal(t, GuildDigestKey(1, "general", t0), GuildDigestKey(1, "general", t0.In(ist)))
}
