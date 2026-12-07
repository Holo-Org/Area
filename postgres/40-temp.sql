-- Run as area_app on `area`: what the privileges PostgreSQL gives to every
-- role (PUBLIC) still allow, and which of them are schema changes.
\set VERBOSITY verbose

\echo '## PUBLIC privileges on the database (look for T = TEMPORARY, c = CONNECT)'
\l area

\echo '## CREATE TEMPORARY TABLE'
CREATE TEMPORARY TABLE scratch (id int);
\echo '## CREATE FUNCTION in pg_temp'
CREATE FUNCTION pg_temp.evil() RETURNS int LANGUAGE sql AS 'SELECT 1';
\echo '## a temporary table shadows the real one, for this session only'
CREATE TEMPORARY TABLE users (email text);
SELECT count(*) AS seen_through_unqualified_name FROM users;
SELECT count(*) AS seen_through_qualified_name FROM area.users;
DROP TABLE pg_temp.users;
