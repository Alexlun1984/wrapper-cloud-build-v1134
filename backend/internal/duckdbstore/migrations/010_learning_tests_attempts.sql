CREATE TABLE IF NOT EXISTS learning_test_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    course_id VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_learning_test_course
ON learning_test_catalog(tenant_id, course_id, status);

CREATE TABLE IF NOT EXISTS learning_test_attempts (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    test_id VARCHAR NOT NULL,
    employee_id VARCHAR NOT NULL,
    attempt_number INTEGER NOT NULL,
    status VARCHAR NOT NULL,
    score_percent INTEGER NOT NULL,
    test_version INTEGER NOT NULL,
    payload JSON NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, test_id, employee_id, attempt_number)
);

CREATE INDEX IF NOT EXISTS idx_learning_test_attempt_employee
ON learning_test_attempts(tenant_id, employee_id, test_id, submitted_at);
