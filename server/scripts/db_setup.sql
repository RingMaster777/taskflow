-- One-time local provisioning for TaskFlow. Run ONCE as the postgres
-- superuser (it creates roles and a database, which need elevated rights):
--
--   psql -v ON_ERROR_STOP=1 -U postgres -h localhost \
--        -f scripts/db_setup.sql \
--        -v owner_pw='<password for taskflow_owner>' \
--        -v app_pw='<password for taskflow_app>'
--
-- Why two roles: taskflow_owner owns the schema and runs migrations;
-- taskflow_app is what the API connects as — it has DML only and is not a
-- table owner, so Postgres row-level security applies to every application
-- query (table owners and superusers bypass RLS unless forced). The app
-- password is the only one the API process ever sees.

CREATE ROLE taskflow_owner LOGIN PASSWORD :'owner_pw';
CREATE ROLE taskflow_app   LOGIN PASSWORD :'app_pw';

CREATE DATABASE taskflow OWNER taskflow_owner;

-- Database-level grants are cluster-wide, so these can run before connecting.
GRANT CONNECT ON DATABASE taskflow TO taskflow_app;

\connect taskflow

GRANT USAGE ON SCHEMA public TO taskflow_app;
