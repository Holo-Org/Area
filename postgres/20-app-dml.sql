-- Run as area_app on database `area`. What the server and the worker do.
-- psql keeps going after an error, so every statement is attempted.

\echo '## who am I'
SELECT current_user, session_user,
       (SELECT rolsuper OR rolcreaterole OR rolcreatedb
          FROM pg_roles WHERE rolname = current_user) AS has_admin_attributes;

\echo '## INSERT into area.users (identity column)'
INSERT INTO area.users (email) VALUES ('a@example.org'), ('b@example.org');

\echo '## INSERT into area.workflows (bigserial: needs the sequence)'
INSERT INTO area.workflows (user_id, name) VALUES (1, 'first');

\echo '## SELECT'
SELECT id, email FROM area.users ORDER BY id;

\echo '## UPDATE'
UPDATE area.users SET email = 'a2@example.org' WHERE id = 1;

\echo '## DELETE'
DELETE FROM area.users WHERE id = 2;

\echo '## INSERT duplicate e-mail: the constraint holds'
INSERT INTO area.users (email) VALUES ('a2@example.org');

\echo '## INSERT ... ON CONFLICT DO NOTHING (the worker deduplication idiom)'
INSERT INTO area.users (email) VALUES ('a2@example.org') ON CONFLICT (email) DO NOTHING;
