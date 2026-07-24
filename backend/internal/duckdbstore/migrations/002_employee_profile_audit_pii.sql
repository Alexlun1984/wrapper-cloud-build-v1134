CREATE TABLE IF NOT EXISTS audit_pii_payloads (
    event_id VARCHAR PRIMARY KEY REFERENCES audit_events(event_id),
    tenant_id VARCHAR NOT NULL,
    payload JSON NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS audit_pii_payloads_expiry_idx
    ON audit_pii_payloads (tenant_id, expires_at);
