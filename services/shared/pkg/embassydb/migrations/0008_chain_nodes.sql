-- F-FED-11 — node directory read model.
--
-- EmbassyRegistry has no listing call, so the directory is built from its
-- finalized events (NodeRegistered / NodeKeyRotated / NodeUpdated /
-- NodeDeregistered) by the chaintq Projector. Frozen state stays in
-- embassy_chain_node_owners (0002); the directory joins both.
--   enc_pub_key   X25519 key (hex, no 0x) of key_version
--   compromised   the last rotation was flagged compromised
--   active        FALSE after NodeDeregistered (a new NodeRegistered sets it
--                 again)
--   block_number / log_index: ordering guard, like every projected row.

CREATE TABLE embassy_chain_nodes (
  node_addr      TEXT    PRIMARY KEY,
  enc_pub_key    TEXT    NOT NULL DEFAULT '',
  key_version    INTEGER NOT NULL DEFAULT 0,
  compromised    BOOLEAN NOT NULL DEFAULT FALSE,
  blob_endpoint  TEXT    NOT NULL DEFAULT '',
  display_name   TEXT    NOT NULL DEFAULT '',
  active         BOOLEAN NOT NULL DEFAULT TRUE,
  registered_tx  TEXT    NOT NULL DEFAULT '',
  block_number   BIGINT  NOT NULL,
  log_index      INTEGER NOT NULL
);

CREATE INDEX embassy_chain_nodes_active ON embassy_chain_nodes (active);
