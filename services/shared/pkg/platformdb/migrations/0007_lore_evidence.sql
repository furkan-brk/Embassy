-- @postgres
CREATE TABLE IF NOT EXISTS public.lore_evidence (
    id bigserial PRIMARY KEY,
    owner_wallet text NOT NULL,
    digest character varying(64) NOT NULL,
    sources text NOT NULL,
    created_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS idx_lore_evidence_owner_wallet ON public.lore_evidence (owner_wallet);
-- @end
