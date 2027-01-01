-- Clearing a notification hides it for one wallet; the audit event stays.
-- dismissed_through covers "clear all", the dismissals table single rows
-- above it.
CREATE TABLE IF NOT EXISTS embassy_notification_dismiss_cursors (
 wallet TEXT NOT NULL PRIMARY KEY,
 dismissed_through BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS embassy_notification_dismissals (
 wallet TEXT NOT NULL,
 audit_idx BIGINT NOT NULL,
 PRIMARY KEY (wallet,audit_idx)
);

-- One row per browser. p256dh and auth only let the node encrypt for it.
CREATE TABLE IF NOT EXISTS embassy_push_subscriptions (
 endpoint TEXT NOT NULL PRIMARY KEY,
 wallet TEXT NOT NULL,
 p256dh TEXT NOT NULL,
 auth TEXT NOT NULL,
 lang TEXT NOT NULL DEFAULT 'en',
 updated_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_push_subscriptions_wallet ON embassy_push_subscriptions(wallet);

-- The newest audit index already considered for push (single row, id 1).
CREATE TABLE IF NOT EXISTS embassy_push_cursor (
 id BIGINT NOT NULL PRIMARY KEY,
 audit_idx BIGINT NOT NULL
);
