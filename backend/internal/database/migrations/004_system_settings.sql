CREATE TABLE IF NOT EXISTS system_settings (
    setting_key VARCHAR(80) PRIMARY KEY,
    setting_value JSONB NOT NULL,
    description VARCHAR(300) NOT NULL DEFAULT '',
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO system_settings(setting_key,setting_value,description)
VALUES('registration_enabled','true'::jsonb,'是否允许新用户通过注册页面创建账号')
ON CONFLICT(setting_key) DO NOTHING;
