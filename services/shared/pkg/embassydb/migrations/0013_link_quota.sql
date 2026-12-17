-- @postgres
ALTER TABLE embassy_jobs ADD COLUMN IF NOT EXISTS quota_at TIMESTAMPTZ;
-- @end
-- @sqlite
ALTER TABLE embassy_jobs ADD COLUMN IF NOT EXISTS quota_at DATETIME;
-- @end
CREATE INDEX IF NOT EXISTS idx_jobs_quota_window ON embassy_jobs (direction, peer, quota_at);
