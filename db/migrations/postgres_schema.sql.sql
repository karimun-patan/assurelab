-- Enable UUID extension if needed, or use text UUIDs generated in Go
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email CITEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('TECHNICIAN', 'INSPECTOR', 'ADMIN')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE instruments (
    id TEXT PRIMARY KEY,
    tracking_number TEXT UNIQUE NOT NULL,
    instrument_name TEXT NOT NULL,
    model_number TEXT NOT NULL,
    serial_number TEXT NOT NULL,
    owner_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'REVOKED')),
    submitted_by TEXT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE certificates (
    id TEXT PRIMARY KEY,
    instrument_id TEXT NOT NULL REFERENCES instruments(id),
    certificate_number TEXT UNIQUE NOT NULL,
    calibrated_by TEXT NOT NULL,
    calibration_date DATE NOT NULL,
    expiry_date DATE NOT NULL,
    readings_json JSONB NOT NULL,
    payload_hash TEXT NOT NULL, -- HMAC signature to prevent DB tampering
    pdf_path TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE verification_logs (
    id TEXT PRIMARY KEY,
    certificate_id TEXT NOT NULL REFERENCES certificates(id),
    ip_address TEXT,
    user_agent TEXT,
    verified_at TIMESTAMPTZ DEFAULT NOW()
);




-- Session manager

CREATE TABLE sessions (
    token CHAR(43) PRIMARY KEY,
    data BYTEA NOT NULL,
    expiry TIMESTAMP(6) NOT NULL
);

CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- down
DROP INDEX IF EXISTS sessions_expiry_idx;
DROP TABLE IF EXISTS sessions;
