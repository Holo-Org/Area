-- +goose Up

-- The seven concepts of the product's data: accounts, external identities,
-- subscriptions, workflows, nodes, runs, and the state of hooks. Identifiers
-- are identity columns, never serial: they need no grant on a sequence.

CREATE TABLE accounts (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email              text        NOT NULL CHECK (email <> ''),
    -- Set when the holder typed back the code AREA sent. Null: unconfirmed account.
    email_confirmed_at timestamptz,
    -- One PHC string, e.g. $argon2id$v=19$m=19456,t=2,p=1$salt$tag. Null for an
    -- account that only signs in through a provider.
    password_hash      text,
    -- Which pepper the hash was made with; 0 is none (no pepper at the MVP).
    password_pepper_id smallint    NOT NULL DEFAULT 0,
    created_at         timestamptz NOT NULL DEFAULT now(),
    CHECK (password_hash IS NOT NULL OR password_pepper_id = 0)
);

CREATE UNIQUE INDEX accounts_email_key ON accounts (lower(email));

-- A person as one sign-in provider knows them, linked to exactly one account.
CREATE TABLE external_identities (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    provider   text        NOT NULL CHECK (provider <> ''),
    subject    text        NOT NULL CHECK (subject <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, subject)
);

CREATE INDEX external_identities_account_id_idx ON external_identities (account_id);

-- An account's setup for one service.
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

-- A workflow's trigger, condition and reactions. A node hangs under the node
-- before it; only a node under a condition has a branch.
CREATE TABLE nodes (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint   NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    parent_id   bigint   REFERENCES nodes (id) ON DELETE CASCADE,
    kind        text     NOT NULL CHECK (kind IN ('trigger', 'condition', 'reaction')),
    branch      text     CHECK (branch IN ('then', 'else')),
    position    integer  NOT NULL DEFAULT 0 CHECK (position >= 0),
    -- The Action or REAction, as the catalogue names it. Null for a condition.
    service     text,
    action      text,
    -- Parameters, comparisons and key paths; validated when the workflow is saved.
    settings    jsonb    NOT NULL DEFAULT '{}'::jsonb,
    CHECK ((kind = 'condition' AND service IS NULL AND action IS NULL)
        OR (kind <> 'condition' AND service IS NOT NULL AND action IS NOT NULL)),
    CHECK ((kind = 'trigger') = (parent_id IS NULL)),
    CHECK (branch IS NULL OR parent_id IS NOT NULL)
);

CREATE INDEX nodes_workflow_id_idx ON nodes (workflow_id);
CREATE INDEX nodes_parent_id_idx ON nodes (parent_id);
-- A workflow has one trigger.
CREATE UNIQUE INDEX nodes_one_trigger_key ON nodes (workflow_id) WHERE kind = 'trigger';

-- What watches a service for one workflow's Action. It belongs to one workflow.
CREATE TABLE hooks (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint      NOT NULL UNIQUE REFERENCES workflows (id) ON DELETE CASCADE,
    -- Opaque: only the Action that wrote it can read it, so the store never parses it.
    cursor     text        NOT NULL,
    -- The first cursor; an overlap never reads below it.
    floor      text        NOT NULL,
    polled_at  timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- The occurrences a hook has already seen. The key is what makes a workflow
-- start at most once for each occurrence, however many times it is read.
CREATE TABLE hook_occurrences (
    hook_id    bigint      NOT NULL REFERENCES hooks (id) ON DELETE CASCADE,
    occurrence text        NOT NULL CHECK (occurrence <> ''),
    seen_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (hook_id, occurrence)
);

-- One walk of a workflow's nodes, started by one occurrence.
CREATE TABLE runs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id bigint      NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    hook_id     bigint      NOT NULL,
    occurrence  text        NOT NULL,
    status      text        NOT NULL DEFAULT 'running'
                CHECK (status IN ('running', 'succeeded', 'failed', 'stopped')),
    -- Why a run failed or stopped.
    reason      text,
    -- What the trigger published, for the key paths of the nodes after it.
    trigger_values jsonb    NOT NULL DEFAULT '{}'::jsonb,
    started_at  timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    -- One run for each occurrence.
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
