BEGIN;

-- Each stop holds the chặng that ends there: how the nhóm goes, and what it costs them all, from low to high.
-- Rows from before this migration have no times or fares.
ALTER TABLE "itinerary_items"
  ADD COLUMN "travel_minutes" double precision CHECK ("travel_minutes" >= 0),
  ADD COLUMN "travel_km" double precision CHECK ("travel_km" >= 0),
  ADD COLUMN "fare_low" bigint CHECK ("fare_low" >= 0),
  ADD COLUMN "fare_high" bigint CHECK ("fare_high" >= "fare_low");

-- The chặng back to the hotel ends at no stop of the lịch trình.
CREATE TABLE "itinerary_returns" (
  "itinerary_id" uuid NOT NULL REFERENCES "itineraries" ("itinerary_id") ON DELETE CASCADE,
  "day_no" integer NOT NULL,
  "base_place_id" uuid NOT NULL REFERENCES "places" ("place_id"),
  "travel_mode" text NOT NULL,
  "travel_minutes" double precision NOT NULL CHECK ("travel_minutes" >= 0),
  "travel_km" double precision NOT NULL CHECK ("travel_km" >= 0),
  "fare_low" bigint NOT NULL CHECK ("fare_low" >= 0),
  "fare_high" bigint NOT NULL CHECK ("fare_high" >= "fare_low"),
  PRIMARY KEY ("itinerary_id", "day_no")
);

COMMIT;
