ALTER TABLE platform_workspaces ADD COLUMN setup_product text NOT NULL DEFAULT ''
    CHECK (setup_product IN ('', 'agent-tale', 'finter', 'embassy'));
