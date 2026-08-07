ALTER TABLE users
    ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;

UPDATE users AS users_target
SET last_login_at = sessions.last_login_at
FROM (
    SELECT user_id, MAX(created_at) AS last_login_at
    FROM auth_sessions
    GROUP BY user_id
) AS sessions
WHERE users_target.id = sessions.user_id
  AND users_target.last_login_at IS NULL;

ALTER TABLE ai_messages
    ADD COLUMN IF NOT EXISTS input_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS output_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS token_usage_estimated BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE ai_messages
    DROP CONSTRAINT IF EXISTS ai_messages_token_usage_check;
ALTER TABLE ai_messages
    ADD CONSTRAINT ai_messages_token_usage_check
    CHECK (input_tokens >= 0 AND output_tokens >= 0 AND total_tokens >= 0);

CREATE INDEX IF NOT EXISTS ai_messages_conversation_created
    ON ai_messages (conversation_id, created_at);

INSERT INTO system_settings(setting_key, setting_value, description)
VALUES
    ('ai_rate_limit_window_minutes', '60'::jsonb, 'AI 用户限流统计窗口，单位为分钟'),
    ('ai_rate_limit_max_messages', '30'::jsonb, '每位用户在统计窗口内最多发送的 AI 消息数，0 表示关闭'),
    ('ai_rate_limit_max_tokens', '200000'::jsonb, '每位用户在统计窗口内最多消耗的 AI Token，0 表示关闭')
ON CONFLICT(setting_key) DO NOTHING;
