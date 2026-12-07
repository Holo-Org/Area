-- Run as area_owner, after 20-app-dml.sql has shown the missing sequence grant.
GRANT USAGE ON SEQUENCE area.workflows_id_seq TO area_app;
