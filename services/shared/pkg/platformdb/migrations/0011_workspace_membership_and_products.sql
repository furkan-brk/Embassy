ALTER TABLE platform_workspaces ADD COLUMN name text NOT NULL DEFAULT '';
ALTER TABLE platform_workspaces ADD COLUMN kind text NOT NULL DEFAULT 'organization'
    CHECK (kind IN ('personal', 'organization'));
ALTER TABLE platform_workspaces ADD COLUMN personal_owner_wallet text
    CHECK (
        (kind = 'organization' AND personal_owner_wallet IS NULL)
        OR (kind = 'personal' AND personal_owner_wallet IS NOT NULL
            AND personal_owner_wallet <> '' AND personal_owner_wallet = lower(personal_owner_wallet))
    );
CREATE UNIQUE INDEX platform_workspaces_personal_owner_node
    ON platform_workspaces (node_id, personal_owner_wallet)
    WHERE personal_owner_wallet IS NOT NULL;

ALTER TABLE platform_workspace_members ADD COLUMN role text NOT NULL DEFAULT 'member'
    CHECK (role IN ('owner', 'admin', 'member', 'viewer'));

ALTER TABLE platform_workspace_products ADD COLUMN enabled boolean NOT NULL DEFAULT TRUE;

CREATE TABLE platform_workspace_member_products (
    workspace_id text NOT NULL,
    wallet text NOT NULL,
    product text NOT NULL,
    PRIMARY KEY (workspace_id, wallet, product),
    FOREIGN KEY (workspace_id, wallet) REFERENCES platform_workspace_members(workspace_id, wallet) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, product) REFERENCES platform_workspace_products(workspace_id, product) ON DELETE CASCADE
);

-- Preserve existing workspace-wide access as explicit member access.
INSERT INTO platform_workspace_member_products (workspace_id, wallet, product)
SELECT m.workspace_id, m.wallet, p.product
FROM platform_workspace_members m
JOIN platform_workspace_products p ON p.workspace_id = m.workspace_id;
