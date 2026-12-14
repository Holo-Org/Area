-- +goose Up
-- A run is the workflow's history, so it outlives the hook that started it: when a
-- changed trigger replaces the hook, its runs stay, with no hook, and keep the key of
-- the occurrence that started them.
ALTER TABLE runs ALTER COLUMN hook_id DROP NOT NULL;
ALTER TABLE runs DROP CONSTRAINT runs_hook_id_occurrence_fkey;
ALTER TABLE runs ADD CONSTRAINT runs_hook_id_occurrence_fkey
    FOREIGN KEY (hook_id, occurrence) REFERENCES hook_occurrences (hook_id, occurrence)
    ON DELETE SET NULL (hook_id);

-- +goose Down
-- The runs of a replaced hook cannot point at an occurrence again, so they go.
DELETE FROM runs WHERE hook_id IS NULL;
ALTER TABLE runs DROP CONSTRAINT runs_hook_id_occurrence_fkey;
ALTER TABLE runs ADD CONSTRAINT runs_hook_id_occurrence_fkey
    FOREIGN KEY (hook_id, occurrence) REFERENCES hook_occurrences (hook_id, occurrence)
    ON DELETE CASCADE;
ALTER TABLE runs ALTER COLUMN hook_id SET NOT NULL;
