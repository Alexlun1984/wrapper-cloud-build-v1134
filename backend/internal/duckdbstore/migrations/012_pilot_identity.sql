-- Repair fresh databases affected by the historical duplicate 004 migration
-- number. IF NOT EXISTS keeps this safe for databases where teams already exist.
CREATE TABLE IF NOT EXISTS teams (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    branch_id VARCHAR NOT NULL,
    master_id VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS teams_order_idx
    ON teams (tenant_id, status, branch_id, id);

-- The inverse repair: older databases may have applied 004_teams before the
-- skill migration with the same numeric prefix.
CREATE TABLE IF NOT EXISTS skill_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    code VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    status VARCHAR NOT NULL,
    version BIGINT NOT NULL CHECK (version >= 1),
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS skill_catalog_order_idx
    ON skill_catalog (tenant_id, status, position, id);

CREATE TABLE IF NOT EXISTS skill_kits (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    code VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    status VARCHAR NOT NULL,
    version BIGINT NOT NULL CHECK (version >= 1),
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS skill_kits_order_idx
    ON skill_kits (tenant_id, status, position, id);

CREATE TABLE IF NOT EXISTS skill_kit_items (
    tenant_id VARCHAR NOT NULL,
    kit_id VARCHAR NOT NULL,
    skill_id VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    required BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (tenant_id, kit_id, skill_id)
);

CREATE INDEX IF NOT EXISTS skill_kit_items_skill_idx
    ON skill_kit_items (tenant_id, skill_id, kit_id);

CREATE TABLE IF NOT EXISTS user_accounts (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    email VARCHAR NOT NULL,
    role VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    version BIGINT NOT NULL CHECK (version >= 1),
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, email)
);

CREATE INDEX IF NOT EXISTS user_accounts_lookup_idx
    ON user_accounts (tenant_id, status, role, email);

CREATE TABLE IF NOT EXISTS auth_credentials (
    tenant_id VARCHAR NOT NULL,
    user_id VARCHAR NOT NULL,
    password_salt BLOB NOT NULL,
    password_hash BLOB NOT NULL,
    iterations INTEGER NOT NULL CHECK (iterations >= 100000),
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, user_id)
);
