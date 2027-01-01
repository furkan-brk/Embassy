-- 0026_notification_dismissed: a cleared notification keeps its row, so its
-- dedup_key still blocks a repeat. agentsvc's AutoMigrate may have added the
-- column already.

-- @postgres
ALTER TABLE notification_events
    ADD COLUMN IF NOT EXISTS dismissed_at timestamptz;
-- @end
