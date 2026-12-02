-- F-FED-03/06/07/08 — EPIC 5 closeout columns on the federation tables.
--
-- embassy_report_agreements:
--   terms_mismatch      requester side: why the provider refused our terms
--                       (TERMS_MISMATCH, UC-08 E1); '' = none reported.
--   change_request      requester side: the provider Officer's last change
--                       request (JSON {reason, change}); UC-08 8.2.
--   change_requested_at unix ms of that request (0 = none).
--   cancel_requested_by finalized CancellationRequested parties (comma
--                       separated wallets); the 14-day window ends at
--                       cancel_window_ends_at (unix ms, 0 = no request).
-- embassy_peer_links:
--   pair_requested_at   unix ms the pending pairing started; an outbound
--                       request older than 24 h expires (UC-05 E2).

ALTER TABLE embassy_report_agreements ADD COLUMN terms_mismatch TEXT NOT NULL DEFAULT '';
ALTER TABLE embassy_report_agreements ADD COLUMN change_request TEXT NOT NULL DEFAULT '';
ALTER TABLE embassy_report_agreements ADD COLUMN change_requested_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE embassy_report_agreements ADD COLUMN cancel_requested_by TEXT NOT NULL DEFAULT '';
ALTER TABLE embassy_report_agreements ADD COLUMN cancel_window_ends_at BIGINT NOT NULL DEFAULT 0;

ALTER TABLE embassy_peer_links ADD COLUMN pair_requested_at BIGINT NOT NULL DEFAULT 0;

-- embassy_chain_checkpoint.finalized_block_time: unix seconds of the last
--   finalized block the listener processed. Agreement expiry is judged on
--   block time like the contract (F-FED-08/09); 0 = not known yet.
ALTER TABLE embassy_chain_checkpoint ADD COLUMN finalized_block_time BIGINT NOT NULL DEFAULT 0;

-- Finalized CancellationRequested events (one row per party). requested_at
-- is the block time the listener had reached when it projected the event
-- (within one 100-block window of the event); the 14-day CANCEL_WINDOW runs
-- from it. The contract enforces the window, this table only shows it.
CREATE TABLE embassy_chain_cancel_requests (
  agreement_id  TEXT    NOT NULL,
  by_addr       TEXT    NOT NULL,
  requested_at  BIGINT  NOT NULL DEFAULT 0,
  block_number  BIGINT  NOT NULL,
  log_index     INTEGER NOT NULL,
  PRIMARY KEY (agreement_id, by_addr)
);
