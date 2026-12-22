BEGIN;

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
