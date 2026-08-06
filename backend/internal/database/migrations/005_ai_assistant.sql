ALTER TABLE users
    ADD COLUMN IF NOT EXISTS risk_profile VARCHAR(16) NOT NULL DEFAULT 'balanced';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_risk_profile_check;
ALTER TABLE users
    ADD CONSTRAINT users_risk_profile_check
    CHECK (risk_profile IN ('cautious', 'steady', 'balanced', 'growth', 'aggressive'));

CREATE TABLE IF NOT EXISTS ai_providers (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    protocol VARCHAR(32) NOT NULL CHECK (protocol IN ('openai_chat', 'openai_responses', 'anthropic_messages')),
    base_url TEXT NOT NULL,
    model VARCHAR(120) NOT NULL,
    encrypted_api_key BYTEA,
    key_hint VARCHAR(12) NOT NULL DEFAULT '',
    max_output_tokens INTEGER NOT NULL DEFAULT 1200 CHECK (max_output_tokens BETWEEN 64 AND 8192),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ai_providers_default_requires_enabled CHECK (NOT is_default OR enabled)
);

CREATE UNIQUE INDEX IF NOT EXISTS ai_providers_name_unique
    ON ai_providers (LOWER(name));
CREATE UNIQUE INDEX IF NOT EXISTS ai_providers_single_default
    ON ai_providers (is_default) WHERE is_default;

CREATE TABLE IF NOT EXISTS ai_conversations (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_id UUID REFERENCES ai_providers(id) ON DELETE SET NULL,
    provider_name VARCHAR(100) NOT NULL,
    protocol VARCHAR(32) NOT NULL CHECK (protocol IN ('openai_chat', 'openai_responses', 'anthropic_messages')),
    base_url TEXT NOT NULL,
    model VARCHAR(120) NOT NULL,
    portfolio_id UUID REFERENCES portfolios(id) ON DELETE SET NULL,
    portfolio_name VARCHAR(150) NOT NULL DEFAULT '',
    risk_profile VARCHAR(16) NOT NULL CHECK (risk_profile IN ('cautious', 'steady', 'balanced', 'growth', 'aggressive')),
    title VARCHAR(160) NOT NULL DEFAULT '新对话',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_message_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ai_conversations_user_recent
    ON ai_conversations (user_id, last_message_at DESC);

CREATE TABLE IF NOT EXISTS ai_messages (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES ai_conversations(id) ON DELETE CASCADE,
    sequence_number BIGSERIAL NOT NULL,
    role VARCHAR(16) NOT NULL CHECK (role IN ('user', 'assistant')),
    content TEXT NOT NULL DEFAULT '',
    target_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(16) NOT NULL CHECK (status IN ('streaming', 'complete', 'cancelled', 'error')),
    provider_name VARCHAR(100) NOT NULL DEFAULT '',
    model VARCHAR(120) NOT NULL DEFAULT '',
    error_code VARCHAR(80) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS ai_messages_conversation_sequence
    ON ai_messages (conversation_id, sequence_number);
