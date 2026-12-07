-- name: RecordEvent :execrows
INSERT INTO processed_events (hook_id, event_id, first_seen_via)
VALUES ($1, $2, $3)
ON CONFLICT (hook_id, event_id) DO NOTHING;

-- name: StartExecution :exec
INSERT INTO executions (hook_id, event_id, via, event_created_at)
VALUES ($1, $2, $3, $4);

-- name: SetCursor :exec
INSERT INTO hook_state (hook_id, cursor)
VALUES ($1, $2)
ON CONFLICT (hook_id) DO UPDATE SET cursor = EXCLUDED.cursor;

-- name: GetCursor :one
SELECT cursor FROM hook_state WHERE hook_id = $1;

-- name: WorkflowsPage :many
SELECT id, owner_id, name, enabled
FROM workflows
WHERE owner_id = sqlc.arg(owner_id) AND id > sqlc.arg(after)
ORDER BY id
LIMIT sqlc.arg(page_size);

-- name: NodesOfWorkflows :many
SELECT id, workflow_id, position, kind
FROM nodes
WHERE workflow_id = ANY(sqlc.arg(workflow_ids)::bigint[])
ORDER BY workflow_id, position;
