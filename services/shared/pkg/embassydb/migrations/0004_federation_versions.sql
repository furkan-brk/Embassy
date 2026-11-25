-- F-STO-03 — optimistic concurrency for the federation aggregates (Job, Link):
-- every update is WHERE id = ? AND <version> = ?; a stale write changes 0
-- rows and fails with ErrConflict (embassydb.Jobs / embassydb.Links).
-- embassy_links already has "version" (the on-chain link version), so its
-- counter is row_version.
--
-- 0003 already creates both columns on a new database. This file adds them to
-- nodes whose tables were created by AutoMigrate before 0003 (Postgres only:
-- SQLite is a test dialect and always starts from 0003).

-- @postgres
ALTER TABLE embassy_jobs ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1;
ALTER TABLE embassy_links ADD COLUMN IF NOT EXISTS row_version BIGINT NOT NULL DEFAULT 1;
-- @end
