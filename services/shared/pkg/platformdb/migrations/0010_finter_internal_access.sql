-- Provisioned locally until Workspace and signed license management own these grants.
CREATE TABLE platform_workspaces (
    id text PRIMARY KEY CHECK (id <> ''),
    node_id text NOT NULL CHECK (node_id <> '')
);

CREATE TABLE platform_workspace_members (
    workspace_id text NOT NULL REFERENCES platform_workspaces(id) ON DELETE CASCADE,
    wallet text NOT NULL CHECK (wallet <> '' AND wallet = lower(wallet)),
    PRIMARY KEY (workspace_id, wallet)
);

-- Business IDs belong to Finter's database. Each local business can have one owner workspace.
CREATE TABLE platform_finter_business_workspaces (
    business_id bigint PRIMARY KEY CHECK (business_id > 0),
    workspace_id text NOT NULL REFERENCES platform_workspaces(id) ON DELETE CASCADE
);

CREATE TABLE platform_workspace_products (
    workspace_id text NOT NULL REFERENCES platform_workspaces(id) ON DELETE CASCADE,
    product text NOT NULL CHECK (product <> ''),
    PRIMARY KEY (workspace_id, product)
);

CREATE TABLE platform_node_product_rights (
    node_id text NOT NULL CHECK (node_id <> ''),
    product text NOT NULL CHECK (product <> ''),
    expires_at timestamptz,
    PRIMARY KEY (node_id, product)
);
