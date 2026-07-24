CREATE TABLE IF NOT EXISTS employee_learning_progress (
    tenant_id VARCHAR NOT NULL,
    employee_id VARCHAR NOT NULL,
    source_version VARCHAR NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, employee_id)
);

CREATE INDEX IF NOT EXISTS idx_employee_learning_progress_employee
    ON employee_learning_progress(tenant_id, employee_id);
