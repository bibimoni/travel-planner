BEGIN;

ALTER TABLE "itinerary_plans" DROP COLUMN IF EXISTS "outline";
DROP TABLE IF EXISTS "trip_outlines";

COMMIT;
