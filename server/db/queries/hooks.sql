-- name: CreateHook :one
INSERT INTO hooks (workflow_id, cursor, floor)
VALUES (@workflow_id, @cursor, @cursor)
RETURNING *;

-- name: GetHookForWorkflow :one
SELECT * FROM hooks WHERE workflow_id = @workflow_id;

-- Hooks of the enabled workflows, for the hook worker.
-- name: ListHooksToPoll :many
SELECT hooks.* FROM hooks
JOIN workflows ON workflows.id = hooks.workflow_id
WHERE workflows.enabled
ORDER BY hooks.polled_at NULLS FIRST, hooks.id;

-- The occurrence key. One row affected: new occurrence, start a run. None: seen
-- already, start nothing. It runs in the same transaction as CreateRun and
-- AdvanceCursor.
-- name: RecordOccurrence :execrows
INSERT INTO hook_occurrences (hook_id, occurrence)
VALUES (@hook_id, @occurrence)
ON CONFLICT (hook_id, occurrence) DO NOTHING;

-- name: AdvanceCursor :execrows
UPDATE hooks SET cursor = @cursor, polled_at = now() WHERE id = @id;

-- name: DeleteHook :execrows
DELETE FROM hooks WHERE id = @id;

-- name: CreateRun :one
INSERT INTO runs (workflow_id, hook_id, occurrence, trigger_values)
VALUES (@workflow_id, @hook_id, @occurrence, @trigger_values)
RETURNING *;

-- name: FinishRun :one
UPDATE runs SET status = @status, reason = sqlc.narg('reason'), finished_at = now()
WHERE id = @id AND status = 'running'
RETURNING *;

-- name: GetRun :one
SELECT runs.* FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.id = @id AND workflows.owner_id = @owner_id;

-- name: ListRuns :many
SELECT runs.* FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.workflow_id = @workflow_id AND workflows.owner_id = @owner_id
ORDER BY runs.id DESC
LIMIT @page_size;
