-- Reverts 000002_grants.up.sql.
BEGIN;

ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  REVOKE SELECT ON TABLES FROM harmotrek_ro;
ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  REVOKE USAGE, SELECT ON SEQUENCES FROM harmotrek_rw;
ALTER DEFAULT PRIVILEGES FOR ROLE harmotrek_owner IN SCHEMA public
  REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM harmotrek_rw;

DO $$
DECLARE t text;
BEGIN
  FOR t IN
    SELECT quote_ident(tablename) FROM pg_tables
    WHERE schemaname = 'public' AND tableowner = 'harmotrek_owner'
  LOOP
    EXECUTE format('REVOKE ALL ON %s FROM harmotrek_rw, harmotrek_ro', t);
  END LOOP;
END $$;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM harmotrek_rw;
REVOKE USAGE ON SCHEMA public FROM harmotrek_rw, harmotrek_ro;

COMMIT;
