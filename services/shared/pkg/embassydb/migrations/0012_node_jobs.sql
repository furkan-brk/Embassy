-- Cursor queries on the authenticated submitter and incoming queue.
CREATE INDEX IF NOT EXISTS idx_embassy_jobs_wallet_page ON embassy_jobs (requester_wallet, direction, id);
CREATE INDEX IF NOT EXISTS idx_embassy_jobs_direction_page ON embassy_jobs (direction, id);
