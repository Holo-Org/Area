-- Run as the cluster superuser (stands for the `postgres` OS user), on the
-- `postgres` database. None of the roles below has a password: they log in
-- through the Unix socket with `peer` (see pg_hba.conf in run.sh).

-- The migration role. In production it owns the database and everything in it.
CREATE ROLE area_owner LOGIN;

-- The role shared by the server and the worker. Created with nothing: no
-- CREATEDB, CREATEROLE, SUPERUSER, and (below) no ownership of anything.
CREATE ROLE area_app LOGIN;

-- Two bystanders: `fresh` is "a new role nobody granted anything to", and
-- `area_other` has a pg_hba.conf line but no pg_ident.conf mapping.
CREATE ROLE fresh LOGIN;
CREATE ROLE area_other LOGIN;

CREATE DATABASE area OWNER area_owner;

-- Counter-example for the README: the same application role, but owning its
-- database, as it would if the server created the database itself.
CREATE DATABASE area_owned_by_app OWNER area_app;
