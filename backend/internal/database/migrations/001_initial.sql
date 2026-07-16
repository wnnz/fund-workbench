CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    username VARCHAR(64) NOT NULL UNIQUE,
    display_name VARCHAR(100) NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(16) NOT NULL CHECK (role IN ('admin', 'member')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    csrf_hash CHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_user ON auth_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_expiry ON auth_sessions(expires_at);

CREATE TABLE IF NOT EXISTS funds (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(12) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    family_key VARCHAR(200) NOT NULL,
    category VARCHAR(60) NOT NULL DEFAULT '其他',
    pinyin VARCHAR(200),
    fund_company VARCHAR(200),
    manager VARCHAR(200),
    established_on DATE,
    latest_size NUMERIC(20,4),
    benchmark TEXT,
    fees JSONB NOT NULL DEFAULT '{}'::jsonb,
    source VARCHAR(32) NOT NULL,
    data_as_of DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_funds_name ON funds(name);
CREATE INDEX IF NOT EXISTS idx_funds_family ON funds(family_key);
CREATE INDEX IF NOT EXISTS idx_funds_category ON funds(category);

CREATE TABLE IF NOT EXISTS fund_nav (
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    nav_date DATE NOT NULL,
    unit_nav NUMERIC(20,8),
    accum_nav NUMERIC(20,8),
    daily_return NUMERIC(16,8),
    source VARCHAR(32) NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fund_id, nav_date)
);
CREATE INDEX IF NOT EXISTS idx_fund_nav_date ON fund_nav(nav_date DESC);

CREATE TABLE IF NOT EXISTS ranking_snapshots (
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    as_of DATE NOT NULL,
    unit_nav NUMERIC(20,8),
    daily_return NUMERIC(16,8),
    return_1w NUMERIC(16,8),
    return_1m NUMERIC(16,8),
    return_3m NUMERIC(16,8),
    return_6m NUMERIC(16,8),
    return_1y NUMERIC(16,8),
    return_2y NUMERIC(16,8),
    return_3y NUMERIC(16,8),
    return_ytd NUMERIC(16,8),
    return_since NUMERIC(16,8),
    fee_text VARCHAR(80),
    source VARCHAR(32) NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fund_id, as_of)
);

CREATE TABLE IF NOT EXISTS fund_holdings (
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    report_period VARCHAR(40) NOT NULL,
    security_code VARCHAR(20) NOT NULL,
    security_name VARCHAR(100) NOT NULL,
    position_rank INTEGER,
    weight NUMERIC(12,6),
    shares NUMERIC(24,6),
    market_value NUMERIC(24,6),
    source VARCHAR(32) NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fund_id, report_period, security_code)
);

CREATE TABLE IF NOT EXISTS industry_allocations (
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    as_of DATE NOT NULL,
    industry VARCHAR(120) NOT NULL,
    weight NUMERIC(12,6),
    market_value NUMERIC(24,6),
    source VARCHAR(32) NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fund_id, as_of, industry)
);

CREATE TABLE IF NOT EXISTS analysis_snapshots (
    id BIGSERIAL PRIMARY KEY,
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    as_of DATE NOT NULL,
    metrics JSONB NOT NULL,
    research_score NUMERIC(8,4),
    score_components JSONB NOT NULL DEFAULT '{}'::jsonb,
    coverage VARCHAR(32) NOT NULL,
    source VARCHAR(32) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (fund_id, as_of)
);

CREATE TABLE IF NOT EXISTS model_runs (
    id BIGSERIAL PRIMARY KEY,
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    trained_through DATE NOT NULL,
    status VARCHAR(32) NOT NULL,
    reason TEXT,
    sample_count INTEGER NOT NULL,
    auc NUMERIC(12,8),
    brier NUMERIC(12,8),
    baseline_brier NUMERIC(12,8),
    probability_up NUMERIC(12,8),
    return_p10 NUMERIC(12,8),
    return_p50 NUMERIC(12,8),
    return_p90 NUMERIC(12,8),
    feature_contributions JSONB NOT NULL DEFAULT '[]'::jsonb,
    model_version VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_model_runs_fund ON model_runs(fund_id, created_at DESC);

CREATE TABLE IF NOT EXISTS watchlist_items (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fund_id BIGINT NOT NULL REFERENCES funds(id) ON DELETE CASCADE,
    alipay_confirmed_at TIMESTAMPTZ,
    note VARCHAR(500),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, fund_id)
);

CREATE TABLE IF NOT EXISTS sync_jobs (
    id UUID PRIMARY KEY,
    job_type VARCHAR(40) NOT NULL,
    status VARCHAR(24) NOT NULL,
    progress INTEGER NOT NULL DEFAULT 0,
    message TEXT,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_sync_jobs_created ON sync_jobs(created_at DESC);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(80) NOT NULL,
    target_type VARCHAR(40),
    target_id VARCHAR(80),
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

