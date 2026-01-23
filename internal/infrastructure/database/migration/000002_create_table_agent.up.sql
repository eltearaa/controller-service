CREATE TABLE IF NOT EXISTS "agent" (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    poll_interval_seconds INTEGER NOT NULL DEFAULT 30,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);