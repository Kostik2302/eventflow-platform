CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL,
    properties JSONB NOT NULL DEFAULT '{}'::jsonb,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS events_occurred_at_idx ON events (occurred_at DESC);
CREATE INDEX IF NOT EXISTS events_type_occurred_at_idx ON events (event_type, occurred_at DESC);
CREATE INDEX IF NOT EXISTS events_user_occurred_at_idx ON events (user_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS events_properties_idx ON events USING GIN (properties);
