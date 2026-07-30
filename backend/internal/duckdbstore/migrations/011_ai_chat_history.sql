CREATE TABLE IF NOT EXISTS ai_chat_history (
    tenant_id VARCHAR NOT NULL,
    id VARCHAR NOT NULL,
    actor_id VARCHAR NOT NULL,
    question VARCHAR NOT NULL,
    answer JSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_ai_chat_history_actor
ON ai_chat_history (tenant_id, actor_id, created_at);
