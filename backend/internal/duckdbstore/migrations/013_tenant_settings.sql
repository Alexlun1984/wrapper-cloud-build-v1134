CREATE TABLE IF NOT EXISTS tenant_settings (
	tenant_id VARCHAR PRIMARY KEY,
	version INTEGER NOT NULL,
	payload JSON NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL
);
