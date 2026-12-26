BEGIN;

DROP TABLE IF EXISTS "itinerary_returns";
ALTER TABLE "itinerary_items"
  DROP COLUMN IF EXISTS "travel_minutes",
  DROP COLUMN IF EXISTS "travel_km",
  DROP COLUMN IF EXISTS "fare_low",
  DROP COLUMN IF EXISTS "fare_high";

COMMIT;
