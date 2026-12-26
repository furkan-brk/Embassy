-- @postgres
CREATE TABLE IF NOT EXISTS public.party_runs (
    id bigserial PRIMARY KEY,
    owner_wallet text NOT NULL,
    scope character varying(64) NOT NULL,
    kind character varying(16) NOT NULL,
    status character varying(24) NOT NULL,
    snapshot text NOT NULL,
    digest character varying(64) NOT NULL,
    request_key character varying(64) NOT NULL,
    result text,
    approved_at timestamp with time zone,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS idx_party_runs_owner_wallet ON public.party_runs (owner_wallet);
CREATE UNIQUE INDEX IF NOT EXISTS idx_party_runs_request_key ON public.party_runs (request_key);
CREATE INDEX IF NOT EXISTS idx_party_queue ON public.party_runs (status, scope);
-- @end
