-- +goose Up

CREATE TABLE accounts (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email              text        NOT NULL CHECK (email <> ''),
    email_confirmed_at timestamptz,
    password_hash      text,
    password_pepper_id smallint    NOT NULL DEFAULT 0,
    created_at         timestamptz NOT NULL DEFAULT now(),
    CHECK (password_hash IS NOT NULL OR password_pepper_id = 0)
);

CREATE UNIQUE INDEX accounts_email_key ON accounts (lower(email));

CREATE TABLE external_identities (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    provider   text        NOT NULL CHECK (provider <> ''),
    subject    text        NOT NULL CHECK (subject <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, subject)
);

CREATE INDEX external_identities_account_id_idx ON external_identities (account_id);

CREATE TABLE subscriptions (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    service    text        NOT NULL CHECK (service <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (account_id, service)
);

CREATE TABLE workflows (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id   bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    name       text        NOT NULL CHECK (name <> ''),
    enabled    boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX workflows_owner_id_idx ON workflows (owner_id);

CREATE TABLE nodes (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint   NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    parent_id   bigint   REFERENCES nodes (id) ON DELETE CASCADE,
    kind        text     NOT NULL CHECK (kind IN ('trigger', 'condition', 'reaction')),
    branch      text     CHECK (branch IN ('then', 'else')),
    position    integer  NOT NULL DEFAULT 0 CHECK (position >= 0),
    service     text,
    action      text,
    settings    jsonb    NOT NULL DEFAULT '{}'::jsonb,
    CHECK ((kind = 'condition' AND service IS NULL AND action IS NULL)
        OR (kind <> 'condition' AND service IS NOT NULL AND action IS NOT NULL)),
    CHECK ((kind = 'trigger') = (parent_id IS NULL)),
    CHECK (branch IS NULL OR parent_id IS NOT NULL)
);

CREATE INDEX nodes_workflow_id_idx ON nodes (workflow_id);
CREATE INDEX nodes_parent_id_idx ON nodes (parent_id);
CREATE UNIQUE INDEX nodes_one_trigger_key ON nodes (workflow_id) WHERE kind = 'trigger';

CREATE TABLE hooks (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint      NOT NULL UNIQUE REFERENCES workflows (id) ON DELETE CASCADE,
    cursor     text        NOT NULL,
    floor      text        NOT NULL,
    polled_at  timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE hook_occurrences (
    hook_id    bigint      NOT NULL REFERENCES hooks (id) ON DELETE CASCADE,
    occurrence text        NOT NULL CHECK (occurrence <> ''),
    seen_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (hook_id, occurrence)
);

CREATE TABLE runs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint      NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    hook_id     bigint      NOT NULL,
    occurrence  text        NOT NULL,
    status      text        NOT NULL DEFAULT 'running'
                CHECK (status IN ('running', 'succeeded', 'failed', 'stopped')),
    reason      text,
    trigger_values jsonb    NOT NULL DEFAULT '{}'::jsonb,
    started_at  timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    UNIQUE (hook_id, occurrence),
    FOREIGN KEY (hook_id, occurrence) REFERENCES hook_occurrences (hook_id, occurrence) ON DELETE CASCADE,
    CHECK ((status = 'running') = (finished_at IS NULL))
);

CREATE INDEX runs_workflow_id_started_at_idx ON runs (workflow_id, started_at DESC);

-- +goose Down
DROP TABLE runs;
DROP TABLE hook_occurrences;
DROP TABLE hooks;
DROP TABLE nodes;
DROP TABLE workflows;
DROP TABLE subscriptions;
DROP TABLE external_identities;
DROP TABLE accounts;
