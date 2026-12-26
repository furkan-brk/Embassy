ALTER TABLE workflow_executions
    ADD COLUMN instance_workspace_id text NOT NULL DEFAULT '',
    ADD COLUMN instance_execution boolean NOT NULL DEFAULT FALSE;

ALTER TABLE mission_runs
    ADD COLUMN instance_workspace_id text NOT NULL DEFAULT '';
