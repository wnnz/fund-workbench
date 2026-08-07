CREATE INDEX IF NOT EXISTS audit_logs_created_at_desc
    ON audit_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS audit_logs_actor_created_at
    ON audit_logs (actor_user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS audit_logs_action_created_at
    ON audit_logs (action, created_at DESC);

CREATE INDEX IF NOT EXISTS ai_messages_created_at_desc
    ON ai_messages (created_at DESC);
