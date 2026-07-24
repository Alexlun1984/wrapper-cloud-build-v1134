CREATE TABLE IF NOT EXISTS learning_material_catalog (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    course_id VARCHAR NOT NULL,
    position INTEGER NOT NULL,
    payload JSON NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_learning_material_catalog_course
    ON learning_material_catalog(tenant_id, course_id, position, id);
