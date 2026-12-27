// Notifications for guild chat mentions and digests.

package notify

// Guild chat hooks. The guild chat channel does not exist yet; these helpers
// fix the notification contract for it so the chat code only has to call them:
//
//   - GuildMention: someone @-mentioned a wallet in a channel. High priority,
//     once per (wallet, message): an edited or redelivered message does not
//     notify twice. Mentioning yourself is not a notification.
//   - GuildDigest: "N new messages in #channel" for a wallet that was not
//     mentioned. At most one per (wallet, guild, channel) per DigestWindow,
//     bucketed on UTC wall time; the first call in a bucket wins and later
//     ones are swallowed, so call it once per window with the count so far
//     (e.g. from a ticker that flushes accumulated counts).
//
// Neither carries message text: the notification says where to look, the
// room shows what was said.

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Kinds written by the guild chat helpers.
const (
	KindGuildMention = "guild.mention"
	KindGuildDigest  = "guild.digest"
)

// DigestWindow is the GuildDigest bucket size.
const DigestWindow = 10 * time.Minute

// ErrGuildRef is returned when a guild helper is missing its guild, channel or
// message reference.
var ErrGuildRef = errors.New("notify: guild id and channel required")

// GuildMentionInput describes one mention.
type GuildMentionInput struct {
	// Wallet is the mentioned wallet (the recipient).
	Wallet string
	// ActorWallet wrote the message; ActorName is how to call them (falls
	// back to "Someone").
	ActorWallet string
	ActorName   string
	GuildID     uint
	GuildName   string
	// Channel is the channel's name/slug as the room route takes it.
	Channel string
	// MessageID identifies the message; it scopes the dedup key and the link.
	MessageID string
}

// GuildMention notifies a mentioned wallet. sent is false (nil error) for a
// self-mention, a disabled guild preference, or a repeat of the same message.
func GuildMention(ctx context.Context, db *gorm.DB, in GuildMentionInput) (bool, error) {
	channel := strings.TrimSpace(in.Channel)
	msg := strings.TrimSpace(in.MessageID)
	if in.GuildID == 0 || channel == "" || msg == "" {
		return false, fmt.Errorf("%w (and a message id for a mention)", ErrGuildRef)
	}
	if w := normWallet(in.Wallet); w != "" && w == normWallet(in.ActorWallet) {
		return false, nil
	}
	actor := strings.TrimSpace(in.ActorName)
	if actor == "" {
		actor = "Someone"
	}
	q := url.Values{}
	q.Set("channel", channel)
	q.Set("message", msg)
	return Send(ctx, db, Event{
		Wallet:      in.Wallet,
		Category:    CategoryGuild,
		Kind:        KindGuildMention,
		Title:       fmt.Sprintf("%s mentioned you in #%s", actor, channel),
		Body:        "In " + guildLabel(in.GuildName),
		Link:        guildRoomLink(in.GuildID, q),
		Priority:    PriorityHigh,
		SourceRef:   fmt.Sprintf("guild_message:%d:%s:%s", in.GuildID, channel, msg),
		ActorWallet: in.ActorWallet,
		Dedup:       DedupKey(fmt.Sprintf("%s:%d:%s:%s", KindGuildMention, in.GuildID, channel, msg)),
	})
}

// GuildDigestInput describes unread activity in one channel for one wallet.
type GuildDigestInput struct {
	Wallet    string
	GuildID   uint
	GuildName string
	Channel   string
	// Count is the number of new messages; <= 0 is a no-op.
	Count int
	// Now picks the bucket; zero means time.Now().
	Now time.Time
}

// GuildDigest writes "N new messages in #channel", at most once per wallet,
// guild and channel per DigestWindow.
func GuildDigest(ctx context.Context, db *gorm.DB, in GuildDigestInput) (bool, error) {
	channel := strings.TrimSpace(in.Channel)
	if in.GuildID == 0 || channel == "" {
		return false, ErrGuildRef
	}
	if in.Count <= 0 {
		return false, nil
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}
	noun := "messages"
	if in.Count == 1 {
		noun = "message"
	}
	q := url.Values{}
	q.Set("channel", channel)
	return Send(ctx, db, Event{
		Wallet:    in.Wallet,
		Category:  CategoryGuild,
		Kind:      KindGuildDigest,
		Title:     fmt.Sprintf("%d new %s in #%s", in.Count, noun, channel),
		Body:      "In " + guildLabel(in.GuildName),
		Link:      guildRoomLink(in.GuildID, q),
		SourceRef: fmt.Sprintf("guild_channel:%d:%s", in.GuildID, channel),
		Dedup:     DedupKey(GuildDigestKey(in.GuildID, channel, now)),
	})
}

// GuildDigestKey is the explicit dedup key GuildDigest uses for (guild,
// channel) at t; the wallet scope is added by DedupKey. Exported so the chat
// code can tell whether a window is already used without sending.
func GuildDigestKey(guildID uint, channel string, t time.Time) string {
	bucket := t.UTC().Unix() / int64(DigestWindow/time.Second)
	return fmt.Sprintf("%s:%d:%s:%d", KindGuildDigest, guildID, strings.TrimSpace(channel), bucket)
}

func guildRoomLink(guildID uint, q url.Values) string {
	return fmt.Sprintf("/guild/%d/room?%s", guildID, q.Encode())
}

func guildLabel(name string) string {
	if n := strings.TrimSpace(name); n != "" {
		return n
	}
	return "a guild"
}
