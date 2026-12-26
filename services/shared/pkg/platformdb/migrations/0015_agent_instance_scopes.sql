CREATE TABLE agent_published_revisions (
    agent_id bigint NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    prompt text NOT NULL,
    title text NOT NULL DEFAULT '',
    description text NOT NULL DEFAULT '',
    tools text NOT NULL DEFAULT '[]',
    PRIMARY KEY (agent_id, revision)
);

ALTER TABLE agent_instances
    ADD COLUMN workspace_id text NOT NULL DEFAULT '',
    ADD COLUMN published_revision bigint,
    ADD CONSTRAINT agent_instance_published_revision_matches
        CHECK (published_revision IS NULL OR published_revision = original_revision),
    ADD FOREIGN KEY (agent_id, published_revision)
        REFERENCES agent_published_revisions(agent_id, revision) ON DELETE RESTRICT;

DROP INDEX idx_instance_owner_version;
CREATE UNIQUE INDEX idx_instance_owner_version
    ON agent_instances (owner_wallet, workspace_id, agent_id, original_revision);
