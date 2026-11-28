ALTER TABLE instruments
    ADD COLUMN IF NOT EXISTS target_spec TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS calibration_interval_days INT NOT NULL DEFAULT 365;

---- create above / drop below ----

ALTER TABLE instruments
    DROP COLUMN IF EXISTS calibration_interval_days,
    DROP COLUMN IF EXISTS target_spec;
