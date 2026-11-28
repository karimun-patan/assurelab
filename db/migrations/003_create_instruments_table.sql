CREATE TABLE IF NOT EXISTS instruments (
    id TEXT PRIMARY KEY,
    tracking_number TEXT UNIQUE NOT NULL,
    instrument_name TEXT NOT NULL,
    model_number TEXT NOT NULL,
    serial_number TEXT NOT NULL,
    owner_name TEXT NOT NULL,
    status TEXT NOT NULL
      DEFAULT 'PENDING' CHECK
              (status IN ('PENDING', 'APPROVED', 'REJECTED', 'REVOKED')),
    rejection_reason TEXT NOT NULL DEFAULT '',
    submitted_by TEXT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_instruments_submitted_by ON instruments(submitted_by);
CREATE INDEX idx_instruments_status ON instruments(status);

---- create above / drop below ----

DROP INDEX IF EXISTS idx_instruments_status;
DROP INDEX IF EXISTS idx_instruments_submitted_by;
DROP TABLE IF EXISTS instruments;
