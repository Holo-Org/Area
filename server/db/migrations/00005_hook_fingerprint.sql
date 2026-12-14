-- +goose Up
-- What a hook was made for: its trigger's service, action and settings, as the
-- workflow held them. A workflow whose trigger changes no longer matches, and the
-- runner replaces its hook, since the old cursor and the occurrences it has seen
-- belong to another trigger. A hook made before this column has none, and is
-- replaced once as well.
ALTER TABLE hooks ADD COLUMN fingerprint text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE hooks DROP COLUMN fingerprint;
