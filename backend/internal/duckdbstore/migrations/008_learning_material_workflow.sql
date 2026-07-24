ALTER TABLE learning_material_catalog ADD COLUMN IF NOT EXISTS status VARCHAR DEFAULT 'active';
ALTER TABLE learning_material_catalog ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 1;
ALTER TABLE learning_material_catalog ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE learning_material_catalog ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

UPDATE learning_material_catalog SET status = 'active' WHERE status IS NULL;
UPDATE learning_material_catalog SET version = 1 WHERE version IS NULL;
