-- Rollback loses the legacy_unreadable_hours list and any per-weekday difference: the old
-- opening_hours column can hold only one daily list, restored below as the safe intersection
-- of windows open on all seven weekdays (overnight splits stay split).
BEGIN;

ALTER TABLE "itinerary_items"
  DROP COLUMN IF EXISTS "hours_unknown",
  DROP COLUMN IF EXISTS "fee_unknown";

ALTER TABLE "places" ADD COLUMN IF NOT EXISTS "opening_hours" jsonb;

-- The old column holds one daily list; a place whose weekdays differ cannot be expressed in
-- it. Keep only windows open on every weekday (the safe result: never claim an open day),
-- and leave opening_hours NULL when no window is shared by all seven days.
UPDATE "places" p
SET "opening_hours" = (
  SELECT jsonb_agg(jsonb_build_object('open_minute', shared."open_minute", 'close_minute', shared."close_minute")
                   ORDER BY shared."open_minute", shared."close_minute")
  FROM (
    SELECT w."open_minute", w."close_minute"
    FROM "place_opening_windows" w
    WHERE w."place_id" = p."place_id"
    GROUP BY w."open_minute", w."close_minute"
    HAVING count(DISTINCT w."weekday") = 7
  ) shared
)
WHERE EXISTS (SELECT 1 FROM "place_opening_windows" w WHERE w."place_id" = p."place_id");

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
  DROP COLUMN IF EXISTS "seed_imported";

DROP TABLE IF EXISTS "import_snapshots";
DROP TABLE IF EXISTS "legacy_unreadable_hours";
DROP TABLE IF EXISTS "activities";
DROP TABLE IF EXISTS "destinations";

COMMIT;
