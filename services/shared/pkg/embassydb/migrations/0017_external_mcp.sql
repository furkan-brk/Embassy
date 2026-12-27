-- Device secrets never leave the client except as TLS bearer credentials.
CREATE TABLE IF NOT EXISTS embassy_mcp_devices (
 id TEXT PRIMARY KEY,
 node TEXT NOT NULL,
 client TEXT NOT NULL,
 wallet TEXT NOT NULL DEFAULT '',
 secret_hash TEXT NOT NULL UNIQUE,
 challenge TEXT NOT NULL DEFAULT '',
 challenge_until BIGINT NOT NULL DEFAULT 0,
 remember_until BIGINT NOT NULL DEFAULT 0,
 access_until BIGINT NOT NULL DEFAULT 0,
 last_used BIGINT NOT NULL DEFAULT 0,
 grants TEXT NOT NULL DEFAULT '[]'
);
CREATE INDEX IF NOT EXISTS idx_mcp_devices_wallet ON embassy_mcp_devices(node,wallet);

CREATE TABLE IF NOT EXISTS embassy_mcp_operations (
 id TEXT PRIMARY KEY,
 device TEXT NOT NULL,
 wallet TEXT NOT NULL,
 action TEXT NOT NULL,
 state TEXT NOT NULL,
 expires BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mcp_operations_expiry ON embassy_mcp_operations(expires);
