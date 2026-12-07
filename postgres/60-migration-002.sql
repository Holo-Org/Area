-- Run as area_owner on `area`: the next migration. A table created later
-- does not inherit the grants of migration 001.
CREATE TABLE area.executions (
    id          bigserial PRIMARY KEY,
    workflow_id bigint NOT NULL REFERENCES area.workflows (id)
);

-- The fix for every later migration: default privileges, set once, apply to
-- what area_owner creates in schema area from now on.
ALTER DEFAULT PRIVILEGES FOR ROLE area_owner IN SCHEMA area
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO area_app;
ALTER DEFAULT PRIVILEGES FOR ROLE area_owner IN SCHEMA area
    GRANT USAGE ON SEQUENCES TO area_app;

CREATE TABLE area.logs (
    id  bigserial PRIMARY KEY,
    msg text NOT NULL
);
