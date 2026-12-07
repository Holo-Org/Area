# Results

Written by `go run ./cmd/harness` on 2026-12-07 13:00.

- PostgreSQL 18.7, default settings, loopback only; go1.27.4 darwin/arm64, 10 CPUs.
- ariga.io/atlas v0.36.2-0.20250730182955-2c6300d0a3e1, entgo.io/ent v0.14.6, github.com/99designs/gqlgen v0.17.98, github.com/jackc/pgx/v5 v5.13.0, github.com/pressly/goose/v3 v3.30.2, github.com/uptrace/bun v1.3.0, github.com/uptrace/bun/dialect/pgdialect v1.3.0, github.com/vikstrous/dataloadgen v0.0.10; sqlc-generated code from sqlc v1.31.1.

## sqlc

| Scenario | Result |
| --- | --- |
| Migrations | 2 up, 2 down, 0 tables left, up again |
| Race: 1000 events, each ingested by 8 connections at once, 5 runs | exactly one workflow per event in 5 of 5 runs; 0 duplicates, 0 missed; 300ms, 270ms, 280ms, 280ms, 270ms per run |
| Injection probe: 9 hostile event ids, hostile hook id and channel | 9 of 9 stored byte for byte, once each; 0 tables dropped; of 45 statements sent, 45 carried the values as bind parameters and 0 inlined them in the SQL text |
| Read: an owner's 25 workflows with 3 nodes each, pages of 10, another owner's 25 alongside | 25 workflows, in order, nodes in position order, none of the other owner's; 3 pages; statements per page: [2 2 2 1] |
| Crash (a): engine killed by SIGKILL while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [14200 13400 2200 3900 2700]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |
| Crash (b): PostgreSQL stopped with `pg_ctl -m immediate` while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [9958 13265 1968 1309 15965]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |

What reached the driver for the first hostile event's insert:

```sql
-- name: RecordEvent :execrows
INSERT INTO processed_events (hook_id, event_id, first_seen_via)
VALUES ($1, $2, $3)
ON CONFLICT (hook_id, event_id) DO NOTHING

```

Bind parameters: `"x'); DROP TABLE executions;--"`, `"' OR '1'='1"`, `"poll'); DELETE FROM hook_state;--"`.

The statements of one page read:

```sql
-- name: WorkflowsPage :many
SELECT id, owner_id, name, enabled
FROM workflows
WHERE owner_id = $1 AND id > $2
ORDER BY id
LIMIT $3
;

-- name: NodesOfWorkflows :many
SELECT id, workflow_id, position, kind
FROM nodes
WHERE workflow_id = ANY($1::bigint[])
ORDER BY workflow_id, position

```

## ent

| Scenario | Result |
| --- | --- |
| Migrations | 1 up, 1 down, 0 tables left, up again |
| Race: 1000 events, each ingested by 8 connections at once, 5 runs | exactly one workflow per event in 5 of 5 runs; 0 duplicates, 0 missed; 310ms, 310ms, 320ms, 310ms, 310ms per run |
| Injection probe: 9 hostile event ids, hostile hook id and channel | 9 of 9 stored byte for byte, once each; 0 tables dropped; of 45 statements sent, 45 carried the values as bind parameters and 0 inlined them in the SQL text |
| Read: an owner's 25 workflows with 3 nodes each, pages of 10, another owner's 25 alongside | 25 workflows, in order, nodes in position order, none of the other owner's; 3 pages; statements per page: [2 2 2 1] |
| Crash (a): engine killed by SIGKILL while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [6000 6900 5200 16500 8200]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |
| Crash (b): PostgreSQL stopped with `pg_ctl -m immediate` while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [1088 15915 15536 18455 12611]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |

What reached the driver for the first hostile event's insert:

```sql
INSERT INTO "processed_events" ("hook_id", "event_id", "first_seen_via", "seen_at") VALUES ($1, $2, $3, $4) ON CONFLICT ("hook_id", "event_id") DO NOTHING RETURNING "id"
```

Bind parameters: `"x'); DROP TABLE executions;--"`, `"' OR '1'='1"`, `"poll'); DELETE FROM hook_state;--"`, `2026-12-07T12:01:09.632266Z`.

The statements of one page read:

```sql
SELECT "workflows"."id", "workflows"."owner_id", "workflows"."name", "workflows"."enabled" FROM "workflows" WHERE "workflows"."owner_id" = $1 AND "workflows"."id" > $2 ORDER BY "workflows"."id" LIMIT 10;

SELECT "nodes"."id", "nodes"."workflow_id", "nodes"."position", "nodes"."kind" FROM "nodes" WHERE "nodes"."workflow_id" IN ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ORDER BY "nodes"."position"
```

## bun

| Scenario | Result |
| --- | --- |
| Migrations | 2 up, 2 down, 0 tables left, up again |
| Race: 1000 events, each ingested by 8 connections at once, 5 runs | exactly one workflow per event in 5 of 5 runs; 0 duplicates, 0 missed; 300ms, 310ms, 310ms, 310ms, 310ms per run |
| Injection probe: 9 hostile event ids, hostile hook id and channel | 9 of 9 stored byte for byte, once each; 0 tables dropped; of 45 statements sent, 0 carried the values as bind parameters and 45 inlined them in the SQL text |
| Read: an owner's 25 workflows with 3 nodes each, pages of 10, another owner's 25 alongside | 25 workflows, in order, nodes in position order, none of the other owner's; 3 pages; statements per page: [2 2 2 1] |
| Crash (a): engine killed by SIGKILL while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [13300 2500 5400 1300 3200]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |
| Crash (b): PostgreSQL stopped with `pg_ctl -m immediate` while ingesting 20000 events, 5 runs | stopped mid-stream in 5 of 5 runs (cursor at [11797 2044 3762 17371 2702]); cursor, recorded events and executions agreed with no gap or duplicate in 5 of 5; after resuming, 20000 events once each in 5 of 5 |

What reached the driver for the first hostile event's insert:

```sql
INSERT INTO "processed_events" AS "processed_event" ("hook_id", "event_id", "first_seen_via") VALUES ('x''); DROP TABLE executions;--', ''' OR ''1''=''1', 'poll''); DELETE FROM hook_state;--') ON CONFLICT (hook_id, event_id) DO NOTHING
```

Bind parameters: none.

The statements of one page read:

```sql
SELECT "workflow"."id", "workflow"."owner_id", "workflow"."name", "workflow"."enabled" FROM "workflows" AS "workflow" WHERE (owner_id = 1) AND (id > 0) ORDER BY "id" LIMIT 10;

SELECT "node"."id", "node"."workflow_id", "node"."position", "node"."kind" FROM "nodes" AS "node" WHERE ("node"."workflow_id" IN (1, 3, 5, 7, 9, 11, 13, 15, 17, 19)) ORDER BY "position"
```

## gqlgen over sqlc

The same read as a GraphQL query, `workflows(after, first: 10) { … nodes { … } }`, through gqlgen's handler.

| Nodes resolved by | Result |
| --- | --- |
| one query per workflow | 25 workflows, in order, nodes in position order, none of the other owner's; 3 pages; statements per page: [11 11 6 1] |
| a dataloader (dataloadgen) | 25 workflows, in order, nodes in position order, none of the other owner's; 3 pages; statements per page: [2 2 2 1] |

The statements of one page read with the dataloader:

```sql
-- name: WorkflowsPage :many
SELECT id, owner_id, name, enabled
FROM workflows
WHERE owner_id = $1 AND id > $2
ORDER BY id
LIMIT $3
;

-- name: NodesOfWorkflows :many
SELECT id, workflow_id, position, kind
FROM nodes
WHERE workflow_id = ANY($1::bigint[])
ORDER BY workflow_id, position

```
