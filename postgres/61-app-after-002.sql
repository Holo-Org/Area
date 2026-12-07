-- Run as area_app on `area`, after migration 002.
\echo '## area.executions, created before the default privileges existed'
SELECT count(*) FROM area.executions;
\echo '## area.logs, created after'
INSERT INTO area.logs (msg) VALUES ('hello');
SELECT id, msg FROM area.logs;
