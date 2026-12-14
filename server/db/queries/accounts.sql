-- name: CreateAccount :one
INSERT INTO accounts (username, email, password_hash, password_pepper_id)
VALUES (sqlc.narg('username'), @email, sqlc.narg('password_hash'), @password_pepper_id)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = @id;

-- name: GetAccountByUsername :one
SELECT * FROM accounts WHERE lower(username) = lower(@username);

-- name: GetConfirmedAccountByEmail :one
SELECT * FROM accounts
WHERE lower(email) = lower(@email) AND email_confirmed_at IS NOT NULL;

-- After one account confirms an address, the other sign-ups for it are void.
-- name: DeleteOtherUnconfirmedByEmail :execrows
DELETE FROM accounts
WHERE lower(email) = lower(@email) AND email_confirmed_at IS NULL AND id <> @id;

-- Unconfirmed accounts are deleted after a week.
-- name: DeleteStaleUnconfirmedAccounts :execrows
DELETE FROM accounts
WHERE email_confirmed_at IS NULL AND created_at < @older_than;

-- name: ConfirmAccountEmail :one
UPDATE accounts SET email_confirmed_at = now()
WHERE id = @id AND email_confirmed_at IS NULL
RETURNING *;

-- A rehash after a successful check: it applies only if the stored hash is still
-- the one that was checked.
-- name: RehashPassword :execrows
UPDATE accounts SET password_hash = @new_hash, password_pepper_id = @new_pepper_id
WHERE id = @id AND password_hash = @old_hash;

-- name: DeleteAccount :execrows
DELETE FROM accounts WHERE id = @id;

-- name: LinkExternalIdentity :one
INSERT INTO external_identities (account_id, provider, subject)
VALUES (@account_id, @provider, @subject)
RETURNING *;

-- name: GetAccountByExternalIdentity :one
SELECT accounts.* FROM accounts
JOIN external_identities ON external_identities.account_id = accounts.id
WHERE external_identities.provider = @provider AND external_identities.subject = @subject;

-- name: ListExternalIdentities :many
SELECT * FROM external_identities WHERE account_id = @account_id ORDER BY id;

-- name: UnlinkExternalIdentity :execrows
DELETE FROM external_identities WHERE id = @id AND account_id = @account_id;

-- name: SubscribeToService :one
INSERT INTO subscriptions (account_id, service)
VALUES (@account_id, @service)
ON CONFLICT (account_id, service) DO UPDATE SET service = EXCLUDED.service
RETURNING *;

-- name: ListSubscriptions :many
SELECT * FROM subscriptions WHERE account_id = @account_id ORDER BY service;

-- name: Unsubscribe :execrows
DELETE FROM subscriptions WHERE account_id = @account_id AND service = @service;
