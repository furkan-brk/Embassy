-- F-EXE-10: local, opt-in search over verified report chunks.
CREATE TABLE embassy_lore_chunks (
  report_id        TEXT    NOT NULL REFERENCES embassy_inbound_reports(report_id) ON DELETE CASCADE,
  chunk_no         INTEGER NOT NULL,
  agreement_id     TEXT    NOT NULL,
  content_hash     TEXT    NOT NULL,
  template_version INTEGER NOT NULL,
  received_at      BIGINT  NOT NULL,
  content          TEXT    NOT NULL,
  PRIMARY KEY (report_id, chunk_no)
);
CREATE INDEX embassy_lore_agreement ON embassy_lore_chunks(agreement_id);
-- @postgres
CREATE INDEX embassy_lore_text ON embassy_lore_chunks USING GIN (to_tsvector('simple', content));
-- @end
