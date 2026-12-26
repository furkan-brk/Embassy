-- 0002_mission_execution (C1, 2026-12-07): a mission run now executes.
-- user_missions.agent_id is the agent a run is sent to; mission_runs keeps
-- the run's status, the agent's reply and timing.
-- Columns match GORM AutoMigrate of models.UserMission / models.MissionRun.

-- @postgres
ALTER TABLE public.user_missions ADD COLUMN IF NOT EXISTS agent_id bigint;
CREATE INDEX IF NOT EXISTS idx_user_missions_agent_id ON public.user_missions USING btree (agent_id);

ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS status character varying(16);
ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS agent_id bigint;
ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS output text;
ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS model character varying(128);
ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS duration_ms bigint;
ALTER TABLE public.mission_runs ADD COLUMN IF NOT EXISTS finished_at timestamp with time zone;
CREATE INDEX IF NOT EXISTS idx_mission_runs_status ON public.mission_runs USING btree (status);
-- @end
