-- 0025_embassy_wallets: a signing wallet per Google account for Embassy
-- nodes, and a record of what it signed. authsvc's AutoMigrate may have added
-- these already.

-- @postgres
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS embassy_idempotency_key text DEFAULT '',
    ADD COLUMN IF NOT EXISTS embassy_wallet_id text DEFAULT '',
    ADD COLUMN IF NOT EXISTS embassy_wallet_address text DEFAULT '';
CREATE TABLE IF NOT EXISTS embassy_signatures (
    id bigserial PRIMARY KEY,
    wallet_address text,
    signer text,
    kind text,
    digest text,
    origin text,
    created_at timestamptz
);
CREATE INDEX IF NOT EXISTS idx_embassy_signatures_wallet_address ON embassy_signatures (wallet_address);
-- @end
