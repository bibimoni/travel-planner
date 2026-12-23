BEGIN;

ALTER TABLE "trips" DROP CONSTRAINT IF EXISTS "trips_destination_fk", DROP COLUMN IF EXISTS "destination_id";

ALTER TABLE "destinations" DROP CONSTRAINT IF EXISTS "destinations_hotel_fk";
DROP TABLE IF EXISTS "place_activities";
DROP TABLE IF EXISTS "place_opening_windows";
DROP INDEX IF EXISTS "place_opening_windows_place_idx";
DROP INDEX IF EXISTS "places_destination_idx";

ALTER TABLE "places"
  DROP CONSTRAINT IF EXISTS "places_destination_fk",
  DROP CONSTRAINT IF EXISTS "places_capacity_positive",
  DROP CONSTRAINT IF EXISTS "places_hours_state_check",
  DROP CONSTRAINT IF EXISTS "places_fee_state_check",
  DROP CONSTRAINT IF EXISTS "places_hours_provenance",
  DROP CONSTRAINT IF EXISTS "places_fee_provenance",
  DROP COLUMN IF EXISTS "destination_id",
  DROP COLUMN IF EXISTS "province",
  DROP COLUMN IF EXISTS "kind",
  DROP COLUMN IF EXISTS "is_base",
  DROP COLUMN IF EXISTS "held_back",
  DROP COLUMN IF EXISTS "capacity",
  DROP COLUMN IF EXISTS "hours_state",
  DROP COLUMN IF EXISTS "hours_source",
  DROP COLUMN IF EXISTS "hours_checked_on",
  DROP COLUMN IF EXISTS "fee_state",
  DROP COLUMN IF EXISTS "fee_source",
  DROP COLUMN IF EXISTS "fee_checked_on",
  DROP COLUMN IF EXISTS "seed_imported",
  ADD COLUMN IF NOT EXISTS "opening_hours" jsonb,
  ADD COLUMN IF NOT EXISTS "visit_duration_min" int;

DROP TABLE IF EXISTS "activities";
DROP TABLE IF EXISTS "destinations";

COMMIT;
