CREATE TABLE IF NOT EXISTS learning_course_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE TABLE IF NOT EXISTS learning_lesson_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    course_id VARCHAR NOT NULL,
    material_id VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    version INTEGER NOT NULL,
    payload JSON NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_learning_lesson_course
ON learning_lesson_catalog(tenant_id, course_id, position);
