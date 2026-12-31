-- A new hook's first cursor is also its floor, and its fingerprint is the one
-- ListWorkflowsWithoutHook gave. No row comes back when the workflow already has a
-- hook.
-- name: CreateHook :one
INSERT INTO hooks (workflow_id, cursor, floor, fingerprint)
VALUES (@workflow_id, @cursor, @cursor, @fingerprint)
ON CONFLICT (workflow_id) DO NOTHING
RETURNING *;

-- Deletes the hook of a workflow with the occurrences it has seen. Its runs stay.
-- name: DeleteHook :exec
DELETE FROM hooks WHERE workflow_id = @workflow_id;

-- Deletes the hook that a workflow still has while it is disabled.
-- name: DeleteHookOfDisabled :exec
DELETE FROM hooks USING workflows
WHERE workflows.id = hooks.workflow_id AND workflows.id = @workflow_id AND NOT workflows.enabled;

-- Every enabled workflow that has a hook, with what its trigger asks for, least
-- recently checked first.
-- name: ListPollTargets :many
SELECT hooks.id AS hook_id, hooks.workflow_id, hooks.cursor, hooks.floor,
       workflows.owner_id, nodes.service, nodes.action, nodes.settings
FROM hooks
JOIN workflows ON workflows.id = hooks.workflow_id
JOIN nodes ON nodes.workflow_id = workflows.id AND nodes.kind = 'trigger'
WHERE workflows.enabled
ORDER BY hooks.polled_at NULLS FIRST, hooks.id;

-- Enabled workflows still waiting for their hook to be created. The fingerprint is
-- what the hook will be made for: the trigger's service, action and settings.
-- name: ListWorkflowsWithoutHook :many
SELECT workflows.id AS workflow_id, workflows.owner_id,
       nodes.service, nodes.action, nodes.settings,
       (nodes.service || '.' || nodes.action || E'\n' || nodes.settings::text)::text AS fingerprint
FROM workflows
JOIN nodes ON nodes.workflow_id = workflows.id AND nodes.kind = 'trigger'
LEFT JOIN hooks ON hooks.workflow_id = workflows.id
WHERE workflows.enabled AND hooks.id IS NULL
ORDER BY workflows.id;

-- Zero rows affected means the occurrence was seen already.
-- name: RecordOccurrence :execrows
INSERT INTO hook_occurrences (hook_id, occurrence, overlap_only)
VALUES (@hook_id, @occurrence, @overlap_only)
ON CONFLICT (hook_id, occurrence) DO NOTHING;

-- name: AdvanceCursor :execrows
UPDATE hooks SET cursor = @cursor, polled_at = now() WHERE id = @id;

-- A poll that read nothing new still counts as a check.
-- name: TouchHook :execrows
UPDATE hooks SET polled_at = now() WHERE id = @id;

-- When the hook of each workflow was last checked. A workflow without a hook, or
-- whose hook was never checked, has no row. Who owns the workflows is not checked.
-- name: ListHookCheckedAt :many
SELECT workflow_id, polled_at FROM hooks
WHERE workflow_id = ANY(@workflow_ids::bigint[]) AND polled_at IS NOT NULL;

-- Deletes the hook of every workflow whose trigger is no longer the one the hook was
-- made for, with the occurrences it has seen, and returns those workflows.
-- name: DeleteStaleHooks :many
DELETE FROM hooks USING nodes
WHERE nodes.workflow_id = hooks.workflow_id AND nodes.kind = 'trigger'
  AND hooks.fingerprint <> (nodes.service || '.' || nodes.action || E'\n' || nodes.settings::text)
RETURNING hooks.workflow_id;

-- name: CreateRun :one
INSERT INTO runs (workflow_id, hook_id, occurrence, trigger_values)
VALUES (@workflow_id, @hook_id, @occurrence, @trigger_values)
RETURNING *;

-- The runs left to execute, those of one workflow together and in the order of their
-- occurrences.
-- name: ListUnfinishedRuns :many
SELECT runs.id, runs.workflow_id, runs.trigger_values, runs.record, workflows.owner_id
FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.status = 'running'
ORDER BY runs.workflow_id, runs.id
LIMIT @page_size;

-- name: WorkflowChangedSinceRun :one
SELECT workflows.updated_at > runs.started_at AS changed
FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.id = @id;

-- name: SaveRunRecord :exec
UPDATE runs SET record = @record WHERE id = @id AND status = 'running';

-- name: FinishRun :execrows
UPDATE runs SET status = @status, reason = sqlc.narg('reason'), node = sqlc.narg('node'),
    missing = sqlc.narg('missing'), record = @record, finished_at = now()
WHERE id = @id AND status = 'running';

-- name: GetRun :one
SELECT runs.* FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.id = @id AND workflows.owner_id = @owner_id;

-- name: ListRuns :many
SELECT runs.* FROM runs
JOIN workflows ON workflows.id = runs.workflow_id
WHERE runs.workflow_id = @workflow_id AND workflows.owner_id = @owner_id
  AND (sqlc.narg('before_id')::bigint IS NULL OR runs.id < sqlc.narg('before_id'))
ORDER BY runs.id DESC
LIMIT @page_size;

-- The newest run of each workflow, found through runs_workflow_id_started_at_idx.
-- name: ListLastRuns :many
SELECT runs.* FROM unnest(@workflow_ids::bigint[]) AS wanted(id)
JOIN runs ON runs.id = (
    SELECT newest.id FROM runs AS newest WHERE newest.workflow_id = wanted.id
    ORDER BY newest.started_at DESC, newest.id DESC LIMIT 1
);
