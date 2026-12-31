-- +goose Up
CREATE INDEX runs_unfinished_idx ON runs (workflow_id, id) WHERE status = 'running';

-- +goose Down
DROP INDEX runs_unfinished_idx;
