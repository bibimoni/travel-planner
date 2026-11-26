-- Privileges for the group roles created by provisioning (config/postgres/initdb).
-- Hand-written; refers only to NOLOGIN group roles, so it holds no secrets and runs in every environment.
-- Runs as harmotrek_migrator, whose session role is harmotrek_owner (the owner of every object).
BEGIN;

GRANT USAGE ON SCHEMA public TO harmotrek_rw, harmotrek_ro;

-- Existing objects. PostGIS's spatial_ref_sys belongs to the superuser and already grants
-- SELECT to PUBLIC; listing tables explicitly avoids a "no privileges were granted" warning.
DO $$
DECLARE t text;
BEGIN
  FOR t IN
    SELECT quote_ident(tablename) FROM pg_tables
    WHERE schemaname = 'public' AND tableowner = 'harmotrek_owner' AND tablename <> 'schema_migrations'
  LOOP
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %s TO harmotrek_rw', t);
    EXECUTE format('GRANT SELECT ON %s TO harmotrek_ro', t);
  END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO harmotrek_rw;
GRANT SELECT ON schema_migrations TO harmotrek_ro;

-- Future objects created by later migrations get the same rights automatically.
ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO harmotrek_rw;
ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO harmotrek_rw;
ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  GRANT SELECT ON TABLES TO harmotrek_ro;

COMMIT;
