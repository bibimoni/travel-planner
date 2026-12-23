BEGIN;

ALTER TABLE "itinerary_plans"
  ADD COLUMN "notes" jsonb NOT NULL DEFAULT '[]'::jsonb;

COMMIT;
