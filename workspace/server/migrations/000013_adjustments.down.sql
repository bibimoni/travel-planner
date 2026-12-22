BEGIN;

-- Bản trước không biết bản sao của đề xuất chưa áp dụng và sẽ coi nó là một phương án thật.
WITH "gone" AS (
  DELETE FROM "adjustments" WHERE "base_plan_id" IS NOT NULL AND "status" <> 'applied' RETURNING "plan_id"
), "stops" AS (
  DELETE FROM "itinerary_items" USING "gone" WHERE "itinerary_items"."itinerary_id" = "gone"."plan_id"
), "plans" AS (
  DELETE FROM "itinerary_plans" USING "gone" WHERE "itinerary_plans"."itinerary_id" = "gone"."plan_id"
  RETURNING "itinerary_plans"."itinerary_id", "itinerary_plans"."ref_id"
), "parents" AS (
  DELETE FROM "itineraries" USING "plans" WHERE "itineraries"."itinerary_id" = "plans"."itinerary_id"
)
DELETE FROM "reference_objects" USING "plans" WHERE "reference_objects"."ref_id" = "plans"."ref_id";

DROP INDEX IF EXISTS "adjustments_plan_unique";
DROP INDEX IF EXISTS "adjustments_trip_idx";
ALTER TABLE "adjustments"
  DROP CONSTRAINT IF EXISTS "adjustments_pending_complete",
  DROP COLUMN IF EXISTS "posted_at",
  DROP COLUMN IF EXISTS "changes",
  DROP COLUMN IF EXISTS "note",
  DROP COLUMN IF EXISTS "day_no",
  DROP COLUMN IF EXISTS "base_plan_id",
  DROP COLUMN IF EXISTS "proposed_by";

COMMIT;
