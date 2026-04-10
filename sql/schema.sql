CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE short_links (
    code VARCHAR(6) PRIMARY KEY,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE,
    max_visits INTEGER DEFAULT -1,
    current_visits INTEGER DEFAULT 0,
    created_ip INET NOT NULL
);

CREATE TABLE access_logs (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    code VARCHAR(6) NOT NULL REFERENCES short_links(code) ON DELETE CASCADE,
    accessed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    ip INET,
    referer TEXT,
    user_agent TEXT,
    country VARCHAR(2),
    region VARCHAR(100),
    city VARCHAR(100)
);

CREATE INDEX idx_short_links_code ON short_links(code);
CREATE INDEX idx_short_links_expires_at ON short_links(expires_at);
CREATE INDEX idx_access_logs_code ON access_logs(code);
CREATE INDEX idx_access_logs_accessed_at ON access_logs(accessed_at);
