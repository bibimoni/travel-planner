BEGIN;

ALTER TABLE "personal_requirements"
  DROP CONSTRAINT "personal_requirements_embedding_model_match",
  DROP COLUMN "embedding_model",
  DROP COLUMN "embedding",
  DROP COLUMN "embedding_tags";

ALTER TABLE "preference_profiles"
  DROP CONSTRAINT "preference_profiles_embedding_model_match",
  DROP COLUMN "embedding_model",
  DROP COLUMN "embedding",
  DROP COLUMN "embedding_tags";

ALTER TABLE "places"
  DROP CONSTRAINT "places_embedding_model_match",
  DROP COLUMN "embedding_model",
  DROP COLUMN "embedding",
  DROP COLUMN "tags";

DROP EXTENSION IF EXISTS vector;

COMMIT;
