-- +goose Up
CREATE TABLE hook_state (
    hook_id TEXT PRIMARY KEY,
    cursor  BIGINT NOT NULL
);

CREATE TABLE processed_events (
    hook_id        TEXT NOT NULL,
    event_id       TEXT NOT NULL,
    first_seen_via TEXT NOT NULL,
    seen_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (hook_id, event_id)
);

CREATE TABLE executions (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hook_id          TEXT NOT NULL,
    event_id         TEXT NOT NULL,
    via              TEXT NOT NULL,
    event_created_at TIMESTAMPTZ NOT NULL,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE executions;
DROP TABLE processed_events;
DROP TABLE hook_state;
