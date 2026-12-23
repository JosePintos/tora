-- CountLoginAttempt adds one attempt and returns the new count. A window that
-- started at or before @expired_at is over, so the count restarts at 1.
--
-- It is one statement on purpose: the row lock makes parallel attempts queue,
-- so each gets a different count. Reading first and writing after would let
-- them all see the same one. The count stops at @max_count, and an attempt
-- never moves the start of a window that is still open.
-- name: CountLoginAttempt :one
INSERT INTO login_attempts (key, window_started_at, failures)
VALUES (@key, @now, 1)
ON CONFLICT (key) DO UPDATE
SET failures = CASE
        WHEN login_attempts.window_started_at <= @expired_at THEN 1
        ELSE LEAST(login_attempts.failures + 1, @max_count::bigint)
    END,
    window_started_at = CASE
        WHEN login_attempts.window_started_at <= @expired_at THEN EXCLUDED.window_started_at
        ELSE login_attempts.window_started_at
    END
RETURNING failures;

-- name: LockLoginAttempts :one
SELECT failures
FROM login_attempts
WHERE key = $1
FOR UPDATE;

-- name: DecrementLoginAttempts :exec
UPDATE login_attempts
SET failures = failures - 1
WHERE key = $1;

-- name: DeleteLoginAttempts :exec
DELETE FROM login_attempts
WHERE key = $1;

-- DeleteExpiredLoginAttempts removes up to @max_rows rows whose window is over.
-- It skips locked rows, so it never waits for another login. MATERIALIZED makes
-- Postgres run the subquery once, which is what makes the LIMIT hold.
-- name: DeleteExpiredLoginAttempts :exec
WITH expired AS MATERIALIZED (
    SELECT old.key
    FROM login_attempts old
    WHERE old.window_started_at <= @expired_at
    ORDER BY old.window_started_at
    LIMIT @max_rows
    FOR UPDATE SKIP LOCKED
)
DELETE FROM login_attempts
USING expired
WHERE login_attempts.key = expired.key;
