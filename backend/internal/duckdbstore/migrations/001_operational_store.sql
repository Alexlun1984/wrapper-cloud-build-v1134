CREATE TABLE IF NOT EXISTS employees (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR NOT NULL,
    display_order INTEGER NOT NULL,
    version BIGINT NOT NULL DEFAULT 1 CHECK (version >= 1),
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS practical_tasks (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR NOT NULL,
    employee_id VARCHAR NOT NULL,
    root_task_id VARCHAR NOT NULL,
    attempt_number INTEGER NOT NULL CHECK (attempt_number >= 1),
    status VARCHAR NOT NULL,
    assigned_reviewer_id VARCHAR,
    version BIGINT NOT NULL CHECK (version >= 1),
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (tenant_id, root_task_id, attempt_number)
);

CREATE TABLE IF NOT EXISTS operations (
    operation_id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR NOT NULL,
    operation_type VARCHAR NOT NULL,
    entity_type VARCHAR NOT NULL,
    entity_id VARCHAR NOT NULL,
    actor_id VARCHAR NOT NULL,
    status VARCHAR NOT NULL CHECK (status IN ('pending', 'completed', 'failed')),
    started_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    error_code VARCHAR
);

CREATE TABLE IF NOT EXISTS audit_events (
    event_id VARCHAR PRIMARY KEY,
    operation_id VARCHAR NOT NULL REFERENCES operations(operation_id),
    tenant_id VARCHAR NOT NULL,
    entity_type VARCHAR NOT NULL,
    entity_id VARCHAR NOT NULL,
    action VARCHAR NOT NULL,
    actor_id VARCHAR NOT NULL,
    actor_role VARCHAR NOT NULL,
    actor_name VARCHAR,
    before_payload JSON,
    after_payload JSON,
    metadata JSON NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS practical_tasks_employee_idx
    ON practical_tasks (tenant_id, employee_id, attempt_number);

CREATE INDEX IF NOT EXISTS audit_events_entity_idx
    ON audit_events (tenant_id, entity_type, entity_id, occurred_at);

CREATE INDEX IF NOT EXISTS audit_events_operation_idx
    ON audit_events (operation_id);
