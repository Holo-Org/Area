-- name: UpsertEmailCode :exec
INSERT INTO email_codes (account_id, salt, code_hash, attempts, expires_at, created_at)
VALUES (@account_id, @salt, @code_hash, 0, @expires_at, @now)
ON CONFLICT (account_id) DO UPDATE
SET salt = EXCLUDED.salt, code_hash = EXCLUDED.code_hash, attempts = 0,
    expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at;

-- name: LockEmailCode :one
SELECT * FROM email_codes WHERE account_id = @account_id FOR UPDATE;

-- name: GetEmailCode :one
SELECT * FROM email_codes WHERE account_id = @account_id;

-- name: CountEmailCodeAttempt :exec
UPDATE email_codes SET attempts = attempts + 1 WHERE account_id = @account_id;

-- name: DeleteEmailCode :exec
DELETE FROM email_codes WHERE account_id = @account_id;

-- name: CreateSession :one
INSERT INTO sessions (account_id, verifier, kind, authenticated_at, last_seen_at, expires_at)
VALUES (@account_id, @verifier, @kind, @now, @now, @expires_at)
RETURNING *;

-- name: GetSessionByVerifier :one
SELECT * FROM sessions WHERE verifier = @verifier;

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = @now WHERE id = @id;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = @id;

-- name: DeleteSessionsOfAccountExcept :execrows
DELETE FROM sessions WHERE account_id = @account_id AND id <> @keep_id;

-- Idle limits depend on the kind, so the caller passes both cutoffs.
-- name: DeleteDeadSessions :execrows
DELETE FROM sessions
WHERE expires_at <= @now
   OR (kind = 'web' AND last_seen_at <= @web_idle_cutoff)
   OR (kind = 'android' AND last_seen_at <= @android_idle_cutoff);
