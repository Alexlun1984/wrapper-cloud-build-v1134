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
