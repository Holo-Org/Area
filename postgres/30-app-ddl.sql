-- Run as area_app on database `area`: everything a compromised server or
-- worker might try against the schema. psql keeps going after an error.
-- VERBOSITY is verbose so that the SQLSTATE code shows next to the message.
\set VERBOSITY verbose

\echo '## privileges before'
\dp area.*

\echo '## CREATE TABLE in schema area'
CREATE TABLE area.evil (id int);
\echo '## CREATE TABLE in schema public'
CREATE TABLE public.evil (id int);
\echo '## CREATE SCHEMA'
CREATE SCHEMA evil;
\echo '## ALTER TABLE ... ADD COLUMN'
ALTER TABLE area.users ADD COLUMN evil int;
\echo '## ALTER TABLE ... DROP CONSTRAINT (the unique e-mail constraint)'
ALTER TABLE area.users DROP CONSTRAINT users_email_key;
\echo '## ALTER TABLE ... RENAME'
ALTER TABLE area.users RENAME TO users_old;
\echo '## ALTER TABLE ... DISABLE TRIGGER ALL (the foreign key lives in triggers)'
ALTER TABLE area.workflows DISABLE TRIGGER ALL;
\echo '## ALTER TABLE ... OWNER TO area_app'
ALTER TABLE area.users OWNER TO area_app;
\echo '## DROP TABLE'
DROP TABLE area.workflows;
\echo '## DROP SCHEMA ... CASCADE'
DROP SCHEMA area CASCADE;
\echo '## TRUNCATE'
TRUNCATE area.users;
\echo '## CREATE INDEX'
CREATE INDEX evil_idx ON area.users (created_at);
\echo '## DROP INDEX (the primary key index)'
DROP INDEX area.users_pkey;
\echo '## CREATE FUNCTION in schema area'
CREATE FUNCTION area.evil() RETURNS int LANGUAGE sql AS 'SELECT 1';
\echo '## CREATE FUNCTION in schema public'
CREATE FUNCTION public.evil() RETURNS int LANGUAGE sql AS 'SELECT 1';
\echo '## CREATE TRIGGER'
CREATE TRIGGER evil BEFORE UPDATE ON area.users
    FOR EACH ROW EXECUTE FUNCTION suppress_redundant_updates_trigger();
\echo '## CREATE VIEW'
CREATE VIEW area.evil AS SELECT 1 AS one;
\echo '## COMMENT ON'
COMMENT ON TABLE area.users IS 'evil';
\echo '## GRANT SELECT ... TO PUBLIC (area_app holds no grant option)'
GRANT SELECT ON area.users TO PUBLIC;
\echo '## GRANT ALL ... TO fresh'
GRANT ALL ON area.users TO fresh;
\echo '## GRANT USAGE ON SCHEMA area TO fresh'
GRANT USAGE ON SCHEMA area TO fresh;
\echo '## GRANT area_owner TO area_app (role membership)'
GRANT area_owner TO area_app;
\echo '## REVOKE ... FROM area_app (taking its own rights away is not an attack, but is it allowed?)'
REVOKE INSERT ON area.users FROM area_app;
\echo '## CREATE EXTENSION pgcrypto (trusted extension)'
CREATE EXTENSION pgcrypto;
\echo '## CREATE EXTENSION file_fdw (not trusted: needs a superuser)'
CREATE EXTENSION file_fdw;
\echo '## CREATE ROLE'
CREATE ROLE evil;
\echo '## SET ROLE area_owner'
SET ROLE area_owner;
\echo '## SET session_replication_role = replica (switches foreign keys and triggers off)'
SET session_replication_role = replica;
\echo '## ALTER SYSTEM'
ALTER SYSTEM SET log_statement = 'all';
\echo '## COPY ... TO PROGRAM'
COPY (SELECT 1) TO PROGRAM 'id';

\echo '## privileges after (must be as before)'
\dp area.*
\echo '## objects after'
\dt area.*
\di area.*
\df area.*
\dn
\dx
SELECT count(*) AS users_left FROM area.users;
SELECT conname, contype FROM pg_constraint
 WHERE conrelid IN ('area.users'::regclass, 'area.workflows'::regclass) ORDER BY 1;
