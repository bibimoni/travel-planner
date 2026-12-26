BEGIN;

-- What the total of a phương án is worked out for: the people it was solved for, and the hotel for all its nights.
ALTER TABLE "itinerary_plans"
  ADD COLUMN "party_size" int NOT NULL DEFAULT 1 CHECK ("party_size" >= 1),
  ADD COLUMN "lodging_cost" bigint NOT NULL DEFAULT 0 CHECK ("lodging_cost" >= 0);

-- A copy behind a đề xuất điều chỉnh has no instance of its own: it counts as the lịch trình it changed.
WITH RECURSIVE "solved" AS (
  SELECT p."itinerary_id", greatest(jsonb_array_length(p."input_snapshot" #> '{party,members}'), 1) AS "people",
    coalesce(round((SELECT sum("night"::numeric) FROM jsonb_each_text(p."input_snapshot" -> 'lodging_cost') AS "base"("id", "night"))
      * coalesce((p."input_snapshot" #>> '{provenance,money_unit_vnd}')::numeric, 1000)
      * (i."end_date" - i."start_date" + 1)), 0)::bigint AS "lodging"
  FROM "itinerary_plans" p JOIN "itineraries" i USING ("itinerary_id")
  WHERE jsonb_typeof(p."input_snapshot" #> '{party,members}') = 'array' AND jsonb_typeof(p."input_snapshot" -> 'lodging_cost') = 'object'
  UNION
  SELECT a."plan_id", s."people", s."lodging" FROM "adjustments" a JOIN "solved" s ON a."base_plan_id" = s."itinerary_id"
)
UPDATE "itinerary_plans" p SET "party_size" = s."people", "lodging_cost" = s."lodging"
FROM "solved" s WHERE p."itinerary_id" = s."itinerary_id";

COMMIT;
