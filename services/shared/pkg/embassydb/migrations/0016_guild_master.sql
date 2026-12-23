-- Guild Master conversations on the node. Every row belongs to one wallet and
-- is never shared with the platform or a peer. Ids are random 52-bit numbers
-- made by the node (JSON-safe), so backups need no sequence to restore.
CREATE TABLE IF NOT EXISTS embassy_gm_projects (
 id BIGINT NOT NULL PRIMARY KEY,
 wallet TEXT NOT NULL,
 name TEXT NOT NULL,
 description TEXT NOT NULL DEFAULT '',
 created_at BIGINT NOT NULL,
 updated_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_embassy_gm_projects_wallet ON embassy_gm_projects (wallet);

CREATE TABLE IF NOT EXISTS embassy_gm_sessions (
 id BIGINT NOT NULL PRIMARY KEY,
 wallet TEXT NOT NULL,
 project_id BIGINT,
 title TEXT NOT NULL,
 problem TEXT NOT NULL,
 pinned BOOLEAN NOT NULL DEFAULT FALSE,
 suggestion TEXT NOT NULL DEFAULT '',
 created_at BIGINT NOT NULL,
 updated_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_embassy_gm_sessions_wallet ON embassy_gm_sessions (wallet, updated_at);

CREATE TABLE IF NOT EXISTS embassy_gm_messages (
 session_id BIGINT NOT NULL,
 seq BIGINT NOT NULL,
 role TEXT NOT NULL,
 agent_title TEXT NOT NULL DEFAULT '',
 content TEXT NOT NULL,
 sent_at BIGINT NOT NULL,
 PRIMARY KEY (session_id, seq)
);
