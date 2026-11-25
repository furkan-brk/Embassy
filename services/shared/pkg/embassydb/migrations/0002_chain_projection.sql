-- F-CHN-04 — finalized chain projections (ADR-K01/K02, K-10).
--
-- Written only by the finalized-log projector (shared/pkg/chaintq/projection.go)
-- from EmbassyRegistry v2 and EmbassyAgreements v1 events. The chain is the
-- source of truth: these tables are a read model, kept apart from the local
-- workflow tables (embassy_report_agreements, embassy_reports, …) whose
-- status columns follow the node's own process. F-FED-10 reconciles the two.
--
-- Every row remembers the (block_number, log_index) of the event that last
-- changed it; an older event never overwrites a newer one, so replaying a
-- window is harmless. Addresses are 0x-prefixed lowercase hex; ids and hashes
-- are lowercase hex without 0x (0001 convention). Times are unix SECONDS here
-- because that is what the contracts store.

CREATE TABLE embassy_chain_node_owners (
  node_addr     TEXT    PRIMARY KEY,
  owner_addr    TEXT    NOT NULL DEFAULT '',
  frozen        BOOLEAN NOT NULL DEFAULT FALSE,
  block_number  BIGINT  NOT NULL,
  log_index     INTEGER NOT NULL
);

CREATE TABLE embassy_chain_officers (
  node_addr     TEXT    NOT NULL,
  officer_addr  TEXT    NOT NULL,
  active        BOOLEAN NOT NULL,
  block_number  BIGINT  NOT NULL,
  log_index     INTEGER NOT NULL,
  PRIMARY KEY (node_addr, officer_addr)
);

CREATE TABLE embassy_chain_agreements (
  agreement_id     TEXT    PRIMARY KEY,
  requester_addr   TEXT    NOT NULL DEFAULT '',
  provider_addr    TEXT    NOT NULL DEFAULT '',
  template_hash    TEXT    NOT NULL DEFAULT '',
  terms_hash       TEXT    NOT NULL DEFAULT '',
  valid_until      BIGINT  NOT NULL DEFAULT 0,
  max_runs         INTEGER NOT NULL DEFAULT 0,
  confirmed        INTEGER NOT NULL DEFAULT 0,
  status           TEXT    NOT NULL CHECK (status IN ('proposed','active','rejected','cancelled','fulfilled')),
  proposer_officer TEXT    NOT NULL DEFAULT '',
  decision_officer TEXT    NOT NULL DEFAULT '',
  propose_tx       TEXT    NOT NULL DEFAULT '',
  decision_tx      TEXT    NOT NULL DEFAULT '',
  cancel_tx        TEXT    NOT NULL DEFAULT '',
  block_number     BIGINT  NOT NULL,
  log_index        INTEGER NOT NULL
);

CREATE TABLE embassy_chain_anchors (
  agreement_id  TEXT    NOT NULL,
  report_id     TEXT    NOT NULL,
  content_hash  TEXT    NOT NULL DEFAULT '',
  officer_addr  TEXT    NOT NULL DEFAULT '',
  state         TEXT    NOT NULL CHECK (state IN ('anchored','confirmed','disputed')),
  computed_hash TEXT    NOT NULL DEFAULT '',
  anchor_tx     TEXT    NOT NULL DEFAULT '',
  receipt_tx    TEXT    NOT NULL DEFAULT '',
  block_number  BIGINT  NOT NULL,
  log_index     INTEGER NOT NULL,
  PRIMARY KEY (agreement_id, report_id)
);

CREATE INDEX embassy_chain_officers_active ON embassy_chain_officers (node_addr, active);
CREATE INDEX embassy_chain_agreements_parties ON embassy_chain_agreements (requester_addr, provider_addr, status);
