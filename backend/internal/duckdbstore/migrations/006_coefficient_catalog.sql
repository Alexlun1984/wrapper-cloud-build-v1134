CREATE TABLE IF NOT EXISTS coefficient_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    value DOUBLE NOT NULL,
    position INTEGER NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, value)
);

CREATE INDEX IF NOT EXISTS idx_coefficient_catalog_position
    ON coefficient_catalog(tenant_id, position, id);
