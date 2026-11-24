-- F-STO-02 — Embassy schema, plan §4 (20 tables) + embassy_audit_anchors
-- (ADR-K07). Postgres is the target (ADR-K13); the sqlite sections exist so
-- unit tests run on the in-memory test database.
--
-- Conventions (plan §4): times are BIGINT unix ms UTC; hashes are lowercase
-- hex without 0x; editable rows carry `version` (optimistic concurrency);
-- no table holds raw tool output. Names carry the embassy_ prefix so they
-- never collide with platform tables (reports, approvals, ...).
--
-- {{BLOB}} → BYTEA | BLOB, {{JSON}} → JSONB | TEXT. A statement ends at a
-- line ending in ';' outside $$ and BEGIN…END. Forward-only: never edit an
-- applied migration, add a new file.

-- (A) identity / access
CREATE TABLE embassy_node_identity_keys (
  key_version   INTEGER PRIMARY KEY,
  node_id       TEXT    NOT NULL,
  x25519_pub    TEXT    NOT NULL,
  ed25519_pub   TEXT    NOT NULL,
  wallet_addr   TEXT    NOT NULL,
  priv_sealed   {{BLOB}} NOT NULL,
  kek_salt      {{BLOB}} NOT NULL,
  status        TEXT    NOT NULL DEFAULT 'active' CHECK (status IN ('active','retired','compromised')),
  created_at    BIGINT  NOT NULL,
  retired_at    BIGINT
);

CREATE TABLE embassy_officers_and_roles (
  wallet_addr   TEXT    PRIMARY KEY,
  role          TEXT    NOT NULL CHECK (role IN ('admin','officer','auditor')),
  display_name  TEXT    NOT NULL DEFAULT '',
  failed_count  INTEGER NOT NULL DEFAULT 0,
  blocked_until BIGINT  NOT NULL DEFAULT 0,
  created_at    BIGINT  NOT NULL,
  version       BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_auth_nonces (
  nonce         TEXT    PRIMARY KEY,
  wallet_addr   TEXT    NOT NULL,
  expires_at    BIGINT  NOT NULL,
  used_at       BIGINT
);

-- (B) MCP tools
CREATE TABLE embassy_mcp_tools (
  tool_id       TEXT    PRIMARY KEY,
  service_id    TEXT    NOT NULL,
  name          TEXT    NOT NULL UNIQUE,
  method        TEXT    NOT NULL,
  path          TEXT    NOT NULL,
  input_schema  {{JSON}} NOT NULL,
  description   TEXT    NOT NULL DEFAULT '',
  data_class    TEXT    NOT NULL DEFAULT 'confidential' CHECK (data_class IN ('public','internal','confidential')),
  agent_allowed BOOLEAN NOT NULL DEFAULT FALSE,
  spec_hash     TEXT    NOT NULL,
  base_uri      TEXT    NOT NULL,
  auth_ref      TEXT    NOT NULL DEFAULT '',
  enabled       BOOLEAN NOT NULL DEFAULT TRUE,
  created_at    BIGINT  NOT NULL,
  version       BIGINT  NOT NULL DEFAULT 1
);

-- (C) peers / federation
CREATE TABLE embassy_peer_links (
  peer_wallet        TEXT    PRIMARY KEY,
  peer_node_id       TEXT    NOT NULL,
  x25519_pub         TEXT    NOT NULL,
  ed25519_pub        TEXT    NOT NULL,
  key_version        INTEGER NOT NULL,
  endpoint           TEXT    NOT NULL,
  blob_endpoint      TEXT    NOT NULL DEFAULT '',
  trust_state        TEXT    NOT NULL DEFAULT 'pending' CHECK (trust_state IN ('pending','trusted','revoked','rejected')),
  link_version       INTEGER NOT NULL DEFAULT 0,
  agreed_scope_hash  TEXT    NOT NULL DEFAULT '',
  granted_scope_hash TEXT    NOT NULL DEFAULT '',
  paired_at          BIGINT,
  version            BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_peer_nonces (
  peer_wallet   TEXT    NOT NULL,
  nonce         TEXT    NOT NULL,
  expires_at    BIGINT  NOT NULL,
  PRIMARY KEY (peer_wallet, nonce)
);

CREATE TABLE embassy_tool_links (
  link_id       TEXT    PRIMARY KEY,
  peer_wallet   TEXT    NOT NULL REFERENCES embassy_peer_links(peer_wallet),
  direction     TEXT    NOT NULL CHECK (direction IN ('outbound','inbound')),
  link_version  INTEGER NOT NULL,
  agreed_tools  {{JSON}} NOT NULL,
  granted_tools {{JSON}} NOT NULL,
  scope_hash    TEXT    NOT NULL,
  grant_hash    TEXT    NOT NULL DEFAULT '',
  status        TEXT    NOT NULL CHECK (status IN ('proposed','countered','active','revoked','rejected')),
  tx_hash       TEXT    NOT NULL DEFAULT '',
  updated_at    BIGINT  NOT NULL,
  version       BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_remote_jobs (
  job_id         TEXT    PRIMARY KEY,
  link_id        TEXT    NOT NULL REFERENCES embassy_tool_links(link_id),
  link_version   INTEGER NOT NULL,
  direction      TEXT    NOT NULL CHECK (direction IN ('outbound','inbound')),
  tool_name      TEXT    NOT NULL,
  blob_id        TEXT    NOT NULL,
  blob_hash      TEXT    NOT NULL,
  size           BIGINT  NOT NULL,
  result_blob_id TEXT    NOT NULL DEFAULT '',
  result_hash    TEXT    NOT NULL DEFAULT '',
  status         TEXT    NOT NULL,
  reason_code    TEXT    NOT NULL DEFAULT '',
  created_tx     TEXT    NOT NULL DEFAULT '',
  final_tx       TEXT    NOT NULL DEFAULT '',
  terminal_at    BIGINT,
  expires_at     BIGINT  NOT NULL
);

-- (D) templates / agreements
CREATE TABLE embassy_report_templates (
  template_id      TEXT    NOT NULL,
  version          INTEGER NOT NULL,
  name             TEXT    NOT NULL,
  purpose          TEXT    NOT NULL DEFAULT '',
  format           TEXT    NOT NULL CHECK (format IN ('json','csv')),
  schema           {{JSON}},
  csv_columns      {{JSON}},
  aggregation_rule {{JSON}},
  forbidden_fields {{JSON}},
  min_group_size   INTEGER NOT NULL DEFAULT 0,
  max_bytes        INTEGER NOT NULL,
  template_hash    TEXT    NOT NULL UNIQUE,
  warning_flag     BOOLEAN NOT NULL DEFAULT FALSE,
  created_at       BIGINT  NOT NULL,
  PRIMARY KEY (template_id, version)
);

CREATE TABLE embassy_report_agreements (
  agreement_id        TEXT    PRIMARY KEY,
  local_role          TEXT    NOT NULL CHECK (local_role IN ('requester','provider')),
  counterparty_wallet TEXT    NOT NULL REFERENCES embassy_peer_links(peer_wallet),
  requester_wallet    TEXT    NOT NULL,
  provider_wallet     TEXT    NOT NULL,
  template_hash       TEXT    NOT NULL REFERENCES embassy_report_templates(template_hash),
  terms               {{JSON}} NOT NULL,
  terms_hash          TEXT    NOT NULL,
  valid_from          BIGINT  NOT NULL,
  valid_until         BIGINT  NOT NULL,
  max_runs            INTEGER NOT NULL CHECK (max_runs > 0),
  runs_approved       INTEGER NOT NULL DEFAULT 0,
  runs_confirmed      INTEGER NOT NULL DEFAULT 0,
  schedule_hint       TEXT    NOT NULL DEFAULT '',
  cond_no_pii         BOOLEAN NOT NULL DEFAULT TRUE,
  cond_local_llm_only BOOLEAN NOT NULL DEFAULT TRUE,
  cond_human_approval BOOLEAN NOT NULL DEFAULT TRUE,
  cond_max_bytes      INTEGER NOT NULL DEFAULT 0,
  lore_enabled        BOOLEAN NOT NULL DEFAULT FALSE,
  status              TEXT    NOT NULL CHECK (status IN ('proposed','active','rejected','cancelled','expired')),
  requester_sig       TEXT    NOT NULL DEFAULT '',
  provider_sig        TEXT    NOT NULL DEFAULT '',
  propose_tx          TEXT    NOT NULL DEFAULT '',
  decision_tx         TEXT    NOT NULL DEFAULT '',
  cancel_tx           TEXT    NOT NULL DEFAULT '',
  terms_delivered     BOOLEAN NOT NULL DEFAULT FALSE,
  version             BIGINT  NOT NULL DEFAULT 1,
  CHECK (valid_until > valid_from),
  CHECK (runs_confirmed <= runs_approved)
);

-- (E) execution (provider)
CREATE TABLE embassy_agent_assignments (
  assignment_id  TEXT    PRIMARY KEY,
  agreement_id   TEXT    NOT NULL REFERENCES embassy_report_agreements(agreement_id),
  prompt_version INTEGER NOT NULL,
  prompt_text    TEXT    NOT NULL,
  prompt_hash    TEXT    NOT NULL,
  tool_allowlist {{JSON}} NOT NULL,
  tool_list_hash TEXT    NOT NULL,
  max_turns      INTEGER NOT NULL DEFAULT 5,
  cron_expr      TEXT    NOT NULL DEFAULT '',
  next_run_at    BIGINT,
  enabled        BOOLEAN NOT NULL DEFAULT TRUE,
  dry_run_result {{JSON}},
  version        BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_agent_runs (
  run_id        TEXT    PRIMARY KEY,
  assignment_id TEXT    NOT NULL REFERENCES embassy_agent_assignments(assignment_id),
  mode          TEXT    NOT NULL CHECK (mode IN ('scheduled','manual','dryrun','rerun')),
  rerun_note    TEXT    NOT NULL DEFAULT '',
  model         TEXT    NOT NULL DEFAULT '',
  status        TEXT    NOT NULL,
  reason        TEXT    NOT NULL DEFAULT '',
  turns         INTEGER NOT NULL DEFAULT 0,
  repairs       INTEGER NOT NULL DEFAULT 0,
  started_at    BIGINT  NOT NULL,
  ended_at      BIGINT  NOT NULL DEFAULT 0,
  latency_ms    BIGINT  NOT NULL DEFAULT 0,
  tool_trace    {{JSON}} NOT NULL,
  version       BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_reports (
  report_id       TEXT    PRIMARY KEY,
  agreement_id    TEXT    NOT NULL REFERENCES embassy_report_agreements(agreement_id),
  run_id          TEXT    NOT NULL REFERENCES embassy_agent_runs(run_id),
  body_canonical  {{BLOB}} NOT NULL,
  content_hash    TEXT    NOT NULL,
  validation      {{JSON}},
  egress_findings {{JSON}},
  status          TEXT    NOT NULL,
  anchor_tx       TEXT    NOT NULL DEFAULT '',
  anchored_at     BIGINT,
  created_at      BIGINT  NOT NULL,
  version         BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_approvals (
  approval_id    TEXT    PRIMARY KEY,
  report_id      TEXT    NOT NULL REFERENCES embassy_reports(report_id),
  officer_wallet TEXT    NOT NULL REFERENCES embassy_officers_and_roles(wallet_addr),
  decision       TEXT    NOT NULL CHECK (decision IN ('approve','reject','reject_rerun')),
  reason_code    TEXT    NOT NULL DEFAULT '',
  comment        TEXT    NOT NULL DEFAULT '',
  signed_message TEXT    NOT NULL,
  signature      TEXT    NOT NULL,
  device_id      TEXT    NOT NULL DEFAULT '',
  decided_at     BIGINT  NOT NULL
);

-- (F) delivery
CREATE TABLE embassy_outbox_envelopes (
  envelope_id     TEXT    PRIMARY KEY,
  report_id       TEXT    NOT NULL REFERENCES embassy_reports(report_id),
  idempotency_key TEXT    NOT NULL UNIQUE,
  blob_path       TEXT    NOT NULL,
  attempts        INTEGER NOT NULL DEFAULT 0,
  next_attempt_at BIGINT  NOT NULL,
  last_error      TEXT    NOT NULL DEFAULT '',
  status          TEXT    NOT NULL CHECK (status IN ('pending','inflight','acked','dead')),
  expires_at      BIGINT  NOT NULL,
  version         BIGINT  NOT NULL DEFAULT 1
);

CREATE TABLE embassy_inbound_reports (
  report_id       TEXT    PRIMARY KEY,
  agreement_id    TEXT    NOT NULL REFERENCES embassy_report_agreements(agreement_id),
  sender_node_id  TEXT    NOT NULL,
  idempotency_key TEXT    NOT NULL UNIQUE,
  blob_path       TEXT    NOT NULL,
  received_hash   TEXT    NOT NULL,
  recomputed_hash TEXT    NOT NULL DEFAULT '',
  anchored_hash   TEXT    NOT NULL DEFAULT '',
  schema_ok       BOOLEAN,
  status          TEXT    NOT NULL,
  ack_json        {{JSON}},
  receipt_tx      TEXT    NOT NULL DEFAULT '',
  dispute_tx      TEXT    NOT NULL DEFAULT '',
  lore_status     TEXT    NOT NULL DEFAULT '',
  received_at     BIGINT  NOT NULL
);

-- (G) chain
CREATE TABLE embassy_chain_tasks (
  task_id     TEXT    PRIMARY KEY,
  kind        TEXT    NOT NULL,
  ref_id      TEXT    NOT NULL,
  calldata    {{BLOB}},
  nonce       BIGINT,
  gas_limit   BIGINT,
  max_fee     TEXT    NOT NULL DEFAULT '',
  tx_hash     TEXT    NOT NULL DEFAULT '',
  attempts    INTEGER NOT NULL DEFAULT 0,
  status      TEXT    NOT NULL,
  error       TEXT    NOT NULL DEFAULT '',
  created_at  BIGINT  NOT NULL,
  version     BIGINT  NOT NULL DEFAULT 1,
  UNIQUE (kind, ref_id)
);

CREATE TABLE embassy_chain_events (
  chain_id     BIGINT  NOT NULL,
  tx_hash      TEXT    NOT NULL,
  log_index    INTEGER NOT NULL,
  block_number BIGINT  NOT NULL,
  contract     TEXT    NOT NULL,
  event_name   TEXT    NOT NULL,
  payload      {{JSON}} NOT NULL,
  processed_at BIGINT,
  PRIMARY KEY (chain_id, tx_hash, log_index)
);

CREATE TABLE embassy_chain_checkpoint (
  chain_id             BIGINT PRIMARY KEY,
  last_finalized_block BIGINT NOT NULL,
  updated_at           BIGINT NOT NULL
);

-- (H) audit — append-only; the chain anchor lives in its own table (ADR-K07)
CREATE TABLE embassy_audit_entries (
  idx            BIGINT  PRIMARY KEY,
  ts             BIGINT  NOT NULL,
  event_type     TEXT    NOT NULL,
  actor          TEXT    NOT NULL,
  payload_refs   {{JSON}} NOT NULL,
  payload_hash   TEXT    NOT NULL,
  prev_hash      TEXT    NOT NULL,
  entry_hash     TEXT    NOT NULL UNIQUE,
  format_version INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE embassy_audit_anchors (
  idx         BIGINT  PRIMARY KEY REFERENCES embassy_audit_entries(idx),
  head_hash   TEXT    NOT NULL,
  tx_hash     TEXT    NOT NULL,
  anchored_at BIGINT  NOT NULL
);

-- indexes (plan §4, NFR-P2)
CREATE INDEX embassy_report_agreements_status_idx ON embassy_report_agreements (status, valid_until);
CREATE INDEX embassy_reports_status_idx ON embassy_reports (status, created_at);
CREATE INDEX embassy_outbox_envelopes_due_idx ON embassy_outbox_envelopes (status, next_attempt_at);
CREATE INDEX embassy_chain_tasks_status_idx ON embassy_chain_tasks (status, created_at);
CREATE INDEX embassy_audit_entries_type_idx ON embassy_audit_entries (event_type, ts);
CREATE INDEX embassy_agent_runs_assignment_idx ON embassy_agent_runs (assignment_id, started_at);

-- append-only enforcement
-- @postgres
CREATE FUNCTION embassy_append_only() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION 'append-only: % on %', TG_OP, TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER embassy_audit_entries_append_only
  BEFORE UPDATE OR DELETE ON embassy_audit_entries
  FOR EACH ROW EXECUTE FUNCTION embassy_append_only();

CREATE TRIGGER embassy_audit_entries_no_truncate
  BEFORE TRUNCATE ON embassy_audit_entries
  FOR EACH STATEMENT EXECUTE FUNCTION embassy_append_only();

CREATE TRIGGER embassy_audit_anchors_append_only
  BEFORE UPDATE OR DELETE ON embassy_audit_anchors
  FOR EACH ROW EXECUTE FUNCTION embassy_append_only();
-- @end
-- @sqlite
CREATE TRIGGER embassy_audit_entries_no_update BEFORE UPDATE ON embassy_audit_entries
BEGIN
  SELECT RAISE(ABORT, 'append-only');
END;

CREATE TRIGGER embassy_audit_entries_no_delete BEFORE DELETE ON embassy_audit_entries
BEGIN
  SELECT RAISE(ABORT, 'append-only');
END;

CREATE TRIGGER embassy_audit_anchors_no_update BEFORE UPDATE ON embassy_audit_anchors
BEGIN
  SELECT RAISE(ABORT, 'append-only');
END;

CREATE TRIGGER embassy_audit_anchors_no_delete BEFORE DELETE ON embassy_audit_anchors
BEGIN
  SELECT RAISE(ABORT, 'append-only');
END;
-- @end
