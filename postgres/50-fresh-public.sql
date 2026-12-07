-- Run as `fresh` (a role nobody granted anything to) on database `area`,
-- then as area_app on `area_owned_by_app`. The PostgreSQL 15 change: the
-- public schema is owned by pg_database_owner, and PUBLIC lost CREATE on it.
\set VERBOSITY verbose

\echo '## who owns schema public, and who can do what on it'
\dn+ public
SELECT has_schema_privilege(current_user, 'public', 'USAGE')  AS usage_on_public,
       has_schema_privilege(current_user, 'public', 'CREATE') AS create_on_public,
       has_database_privilege(current_user, current_database(), 'CREATE') AS create_schema_in_db,
       has_database_privilege(current_user, current_database(), 'TEMPORARY') AS temp_in_db;

\echo '## CREATE TABLE in public'
CREATE TABLE public.t (id int);
\echo '## CREATE SCHEMA'
CREATE SCHEMA s;
\echo '## SELECT from the application tables (no USAGE on schema area)'
SELECT * FROM area.users;
\echo '## CREATE TABLE in public, where the role is the database owner (area_owned_by_app)'
\c area_owned_by_app area_app
\dn+ public
CREATE TABLE public.t (id int);
\dt public.*
