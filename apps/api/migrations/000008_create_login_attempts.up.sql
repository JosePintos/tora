-- login_attempts counts recent failed logins, to stop password guessing
-- (docs/specs/_root/0001-deploy-to-aws/index.md, "Login limiter").
--
-- key is the SHA-256 (hex) of "username:<name>" or "ip:<address>". There is no
-- foreign key to users on purpose: names that don't exist are counted too, or
-- the limit would reveal which ones do.

CREATE TABLE login_attempts (
    key               TEXT PRIMARY KEY,
    window_started_at TIMESTAMPTZ NOT NULL,
    failures          INTEGER NOT NULL CHECK (failures > 0)
);

-- Finds the expired rows to delete without reading the whole table.
CREATE INDEX idx_login_attempts_window_started_at ON login_attempts(window_started_at);
