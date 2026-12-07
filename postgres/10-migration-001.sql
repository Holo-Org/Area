-- Migration 001, run as area_owner on database `area`, as the migration
-- runner would. Everything created here is owned by area_owner.

CREATE SCHEMA area;

-- identity column: no sequence privilege will be needed to insert.
CREATE TABLE area.users (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- bigserial column: `DEFAULT nextval(...)`, so the sequence needs a grant.
CREATE TABLE area.workflows (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES area.users (id),
    name       text NOT NULL,
    definition jsonb NOT NULL DEFAULT '{}',
    UNIQUE (user_id, name)
);

-- The application role: data rights only. No sequence grant yet, on purpose:
-- 20-app-dml.sql shows what that costs, 15-migration-001b.sql fixes it.
GRANT USAGE ON SCHEMA area TO area_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON area.users, area.workflows TO area_app;
