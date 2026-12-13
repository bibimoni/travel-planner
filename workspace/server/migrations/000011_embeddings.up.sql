BEGIN;

-- Provisioning creates this extension as superuser; IF NOT EXISTS also supports scratch databases.
CREATE EXTENSION IF NOT EXISTS vector;

ALTER TABLE "places"
  ADD COLUMN "tags" jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN "embedding" vector(1024),
  ADD COLUMN "embedding_model" text,
  ADD CONSTRAINT "places_embedding_model_match" CHECK ((embedding IS NULL) = (embedding_model IS NULL));

ALTER TABLE "preference_profiles"
  ADD COLUMN "embedding_tags" jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN "embedding" vector(1024),
  ADD COLUMN "embedding_model" text,
  ADD CONSTRAINT "preference_profiles_embedding_model_match" CHECK ((embedding IS NULL) = (embedding_model IS NULL));

ALTER TABLE "personal_requirements"
  ADD COLUMN "embedding_tags" jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN "embedding" vector(1024),
  ADD COLUMN "embedding_model" text,
  ADD CONSTRAINT "personal_requirements_embedding_model_match" CHECK ((embedding IS NULL) = (embedding_model IS NULL));

COMMIT;
