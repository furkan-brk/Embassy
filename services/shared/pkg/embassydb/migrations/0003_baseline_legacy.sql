-- F-STO-01 baseline — the 12 Embassy tables that predate embassydb and were
-- created by GORM AutoMigrate (models.Embassy*). This file is their exact
-- AutoMigrate DDL (dumped from Postgres 16 and sqlite, 25 Kas 2026), written
-- with IF NOT EXISTS so it is the "baseline adoption" step: a database that
-- already has them (every node deployed so far) is left untouched, a new one
-- gets them from SQL. From this version on SQL owns them; embassyjobs and
-- chainworker no longer AutoMigrate them. TestBaselineMatchesGORM fails if a
-- model changes without a new migration. The optimistic-concurrency
-- columns of embassy_jobs (version) and embassy_links (row_version) are
-- included; 0004 adds them to databases that predate this file.
--
-- Mapping to plan §4 (0001) — these are the federation job/link tables, which
-- the plan does not model; they stay next to the plan tables:
--   embassy_links / embassy_scope_lists / embassy_link_scopes  link mirror + scope dictionary (E9 #18)
--   embassy_jobs / embassy_job_events / embassy_blobs          cross-node jobs (E9 #17)
--   embassy_node_keys / embassy_node_ops                       X25519 key history, registry ops (E9 #20)
--   embassy_tool_policies / embassy_blob_sig_useds / embassy_rate_buckets  inbound policy, replay, rate limits (E9 #19)
--   embassy_audits                                             legacy job audit (replaced by embassy_audit_entries, F-STO-06)

-- @postgres
CREATE TABLE IF NOT EXISTS embassy_audits (
  id bigserial PRIMARY KEY,
  at timestamp with time zone NOT NULL,
  actor character varying(42) NOT NULL,
  action character varying(32) NOT NULL,
  job_row bigint,
  job_id character varying(80),
  peer character varying(42),
  result character varying(64) NOT NULL,
  detail character varying(600)
);

CREATE TABLE IF NOT EXISTS embassy_blob_sig_useds (
  sig_hash character varying(64) NOT NULL,
  expires_at timestamp with time zone NOT NULL,
  PRIMARY KEY (sig_hash)
);

CREATE TABLE IF NOT EXISTS embassy_blobs (
  blob_id character varying(64) NOT NULL,
  kind smallint NOT NULL,
  hash character varying(64) NOT NULL,
  size bigint NOT NULL,
  job_id character varying(80),
  terminal_at timestamp with time zone,
  created_at timestamp with time zone,
  PRIMARY KEY (blob_id)
);

CREATE TABLE IF NOT EXISTS embassy_job_events (
  id bigserial PRIMARY KEY,
  kind character varying(16) NOT NULL,
  job_id character varying(80) NOT NULL,
  from_node character varying(42) NOT NULL,
  to_node character varying(42) NOT NULL,
  link_version bigint,
  to_key_version bigint,
  payload_hash character varying(64),
  payload_blob character varying(64),
  payload_size bigint,
  reason_code smallint,
  result_hash character varying(64),
  result_blob character varying(64),
  result_size bigint,
  ok boolean,
  tx_hash character varying(66) NOT NULL,
  log_index bigint NOT NULL,
  block bigint,
  created_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_jobs (
  id bigserial PRIMARY KEY,
  direction character varying(3) NOT NULL,
  job_id character varying(80),
  peer character varying(42) NOT NULL,
  state character varying(24) NOT NULL,
  chain_state character varying(16),
  tool character varying(255),
  link_version bigint,
  to_key_version bigint,
  reason_code smallint,
  payload_blob_id character varying(64),
  payload_hash character varying(64),
  payload_size bigint,
  result_blob_id character varying(64),
  result_hash character varying(64),
  result_size bigint,
  result_ok boolean,
  inbound_blob_key character varying(120),
  request_nonce character varying(64),
  workflow_id character varying(128),
  create_tx_hash character varying(66),
  requester_wallet character varying(42),
  error character varying(255),
  decided_by character varying(42),
  admitted_at timestamp with time zone,
  content_enc text,
  content_key_enc text,
  content_expires_at timestamp with time zone,
  shredded_at timestamp with time zone,
  terminal_at timestamp with time zone,
  version bigint DEFAULT 1 NOT NULL,
  created_at timestamp with time zone,
  updated_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_link_scopes (
  id bigserial PRIMARY KEY,
  from_node character varying(42) NOT NULL,
  to_node character varying(42) NOT NULL,
  link_version bigint NOT NULL,
  kind character varying(8) NOT NULL,
  tools_json text NOT NULL,
  scope_hash character varying(64) NOT NULL,
  created_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_links (
  id bigserial PRIMARY KEY,
  from_node character varying(42) NOT NULL,
  to_node character varying(42) NOT NULL,
  state character varying(16) NOT NULL,
  pending character varying(16) NOT NULL,
  version bigint,
  pending_scope_hash character varying(64),
  agreed_scope_hash character varying(64),
  grant_scope_hash character varying(64),
  revoked_at_version bigint,
  last_block bigint,
  last_tx character varying(66),
  last_log bigint,
  row_version bigint DEFAULT 1 NOT NULL,
  created_at timestamp with time zone,
  updated_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_node_keys (
  version bigint NOT NULL,
  enc_pub_key character varying(66) NOT NULL,
  sealed_priv text,
  state character varying(16) NOT NULL,
  compromised boolean,
  rotated_at timestamp with time zone,
  created_at timestamp with time zone,
  updated_at timestamp with time zone,
  PRIMARY KEY (version)
);

CREATE TABLE IF NOT EXISTS embassy_node_ops (
  id bigserial PRIMARY KEY,
  op character varying(32) NOT NULL,
  operator character varying(64),
  key_version bigint,
  tx_hash character varying(80),
  status character varying(16) NOT NULL,
  error_type character varying(64),
  created_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_rate_buckets (
  key character varying(120) NOT NULL,
  count bigint NOT NULL,
  expires_at timestamp with time zone NOT NULL,
  PRIMARY KEY (key)
);

CREATE TABLE IF NOT EXISTS embassy_scope_lists (
  id bigserial PRIMARY KEY,
  from_node character varying(42) NOT NULL,
  to_node character varying(42) NOT NULL,
  scope_hash character varying(64) NOT NULL,
  tools_json text NOT NULL,
  created_at timestamp with time zone
);

CREATE TABLE IF NOT EXISTS embassy_tool_policies (
  id bigserial PRIMARY KEY,
  peer character varying(42) NOT NULL,
  tool character varying(255) NOT NULL,
  mode character varying(8) NOT NULL,
  updated_by character varying(42),
  created_at timestamp with time zone,
  updated_at timestamp with time zone
);

CREATE INDEX IF NOT EXISTS idx_embassy_audits_action ON embassy_audits (action);

CREATE INDEX IF NOT EXISTS idx_embassy_audits_at ON embassy_audits (at);

CREATE INDEX IF NOT EXISTS idx_embassy_audits_job_id ON embassy_audits (job_id);

CREATE INDEX IF NOT EXISTS idx_embassy_audits_peer ON embassy_audits (peer);

CREATE INDEX IF NOT EXISTS idx_embassy_blob_sig_useds_expires_at ON embassy_blob_sig_useds (expires_at);

CREATE INDEX IF NOT EXISTS idx_embassy_blobs_created_at ON embassy_blobs (created_at);

CREATE INDEX IF NOT EXISTS idx_embassy_blobs_job_id ON embassy_blobs (job_id);

CREATE INDEX IF NOT EXISTS idx_embassy_blobs_terminal_at ON embassy_blobs (terminal_at);

CREATE INDEX IF NOT EXISTS idx_embassy_job_events_job_id ON embassy_job_events (job_id);

CREATE INDEX IF NOT EXISTS idx_embassy_job_events_tx_hash ON embassy_job_events (tx_hash);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_admitted_at ON embassy_jobs (admitted_at);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_content_expires_at ON embassy_jobs (content_expires_at);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_direction ON embassy_jobs (direction);

CREATE UNIQUE INDEX IF NOT EXISTS idx_embassy_jobs_inbound_blob_key ON embassy_jobs (inbound_blob_key);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_peer ON embassy_jobs (peer);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_requester_wallet ON embassy_jobs (requester_wallet);

CREATE INDEX IF NOT EXISTS idx_embassy_jobs_state ON embassy_jobs (state);

CREATE INDEX IF NOT EXISTS idx_embassy_node_ops_created_at ON embassy_node_ops (created_at);

CREATE INDEX IF NOT EXISTS idx_embassy_node_ops_op ON embassy_node_ops (op);

CREATE INDEX IF NOT EXISTS idx_embassy_rate_buckets_expires_at ON embassy_rate_buckets (expires_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_job_dir_id ON embassy_jobs (direction, job_id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_job_event ON embassy_job_events (tx_hash, log_index);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_link ON embassy_links (from_node, to_node);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_link_scope ON embassy_link_scopes (from_node, to_node, link_version, kind);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_scope_list ON embassy_scope_lists (from_node, to_node, scope_hash);

CREATE UNIQUE INDEX IF NOT EXISTS uq_embassy_tool_policy ON embassy_tool_policies (peer, tool);
-- @end

-- @sqlite
CREATE TABLE IF NOT EXISTS `embassy_audits` (`id` integer PRIMARY KEY AUTOINCREMENT,`at` datetime NOT NULL,`actor` text NOT NULL,`action` text NOT NULL,`job_row` integer,`job_id` text,`peer` text,`result` text NOT NULL,`detail` text);
CREATE TABLE IF NOT EXISTS `embassy_blob_sig_useds` (`sig_hash` text,`expires_at` datetime NOT NULL,PRIMARY KEY (`sig_hash`));
CREATE TABLE IF NOT EXISTS `embassy_blobs` (`blob_id` text,`kind` integer NOT NULL,`hash` text NOT NULL,`size` integer NOT NULL,`job_id` text,`terminal_at` datetime,`created_at` datetime,PRIMARY KEY (`blob_id`));
CREATE TABLE IF NOT EXISTS `embassy_job_events` (`id` integer PRIMARY KEY AUTOINCREMENT,`kind` text NOT NULL,`job_id` text NOT NULL,`from_node` text NOT NULL,`to_node` text NOT NULL,`link_version` integer,`to_key_version` integer,`payload_hash` text,`payload_blob` text,`payload_size` integer,`reason_code` integer,`result_hash` text,`result_blob` text,`result_size` integer,`ok` numeric,`tx_hash` text NOT NULL,`log_index` integer NOT NULL,`block` integer,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_jobs` (`id` integer PRIMARY KEY AUTOINCREMENT,`direction` text NOT NULL,`job_id` text,`peer` text NOT NULL,`state` text NOT NULL,`chain_state` text,`tool` text,`link_version` integer,`to_key_version` integer,`reason_code` integer,`payload_blob_id` text,`payload_hash` text,`payload_size` integer,`result_blob_id` text,`result_hash` text,`result_size` integer,`result_ok` numeric,`inbound_blob_key` text,`request_nonce` text,`workflow_id` text,`create_tx_hash` text,`requester_wallet` text,`error` text,`decided_by` text,`admitted_at` datetime,`content_enc` text,`content_key_enc` text,`content_expires_at` datetime,`shredded_at` datetime,`terminal_at` datetime,`version` integer NOT NULL DEFAULT 1,`created_at` datetime,`updated_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_link_scopes` (`id` integer PRIMARY KEY AUTOINCREMENT,`from_node` text NOT NULL,`to_node` text NOT NULL,`link_version` integer NOT NULL,`kind` text NOT NULL,`tools_json` text NOT NULL,`scope_hash` text NOT NULL,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_links` (`id` integer PRIMARY KEY AUTOINCREMENT,`from_node` text NOT NULL,`to_node` text NOT NULL,`state` text NOT NULL,`pending` text NOT NULL,`version` integer,`pending_scope_hash` text,`agreed_scope_hash` text,`grant_scope_hash` text,`revoked_at_version` integer,`last_block` integer,`last_tx` text,`last_log` integer,`row_version` integer NOT NULL DEFAULT 1,`created_at` datetime,`updated_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_node_keys` (`version` integer,`enc_pub_key` text NOT NULL,`sealed_priv` text,`state` text NOT NULL,`compromised` numeric,`rotated_at` datetime,`created_at` datetime,`updated_at` datetime,PRIMARY KEY (`version`));
CREATE TABLE IF NOT EXISTS `embassy_node_ops` (`id` integer PRIMARY KEY AUTOINCREMENT,`op` text NOT NULL,`operator` text,`key_version` integer,`tx_hash` text,`status` text NOT NULL,`error_type` text,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_rate_buckets` (`key` text,`count` integer NOT NULL,`expires_at` datetime NOT NULL,PRIMARY KEY (`key`));
CREATE TABLE IF NOT EXISTS `embassy_scope_lists` (`id` integer PRIMARY KEY AUTOINCREMENT,`from_node` text NOT NULL,`to_node` text NOT NULL,`scope_hash` text NOT NULL,`tools_json` text NOT NULL,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `embassy_tool_policies` (`id` integer PRIMARY KEY AUTOINCREMENT,`peer` text NOT NULL,`tool` text NOT NULL,`mode` text NOT NULL,`updated_by` text,`created_at` datetime,`updated_at` datetime);
CREATE INDEX IF NOT EXISTS `idx_embassy_audits_action` ON `embassy_audits`(`action`);
CREATE INDEX IF NOT EXISTS `idx_embassy_audits_at` ON `embassy_audits`(`at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_audits_job_id` ON `embassy_audits`(`job_id`);
CREATE INDEX IF NOT EXISTS `idx_embassy_audits_peer` ON `embassy_audits`(`peer`);
CREATE INDEX IF NOT EXISTS `idx_embassy_blob_sig_useds_expires_at` ON `embassy_blob_sig_useds`(`expires_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_blobs_created_at` ON `embassy_blobs`(`created_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_blobs_job_id` ON `embassy_blobs`(`job_id`);
CREATE INDEX IF NOT EXISTS `idx_embassy_blobs_terminal_at` ON `embassy_blobs`(`terminal_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_job_events_job_id` ON `embassy_job_events`(`job_id`);
CREATE INDEX IF NOT EXISTS `idx_embassy_job_events_tx_hash` ON `embassy_job_events`(`tx_hash`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_admitted_at` ON `embassy_jobs`(`admitted_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_content_expires_at` ON `embassy_jobs`(`content_expires_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_direction` ON `embassy_jobs`(`direction`);
CREATE UNIQUE INDEX IF NOT EXISTS `idx_embassy_jobs_inbound_blob_key` ON `embassy_jobs`(`inbound_blob_key`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_peer` ON `embassy_jobs`(`peer`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_requester_wallet` ON `embassy_jobs`(`requester_wallet`);
CREATE INDEX IF NOT EXISTS `idx_embassy_jobs_state` ON `embassy_jobs`(`state`);
CREATE INDEX IF NOT EXISTS `idx_embassy_node_ops_created_at` ON `embassy_node_ops`(`created_at`);
CREATE INDEX IF NOT EXISTS `idx_embassy_node_ops_op` ON `embassy_node_ops`(`op`);
CREATE INDEX IF NOT EXISTS `idx_embassy_rate_buckets_expires_at` ON `embassy_rate_buckets`(`expires_at`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_job_dir_id` ON `embassy_jobs`(`direction`,`job_id`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_job_event` ON `embassy_job_events`(`tx_hash`,`log_index`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_link` ON `embassy_links`(`from_node`,`to_node`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_link_scope` ON `embassy_link_scopes`(`from_node`,`to_node`,`link_version`,`kind`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_scope_list` ON `embassy_scope_lists`(`from_node`,`to_node`,`scope_hash`);
CREATE UNIQUE INDEX IF NOT EXISTS `uq_embassy_tool_policy` ON `embassy_tool_policies`(`peer`,`tool`);
-- @end
