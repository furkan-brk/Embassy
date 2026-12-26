-- 0001_baseline: the platform schema as GORM AutoMigrate built it on
-- 2026-12-07 (every service's migrate.go plus the outbox and chain listener
-- tables), captured with pg_dump --schema-only from an empty Postgres 16.
--
-- New databases: `migrate up` runs this file. Databases AutoMigrate already
-- built: `migrate stamp 1` records it without running it.
-- Never edit this file after it ships (checksummed); add 0002_... instead.
-- Postgres only: unit tests build their schema with testutil.NewTestDB.

-- @postgres
CREATE TABLE public.achievements (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    type character varying(32) NOT NULL,
    earned_at timestamp with time zone
);

CREATE SEQUENCE public.achievements_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.achievements_id_seq OWNED BY public.achievements.id;

CREATE TABLE public.agent_lore_bindings (
    id bigint NOT NULL,
    agent_id bigint NOT NULL,
    lore_id bigint NOT NULL,
    wallet character varying(64),
    mode text DEFAULT 'auto'::text,
    priority bigint DEFAULT 0,
    top_k bigint DEFAULT 5,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.agent_lore_bindings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agent_lore_bindings_id_seq OWNED BY public.agent_lore_bindings.id;

CREATE TABLE public.agent_ratings (
    id bigint NOT NULL,
    agent_id bigint NOT NULL,
    wallet text NOT NULL,
    rating bigint NOT NULL,
    comment text,
    helpful bigint DEFAULT 0 NOT NULL,
    hidden boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.agent_ratings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agent_ratings_id_seq OWNED BY public.agent_ratings.id;

CREATE TABLE public.agent_tool_set_grants (
    id bigint NOT NULL,
    owner_wallet character varying(64) NOT NULL,
    agent_id bigint NOT NULL,
    tool_set_id bigint NOT NULL,
    tool_set_slug character varying(80),
    enabled_tools text,
    enabled boolean DEFAULT true,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.agent_tool_set_grants_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agent_tool_set_grants_id_seq OWNED BY public.agent_tool_set_grants.id;

CREATE TABLE public.agent_use_logs (
    id bigint NOT NULL,
    agent_id bigint NOT NULL,
    wallet text,
    ip_hash text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.agent_use_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agent_use_logs_id_seq OWNED BY public.agent_use_logs.id;

CREATE TABLE public.agent_versions (
    id bigint NOT NULL,
    agent_id bigint NOT NULL,
    version bigint NOT NULL,
    fields_json text NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.agent_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agent_versions_id_seq OWNED BY public.agent_versions.id;

CREATE TABLE public.agents (
    id bigint NOT NULL,
    title text NOT NULL,
    description text,
    prompt text NOT NULL,
    category text,
    creator_wallet text,
    character_type text,
    subclass text,
    character_data jsonb DEFAULT '{}'::jsonb NOT NULL,
    rarity text DEFAULT 'common'::text,
    tags text[],
    generated_image text,
    image_url text,
    use_count bigint DEFAULT 0,
    save_count bigint DEFAULT 0,
    price numeric DEFAULT 0,
    prompt_score bigint DEFAULT 0,
    service_description text,
    card_version text DEFAULT '1.0'::text,
    last_image_regen timestamp with time zone,
    domain text,
    role_family text,
    capabilities text[],
    tools text[],
    accent_color text,
    gradient_end text,
    emoji text,
    image_status text DEFAULT 'pending'::text,
    fork_parent_id bigint,
    fork_number bigint DEFAULT 0,
    slug text,
    source_repo text,
    source_url text,
    policy_version text,
    deck_id text DEFAULT 'sigil'::text,
    image_aspect text DEFAULT '1:1'::text,
    image_seed bigint,
    chain_status text,
    chain_tx_hash text,
    content_hash text,
    image_hash text,
    revision_id bigint DEFAULT 1,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.agents_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.agents_id_seq OWNED BY public.agents.id;

CREATE TABLE public.ai_configurations (
    id bigint NOT NULL,
    slot character varying(64),
    capability character varying(16),
    provider character varying(32),
    enc_key text,
    key_masked character varying(64),
    base_url text,
    model character varying(128),
    available_models text DEFAULT '[]'::text,
    is_active boolean DEFAULT true,
    updated_by character varying(64),
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.ai_configurations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.ai_configurations_id_seq OWNED BY public.ai_configurations.id;

CREATE TABLE public.api_keys (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    name character varying(100),
    key_hash character varying(200) NOT NULL,
    prefix character varying(32),
    scopes character varying(500),
    last_used_at timestamp with time zone,
    revoked_at timestamp with time zone,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.api_keys_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.api_keys_id_seq OWNED BY public.api_keys.id;

CREATE TABLE public.base_assignments (
    id bigint NOT NULL,
    owner_wallet character varying(64) NOT NULL,
    base_id bigint NOT NULL,
    agent_id bigint NOT NULL,
    agent_title character varying(255),
    prompt_snapshot text NOT NULL,
    prompt_version bigint DEFAULT 1,
    max_turns bigint DEFAULT 5,
    schedule character varying(64),
    enabled boolean DEFAULT true,
    last_synced_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.base_assignments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.base_assignments_id_seq OWNED BY public.base_assignments.id;

CREATE TABLE public.base_reports (
    id bigint NOT NULL,
    owner_wallet character varying(64) NOT NULL,
    base_id bigint NOT NULL,
    report_uid character varying(64) NOT NULL,
    assignment_id bigint,
    agent_id bigint,
    prompt_version bigint,
    status character varying(16),
    summary text,
    output_json text,
    tool_calls_json text,
    provider character varying(32),
    model character varying(64),
    approved_by character varying(128),
    approved_at timestamp with time zone,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    received_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.base_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.base_reports_id_seq OWNED BY public.base_reports.id;

CREATE TABLE public.case_runs (
    id bigint NOT NULL,
    owner_wallet character varying(64) NOT NULL,
    base_ids text NOT NULL,
    case_no bigint NOT NULL,
    status character varying(32) DEFAULT 'pending'::character varying,
    input_json text,
    output_json text,
    credits_spent bigint DEFAULT 0,
    attest_hash character varying(64),
    attest_tx character varying(80),
    attested_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.case_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.case_runs_id_seq OWNED BY public.case_runs.id;

CREATE TABLE public.chain_checkpoints (
    name character varying(64) NOT NULL,
    next_block bigint NOT NULL,
    updated_at timestamp with time zone
);

CREATE TABLE public.chain_event_seens (
    id bigint NOT NULL,
    listener character varying(64) NOT NULL,
    tx_hash character varying(66) NOT NULL,
    log_index bigint NOT NULL,
    block_number bigint NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.chain_event_seens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chain_event_seens_id_seq OWNED BY public.chain_event_seens.id;

CREATE TABLE public.chat_sessions (
    id bigint NOT NULL,
    session_id character varying(80) NOT NULL,
    wallet character varying(64) NOT NULL,
    agent_id bigint,
    surface character varying(16),
    title text,
    lore_id bigint,
    closed_at timestamp with time zone,
    messages_json text DEFAULT '[]'::text,
    message_count bigint DEFAULT 0,
    distilled_through bigint DEFAULT 0,
    last_active_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.chat_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.chat_sessions_id_seq OWNED BY public.chat_sessions.id;

CREATE TABLE public.connectors (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    name character varying(100),
    base_url character varying(500),
    targets text,
    token_hash character varying(200) NOT NULL,
    prefix character varying(32),
    last_used_at timestamp with time zone,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.connectors_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.connectors_id_seq OWNED BY public.connectors.id;

CREATE TABLE public.credit_ledger_entries (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    delta bigint NOT NULL,
    balance_after bigint NOT NULL,
    action_type character varying(64) NOT NULL,
    node_ref character varying(128),
    cost_breakdown text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.credit_ledger_entries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.credit_ledger_entries_id_seq OWNED BY public.credit_ledger_entries.id;

CREATE TABLE public.credit_transactions (
    id bigint NOT NULL,
    wallet text NOT NULL,
    type text NOT NULL,
    amount bigint NOT NULL,
    agent_id bigint,
    tx_hash text,
    action character varying(32),
    metadata text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.credit_transactions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.credit_transactions_id_seq OWNED BY public.credit_transactions.id;

CREATE TABLE public.foreign_credentials (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    name character varying(64) NOT NULL,
    value_enc text NOT NULL,
    value_masked character varying(32),
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.foreign_credentials_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.foreign_credentials_id_seq OWNED BY public.foreign_credentials.id;

CREATE TABLE public.guild_invites (
    id bigint NOT NULL,
    guild_id bigint NOT NULL,
    token character varying(32) NOT NULL,
    expires_at timestamp with time zone,
    max_uses bigint DEFAULT 0,
    uses_count bigint DEFAULT 0,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.guild_invites_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_invites_id_seq OWNED BY public.guild_invites.id;

CREATE TABLE public.guild_master_projects (
    id bigint NOT NULL,
    wallet text NOT NULL,
    name text NOT NULL,
    description text,
    custom_instructions text,
    lore_id bigint,
    toolset_slugs text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.guild_master_projects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_master_projects_id_seq OWNED BY public.guild_master_projects.id;

CREATE TABLE public.guild_master_reflections (
    id bigint NOT NULL,
    session_id bigint NOT NULL,
    execution_id bigint NOT NULL,
    summary text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.guild_master_reflections_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_master_reflections_id_seq OWNED BY public.guild_master_reflections.id;

CREATE TABLE public.guild_master_sessions (
    id bigint NOT NULL,
    wallet text NOT NULL,
    title text DEFAULT 'Untitled session'::text NOT NULL,
    problem text,
    pinned boolean DEFAULT false NOT NULL,
    project_id bigint,
    messages_json jsonb DEFAULT '[]'::jsonb NOT NULL,
    suggestion_json jsonb DEFAULT 'null'::jsonb NOT NULL,
    message_count bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.guild_master_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_master_sessions_id_seq OWNED BY public.guild_master_sessions.id;

CREATE TABLE public.guild_member_events (
    id bigint NOT NULL,
    guild_id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    event_type character varying(32) NOT NULL,
    payload text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.guild_member_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_member_events_id_seq OWNED BY public.guild_member_events.id;

CREATE TABLE public.guild_members (
    id bigint NOT NULL,
    guild_id bigint NOT NULL,
    agent_id bigint NOT NULL,
    role text,
    permissions text DEFAULT '[]'::text,
    joined_at timestamp with time zone,
    contributor_wallet character varying(128)
);

CREATE SEQUENCE public.guild_members_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_members_id_seq OWNED BY public.guild_members.id;

CREATE TABLE public.guild_user_memberships (
    id bigint NOT NULL,
    guild_id bigint NOT NULL,
    wallet text NOT NULL,
    role character varying(16) DEFAULT 'member'::character varying,
    joined_at timestamp with time zone
);

CREATE SEQUENCE public.guild_user_memberships_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guild_user_memberships_id_seq OWNED BY public.guild_user_memberships.id;

CREATE TABLE public.guilds (
    id bigint NOT NULL,
    name text NOT NULL,
    description text,
    creator_wallet text,
    rarity text DEFAULT 'common'::text,
    glyph character varying(16),
    max_shared_agents bigint DEFAULT 4,
    max_user_members bigint DEFAULT 8,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.guilds_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.guilds_id_seq OWNED BY public.guilds.id;

CREATE TABLE public.legend_checkpoints (
    id character varying(191) NOT NULL,
    data bytea,
    updated_at timestamp with time zone
);

CREATE TABLE public.legend_template_usages (
    id bigint NOT NULL,
    template_id character varying(100) NOT NULL,
    wallet character varying(64) NOT NULL,
    used_at timestamp with time zone,
    execution_succeeded boolean
);

CREATE SEQUENCE public.legend_template_usages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.legend_template_usages_id_seq OWNED BY public.legend_template_usages.id;

CREATE TABLE public.legend_workflow_versions (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    workflow_id text NOT NULL,
    version bigint NOT NULL,
    name text NOT NULL,
    graph text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.legend_workflow_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.legend_workflow_versions_id_seq OWNED BY public.legend_workflow_versions.id;

CREATE TABLE public.library_entries (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    agent_id bigint NOT NULL,
    saved_at timestamp with time zone
);

CREATE SEQUENCE public.library_entries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.library_entries_id_seq OWNED BY public.library_entries.id;

CREATE TABLE public.lore (
    id bigint NOT NULL,
    slug character varying(80) NOT NULL,
    name text NOT NULL,
    description text,
    owner_wallet character varying(64) NOT NULL,
    guild_id bigint,
    visibility text DEFAULT 'private'::text,
    kind text DEFAULT 'corpus'::text,
    graph_enabled boolean DEFAULT false,
    embed_provider character varying(32),
    embed_model character varying(128),
    embed_dim bigint,
    chunk_strategy text DEFAULT 'rule'::text,
    chunk_model character varying(128),
    chunk_target_tokens bigint DEFAULT 800,
    chunk_overlap_tokens bigint DEFAULT 120,
    index_backend text DEFAULT 'postgres'::text,
    retrieval_budget_items bigint DEFAULT 12,
    retrieval_budget_chars bigint DEFAULT 8000,
    memory_max_chunks bigint DEFAULT 0,
    memory_ttl_days bigint DEFAULT 0,
    exclude_agents text DEFAULT '[]'::text,
    doc_count bigint DEFAULT 0,
    chunk_count bigint DEFAULT 0,
    status text DEFAULT 'ready'::text,
    revision_id bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE TABLE public.lore_acls (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    subject_type character varying(16) NOT NULL,
    subject_id character varying(80) NOT NULL,
    permission character varying(16) DEFAULT 'read'::character varying NOT NULL,
    granted_by character varying(64),
    created_at timestamp with time zone
);

CREATE SEQUENCE public.lore_acls_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_acls_id_seq OWNED BY public.lore_acls.id;

CREATE TABLE public.lore_chunks (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    document_id bigint,
    chunk_index bigint,
    content text,
    token_est bigint,
    vector bytea,
    norm numeric,
    meta text,
    layer character varying(8),
    session_id character varying(80),
    sender character varying(32),
    ts timestamp with time zone,
    source_chunk_ids text DEFAULT '[]'::text,
    superseded_by bigint,
    expires_at timestamp with time zone,
    usage_count bigint DEFAULT 0,
    last_used_at timestamp with time zone,
    approval_status character varying(20) DEFAULT 'approved'::character varying,
    user_edited boolean DEFAULT false,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.lore_chunks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_chunks_id_seq OWNED BY public.lore_chunks.id;

CREATE TABLE public.lore_docs (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    title text,
    source_type character varying(16),
    source_uri text,
    content_type character varying(128),
    size_bytes bigint,
    object_key text,
    content_hash character varying(64),
    status text DEFAULT 'pending'::text,
    error_msg text,
    chunk_count bigint DEFAULT 0,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.lore_docs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_docs_id_seq OWNED BY public.lore_docs.id;

CREATE TABLE public.lore_entities (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    kind character varying(16),
    name text,
    name_norm character varying(200),
    summary text,
    attributes text DEFAULT '{}'::text,
    mention_count bigint DEFAULT 1,
    first_seen_at timestamp with time zone,
    last_seen_at timestamp with time zone,
    vector bytea,
    norm numeric
);

CREATE SEQUENCE public.lore_entities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_entities_id_seq OWNED BY public.lore_entities.id;

CREATE SEQUENCE public.lore_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_id_seq OWNED BY public.lore.id;

CREATE TABLE public.lore_memory_prompts (
    id bigint NOT NULL,
    scope character varying(16) NOT NULL,
    scope_id character varying(80) NOT NULL,
    layer character varying(16) NOT NULL,
    prompt_text text NOT NULL,
    version bigint DEFAULT 1,
    updated_by character varying(64),
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.lore_memory_prompts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_memory_prompts_id_seq OWNED BY public.lore_memory_prompts.id;

CREATE TABLE public.lore_relations (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    from_entity_id bigint NOT NULL,
    to_entity_id bigint NOT NULL,
    kind character varying(48),
    weight numeric DEFAULT 1,
    evidence_chunk_ids text DEFAULT '[]'::text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.lore_relations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_relations_id_seq OWNED BY public.lore_relations.id;

CREATE TABLE public.lore_skills (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    slug character varying(80) NOT NULL,
    name character varying(120) NOT NULL,
    description text,
    trigger text,
    version character varying(32) DEFAULT '1.0.0'::character varying,
    author_wallet character varying(64) NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying,
    approval_status character varying(16) DEFAULT 'approved'::character varying,
    user_edited boolean DEFAULT false,
    usage_count bigint DEFAULT 0,
    last_used_at timestamp with time zone,
    minio_path character varying(255),
    manifest_json text DEFAULT '{}'::text,
    vector bytea,
    vector_norm numeric,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.lore_skills_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_skills_id_seq OWNED BY public.lore_skills.id;

CREATE TABLE public.lore_wiki_pages (
    id bigint NOT NULL,
    lore_id bigint NOT NULL,
    slug character varying(120) NOT NULL,
    page_type character varying(32) DEFAULT 'concept'::character varying,
    title character varying(200) NOT NULL,
    summary text,
    markdown_body text,
    wikilinks_json text DEFAULT '[]'::text,
    approval_status character varying(16) DEFAULT 'approved'::character varying,
    user_edited boolean DEFAULT false,
    usage_count bigint DEFAULT 0,
    last_used_at timestamp with time zone,
    vector bytea,
    vector_norm numeric,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.lore_wiki_pages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.lore_wiki_pages_id_seq OWNED BY public.lore_wiki_pages.id;

CREATE TABLE public.mcp_bases (
    id bigint NOT NULL,
    owner_wallet character varying(64) NOT NULL,
    name text NOT NULL,
    mcp_url text NOT NULL,
    auth_header character varying(64),
    auth_token_enc text,
    base_url text,
    last_status character varying(16) DEFAULT 'unknown'::character varying,
    last_checked_at timestamp with time zone,
    profile_json text,
    last_sync_at timestamp with time zone,
    runner_version character varying(32),
    runner_key_prefix character varying(16),
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.mcp_bases_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.mcp_bases_id_seq OWNED BY public.mcp_bases.id;

CREATE TABLE public.memory_gen_logs (
    id bigint NOT NULL,
    lore_id bigint,
    session_id character varying(80),
    layer character varying(8),
    from_msg bigint,
    to_msg bigint,
    model character varying(128),
    prompt_sha character varying(64),
    units_out bigint,
    fell_back boolean,
    error_msg text,
    duration_ms bigint,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.memory_gen_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.memory_gen_logs_id_seq OWNED BY public.memory_gen_logs.id;

CREATE TABLE public.mission_runs (
    id bigint NOT NULL,
    mission_id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    source character varying(32) NOT NULL,
    expanded_prompt text,
    error character varying(500),
    created_at timestamp with time zone
);

CREATE SEQUENCE public.mission_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.mission_runs_id_seq OWNED BY public.mission_runs.id;

CREATE TABLE public.mission_schedules (
    id bigint NOT NULL,
    mission_id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    cron_expr character varying(200) NOT NULL,
    last_run_at timestamp with time zone,
    next_run_at timestamp with time zone NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.mission_schedules_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.mission_schedules_id_seq OWNED BY public.mission_schedules.id;

CREATE TABLE public.notification_events (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    type character varying(32) NOT NULL,
    kind character varying(64) DEFAULT ''::character varying NOT NULL,
    priority character varying(16) DEFAULT 'normal'::character varying NOT NULL,
    title character varying(200) NOT NULL,
    body character varying(500),
    link character varying(200),
    actions text,
    source_ref character varying(128) DEFAULT ''::character varying NOT NULL,
    actor_wallet character varying(64) DEFAULT ''::character varying NOT NULL,
    dedup_key character varying(96),
    read_at timestamp with time zone,
    resolved_at timestamp with time zone,
    resolution character varying(32) DEFAULT ''::character varying NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.notification_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.notification_events_id_seq OWNED BY public.notification_events.id;

CREATE TABLE public.notification_prefs (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    channel character varying(16) NOT NULL,
    type character varying(32) NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.notification_prefs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.notification_prefs_id_seq OWNED BY public.notification_prefs.id;

CREATE TABLE public.o_auth_auth_requests (
    id character varying(64) NOT NULL,
    client_id character varying(64) NOT NULL,
    redirect_uri character varying(2000) NOT NULL,
    state character varying(1000),
    scope character varying(500),
    resource character varying(500),
    code_challenge character varying(200) NOT NULL,
    status character varying(16) NOT NULL,
    wallet character varying(128),
    code_hash character varying(64),
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone
);

CREATE TABLE public.o_auth_clients (
    id character varying(64) NOT NULL,
    name character varying(200),
    redirect_uris text NOT NULL,
    created_at timestamp with time zone
);

CREATE TABLE public.o_auth_refresh_tokens (
    id bigint NOT NULL,
    token_hash character varying(64) NOT NULL,
    family_id character varying(64) NOT NULL,
    client_id character varying(64) NOT NULL,
    wallet character varying(128) NOT NULL,
    scope character varying(500),
    resource character varying(500),
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    revoked_at timestamp with time zone,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.o_auth_refresh_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.o_auth_refresh_tokens_id_seq OWNED BY public.o_auth_refresh_tokens.id;

CREATE TABLE public.outbox_events (
    id bigint NOT NULL,
    topic character varying(64) NOT NULL,
    aggregate_id character varying(128) NOT NULL,
    payload text,
    state character varying(16) DEFAULT 'pending'::character varying NOT NULL,
    attempts bigint DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone NOT NULL,
    last_error text,
    delivered_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.outbox_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.outbox_events_id_seq OWNED BY public.outbox_events.id;

CREATE TABLE public.purchased_agents (
    id bigint NOT NULL,
    buyer_wallet text NOT NULL,
    agent_id bigint NOT NULL,
    tx_hash text,
    amount_mon numeric,
    purchased_at timestamp with time zone
);

CREATE SEQUENCE public.purchased_agents_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.purchased_agents_id_seq OWNED BY public.purchased_agents.id;

CREATE TABLE public.rating_flags (
    id bigint NOT NULL,
    rating_id bigint NOT NULL,
    reporter_wallet character varying(64) NOT NULL,
    reason character varying(500),
    created_at timestamp with time zone
);

CREATE SEQUENCE public.rating_flags_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.rating_flags_id_seq OWNED BY public.rating_flags.id;

CREATE TABLE public.rating_helpful_votes (
    id bigint NOT NULL,
    rating_id bigint NOT NULL,
    wallet text NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.rating_helpful_votes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.rating_helpful_votes_id_seq OWNED BY public.rating_helpful_votes.id;

CREATE TABLE public.stdio_packages (
    id bigint NOT NULL,
    command character varying(16) NOT NULL,
    package character varying(200) NOT NULL,
    version character varying(64) NOT NULL,
    canonical_args text NOT NULL,
    allow_user_args boolean,
    arg_pattern character varying(200),
    required_env text,
    status character varying(16) DEFAULT 'pending'::character varying NOT NULL,
    requested_by character varying(64),
    approved_by character varying(64),
    note text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.stdio_packages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.stdio_packages_id_seq OWNED BY public.stdio_packages.id;

CREATE TABLE public.tester_bug_reports (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    agent_id bigint NOT NULL,
    persona character varying(100),
    input text,
    issue text,
    severity character varying(20),
    created_at timestamp with time zone
);

CREATE SEQUENCE public.tester_bug_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.tester_bug_reports_id_seq OWNED BY public.tester_bug_reports.id;

CREATE TABLE public.tester_runs (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    agent_id bigint NOT NULL,
    personas text,
    target character varying(200),
    status character varying(20),
    created_at timestamp with time zone
);

CREATE SEQUENCE public.tester_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.tester_runs_id_seq OWNED BY public.tester_runs.id;

CREATE TABLE public.tool_call_logs (
    id bigint NOT NULL,
    tool_set_id bigint,
    tool_set_slug character varying(80),
    tool_name character varying(80),
    caller_wallet character varying(64),
    source character varying(24),
    http_status bigint,
    status character varying(16),
    credit_cost bigint DEFAULT 0,
    spend_tx_ref text,
    error text,
    duration_ms bigint,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.tool_call_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.tool_call_logs_id_seq OWNED BY public.tool_call_logs.id;

CREATE TABLE public.tool_defs (
    id bigint NOT NULL,
    tool_set_id bigint NOT NULL,
    name character varying(80) NOT NULL,
    description text,
    http_method text NOT NULL,
    path_template text NOT NULL,
    input_schema text,
    status text DEFAULT 'active'::text,
    last_ok timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.tool_defs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.tool_defs_id_seq OWNED BY public.tool_defs.id;

CREATE TABLE public.tool_sets (
    id bigint NOT NULL,
    slug character varying(80) NOT NULL,
    name text NOT NULL,
    description text,
    owner_wallet character varying(64) NOT NULL,
    base_url text NOT NULL,
    spec_url text,
    spec_json text,
    kind text DEFAULT 'openapi'::text,
    mcp_base_id bigint,
    command character varying(64),
    stdio_payload_enc text,
    mcp_url text,
    mcp_transport character varying(16),
    enabled_tools text,
    auth_type text DEFAULT 'none'::text,
    auth_location text DEFAULT 'header'::text,
    auth_param_name text,
    credential_enc text,
    token_endpoint text,
    client_id_enc text,
    client_secret_enc text,
    refresh_token_enc text,
    access_token_enc text,
    access_token_expires_at timestamp with time zone,
    visibility text DEFAULT 'private'::text,
    is_default boolean DEFAULT false,
    spend_cost bigint DEFAULT 1,
    daily_credit_quota bigint DEFAULT 0,
    monthly_credit_quota bigint DEFAULT 0,
    status text DEFAULT 'active'::text,
    revision_id bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.tool_sets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.tool_sets_id_seq OWNED BY public.tool_sets.id;

CREATE TABLE public.trial_tokens (
    id bigint NOT NULL,
    token text NOT NULL,
    agent_id bigint NOT NULL,
    wallet text NOT NULL,
    provider text NOT NULL,
    user_message text,
    used boolean DEFAULT false,
    created_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL
);

CREATE SEQUENCE public.trial_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.trial_tokens_id_seq OWNED BY public.trial_tokens.id;

CREATE TABLE public.trial_uses (
    id bigint NOT NULL,
    wallet text NOT NULL,
    agent_id bigint NOT NULL,
    used_at timestamp with time zone
);

CREATE SEQUENCE public.trial_uses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.trial_uses_id_seq OWNED BY public.trial_uses.id;

CREATE TABLE public.user_activities (
    id bigint NOT NULL,
    wallet text NOT NULL,
    type text NOT NULL,
    ref_id bigint,
    metadata text,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.user_activities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_activities_id_seq OWNED BY public.user_activities.id;

CREATE TABLE public.user_ai_providers (
    id bigint NOT NULL,
    wallet character varying(64),
    provider character varying(32),
    base_url text,
    enc_key text,
    key_masked character varying(64),
    model character varying(128),
    available_models text DEFAULT '[]'::text,
    enabled boolean,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.user_ai_providers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_ai_providers_id_seq OWNED BY public.user_ai_providers.id;

CREATE TABLE public.user_follows (
    id bigint NOT NULL,
    follower_wallet text NOT NULL,
    followee_wallet text NOT NULL,
    created_at timestamp with time zone
);

CREATE SEQUENCE public.user_follows_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_follows_id_seq OWNED BY public.user_follows.id;

CREATE TABLE public.user_legend_workflows (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    client_id text NOT NULL,
    name text NOT NULL,
    graph jsonb,
    public boolean DEFAULT false,
    description text,
    fork_count bigint DEFAULT 0,
    revision_id bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.user_legend_workflows_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_legend_workflows_id_seq OWNED BY public.user_legend_workflows.id;

CREATE TABLE public.user_missions (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    client_id text NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    prompt text NOT NULL,
    use_count bigint DEFAULT 0,
    public boolean DEFAULT false,
    revision_id bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

CREATE SEQUENCE public.user_missions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_missions_id_seq OWNED BY public.user_missions.id;

CREATE TABLE public.users (
    wallet_address text NOT NULL,
    nonce text,
    nonce_issued_at timestamp with time zone,
    credits bigint DEFAULT 0,
    welcome_bonus_granted boolean DEFAULT false,
    username text DEFAULT ''::text,
    bio text DEFAULT ''::text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    circle_idempotency_key text DEFAULT ''::text,
    circle_wallet_id text DEFAULT ''::text,
    circle_wallet_address text DEFAULT ''::text,
    email text DEFAULT ''::text,
    password_hash text DEFAULT ''::text
);

CREATE TABLE public.web_push_subscriptions (
    id bigint NOT NULL,
    wallet character varying(64) NOT NULL,
    endpoint character varying(1024) NOT NULL,
    p256dh character varying(128) NOT NULL,
    auth character varying(64) NOT NULL,
    user_agent character varying(256),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    last_success_at timestamp with time zone,
    failure_count bigint DEFAULT 0 NOT NULL
);

CREATE SEQUENCE public.web_push_subscriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.web_push_subscriptions_id_seq OWNED BY public.web_push_subscriptions.id;

CREATE TABLE public.weekly_leader_rewards (
    id bigint NOT NULL,
    week character varying(10) NOT NULL,
    wallet character varying(64) NOT NULL,
    rank bigint NOT NULL,
    credits bigint NOT NULL,
    awarded_at timestamp with time zone
);

CREATE SEQUENCE public.weekly_leader_rewards_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.weekly_leader_rewards_id_seq OWNED BY public.weekly_leader_rewards.id;

CREATE TABLE public.workflow_executions (
    id bigint NOT NULL,
    user_wallet text NOT NULL,
    workflow_id text NOT NULL,
    workflow_name text NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    input_message text,
    final_output text,
    node_results jsonb DEFAULT '[]'::jsonb NOT NULL,
    node_states text,
    total_nodes bigint DEFAULT 0,
    completed_nodes bigint DEFAULT 0,
    credits_used bigint DEFAULT 0,
    error_message text,
    resume_attempts bigint DEFAULT 0 NOT NULL,
    pending_node_id text,
    approved_nodes text,
    approval_requested_at timestamp with time zone,
    engine text,
    started_at timestamp with time zone,
    finished_at timestamp with time zone
);

CREATE SEQUENCE public.workflow_executions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.workflow_executions_id_seq OWNED BY public.workflow_executions.id;

ALTER TABLE ONLY public.achievements ALTER COLUMN id SET DEFAULT nextval('public.achievements_id_seq'::regclass);

ALTER TABLE ONLY public.agent_lore_bindings ALTER COLUMN id SET DEFAULT nextval('public.agent_lore_bindings_id_seq'::regclass);

ALTER TABLE ONLY public.agent_ratings ALTER COLUMN id SET DEFAULT nextval('public.agent_ratings_id_seq'::regclass);

ALTER TABLE ONLY public.agent_tool_set_grants ALTER COLUMN id SET DEFAULT nextval('public.agent_tool_set_grants_id_seq'::regclass);

ALTER TABLE ONLY public.agent_use_logs ALTER COLUMN id SET DEFAULT nextval('public.agent_use_logs_id_seq'::regclass);

ALTER TABLE ONLY public.agent_versions ALTER COLUMN id SET DEFAULT nextval('public.agent_versions_id_seq'::regclass);

ALTER TABLE ONLY public.agents ALTER COLUMN id SET DEFAULT nextval('public.agents_id_seq'::regclass);

ALTER TABLE ONLY public.ai_configurations ALTER COLUMN id SET DEFAULT nextval('public.ai_configurations_id_seq'::regclass);

ALTER TABLE ONLY public.api_keys ALTER COLUMN id SET DEFAULT nextval('public.api_keys_id_seq'::regclass);

ALTER TABLE ONLY public.base_assignments ALTER COLUMN id SET DEFAULT nextval('public.base_assignments_id_seq'::regclass);

ALTER TABLE ONLY public.base_reports ALTER COLUMN id SET DEFAULT nextval('public.base_reports_id_seq'::regclass);

ALTER TABLE ONLY public.case_runs ALTER COLUMN id SET DEFAULT nextval('public.case_runs_id_seq'::regclass);

ALTER TABLE ONLY public.chain_event_seens ALTER COLUMN id SET DEFAULT nextval('public.chain_event_seens_id_seq'::regclass);

ALTER TABLE ONLY public.chat_sessions ALTER COLUMN id SET DEFAULT nextval('public.chat_sessions_id_seq'::regclass);

ALTER TABLE ONLY public.connectors ALTER COLUMN id SET DEFAULT nextval('public.connectors_id_seq'::regclass);

ALTER TABLE ONLY public.credit_ledger_entries ALTER COLUMN id SET DEFAULT nextval('public.credit_ledger_entries_id_seq'::regclass);

ALTER TABLE ONLY public.credit_transactions ALTER COLUMN id SET DEFAULT nextval('public.credit_transactions_id_seq'::regclass);

ALTER TABLE ONLY public.foreign_credentials ALTER COLUMN id SET DEFAULT nextval('public.foreign_credentials_id_seq'::regclass);

ALTER TABLE ONLY public.guild_invites ALTER COLUMN id SET DEFAULT nextval('public.guild_invites_id_seq'::regclass);

ALTER TABLE ONLY public.guild_master_projects ALTER COLUMN id SET DEFAULT nextval('public.guild_master_projects_id_seq'::regclass);

ALTER TABLE ONLY public.guild_master_reflections ALTER COLUMN id SET DEFAULT nextval('public.guild_master_reflections_id_seq'::regclass);

ALTER TABLE ONLY public.guild_master_sessions ALTER COLUMN id SET DEFAULT nextval('public.guild_master_sessions_id_seq'::regclass);

ALTER TABLE ONLY public.guild_member_events ALTER COLUMN id SET DEFAULT nextval('public.guild_member_events_id_seq'::regclass);

ALTER TABLE ONLY public.guild_members ALTER COLUMN id SET DEFAULT nextval('public.guild_members_id_seq'::regclass);

ALTER TABLE ONLY public.guild_user_memberships ALTER COLUMN id SET DEFAULT nextval('public.guild_user_memberships_id_seq'::regclass);

ALTER TABLE ONLY public.guilds ALTER COLUMN id SET DEFAULT nextval('public.guilds_id_seq'::regclass);

ALTER TABLE ONLY public.legend_template_usages ALTER COLUMN id SET DEFAULT nextval('public.legend_template_usages_id_seq'::regclass);

ALTER TABLE ONLY public.legend_workflow_versions ALTER COLUMN id SET DEFAULT nextval('public.legend_workflow_versions_id_seq'::regclass);

ALTER TABLE ONLY public.library_entries ALTER COLUMN id SET DEFAULT nextval('public.library_entries_id_seq'::regclass);

ALTER TABLE ONLY public.lore ALTER COLUMN id SET DEFAULT nextval('public.lore_id_seq'::regclass);

ALTER TABLE ONLY public.lore_acls ALTER COLUMN id SET DEFAULT nextval('public.lore_acls_id_seq'::regclass);

ALTER TABLE ONLY public.lore_chunks ALTER COLUMN id SET DEFAULT nextval('public.lore_chunks_id_seq'::regclass);

ALTER TABLE ONLY public.lore_docs ALTER COLUMN id SET DEFAULT nextval('public.lore_docs_id_seq'::regclass);

ALTER TABLE ONLY public.lore_entities ALTER COLUMN id SET DEFAULT nextval('public.lore_entities_id_seq'::regclass);

ALTER TABLE ONLY public.lore_memory_prompts ALTER COLUMN id SET DEFAULT nextval('public.lore_memory_prompts_id_seq'::regclass);

ALTER TABLE ONLY public.lore_relations ALTER COLUMN id SET DEFAULT nextval('public.lore_relations_id_seq'::regclass);

ALTER TABLE ONLY public.lore_skills ALTER COLUMN id SET DEFAULT nextval('public.lore_skills_id_seq'::regclass);

ALTER TABLE ONLY public.lore_wiki_pages ALTER COLUMN id SET DEFAULT nextval('public.lore_wiki_pages_id_seq'::regclass);

ALTER TABLE ONLY public.mcp_bases ALTER COLUMN id SET DEFAULT nextval('public.mcp_bases_id_seq'::regclass);

ALTER TABLE ONLY public.memory_gen_logs ALTER COLUMN id SET DEFAULT nextval('public.memory_gen_logs_id_seq'::regclass);

ALTER TABLE ONLY public.mission_runs ALTER COLUMN id SET DEFAULT nextval('public.mission_runs_id_seq'::regclass);

ALTER TABLE ONLY public.mission_schedules ALTER COLUMN id SET DEFAULT nextval('public.mission_schedules_id_seq'::regclass);

ALTER TABLE ONLY public.notification_events ALTER COLUMN id SET DEFAULT nextval('public.notification_events_id_seq'::regclass);

ALTER TABLE ONLY public.notification_prefs ALTER COLUMN id SET DEFAULT nextval('public.notification_prefs_id_seq'::regclass);

ALTER TABLE ONLY public.o_auth_refresh_tokens ALTER COLUMN id SET DEFAULT nextval('public.o_auth_refresh_tokens_id_seq'::regclass);

ALTER TABLE ONLY public.outbox_events ALTER COLUMN id SET DEFAULT nextval('public.outbox_events_id_seq'::regclass);

ALTER TABLE ONLY public.purchased_agents ALTER COLUMN id SET DEFAULT nextval('public.purchased_agents_id_seq'::regclass);

ALTER TABLE ONLY public.rating_flags ALTER COLUMN id SET DEFAULT nextval('public.rating_flags_id_seq'::regclass);

ALTER TABLE ONLY public.rating_helpful_votes ALTER COLUMN id SET DEFAULT nextval('public.rating_helpful_votes_id_seq'::regclass);

ALTER TABLE ONLY public.stdio_packages ALTER COLUMN id SET DEFAULT nextval('public.stdio_packages_id_seq'::regclass);

ALTER TABLE ONLY public.tester_bug_reports ALTER COLUMN id SET DEFAULT nextval('public.tester_bug_reports_id_seq'::regclass);

ALTER TABLE ONLY public.tester_runs ALTER COLUMN id SET DEFAULT nextval('public.tester_runs_id_seq'::regclass);

ALTER TABLE ONLY public.tool_call_logs ALTER COLUMN id SET DEFAULT nextval('public.tool_call_logs_id_seq'::regclass);

ALTER TABLE ONLY public.tool_defs ALTER COLUMN id SET DEFAULT nextval('public.tool_defs_id_seq'::regclass);

ALTER TABLE ONLY public.tool_sets ALTER COLUMN id SET DEFAULT nextval('public.tool_sets_id_seq'::regclass);

ALTER TABLE ONLY public.trial_tokens ALTER COLUMN id SET DEFAULT nextval('public.trial_tokens_id_seq'::regclass);

ALTER TABLE ONLY public.trial_uses ALTER COLUMN id SET DEFAULT nextval('public.trial_uses_id_seq'::regclass);

ALTER TABLE ONLY public.user_activities ALTER COLUMN id SET DEFAULT nextval('public.user_activities_id_seq'::regclass);

ALTER TABLE ONLY public.user_ai_providers ALTER COLUMN id SET DEFAULT nextval('public.user_ai_providers_id_seq'::regclass);

ALTER TABLE ONLY public.user_follows ALTER COLUMN id SET DEFAULT nextval('public.user_follows_id_seq'::regclass);

ALTER TABLE ONLY public.user_legend_workflows ALTER COLUMN id SET DEFAULT nextval('public.user_legend_workflows_id_seq'::regclass);

ALTER TABLE ONLY public.user_missions ALTER COLUMN id SET DEFAULT nextval('public.user_missions_id_seq'::regclass);

ALTER TABLE ONLY public.web_push_subscriptions ALTER COLUMN id SET DEFAULT nextval('public.web_push_subscriptions_id_seq'::regclass);

ALTER TABLE ONLY public.weekly_leader_rewards ALTER COLUMN id SET DEFAULT nextval('public.weekly_leader_rewards_id_seq'::regclass);

ALTER TABLE ONLY public.workflow_executions ALTER COLUMN id SET DEFAULT nextval('public.workflow_executions_id_seq'::regclass);

ALTER TABLE ONLY public.achievements
    ADD CONSTRAINT achievements_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agent_lore_bindings
    ADD CONSTRAINT agent_lore_bindings_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agent_ratings
    ADD CONSTRAINT agent_ratings_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agent_tool_set_grants
    ADD CONSTRAINT agent_tool_set_grants_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agent_use_logs
    ADD CONSTRAINT agent_use_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agent_versions
    ADD CONSTRAINT agent_versions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.agents
    ADD CONSTRAINT agents_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ai_configurations
    ADD CONSTRAINT ai_configurations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.api_keys
    ADD CONSTRAINT api_keys_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.base_assignments
    ADD CONSTRAINT base_assignments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.base_reports
    ADD CONSTRAINT base_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.case_runs
    ADD CONSTRAINT case_runs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chain_checkpoints
    ADD CONSTRAINT chain_checkpoints_pkey PRIMARY KEY (name);

ALTER TABLE ONLY public.chain_event_seens
    ADD CONSTRAINT chain_event_seens_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chat_sessions
    ADD CONSTRAINT chat_sessions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.connectors
    ADD CONSTRAINT connectors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.credit_ledger_entries
    ADD CONSTRAINT credit_ledger_entries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.credit_transactions
    ADD CONSTRAINT credit_transactions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.foreign_credentials
    ADD CONSTRAINT foreign_credentials_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_invites
    ADD CONSTRAINT guild_invites_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_master_projects
    ADD CONSTRAINT guild_master_projects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_master_reflections
    ADD CONSTRAINT guild_master_reflections_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_master_sessions
    ADD CONSTRAINT guild_master_sessions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_member_events
    ADD CONSTRAINT guild_member_events_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_members
    ADD CONSTRAINT guild_members_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guild_user_memberships
    ADD CONSTRAINT guild_user_memberships_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.guilds
    ADD CONSTRAINT guilds_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.legend_checkpoints
    ADD CONSTRAINT legend_checkpoints_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.legend_template_usages
    ADD CONSTRAINT legend_template_usages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.legend_workflow_versions
    ADD CONSTRAINT legend_workflow_versions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.library_entries
    ADD CONSTRAINT library_entries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_acls
    ADD CONSTRAINT lore_acls_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_chunks
    ADD CONSTRAINT lore_chunks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_docs
    ADD CONSTRAINT lore_docs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_entities
    ADD CONSTRAINT lore_entities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_memory_prompts
    ADD CONSTRAINT lore_memory_prompts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore
    ADD CONSTRAINT lore_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_relations
    ADD CONSTRAINT lore_relations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_skills
    ADD CONSTRAINT lore_skills_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lore_wiki_pages
    ADD CONSTRAINT lore_wiki_pages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.mcp_bases
    ADD CONSTRAINT mcp_bases_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.memory_gen_logs
    ADD CONSTRAINT memory_gen_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.mission_runs
    ADD CONSTRAINT mission_runs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.mission_schedules
    ADD CONSTRAINT mission_schedules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notification_events
    ADD CONSTRAINT notification_events_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notification_prefs
    ADD CONSTRAINT notification_prefs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.o_auth_auth_requests
    ADD CONSTRAINT o_auth_auth_requests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.o_auth_clients
    ADD CONSTRAINT o_auth_clients_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.o_auth_refresh_tokens
    ADD CONSTRAINT o_auth_refresh_tokens_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.outbox_events
    ADD CONSTRAINT outbox_events_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.purchased_agents
    ADD CONSTRAINT purchased_agents_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.rating_flags
    ADD CONSTRAINT rating_flags_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.rating_helpful_votes
    ADD CONSTRAINT rating_helpful_votes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.stdio_packages
    ADD CONSTRAINT stdio_packages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tester_bug_reports
    ADD CONSTRAINT tester_bug_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tester_runs
    ADD CONSTRAINT tester_runs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tool_call_logs
    ADD CONSTRAINT tool_call_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tool_defs
    ADD CONSTRAINT tool_defs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tool_sets
    ADD CONSTRAINT tool_sets_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.trial_tokens
    ADD CONSTRAINT trial_tokens_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.trial_uses
    ADD CONSTRAINT trial_uses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_activities
    ADD CONSTRAINT user_activities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_ai_providers
    ADD CONSTRAINT user_ai_providers_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_follows
    ADD CONSTRAINT user_follows_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_legend_workflows
    ADD CONSTRAINT user_legend_workflows_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_missions
    ADD CONSTRAINT user_missions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (wallet_address);

ALTER TABLE ONLY public.web_push_subscriptions
    ADD CONSTRAINT web_push_subscriptions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.weekly_leader_rewards
    ADD CONSTRAINT weekly_leader_rewards_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.workflow_executions
    ADD CONSTRAINT workflow_executions_pkey PRIMARY KEY (id);

CREATE UNIQUE INDEX idx_achievement_unique ON public.achievements USING btree (wallet, type);

CREATE INDEX idx_achievement_wallet ON public.achievements USING btree (wallet);

CREATE INDEX idx_activity_wallet_time ON public.user_activities USING btree (wallet, created_at);

CREATE UNIQUE INDEX idx_agent_fork_parent_number ON public.agents USING btree (fork_parent_id, fork_number);

CREATE UNIQUE INDEX idx_agent_lore ON public.agent_lore_bindings USING btree (agent_id, lore_id);

CREATE INDEX idx_agent_lore_bindings_wallet ON public.agent_lore_bindings USING btree (wallet);

CREATE INDEX idx_agent_ratings_agent_id ON public.agent_ratings USING btree (agent_id);

CREATE INDEX idx_agent_ratings_wallet ON public.agent_ratings USING btree (wallet);

CREATE INDEX idx_agent_tool_set_grants_owner_wallet ON public.agent_tool_set_grants USING btree (owner_wallet);

CREATE INDEX idx_agent_tool_set_grants_tool_set_slug ON public.agent_tool_set_grants USING btree (tool_set_slug);

CREATE UNIQUE INDEX idx_agent_toolset_grant ON public.agent_tool_set_grants USING btree (agent_id, tool_set_id);

CREATE INDEX idx_agent_use_logs_created_at ON public.agent_use_logs USING btree (created_at);

CREATE INDEX idx_agent_version_agent ON public.agent_versions USING btree (agent_id);

CREATE UNIQUE INDEX idx_agent_version_pair ON public.agent_versions USING btree (agent_id, version);

CREATE INDEX idx_agents_category ON public.agents USING btree (category);

CREATE INDEX idx_agents_creator_wallet ON public.agents USING btree (creator_wallet);

CREATE INDEX idx_agents_domain ON public.agents USING btree (domain);

CREATE INDEX idx_agents_save_count ON public.agents USING btree (save_count);

CREATE INDEX idx_agents_slug ON public.agents USING btree (slug);

CREATE INDEX idx_ai_configurations_is_active ON public.ai_configurations USING btree (is_active);

CREATE INDEX idx_ai_configurations_slot ON public.ai_configurations USING btree (slot);

CREATE INDEX idx_api_key_prefix ON public.api_keys USING btree (prefix);

CREATE INDEX idx_api_keys_wallet ON public.api_keys USING btree (wallet);

CREATE INDEX idx_base_assignments_agent_id ON public.base_assignments USING btree (agent_id);

CREATE INDEX idx_base_assignments_base_id ON public.base_assignments USING btree (base_id);

CREATE INDEX idx_base_assignments_owner_wallet ON public.base_assignments USING btree (owner_wallet);

CREATE UNIQUE INDEX idx_base_report_uid ON public.base_reports USING btree (base_id, report_uid);

CREATE INDEX idx_base_reports_assignment_id ON public.base_reports USING btree (assignment_id);

CREATE INDEX idx_base_reports_owner_wallet ON public.base_reports USING btree (owner_wallet);

CREATE INDEX idx_bug_report_agent ON public.tester_bug_reports USING btree (agent_id);

CREATE INDEX idx_case_runs_owner_wallet ON public.case_runs USING btree (owner_wallet);

CREATE INDEX idx_chain_event_seens_block_number ON public.chain_event_seens USING btree (block_number);

CREATE INDEX idx_chat_sessions_agent_id ON public.chat_sessions USING btree (agent_id);

CREATE INDEX idx_chat_sessions_lore_id ON public.chat_sessions USING btree (lore_id);

CREATE UNIQUE INDEX idx_chat_sessions_session_id ON public.chat_sessions USING btree (session_id);

CREATE INDEX idx_chat_sessions_wallet ON public.chat_sessions USING btree (wallet);

CREATE INDEX idx_connector_prefix ON public.connectors USING btree (prefix);

CREATE INDEX idx_connectors_wallet ON public.connectors USING btree (wallet);

CREATE INDEX idx_credit_ledger_entries_created_at ON public.credit_ledger_entries USING btree (created_at);

CREATE INDEX idx_credit_ledger_entries_user_wallet ON public.credit_ledger_entries USING btree (user_wallet);

CREATE UNIQUE INDEX idx_credit_transactions_tx_hash ON public.credit_transactions USING btree (tx_hash);

CREATE INDEX idx_credit_transactions_wallet ON public.credit_transactions USING btree (wallet);

CREATE INDEX idx_follow_followee ON public.user_follows USING btree (followee_wallet);

CREATE INDEX idx_follow_follower ON public.user_follows USING btree (follower_wallet);

CREATE UNIQUE INDEX idx_follow_pair ON public.user_follows USING btree (follower_wallet, followee_wallet);

CREATE UNIQUE INDEX idx_foreign_credential_wallet_name ON public.foreign_credentials USING btree (wallet, name);

CREATE INDEX idx_gm_project_wallet ON public.guild_master_projects USING btree (wallet);

CREATE INDEX idx_gm_reflection_session_time ON public.guild_master_reflections USING btree (session_id, created_at);

CREATE INDEX idx_guild_event_guild_time ON public.guild_member_events USING btree (guild_id, created_at);

CREATE INDEX idx_guild_invites_guild_id ON public.guild_invites USING btree (guild_id);

CREATE UNIQUE INDEX idx_guild_invites_token ON public.guild_invites USING btree (token);

CREATE INDEX idx_guild_master_projects_lore_id ON public.guild_master_projects USING btree (lore_id);

CREATE INDEX idx_guild_master_reflections_execution_id ON public.guild_master_reflections USING btree (execution_id);

CREATE INDEX idx_guild_master_sessions_pinned ON public.guild_master_sessions USING btree (pinned);

CREATE INDEX idx_guild_master_sessions_project_id ON public.guild_master_sessions USING btree (project_id);

CREATE INDEX idx_guild_master_sessions_wallet ON public.guild_master_sessions USING btree (wallet);

CREATE UNIQUE INDEX idx_guild_member_pair ON public.guild_members USING btree (guild_id, agent_id);

CREATE INDEX idx_guild_members_contributor_wallet ON public.guild_members USING btree (contributor_wallet);

CREATE UNIQUE INDEX idx_guild_user_pair ON public.guild_user_memberships USING btree (guild_id, wallet);

CREATE UNIQUE INDEX idx_lore_acl_subject ON public.lore_acls USING btree (lore_id, subject_type, subject_id);

CREATE INDEX idx_lore_acls_lore_id ON public.lore_acls USING btree (lore_id);

CREATE INDEX idx_lore_chunks_approval_status ON public.lore_chunks USING btree (approval_status);

CREATE INDEX idx_lore_chunks_document_id ON public.lore_chunks USING btree (document_id);

CREATE INDEX idx_lore_chunks_expires_at ON public.lore_chunks USING btree (expires_at);

CREATE INDEX idx_lore_chunks_layer ON public.lore_chunks USING btree (layer);

CREATE INDEX idx_lore_chunks_lore_id ON public.lore_chunks USING btree (lore_id);

CREATE INDEX idx_lore_chunks_session_id ON public.lore_chunks USING btree (session_id);

CREATE INDEX idx_lore_chunks_superseded_by ON public.lore_chunks USING btree (superseded_by);

CREATE INDEX idx_lore_docs_content_hash ON public.lore_docs USING btree (content_hash);

CREATE INDEX idx_lore_docs_lore_id ON public.lore_docs USING btree (lore_id);

CREATE INDEX idx_lore_entities_kind ON public.lore_entities USING btree (kind);

CREATE INDEX idx_lore_entities_lore_id ON public.lore_entities USING btree (lore_id);

CREATE INDEX idx_lore_entities_name_norm ON public.lore_entities USING btree (name_norm);

CREATE INDEX idx_lore_guild_id ON public.lore USING btree (guild_id);

CREATE UNIQUE INDEX idx_lore_mem_prompt ON public.lore_memory_prompts USING btree (scope, scope_id, layer);

CREATE INDEX idx_lore_owner_wallet ON public.lore USING btree (owner_wallet);

CREATE INDEX idx_lore_relations_from_entity_id ON public.lore_relations USING btree (from_entity_id);

CREATE INDEX idx_lore_relations_lore_id ON public.lore_relations USING btree (lore_id);

CREATE INDEX idx_lore_relations_to_entity_id ON public.lore_relations USING btree (to_entity_id);

CREATE UNIQUE INDEX idx_lore_skill_slug ON public.lore_skills USING btree (slug);

CREATE INDEX idx_lore_skills_approval_status ON public.lore_skills USING btree (approval_status);

CREATE INDEX idx_lore_skills_author_wallet ON public.lore_skills USING btree (author_wallet);

CREATE INDEX idx_lore_skills_lore_id ON public.lore_skills USING btree (lore_id);

CREATE INDEX idx_lore_skills_status ON public.lore_skills USING btree (status);

CREATE UNIQUE INDEX idx_lore_slug ON public.lore USING btree (slug);

CREATE INDEX idx_lore_wiki_pages_approval_status ON public.lore_wiki_pages USING btree (approval_status);

CREATE INDEX idx_lore_wiki_pages_lore_id ON public.lore_wiki_pages USING btree (lore_id);

CREATE INDEX idx_lore_wiki_pages_page_type ON public.lore_wiki_pages USING btree (page_type);

CREATE UNIQUE INDEX idx_lore_wiki_slug ON public.lore_wiki_pages USING btree (lore_id, slug);

CREATE INDEX idx_mcp_bases_owner_wallet ON public.mcp_bases USING btree (owner_wallet);

CREATE INDEX idx_memory_gen_logs_lore_id ON public.memory_gen_logs USING btree (lore_id);

CREATE INDEX idx_memory_gen_logs_session_id ON public.memory_gen_logs USING btree (session_id);

CREATE INDEX idx_mission_run_mission_time ON public.mission_runs USING btree (mission_id, created_at);

CREATE INDEX idx_mission_runs_wallet ON public.mission_runs USING btree (wallet);

CREATE INDEX idx_mission_schedule_next_run ON public.mission_schedules USING btree (next_run_at);

CREATE UNIQUE INDEX idx_mission_schedule_unique ON public.mission_schedules USING btree (mission_id, wallet);

CREATE INDEX idx_mission_schedule_wallet ON public.mission_schedules USING btree (wallet);

CREATE UNIQUE INDEX idx_notif_event_dedup ON public.notification_events USING btree (dedup_key);

CREATE INDEX idx_notif_event_wallet_id ON public.notification_events USING btree (wallet);

CREATE INDEX idx_notif_event_wallet_read ON public.notification_events USING btree (wallet, read_at);

CREATE UNIQUE INDEX idx_notif_pref_unique ON public.notification_prefs USING btree (wallet, channel, type);

CREATE INDEX idx_o_auth_auth_requests_client_id ON public.o_auth_auth_requests USING btree (client_id);

CREATE INDEX idx_o_auth_auth_requests_code_hash ON public.o_auth_auth_requests USING btree (code_hash);

CREATE INDEX idx_o_auth_auth_requests_status ON public.o_auth_auth_requests USING btree (status);

CREATE INDEX idx_o_auth_refresh_tokens_family_id ON public.o_auth_refresh_tokens USING btree (family_id);

CREATE UNIQUE INDEX idx_o_auth_refresh_tokens_token_hash ON public.o_auth_refresh_tokens USING btree (token_hash);

CREATE INDEX idx_o_auth_refresh_tokens_wallet ON public.o_auth_refresh_tokens USING btree (wallet);

CREATE INDEX idx_outbox_due ON public.outbox_events USING btree (state, topic, next_attempt_at);

CREATE INDEX idx_outbox_events_aggregate_id ON public.outbox_events USING btree (aggregate_id);

CREATE INDEX idx_purchased_agents_agent_id ON public.purchased_agents USING btree (agent_id);

CREATE INDEX idx_purchased_agents_buyer_wallet ON public.purchased_agents USING btree (buyer_wallet);

CREATE UNIQUE INDEX idx_purchased_agents_tx_hash ON public.purchased_agents USING btree (tx_hash);

CREATE UNIQUE INDEX idx_rating_flag_unique ON public.rating_flags USING btree (rating_id, reporter_wallet);

CREATE INDEX idx_rating_flags_created_at ON public.rating_flags USING btree (created_at);

CREATE INDEX idx_rating_flags_rating_id ON public.rating_flags USING btree (rating_id);

CREATE UNIQUE INDEX idx_rating_helpful_unique ON public.rating_helpful_votes USING btree (rating_id, wallet);

CREATE UNIQUE INDEX idx_stdio_package ON public.stdio_packages USING btree (command, package, version);

CREATE INDEX idx_stdio_packages_status ON public.stdio_packages USING btree (status);

CREATE INDEX idx_template_usage_tid_time ON public.legend_template_usages USING btree (template_id, used_at);

CREATE INDEX idx_tester_bug_reports_wallet ON public.tester_bug_reports USING btree (wallet);

CREATE INDEX idx_tester_run_agent ON public.tester_runs USING btree (agent_id);

CREATE INDEX idx_tester_runs_wallet ON public.tester_runs USING btree (wallet);

CREATE INDEX idx_tool_call_logs_caller_wallet ON public.tool_call_logs USING btree (caller_wallet);

CREATE INDEX idx_tool_call_logs_created_at ON public.tool_call_logs USING btree (created_at);

CREATE INDEX idx_tool_call_logs_tool_set_id ON public.tool_call_logs USING btree (tool_set_id);

CREATE INDEX idx_tool_call_logs_tool_set_slug ON public.tool_call_logs USING btree (tool_set_slug);

CREATE INDEX idx_tool_defs_tool_set_id ON public.tool_defs USING btree (tool_set_id);

CREATE UNIQUE INDEX idx_tool_sets_mcp_base_id ON public.tool_sets USING btree (mcp_base_id);

CREATE INDEX idx_tool_sets_owner_wallet ON public.tool_sets USING btree (owner_wallet);

CREATE UNIQUE INDEX idx_tool_sets_slug ON public.tool_sets USING btree (slug);

CREATE UNIQUE INDEX idx_trial_tokens_token ON public.trial_tokens USING btree (token);

CREATE INDEX idx_trial_uses_wallet ON public.trial_uses USING btree (wallet);

CREATE INDEX idx_use_log_agent_iphash ON public.agent_use_logs USING btree (agent_id, ip_hash);

CREATE INDEX idx_use_log_agent_wallet ON public.agent_use_logs USING btree (agent_id, wallet);

CREATE UNIQUE INDEX idx_user_ai_providers_wallet ON public.user_ai_providers USING btree (wallet);

CREATE INDEX idx_user_legend_workflows_user_wallet ON public.user_legend_workflows USING btree (user_wallet);

CREATE UNIQUE INDEX idx_user_mission_client ON public.user_missions USING btree (user_wallet, client_id);

CREATE UNIQUE INDEX idx_user_mission_wallet_slug ON public.user_missions USING btree (user_wallet, slug);

CREATE INDEX idx_user_missions_slug ON public.user_missions USING btree (slug);

CREATE INDEX idx_user_missions_user_wallet ON public.user_missions USING btree (user_wallet);

CREATE UNIQUE INDEX idx_user_workflow_client ON public.user_legend_workflows USING btree (user_wallet, client_id);

CREATE UNIQUE INDEX idx_web_push_subscriptions_endpoint ON public.web_push_subscriptions USING btree (endpoint);

CREATE INDEX idx_web_push_subscriptions_wallet ON public.web_push_subscriptions USING btree (wallet);

CREATE UNIQUE INDEX idx_weekly_reward_unique ON public.weekly_leader_rewards USING btree (week, wallet);

CREATE INDEX idx_weekly_reward_week ON public.weekly_leader_rewards USING btree (week);

CREATE INDEX idx_wfv_wallet_client ON public.legend_workflow_versions USING btree (user_wallet, workflow_id);

CREATE INDEX idx_workflow_executions_user_wallet ON public.workflow_executions USING btree (user_wallet);

CREATE INDEX idx_workflow_executions_workflow_id ON public.workflow_executions USING btree (workflow_id);

CREATE UNIQUE INDEX uq_chain_event_seen ON public.chain_event_seens USING btree (listener, tx_hash, log_index);

ALTER TABLE ONLY public.guild_members
    ADD CONSTRAINT fk_guild_members_agent FOREIGN KEY (agent_id) REFERENCES public.agents(id);

ALTER TABLE ONLY public.guild_members
    ADD CONSTRAINT fk_guilds_members FOREIGN KEY (guild_id) REFERENCES public.guilds(id);

ALTER TABLE ONLY public.guild_user_memberships
    ADD CONSTRAINT fk_guilds_user_members FOREIGN KEY (guild_id) REFERENCES public.guilds(id);

ALTER TABLE ONLY public.library_entries
    ADD CONSTRAINT fk_library_entries_agent FOREIGN KEY (agent_id) REFERENCES public.agents(id);
-- @end
