-- Application role: the backend runs as it, so RLS applies to every query.
-- It is neither the schema owner nor BYPASSRLS; a superuser connection would
-- silently skip tenant isolation.
\getenv app_user DATABASE_APP_USER
\getenv app_password DATABASE_APP_PASSWORD

-- Idempotent: the init directory runs once per empty volume, but a manual
-- re-run must not fail.
SELECT format(
	'CREATE ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE',
	:'app_user', :'app_password')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'app_user')
\gexec

GRANT USAGE ON SCHEMA public TO :"app_user";

-- Tables are created later by the migration role; the app role gets access as
-- they appear, and RLS still filters every row. Defaults belong to the role
-- that runs this script, which is the migration role.
ALTER DEFAULT PRIVILEGES IN SCHEMA public
	GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO :"app_user";
ALTER DEFAULT PRIVILEGES IN SCHEMA public
	GRANT USAGE, SELECT ON SEQUENCES TO :"app_user";
ALTER DEFAULT PRIVILEGES IN SCHEMA public
	GRANT EXECUTE ON FUNCTIONS TO :"app_user";
