ALTER TABLE instance_model_calls
    ADD COLUMN model_catalog_id text NOT NULL DEFAULT '',
    ADD COLUMN model_version text NOT NULL DEFAULT '';
