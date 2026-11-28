CREATE TABLE verification_logs (
    id TEXT PRIMARY KEY,
    certificate_id TEXT NOT NULL REFERENCES certificates(id),
    ip_address TEXT,
    user_agent TEXT,
    verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_verification_logs_cert_id
  ON verification_logs(certificate_id);

---- create above / drop below ----

DROP INDEX IF EXISTS idx_verification_logs_certificate_id;
DROP TABLE IF EXISTS verification_logs;
