-- +goose Up
CREATE TABLE accounts (
    id    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL UNIQUE
);

CREATE TABLE workflows (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    name     TEXT NOT NULL,
    enabled  BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX workflows_owner_id_id ON workflows (owner_id, id);

CREATE TABLE nodes (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workflow_id BIGINT NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('trigger', 'condition', 'reaction')),
    UNIQUE (workflow_id, position)
);

-- +goose Down
DROP TABLE nodes;
DROP TABLE workflows;
DROP TABLE accounts;
