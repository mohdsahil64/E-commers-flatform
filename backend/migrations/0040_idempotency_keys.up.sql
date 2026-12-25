-- Stored results of requests sent with an Idempotency-Key header (checkout,
-- payment start), so a retried request returns the original response instead
-- of creating a second order/payment. Rows are deleted after 24 hours.
CREATE TABLE IF NOT EXISTS idempotency_keys (
    id           TEXT PRIMARY KEY,           -- sha256(user | method | path | client key)
    user_id      TEXT NOT NULL,
    request_hash TEXT NOT NULL,              -- sha256(request body)
    state        TEXT NOT NULL DEFAULT 'processing' CHECK (state IN ('processing', 'done')),
    status_code  INTEGER,
    body         BYTEA,
    content_type TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ix_idempotency_keys_created ON idempotency_keys (created_at);
