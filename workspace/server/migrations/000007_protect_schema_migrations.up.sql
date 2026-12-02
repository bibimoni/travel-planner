BEGIN;

REVOKE INSERT, UPDATE, DELETE ON "schema_migrations" FROM "harmotrek_rw";

COMMIT;
