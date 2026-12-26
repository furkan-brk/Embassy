CREATE TABLE instance_model_budgets (
    workspace_id text NOT NULL,
    product text NOT NULL,
    business_id bigint NOT NULL,
    period text NOT NULL,
    reserved_tokens bigint NOT NULL CHECK (reserved_tokens > 0),
    PRIMARY KEY (workspace_id, product, business_id, period)
);

CREATE TABLE instance_model_calls (
    id bigserial PRIMARY KEY,
    workspace_id text NOT NULL,
    product text NOT NULL,
    business_id bigint NOT NULL,
    instance_id bigint NOT NULL,
    purpose text NOT NULL,
    provider text NOT NULL,
    model text NOT NULL,
    reserved_tokens bigint NOT NULL,
    status text NOT NULL,
    started_at timestamptz NOT NULL,
    finished_at timestamptz
);
CREATE INDEX instance_model_calls_scope ON instance_model_calls (workspace_id, product, business_id, started_at);
