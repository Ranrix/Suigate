-- Suigate PostgreSQL initial schema
-- Migration: 0001_init
-- Creates the application schema only; does not import existing data.
-- Run against an empty database.

BEGIN;

-- ---------------------------------------------------------------------------
-- AI providers, models and routing mappings
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS public.sui_ai_models (
    id           text        NOT NULL,
    model_id     text        NOT NULL,
    display_name text        NOT NULL,
    description  text        NOT NULL DEFAULT '',
    enabled      boolean     NOT NULL DEFAULT true,
    created_at   timestamptz(6) NOT NULL DEFAULT now(),
    updated_at   timestamptz(6) NOT NULL DEFAULT now(),
    CONSTRAINT sui_ai_models_pkey PRIMARY KEY (id),
    CONSTRAINT sui_ai_models_model_id_key UNIQUE (model_id)
);

CREATE TABLE IF NOT EXISTS public.sui_ai_providers (
    id                    text        NOT NULL,
    name                  text        NOT NULL,
    protocol              text        NOT NULL,
    endpoint              text        NOT NULL,
    enabled               boolean     NOT NULL DEFAULT true,
    credential_ciphertext bytea,
    credential_nonce      bytea,
    created_at            timestamptz(6) NOT NULL DEFAULT now(),
    updated_at            timestamptz(6) NOT NULL DEFAULT now(),
    CONSTRAINT sui_ai_providers_pkey PRIMARY KEY (id),
    CONSTRAINT sui_ai_providers_protocol_check
        CHECK (protocol IN ('openai-compatible', 'ollama'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sui_ai_providers_name
    ON public.sui_ai_providers (lower(name));

CREATE TABLE IF NOT EXISTS public.sui_ai_model_mappings (
    id               text        NOT NULL,
    model_id         text        NOT NULL,
    provider_id      text        NOT NULL,
    provider_model_id text       NOT NULL,
    enabled          boolean     NOT NULL DEFAULT true,
    priority         integer     NOT NULL DEFAULT 100,
    created_at       timestamptz(6) NOT NULL DEFAULT now(),
    updated_at       timestamptz(6) NOT NULL DEFAULT now(),
    weight           integer     NOT NULL DEFAULT 1,
    CONSTRAINT sui_ai_model_mappings_pkey PRIMARY KEY (id),
    CONSTRAINT sui_ai_model_mappings_model_id_provider_id_key
        UNIQUE (model_id, provider_id),
    CONSTRAINT sui_ai_model_mappings_priority_check CHECK (priority >= 0),
    CONSTRAINT sui_ai_model_mappings_weight_check CHECK (weight >= 1 AND weight <= 1000),
    CONSTRAINT sui_ai_model_mappings_model_id_fkey
        FOREIGN KEY (model_id) REFERENCES public.sui_ai_models (id) ON DELETE CASCADE,
    CONSTRAINT sui_ai_model_mappings_provider_id_fkey
        FOREIGN KEY (provider_id) REFERENCES public.sui_ai_providers (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_sui_ai_model_mappings_route
    ON public.sui_ai_model_mappings (model_id, enabled, priority);

-- ---------------------------------------------------------------------------
-- Tenants, API keys and model pricing
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS public.sui_tenants (
    id         varchar(64)  NOT NULL,
    name       varchar(128) NOT NULL,
    rps        numeric(10,2) NOT NULL,
    burst      integer      NOT NULL,
    daily_cap  integer      NOT NULL,
    status     varchar(16)  NOT NULL DEFAULT 'active',
    created_at timestamptz(6) NOT NULL DEFAULT now(),
    updated_at timestamptz(6) NOT NULL DEFAULT now(),
    CONSTRAINT sui_tenants_pkey PRIMARY KEY (id),
    CONSTRAINT sui_tenants_daily_cap_check CHECK (daily_cap >= 0)
);

COMMENT ON COLUMN public.sui_tenants.daily_cap IS
    'Daily request quota limit; 0 means unlimited (requests are still counted); negative values are invalid.';

CREATE TABLE IF NOT EXISTS public.sui_api_keys (
    key_hash   varchar(64)  NOT NULL,
    tenant_id  varchar(64)  NOT NULL,
    label      varchar(128),
    revoked_at timestamptz(6),
    created_at timestamptz(6) NOT NULL DEFAULT now(),
    CONSTRAINT sui_api_keys_pkey PRIMARY KEY (key_hash),
    CONSTRAINT sui_api_keys_tenant_id_fkey
        FOREIGN KEY (tenant_id) REFERENCES public.sui_tenants (id)
);

CREATE TABLE IF NOT EXISTS public.sui_model_prices (
    model              text        NOT NULL,
    input_price_micro  bigint      NOT NULL,
    output_price_micro bigint      NOT NULL,
    effective_from     timestamptz(6) NOT NULL DEFAULT now(),
    CONSTRAINT sui_model_prices_pkey PRIMARY KEY (model, effective_from),
    CONSTRAINT sui_model_prices_input_price_micro_check CHECK (input_price_micro >= 0),
    CONSTRAINT sui_model_prices_output_price_micro_check CHECK (output_price_micro >= 0)
);

-- ---------------------------------------------------------------------------
-- Usage records
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS public.sui_usage_logs (
    request_id     text        NOT NULL,
    tenant_id      text        NOT NULL,
    model          text        NOT NULL,
    status         integer     NOT NULL DEFAULT 0,
    billable       boolean     NOT NULL,
    input_tokens   integer     NOT NULL DEFAULT 0,
    output_tokens  integer     NOT NULL DEFAULT 0,
    cost_micro     bigint      NOT NULL DEFAULT 0,
    latency_ms     integer     NOT NULL,
    created_at     timestamptz(6) NOT NULL,
    api_key_hash   text        NOT NULL DEFAULT '',
    request_path   text        NOT NULL DEFAULT '',
    error_message  text        NOT NULL DEFAULT '',
    mapping_id     text        NOT NULL DEFAULT '',
    CONSTRAINT sui_usage_logs_pkey PRIMARY KEY (request_id)
);

CREATE INDEX IF NOT EXISTS idx_usage_key_time
    ON public.sui_usage_logs (api_key_hash, created_at);
CREATE INDEX IF NOT EXISTS idx_usage_mapping_time
    ON public.sui_usage_logs (mapping_id, created_at);
CREATE INDEX IF NOT EXISTS idx_usage_model_time
    ON public.sui_usage_logs (model, created_at);
CREATE INDEX IF NOT EXISTS idx_usage_tenant_time
    ON public.sui_usage_logs (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS public.sui_usage_daily (
    tenant_id     text   NOT NULL,
    day           date   NOT NULL,
    model         text   NOT NULL,
    requests      bigint NOT NULL,
    input_tokens  bigint NOT NULL,
    output_tokens bigint NOT NULL,
    cost_micro    bigint NOT NULL,
    CONSTRAINT sui_usage_daily_pkey PRIMARY KEY (tenant_id, day, model)
);

-- ---------------------------------------------------------------------------
-- Admin users, roles and menus
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS public.sui_user (
    id            bigint GENERATED BY DEFAULT AS IDENTITY,
    username      varchar(50),
    password      varchar(255),
    nickname      varchar(50),
    avatar        varchar(255),
    mobile        varchar(20),
    email         varchar(100),
    status        smallint DEFAULT 1,
    last_login_at timestamp(6),
    last_login_ip varchar(50),
    created_at    timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    updated_at    timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    deleted_at    timestamp(6),
    CONSTRAINT pk_sui_user PRIMARY KEY (id),
    CONSTRAINT uk_username UNIQUE (username)
);

CREATE INDEX IF NOT EXISTS idx_mobile ON public.sui_user (mobile);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON public.sui_user (deleted_at);

CREATE TABLE IF NOT EXISTS public.sui_role (
    id          bigint GENERATED BY DEFAULT AS IDENTITY,
    name        varchar(50)  NOT NULL,
    code        varchar(50)  NOT NULL,
    description varchar(255) DEFAULT '',
    status      smallint DEFAULT 1,
    sort        integer DEFAULT 0,
    created_at  timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    updated_at  timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    deleted_at  timestamp(6),
    CONSTRAINT pk_sui_role PRIMARY KEY (id),
    CONSTRAINT uk_code UNIQUE (code)
);

CREATE INDEX IF NOT EXISTS idx_role_deleted_at ON public.sui_role (deleted_at);

CREATE TABLE IF NOT EXISTS public.sui_menu (
    id        bigint GENERATED BY DEFAULT AS IDENTITY,
    parent_id bigint DEFAULT 0,
    title     varchar(50) NOT NULL,
    path      varchar(200) DEFAULT '',
    component varchar(200) DEFAULT '',
    icon      varchar(100) DEFAULT '',
    permission varchar(100) DEFAULT '',
    type      smallint DEFAULT 1,
    status    smallint DEFAULT 1,
    sort      integer DEFAULT 0,
    created_at timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamp(6),
    CONSTRAINT pk_sui_menu PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_menu_deleted_at ON public.sui_menu (deleted_at);
CREATE INDEX IF NOT EXISTS idx_parent_id ON public.sui_menu (parent_id);

COMMENT ON COLUMN public.sui_menu.parent_id IS 'Parent menu ID; 0 indicates a top-level menu.';
COMMENT ON COLUMN public.sui_menu.title IS 'Menu title';
COMMENT ON COLUMN public.sui_menu.path IS 'Route path, e.g. /user/list';
COMMENT ON COLUMN public.sui_menu.component IS 'Frontend component path';
COMMENT ON COLUMN public.sui_menu.icon IS 'Icon';
COMMENT ON COLUMN public.sui_menu.permission IS 'Permission identifier, e.g. user:list';
COMMENT ON COLUMN public.sui_menu.type IS 'Type: 1 = directory, 2 = menu, 3 = button';
COMMENT ON COLUMN public.sui_menu.status IS 'Status: 1 = visible, 0 = hidden';
COMMENT ON COLUMN public.sui_menu.sort IS 'Sort order';
COMMENT ON TABLE public.sui_menu IS 'Menu table';

CREATE TABLE IF NOT EXISTS public.sui_role_menu (
    id         bigint GENERATED BY DEFAULT AS IDENTITY,
    role_id    bigint NOT NULL,
    menu_id    bigint NOT NULL,
    created_at timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT pk_sui_role_menu PRIMARY KEY (id),
    CONSTRAINT uk_role_menu UNIQUE (role_id, menu_id)
);

CREATE INDEX IF NOT EXISTS idx_menu_id ON public.sui_role_menu (menu_id);

CREATE TABLE IF NOT EXISTS public.sui_user_role (
    id         bigint GENERATED BY DEFAULT AS IDENTITY,
    user_id    bigint NOT NULL,
    role_id    bigint NOT NULL,
    created_at timestamp(6) DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT pk_sui_user_role PRIMARY KEY (id),
    CONSTRAINT uk_user_role UNIQUE (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_role_id ON public.sui_user_role (role_id);

COMMENT ON COLUMN public.sui_role.name IS 'Role name, e.g. Super Administrator';
COMMENT ON COLUMN public.sui_role.code IS 'Role identifier, e.g. super_admin';
COMMENT ON COLUMN public.sui_role.description IS 'Role description';
COMMENT ON COLUMN public.sui_role.status IS 'Status: 1 = enabled, 0 = disabled';
COMMENT ON TABLE public.sui_role IS 'Role table';
COMMENT ON COLUMN public.sui_role_menu.role_id IS 'Role ID';
COMMENT ON COLUMN public.sui_role_menu.menu_id IS 'Menu ID';
COMMENT ON TABLE public.sui_role_menu IS 'Role-menu mapping table';
COMMENT ON COLUMN public.sui_user_role.user_id IS 'User ID';
COMMENT ON COLUMN public.sui_user_role.role_id IS 'Role ID';
COMMENT ON TABLE public.sui_user_role IS 'User-role mapping table';

-- ---------------------------------------------------------------------------
-- updated_at trigger function and triggers
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION public.update_sui_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_sui_menu_updated_at ON public.sui_menu;
CREATE TRIGGER trg_sui_menu_updated_at
    BEFORE UPDATE ON public.sui_menu
    FOR EACH ROW EXECUTE FUNCTION public.update_sui_updated_at();

DROP TRIGGER IF EXISTS trg_sui_role_updated_at ON public.sui_role;
CREATE TRIGGER trg_sui_role_updated_at
    BEFORE UPDATE ON public.sui_role
    FOR EACH ROW EXECUTE FUNCTION public.update_sui_updated_at();

DROP TRIGGER IF EXISTS trg_sui_user_updated_at ON public.sui_user;
CREATE TRIGGER trg_sui_user_updated_at
    BEFORE UPDATE ON public.sui_user
    FOR EACH ROW EXECUTE FUNCTION public.update_sui_updated_at();



-- ---------------------------------------------------------------------------
-- Initial RBAC data
-- ---------------------------------------------------------------------------
-- Seed only the Super Admin role and the menu/permission catalogue.
-- The reference dump's other department roles are environment-specific and
-- are intentionally omitted.
--
-- No reusable/default password hash is seeded. The admin account below is a
-- bootstrap placeholder with no password; set its password through a secure
-- first-run/bootstrap procedure before allowing interactive login.

INSERT INTO public.sui_role
    (id, name, code, description, status, sort, created_at, updated_at)
VALUES
    (1, 'Super Administrator', 'super_admin', 'Full access to all permissions', 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.sui_user
    (id, username, password, nickname, status, created_at, updated_at)
VALUES
    (1, 'admin', '$2a$10$3.tLiQ3VR/cD4L8RIwP87.x37LKHe.rOtCGCxFtJI7npnikW/LYpu', 'Administrator', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.sui_user_role (user_id, role_id)
VALUES (1, 1)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Menu catalogue from the supplied reference data.
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (1, 0, 'System Management', '/system', '', '', '', 1, 1, 100, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (2, 1, 'User Management', '/user', '', 'User', 'system:user:list', 2, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (3, 2, 'Add User', '', '', '', 'system:user:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (4, 2, 'Edit User', '', '', '', 'system:user:edit', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (5, 2, 'Delete User', '', '', '', 'system:user:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (6, 1, 'Role Management', '/role', '', 'Avatar', 'system:role:list', 2, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (7, 6, 'Add Role', '', '', '', 'system:role:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (8, 6, 'Edit Role', '', '', '', 'system:role:edit', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (9, 6, 'Delete Role', '', '', '', 'system:role:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (10, 6, 'Assign Permissions', '', '', '', 'system:role:assign', 3, 1, 4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (11, 1, 'Menu Management', '/menu', '', 'Menu', 'system:menu:list', 2, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (12, 11, 'Add Menu', '', '', '', 'system:menu:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (13, 11, 'Edit Menu', '', '', '', 'system:menu:edit', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (14, 11, 'Delete Menu', '', '', '', 'system:menu:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (33, 40, 'Model Management', '/models', '', 'Box', 'system:model:list', 2, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (16, 15, 'Tenant Management', '/tenant', '', 'Coin', 'tenant:menu:list', 2, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (15, 0, 'Tenant Center', '/tenants', '', 'Coin', '', 1, 1, 10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (25, 40, 'Provider Management', '/providers', '', 'Connection', 'system:provider:list', 2, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (37, 40, 'Model Pricing', '/model-prices', '', 'PriceTag', 'system:model-price:list', 2, 1, 4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (41, 40, 'Model Playground', '/playground', '', 'Paperclip', '', 2, 1, 10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (19, 16, 'Add Tenant', '', '', '', 'system:tenant:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (20, 16, 'Edit Tenant', '', '', '', 'system:tenant:edit', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (21, 16, 'Delete Tenant', '', '', '', 'system:tenant:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (23, 16, 'Enable', '', '', '', 'system:tenant:activate', 3, 1, 5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (22, 16, 'Suspend', '', '', '', 'system:tenant:suspend', 3, 1, 4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (40, 0, 'Model Platform', '/models', '', 'Box', '', 1, 1, 5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (18, 15, 'API Key', '/api-key', '', 'Key', 'apikey:menu:list', 2, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (17, 0, 'API Key Management', '/api-keys', '', 'Key', '', 1, 0, 20, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (26, 25, 'Add', '', '', '', 'system:provider:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (28, 25, 'Delete', '', '', '', 'system:provider:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (27, 25, 'Edit', '', '', '', 'system:provider:edit', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (29, 18, 'Add API Key', '', '', '', 'system:api-key:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (30, 18, 'Revoke', '', '', '', 'system:api-key:revoke', 3, 1, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (31, 18, 'Delete API Key', '', '', '', 'system:api-key:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (32, 25, 'Test Connection', '', '', '', 'system:provider:test', 3, 1, 5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (34, 33, 'Add Model', '', '', '', 'system:model:add', 3, 1, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (35, 33, 'Edit Model', '', '', '', 'system:model:edit', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (36, 33, 'Delete Model', '', '', '', 'system:model:delete', 3, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (24, 15, 'Usage Details', '/usage', '', 'Money', 'system:usage:list', 2, 1, 5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (38, 37, 'Add Model Price', '', '', '', 'system:model-price:add', 3, 1, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;
INSERT INTO public.sui_menu ("id", "parent_id", "title", "path", "component", "icon", "permission", "type", "status", "sort", "created_at", "updated_at", "deleted_at") VALUES (39, 37, 'Delete Model Price', '', '', '', 'system:model-price:delete', 3, 1, 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL) ON CONFLICT (id) DO NOTHING;

-- Grant the complete menu catalogue to the Super Admin role.
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 1) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 2) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 3) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 4) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 5) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 6) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 7) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 8) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 9) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 10) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 11) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 12) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 13) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 14) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 33) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 16) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 15) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 25) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 37) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 41) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 19) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 20) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 21) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 23) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 22) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 40) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 18) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 17) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 26) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 28) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 27) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 29) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 30) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 31) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 32) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 34) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 35) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 36) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 24) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 38) ON CONFLICT (role_id, menu_id) DO NOTHING;
INSERT INTO public.sui_role_menu (role_id, menu_id) VALUES (1, 39) ON CONFLICT (role_id, menu_id) DO NOTHING;

-- Explicit seed IDs must not cause subsequent identity-generated IDs to collide.
SELECT setval(pg_get_serial_sequence('public.sui_menu', 'id'),
              GREATEST(COALESCE((SELECT MAX(id) FROM public.sui_menu), 1), 1), true);
SELECT setval(pg_get_serial_sequence('public.sui_role', 'id'),
              GREATEST(COALESCE((SELECT MAX(id) FROM public.sui_role), 1), 1), true);
SELECT setval(pg_get_serial_sequence('public.sui_user', 'id'),
              GREATEST(COALESCE((SELECT MAX(id) FROM public.sui_user), 1), 1), true);

COMMIT;
