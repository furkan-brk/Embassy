-- @postgres
-- 06-lore §6.4–6.6: provenance, Wiki/Skill version history, Party branch
-- reports, Lore scope and the source trace of synthesized Wiki pages.
ALTER TABLE public.lore ADD COLUMN IF NOT EXISTS scope_kind character varying(16);
ALTER TABLE public.lore ADD COLUMN IF NOT EXISTS scope_ref character varying(120);
CREATE INDEX IF NOT EXISTS idx_lore_scope_kind ON public.lore (scope_kind);
CREATE INDEX IF NOT EXISTS idx_lore_scope_ref ON public.lore (scope_ref);
ALTER TABLE public.lore_wiki_pages ADD COLUMN IF NOT EXISTS source_refs text DEFAULT '[]';

CREATE TABLE IF NOT EXISTS public.lore_provenance (
    id bigserial PRIMARY KEY,
    lore_id bigint NOT NULL,
    channel character varying(16) NOT NULL,
    record_id bigint NOT NULL,
    project_id bigint,
    plan_version character varying(32),
    root_run_id character varying(80),
    parent_run_id character varying(80),
    branch_id character varying(80),
    task character varying(200),
    agent_id bigint,
    agent_revision bigint,
    instance_id bigint,
    environment character varying(16),
    outcome character varying(16),
    source character varying(16),
    observed_at timestamp with time zone,
    created_by character varying(64),
    created_at timestamp with time zone
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_lore_prov_record ON public.lore_provenance (lore_id, channel, record_id);
CREATE INDEX IF NOT EXISTS idx_lore_provenance_project_id ON public.lore_provenance (project_id);
CREATE INDEX IF NOT EXISTS idx_lore_provenance_root_run_id ON public.lore_provenance (root_run_id);
CREATE INDEX IF NOT EXISTS idx_lore_provenance_branch_id ON public.lore_provenance (branch_id);
CREATE INDEX IF NOT EXISTS idx_lore_provenance_instance_id ON public.lore_provenance (instance_id);
CREATE INDEX IF NOT EXISTS idx_lore_provenance_environment ON public.lore_provenance (environment);

CREATE TABLE IF NOT EXISTS public.lore_record_versions (
    id bigserial PRIMARY KEY,
    lore_id bigint NOT NULL,
    kind character varying(8) NOT NULL,
    record_id bigint NOT NULL,
    version bigint NOT NULL,
    title character varying(200),
    body text,
    approval_status character varying(16),
    source_refs text DEFAULT '[]',
    change character varying(32),
    author_wallet character varying(64),
    created_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS idx_lore_version_record ON public.lore_record_versions (lore_id, kind, record_id);

CREATE TABLE IF NOT EXISTS public.lore_branch_reports (
    id bigserial PRIMARY KEY,
    lore_id bigint NOT NULL,
    root_run_id character varying(80) NOT NULL,
    parent_run_id character varying(80),
    branch_id character varying(80) NOT NULL,
    task character varying(200),
    summary text NOT NULL,
    evidence text DEFAULT '[]',
    gaps text DEFAULT '[]',
    conflicts text DEFAULT '[]',
    author_wallet character varying(64) NOT NULL,
    created_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS idx_lore_branch_report ON public.lore_branch_reports (lore_id, root_run_id);
-- @end
