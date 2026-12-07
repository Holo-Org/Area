-- Run as area_owner on `area`: take the TEMPORARY privilege away from every
-- role, then let 40-temp.sql run again as area_app.
REVOKE TEMPORARY ON DATABASE area FROM PUBLIC;
