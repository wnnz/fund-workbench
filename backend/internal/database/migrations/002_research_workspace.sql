ALTER TABLE watchlist_items
    ADD COLUMN IF NOT EXISTS group_name VARCHAR(80) NOT NULL DEFAULT '重点观察',
    ADD COLUMN IF NOT EXISTS tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS rating INTEGER CHECK (rating BETWEEN 0 AND 5),
    ADD COLUMN IF NOT EXISTS research_status VARCHAR(32) NOT NULL DEFAULT 'watching';

CREATE TABLE IF NOT EXISTS saved_screens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS alert_rules (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fund_id BIGINT REFERENCES funds(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    metric VARCHAR(40) NOT NULL,
    operator VARCHAR(8) NOT NULL CHECK (operator IN ('gt','gte','lt','lte')),
    threshold NUMERIC(20,8) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_alert_rules_user ON alert_rules(user_id, enabled);

CREATE TABLE IF NOT EXISTS alert_events (
    id UUID PRIMARY KEY,
    rule_id UUID NOT NULL REFERENCES alert_rules(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fund_id BIGINT REFERENCES funds(id) ON DELETE CASCADE,
    message TEXT NOT NULL,
    observed_value NUMERIC(20,8),
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_alert_events_user ON alert_events(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS portfolios (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    benchmark_code VARCHAR(12) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS portfolio_transactions (
    id UUID PRIMARY KEY,
    portfolio_id UUID NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    transaction_type VARCHAR(16) NOT NULL CHECK (transaction_type IN ('buy','sell','dividend','fee')),
    transaction_date DATE NOT NULL,
    units NUMERIC(24,8) NOT NULL DEFAULT 0,
    amount NUMERIC(24,8) NOT NULL DEFAULT 0,
    fee NUMERIC(24,8) NOT NULL DEFAULT 0,
    note VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_portfolio_transactions_portfolio ON portfolio_transactions(portfolio_id, transaction_date);

CREATE INDEX IF NOT EXISTS idx_model_runs_created ON model_runs(created_at DESC);
