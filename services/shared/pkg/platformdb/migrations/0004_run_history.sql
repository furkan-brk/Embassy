-- Immutable run facts and transactional receipts. Do not backfill outcomes
-- from legacy credit estimates or from the mere existence of a transcript.
-- @postgres
CREATE TABLE IF NOT EXISTS public.run_events (
    id bigserial PRIMARY KEY,
    schema_version bigint NOT NULL,
    event_id character varying(64) NOT NULL,
    run_id character varying(96) NOT NULL,
    call_id character varying(96),
    parent_call_id character varying(96),
    operation_id character varying(64),
    actor_ref character varying(80),
    source_ref character varying(128),
    kind character varying(32) NOT NULL,
    status character varying(32) NOT NULL,
    attempt bigint,
    duration_ms bigint,
    created_at timestamp with time zone
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_run_events_event_id ON public.run_events (event_id);
CREATE INDEX IF NOT EXISTS idx_run_events_run_id ON public.run_events (run_id);
CREATE INDEX IF NOT EXISTS idx_run_events_operation_id ON public.run_events (operation_id);
CREATE TABLE IF NOT EXISTS public.operation_receipts (
    operation_id character varying(64) PRIMARY KEY,
    digest character varying(64) NOT NULL,
    created_at timestamp with time zone
);
-- @end
