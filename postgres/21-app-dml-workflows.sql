-- Run as area_app, after 15-migration-001b.sql granted the sequence.
\echo '## INSERT into area.workflows, now that the sequence is granted'
INSERT INTO area.workflows (user_id, name) VALUES (1, 'first');
INSERT INTO area.workflows (user_id, name) VALUES (1, 'first');
SELECT id, user_id, name FROM area.workflows;
