-- +goose Up
-- An occurrence is "overlap only" when it was new to the hook, yet older than the
-- hook's cursor: a poll that read strictly after the cursor would have missed it.
-- The count over real use says whether the overlap window ever earns its cost.
ALTER TABLE hook_occurrences ADD COLUMN overlap_only boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE hook_occurrences DROP COLUMN overlap_only;
