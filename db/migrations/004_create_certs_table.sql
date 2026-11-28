CREATE TABLE IF NOT EXISTS certificates (
    id TEXT PRIMARY KEY,
    instrument_id TEXT NOT NULL UNIQUE REFERENCES instruments(id),
    certificate_number TEXT UNIQUE NOT NULL,
    calibrated_by TEXT NOT NULL,
    calibration_date DATE NOT NULL,
    expiry_date DATE NOT NULL,
    readings_json JSONB NOT NULL,
    payload_hash TEXT NOT NULL,
    pdf_path TEXT NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

---- create above / drop below ----

DROP TABLE IF EXISTS certificates;
