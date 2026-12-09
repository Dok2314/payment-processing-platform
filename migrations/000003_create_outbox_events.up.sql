CREATE TABLE outbox_events(
    id         TEXT PRIMARY KEY,
    payment_id TEXT NOT NULL REFERENCES payments(id),
    event_type TEXT NOT NULL, 
    payload JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX idx_outbox_events_pending
ON outbox_events(created_at)
WHERE processed_at IS NULL;