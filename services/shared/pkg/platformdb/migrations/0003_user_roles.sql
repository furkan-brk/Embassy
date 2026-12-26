-- 0003_user_roles (RBAC, 2026-12-07): platform roles on top of ADMIN_WALLETS.
-- user_roles holds granted roles; user_role_events is the append-only audit.
-- Columns match GORM AutoMigrate of models.UserRole / models.UserRoleEvent.

-- @postgres
CREATE TABLE IF NOT EXISTS public.user_roles (
    id bigserial PRIMARY KEY,
    wallet character varying(42) NOT NULL,
    role character varying(32) NOT NULL,
    granted_by character varying(42),
    created_at timestamp with time zone
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_wallet_role ON public.user_roles USING btree (wallet, role);

CREATE TABLE IF NOT EXISTS public.user_role_events (
    id bigserial PRIMARY KEY,
    wallet character varying(42) NOT NULL,
    role character varying(32) NOT NULL,
    action character varying(16) NOT NULL,
    actor character varying(42) NOT NULL,
    created_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS idx_user_role_events_wallet ON public.user_role_events USING btree (wallet);
CREATE INDEX IF NOT EXISTS idx_user_role_events_created_at ON public.user_role_events USING btree (created_at);
-- @end
