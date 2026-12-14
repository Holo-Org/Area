-- +goose Up

-- A local account has a username. An account that signed up through an identity
-- provider may have none, so the column is nullable; the service never creates a
-- local account without one.
ALTER TABLE accounts ADD COLUMN username text CHECK (username <> '');

CREATE UNIQUE INDEX accounts_username_key ON accounts (lower(username));

-- Address uniqueness applies to confirmed addresses only: several unconfirmed
-- sign-ups may share one, and the first to confirm wins.
DROP INDEX accounts_email_key;
CREATE UNIQUE INDEX accounts_confirmed_email_key ON accounts (lower(email))
    WHERE email_confirmed_at IS NOT NULL;
CREATE INDEX accounts_email_idx ON accounts (lower(email));

-- At most one live code per account: a new one replaces the old.
CREATE TABLE email_codes (
    account_id bigint      PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    salt       bytea       NOT NULL,
    code_hash  bytea       NOT NULL,
    attempts   smallint    NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- The token itself is never stored, only the SHA-256 of it.
CREATE TABLE sessions (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id       bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    verifier         bytea       NOT NULL UNIQUE,
    kind             text        NOT NULL CHECK (kind IN ('web', 'android')),
    authenticated_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at     timestamptz NOT NULL DEFAULT now(),
    expires_at       timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sessions_account_id_idx ON sessions (account_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

-- +goose Down
DROP TABLE sessions;
DROP TABLE email_codes;
DROP INDEX accounts_email_idx;
DROP INDEX accounts_confirmed_email_key;
CREATE UNIQUE INDEX accounts_email_key ON accounts (lower(email));
DROP INDEX accounts_username_key;
ALTER TABLE accounts DROP COLUMN username;
