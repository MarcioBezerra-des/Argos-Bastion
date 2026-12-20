-- Argos PostgreSQL bootstrap. Run as a superuser with psql; safe to re-run.
--
--   ARGOS_OWNER_PW=... ARGOS_APP_PW=... psql -X -v db=argos -f bootstrap.sql
--
-- Passwords come from the environment (\getenv), never from psql arguments, so they do not
-- show up in the process list.
--
-- Roles:
--   argos_owner  owns the schema and runs migrations. Never used by the running server.
--   argos_app    used by the server. Not an owner, no BYPASSRLS, so forced RLS always applies.

\set ON_ERROR_STOP on

-- Keep the role passwords out of the server log.
SET log_statement = 'none';
SET log_min_error_statement = 'panic';

\getenv owner_pw ARGOS_OWNER_PW
\getenv app_pw ARGOS_APP_PW
\if :{?owner_pw}
\else
DO $$ BEGIN RAISE EXCEPTION 'ARGOS_OWNER_PW is not set'; END $$;
\endif
\if :{?app_pw}
\else
DO $$ BEGIN RAISE EXCEPTION 'ARGOS_APP_PW is not set'; END $$;
\endif
\if :{?db}
\else
DO $$ BEGIN RAISE EXCEPTION 'psql variable db is not set'; END $$;
\endif

SELECT format('CREATE ROLE argos_owner LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'owner_pw')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'argos_owner')
\gexec

SELECT format('CREATE ROLE argos_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'app_pw')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'argos_app')
\gexec

-- Re-assert attributes and passwords on re-run.
SELECT format('ALTER ROLE argos_owner LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'owner_pw') \gexec
SELECT format('ALTER ROLE argos_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'app_pw') \gexec

SELECT format('CREATE DATABASE %I OWNER argos_owner ENCODING ''UTF8'' TEMPLATE template0', :'db')
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = :'db')
\gexec

-- Only the Argos databases accept the Argos roles. No TEMPORARY: temp tables could shadow real ones.
REVOKE CONNECT ON DATABASE postgres, template1 FROM PUBLIC;
SELECT format('REVOKE ALL ON DATABASE %I FROM PUBLIC', :'db') \gexec
SELECT format('REVOKE ALL ON DATABASE %I FROM argos_app', :'db') \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO argos_app', :'db') \gexec

\connect :db

SET log_statement = 'none';
REVOKE ALL ON SCHEMA public FROM PUBLIC;
CREATE SCHEMA IF NOT EXISTS argos AUTHORIZATION argos_owner;
REVOKE ALL ON SCHEMA argos FROM PUBLIC;
GRANT USAGE ON SCHEMA argos TO argos_app;

-- New functions are not executable by everyone; each migration grants EXECUTE explicitly.
ALTER DEFAULT PRIVILEGES FOR ROLE argos_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;

SELECT format('ALTER ROLE argos_owner IN DATABASE %I SET search_path = argos', :'db') \gexec
SELECT format('ALTER ROLE argos_app IN DATABASE %I SET search_path = argos', :'db') \gexec
