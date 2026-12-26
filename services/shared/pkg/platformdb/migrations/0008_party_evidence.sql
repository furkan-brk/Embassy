-- @postgres
ALTER TABLE public.party_runs ADD COLUMN IF NOT EXISTS evidence_id bigint;
CREATE INDEX IF NOT EXISTS idx_party_runs_evidence_id ON public.party_runs (evidence_id);
-- @end
