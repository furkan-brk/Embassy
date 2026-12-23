-- Notifications are a view of the audit log. Only the per-wallet read state
-- is stored, never a copy of the event: read_through covers "mark all read",
-- the reads table covers single rows above it.
CREATE TABLE IF NOT EXISTS embassy_notification_cursors (
 wallet TEXT NOT NULL PRIMARY KEY,
 read_through BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS embassy_notification_reads (
 wallet TEXT NOT NULL,
 audit_idx BIGINT NOT NULL,
 PRIMARY KEY (wallet,audit_idx)
);
