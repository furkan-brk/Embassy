ALTER TABLE user_missions
    ADD COLUMN instance_id bigint NOT NULL DEFAULT 0,
    ADD COLUMN instance_revision bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT mission_instance_pin CHECK (
        (instance_id = 0 AND instance_revision = 0) OR
        (instance_id > 0 AND instance_revision > 0 AND agent_id IS NOT NULL)
    );
ALTER TABLE mission_runs
    ADD COLUMN instance_id bigint NOT NULL DEFAULT 0,
    ADD COLUMN instance_revision bigint NOT NULL DEFAULT 0;
