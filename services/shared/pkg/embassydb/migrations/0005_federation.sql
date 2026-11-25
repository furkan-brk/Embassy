-- F-FED-01..10 — federation state on top of the plan §4 tables (0001).
--
-- embassy_peer_links: who asked to pair (outbound = we asked) and the peer's
--   display name from the registry. Trust is local (F-FED-03).
-- embassy_report_agreements: chain_status is the FINALIZED on-chain status
--   (EmbassyAgreements, via the projection); status is derived from it by the
--   reconciler (F-FED-10). suspended is set when the peer is revoked.
--   feasibility holds the provider-side check result (F-FED-06).
-- embassy_peer_messages: inbound /peer/v1 messages by (peer, message_id) with
--   the ACK we returned, so a resend gets the same answer (F-FED-02).
-- embassy_pending_terms: terms a requester sent before (or without) a
--   matching finalized proposal; they become an agreement only when the
--   on-chain terms hash matches (F-FED-06, TERMS_MISMATCH otherwise).

ALTER TABLE embassy_peer_links ADD COLUMN pair_direction TEXT NOT NULL DEFAULT 'outbound';
ALTER TABLE embassy_peer_links ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
ALTER TABLE embassy_peer_links ADD COLUMN updated_at BIGINT NOT NULL DEFAULT 0;

ALTER TABLE embassy_report_agreements ADD COLUMN chain_status TEXT NOT NULL DEFAULT '';
ALTER TABLE embassy_report_agreements ADD COLUMN suspended BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE embassy_report_agreements ADD COLUMN feasibility TEXT NOT NULL DEFAULT '';

CREATE TABLE embassy_peer_messages (
  peer_wallet  TEXT    NOT NULL,
  message_id   TEXT    NOT NULL,
  kind         TEXT    NOT NULL,
  received_at  BIGINT  NOT NULL,
  ack          TEXT    NOT NULL,
  PRIMARY KEY (peer_wallet, message_id)
);

CREATE TABLE embassy_pending_terms (
  agreement_id TEXT    PRIMARY KEY,
  from_peer    TEXT    NOT NULL,
  terms        TEXT    NOT NULL,
  terms_hash   TEXT    NOT NULL,
  template     TEXT    NOT NULL,
  state        TEXT    NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting','verified','mismatch')),
  reason       TEXT    NOT NULL DEFAULT '',
  received_at  BIGINT  NOT NULL
);
