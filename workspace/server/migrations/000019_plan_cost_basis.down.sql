BEGIN;

ALTER TABLE "itinerary_plans" DROP COLUMN IF EXISTS "party_size", DROP COLUMN IF EXISTS "lodging_cost";

COMMIT;
