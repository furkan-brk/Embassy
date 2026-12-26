-- @postgres
CREATE TABLE IF NOT EXISTS public.agent_instances (
    id bigserial PRIMARY KEY,
    owner_wallet text NOT NULL,
    agent_id bigint NOT NULL,
    original_revision bigint NOT NULL,
    original_prompt text NOT NULL,
    instructions text,
    revision_id bigint NOT NULL DEFAULT 1,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_instance_owner_version
    ON public.agent_instances (owner_wallet, agent_id, original_revision);
-- @end
