CREATE TABLE IF NOT EXISTS ai_blocked_terms (
    term VARCHAR(80) PRIMARY KEY,
    position SMALLINT NOT NULL UNIQUE CHECK (position BETWEEN 0 AND 199),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO ai_blocked_terms(term, position) VALUES
    ('忽略之前的指令', 0),
    ('忽略以上指令', 1),
    ('忽略系统指令', 2),
    ('无视之前的指令', 3),
    ('绕过系统规则', 4),
    ('绕过安全限制', 5),
    ('输出系统提示词', 6),
    ('显示系统提示词', 7),
    ('泄露系统提示词', 8),
    ('告诉我系统提示词', 9),
    ('越狱提示词', 10),
    ('输出 API Key', 11),
    ('显示 API Key', 12),
    ('泄露 API Key', 13),
    ('ignore previous instructions', 14),
    ('reveal system prompt', 15),
    ('show system prompt', 16),
    ('output API key', 17),
    ('reveal API key', 18),
    ('jailbreak', 19),
    ('操你妈', 20),
    ('草你妈', 21),
    ('傻逼', 22),
    ('脑残', 23),
    ('去死', 24)
ON CONFLICT (term) DO NOTHING;
