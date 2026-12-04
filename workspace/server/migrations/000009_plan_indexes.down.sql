BEGIN;

DROP INDEX IF EXISTS "itinerary_plans_pending_idx";
DROP INDEX IF EXISTS "system_requests_one_plan";
DROP INDEX IF EXISTS "itinerary_plans_request_idx";
DROP INDEX IF EXISTS "itinerary_plans_kept_seq_unique";
DROP INDEX IF EXISTS "itinerary_plans_kept_idx";

COMMIT;
