ALTER TABLE mission_schedules ADD COLUMN workspace_id text
    REFERENCES platform_workspaces(id) ON DELETE RESTRICT;
