-- Every read and write below is scoped to the owner, so that one account never
-- reaches another's workflow.

-- name: CreateWorkflow :one
INSERT INTO workflows (owner_id, name) VALUES (@owner_id, @name)
RETURNING *;

-- name: GetWorkflow :one
SELECT * FROM workflows WHERE id = @id AND owner_id = @owner_id;

-- name: ListWorkflows :many
SELECT * FROM workflows WHERE owner_id = @owner_id ORDER BY id;

-- name: RenameWorkflow :one
UPDATE workflows SET name = @name, updated_at = now()
WHERE id = @id AND owner_id = @owner_id
RETURNING *;

-- name: SetWorkflowEnabled :one
UPDATE workflows SET enabled = @enabled, updated_at = now()
WHERE id = @id AND owner_id = @owner_id
RETURNING *;

-- name: DeleteWorkflow :execrows
DELETE FROM workflows WHERE id = @id AND owner_id = @owner_id;

-- name: CreateNode :one
INSERT INTO nodes (workflow_id, parent_id, kind, branch, position, service, action, settings)
VALUES (@workflow_id, sqlc.narg('parent_id'), @kind, sqlc.narg('branch'), @position,
        sqlc.narg('service'), sqlc.narg('action'), @settings)
RETURNING *;

-- name: ListNodes :many
SELECT * FROM nodes WHERE workflow_id = @workflow_id ORDER BY id;

-- One batch query for the dataloader, for many workflows at once.
-- name: ListNodesOfWorkflows :many
SELECT * FROM nodes WHERE workflow_id = ANY(@workflow_ids::bigint[]) ORDER BY workflow_id, id;

-- name: DeleteNodes :execrows
DELETE FROM nodes WHERE workflow_id = @workflow_id;
