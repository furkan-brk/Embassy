CREATE TABLE platform_workspace_invitations (
    workspace_id text NOT NULL REFERENCES platform_workspaces(id) ON DELETE CASCADE,
    wallet text NOT NULL CHECK (wallet <> '' AND wallet = lower(wallet)),
    issuer_wallet text NOT NULL CHECK (issuer_wallet <> ''),
    role text NOT NULL CHECK (role IN ('member', 'viewer')),
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    PRIMARY KEY (workspace_id, wallet)
);
