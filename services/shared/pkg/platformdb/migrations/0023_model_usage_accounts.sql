CREATE TABLE model_usages (
    id bigserial PRIMARY KEY,
    workspace_id text NOT NULL,
    product text NOT NULL,
    business_id bigint NOT NULL,
    purpose text NOT NULL,
    capability text NOT NULL,
    model_catalog_id text NOT NULL,
    model_version text NOT NULL,
    provider text NOT NULL,
    model text NOT NULL,
    selection_reason text NOT NULL,
    outcome text NOT NULL,
    duration_millis bigint NOT NULL CHECK (duration_millis >= 0),
    local_resource_millis bigint CHECK (local_resource_millis >= 0),
    provider_cost_micros bigint CHECK (provider_cost_micros >= 0),
    currency text NOT NULL DEFAULT '',
    cost_estimated boolean NOT NULL DEFAULT FALSE,
    recorded_at timestamptz NOT NULL,
    CHECK (local_resource_millis IS NULL OR provider_cost_micros IS NULL)
);
CREATE INDEX model_usages_scope ON model_usages (workspace_id, product, business_id, recorded_at);

CREATE TABLE model_provider_budgets (
    workspace_id text NOT NULL,
    product text NOT NULL,
    model_catalog_id text NOT NULL,
    period text NOT NULL,
    reserved_requests bigint NOT NULL CHECK (reserved_requests > 0),
    PRIMARY KEY (workspace_id, product, model_catalog_id, period)
);
