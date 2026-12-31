-- +goose Up
-- record is what engine.Record holds. node and missing say where a run failed or
-- stopped, and on which key path.
ALTER TABLE runs
    ADD COLUMN record  jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN node    text,
    ADD COLUMN missing text;

-- +goose Down
ALTER TABLE runs DROP COLUMN record, DROP COLUMN node, DROP COLUMN missing;
