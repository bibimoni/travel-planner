BEGIN;

ALTER TABLE "users" ADD COLUMN "credential_version" integer NOT NULL DEFAULT 0;

REVOKE INSERT, UPDATE, DELETE ON "schema_migrations" FROM "harmotrek_rw";

COMMIT;
