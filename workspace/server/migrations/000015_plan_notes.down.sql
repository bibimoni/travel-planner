BEGIN;

ALTER TABLE "itinerary_plans"
  DROP COLUMN IF EXISTS "notes";

COMMIT;
