BEGIN;

-- Activity table: the whole 2024 Adult Compendium, unchanged (workspace/seed/compendium/activities.csv).
CREATE TABLE "activities" (
  "code" text PRIMARY KEY,
  "heading" text NOT NULL,
  "met" numeric NOT NULL,
  "estimated" boolean NOT NULL,
  "description" text NOT NULL,
  CONSTRAINT "activities_code_format" CHECK ("code" ~ '^[0-9]{5}$'),
  CONSTRAINT "activities_met_positive" CHECK ("met" > 0)
);

CREATE TABLE "destinations" (
  "destination_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" text NOT NULL UNIQUE,
  "province" text NOT NULL,
  "hotel_place_id" uuid,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

ALTER TABLE "places"
  ADD COLUMN "destination_id" uuid,
  ADD COLUMN "province" text,
  ADD COLUMN "kind" text,
  ADD COLUMN "is_base" boolean NOT NULL DEFAULT false,
  ADD COLUMN "held_back" boolean NOT NULL DEFAULT false,
  ADD COLUMN "capacity" int,
  ADD COLUMN "hours_state" text NOT NULL DEFAULT 'unknown',
  ADD COLUMN "hours_source" text,
  ADD COLUMN "hours_checked_on" date,
  ADD COLUMN "fee_state" text NOT NULL DEFAULT 'unknown',
  ADD COLUMN "fee_source" text,
  ADD COLUMN "fee_checked_on" date,
  ADD COLUMN "seed_imported" boolean NOT NULL DEFAULT false,
  ADD CONSTRAINT "places_destination_fk" FOREIGN KEY ("destination_id")
    REFERENCES "destinations" ("destination_id") DEFERRABLE INITIALLY IMMEDIATE,
  ADD CONSTRAINT "places_capacity_positive" CHECK ("capacity" IS NULL OR "capacity" > 0),
  ADD CONSTRAINT "places_hours_state_check" CHECK ("hours_state" IN ('unknown', 'osm', 'prepared', 'confirmed')),
  ADD CONSTRAINT "places_fee_state_check" CHECK ("fee_state" IN ('unknown', 'osm', 'prepared', 'confirmed')),
  ADD CONSTRAINT "places_hours_provenance" CHECK (
    "hours_state" = 'unknown' OR ("hours_source" IS NOT NULL AND "hours_checked_on" IS NOT NULL)),
  ADD CONSTRAINT "places_fee_provenance" CHECK (
    "fee_state" = 'unknown' OR ("fee_source" IS NOT NULL AND "fee_checked_on" IS NOT NULL));

ALTER TABLE "destinations"
  ADD CONSTRAINT "destinations_hotel_fk" FOREIGN KEY ("hotel_place_id")
    REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

-- Freeze whether each stop's hours/fee were unknown when the plan was made, so a later
-- confirmation of the place does not silently retract the warning beside an old total.
ALTER TABLE "itinerary_items"
  ADD COLUMN "hours_unknown" boolean NOT NULL DEFAULT false,
  ADD COLUMN "fee_unknown" boolean NOT NULL DEFAULT false;

CREATE TABLE "place_opening_windows" (
  "place_id" uuid NOT NULL REFERENCES "places" ("place_id") ON DELETE CASCADE,
  "weekday" smallint NOT NULL,
  "open_minute" int NOT NULL,
  "close_minute" int NOT NULL,
  PRIMARY KEY ("place_id", "weekday", "open_minute", "close_minute"),
  CONSTRAINT "place_opening_windows_weekday" CHECK ("weekday" BETWEEN 0 AND 6),
  CONSTRAINT "place_opening_windows_clock" CHECK ("open_minute" >= 0 AND "close_minute" <= 1440 AND "open_minute" < "close_minute")
);

CREATE TABLE "place_activities" (
  "place_id" uuid NOT NULL REFERENCES "places" ("place_id") ON DELETE CASCADE,
  "activity_code" text NOT NULL REFERENCES "activities" ("code"),
  "minutes" int NOT NULL,
  "origin" text NOT NULL,
  "nearest_match" boolean NOT NULL DEFAULT false,
  PRIMARY KEY ("place_id", "activity_code"),
  CONSTRAINT "place_activities_minutes_positive" CHECK ("minutes" > 0),
  CONSTRAINT "place_activities_origin_check" CHECK ("origin" IN ('rule', 'ai', 'confirmed'))
);

ALTER TABLE "trips"
  ADD COLUMN "destination_id" uuid,
  ADD CONSTRAINT "trips_destination_fk" FOREIGN KEY ("destination_id")
    REFERENCES "destinations" ("destination_id") DEFERRABLE INITIALLY IMMEDIATE;

-- The old seed wrote synthetic hours, fees, dwell times and capacities. Rule 2 removes
-- them from databases that already had them; names, positions, links and references stay.
UPDATE "places"
SET "seed_imported" = true,
    "is_base" = COALESCE(("osm_tags"->>'is_base')::boolean, false)
WHERE "osm_tags" ? 'source_instance_id';

UPDATE "places"
SET "opening_hours" = NULL,
    "cost" = NULL,
    "visit_duration_min" = NULL,
    "osm_tags" = "osm_tags" - 'capacity' - 'fee_kind' - 'is_base' - 'source_instance_id'
WHERE "seed_imported";

-- Person-entered rows keep their hours and dwell time: the old daily JSON schedule is
-- copied into the weekday table for every weekday, and visit_duration_min stays beside
-- the activity minutes as the fallback for a place without activities.
INSERT INTO "place_opening_windows" ("place_id", "weekday", "open_minute", "close_minute")
SELECT p."place_id", weekday."n",
       (item->>'open_minute')::int, (item->>'close_minute')::int
FROM "places" p
CROSS JOIN generate_series(0, 6) AS weekday(n)
CROSS JOIN LATERAL jsonb_array_elements(
  CASE WHEN jsonb_typeof(p."opening_hours") = 'array' THEN p."opening_hours" ELSE '[]'::jsonb END) AS item
WHERE p."seed_imported" = false
  AND p."opening_hours" IS NOT NULL
  AND (item->>'open_minute') ~ '^[0-9]+$'
  AND (item->>'close_minute') ~ '^[0-9]+$'
  AND (item->>'open_minute')::int >= 0
  AND (item->>'close_minute')::int <= 1440
  AND (item->>'open_minute')::int < (item->>'close_minute')::int
ON CONFLICT DO NOTHING;

UPDATE "places" p
SET "hours_state" = 'confirmed',
    "hours_source" = COALESCE(
      (SELECT 'legacy:' || s."source_name"::text FROM "place_sources" s
       WHERE s."place_id" = p."place_id" ORDER BY s."fetched_at" NULLS LAST LIMIT 1),
      'legacy'),
    "hours_checked_on" = COALESCE(
      (SELECT s."fetched_at"::date FROM "place_sources" s
       WHERE s."place_id" = p."place_id" AND s."fetched_at" IS NOT NULL
       ORDER BY s."fetched_at" DESC LIMIT 1),
      current_date)
WHERE p."seed_imported" = false
  AND EXISTS (SELECT 1 FROM "place_opening_windows" w WHERE w."place_id" = p."place_id");

-- A person-entered fee is kept with the same legacy confirmed provenance, so a later
-- import never treats it as unknown or overwrites it.
UPDATE "places" p
SET "fee_state" = 'confirmed',
    "fee_source" = COALESCE(
      (SELECT 'legacy:' || s."source_name"::text FROM "place_sources" s
       WHERE s."place_id" = p."place_id" ORDER BY s."fetched_at" NULLS LAST LIMIT 1),
      'legacy'),
    "fee_checked_on" = COALESCE(
      (SELECT s."fetched_at"::date FROM "place_sources" s
       WHERE s."place_id" = p."place_id" AND s."fetched_at" IS NOT NULL
       ORDER BY s."fetched_at" DESC LIMIT 1),
      current_date)
WHERE p."seed_imported" = false
  AND p."cost" IS NOT NULL;

-- Existing plans keep the truth they were shown: mark plans whose place is unknown now.
UPDATE "itinerary_items" ii
SET "hours_unknown" = (p."hours_state" = 'unknown'),
    "fee_unknown" = (p."fee_state" = 'unknown')
FROM "places" p
WHERE p."place_id" = ii."place_id";

ALTER TABLE "places"
  DROP COLUMN "opening_hours";

CREATE INDEX "places_destination_idx" ON "places" ("destination_id") WHERE "held_back" = false;
CREATE INDEX "place_opening_windows_place_idx" ON "place_opening_windows" ("place_id");

COMMIT;
