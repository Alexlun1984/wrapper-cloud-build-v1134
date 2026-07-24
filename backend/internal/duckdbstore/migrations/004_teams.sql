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
