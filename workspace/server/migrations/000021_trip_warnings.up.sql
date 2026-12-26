BEGIN;

-- Cảnh báo hành trình: what may no longer work in the lịch trình in force, with options. It never changes the lịch trình.
CREATE TABLE "trip_warnings" (
  "warning_id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "trip_id" uuid NOT NULL REFERENCES "trips" ("trip_id") ON DELETE CASCADE,
  "plan_id" uuid NOT NULL REFERENCES "itinerary_plans" ("itinerary_id") ON DELETE CASCADE,
  "on_date" date NOT NULL,
  "urgent" boolean NOT NULL,
  "problems" jsonb NOT NULL,
  "created_at" timestamptz NOT NULL,
  -- One replica at a time sends it; a crashed one is followed by the next after this moment.
  "sending_until" timestamptz,
  "notified_at" timestamptz,
  "posted_at" timestamptz
);

CREATE INDEX "trip_warnings_trip_idx" ON "trip_warnings" ("trip_id", "created_at");
CREATE INDEX "trip_warnings_unsent_idx" ON "trip_warnings" ("created_at") WHERE "notified_at" IS NULL OR "posted_at" IS NULL;

-- How the live sources did when a running chuyến đi was last looked at. No answer of a source is stored.
CREATE TABLE "trip_watches" (
  "trip_id" uuid PRIMARY KEY REFERENCES "trips" ("trip_id") ON DELETE CASCADE,
  "checked_at" timestamptz,
  "traffic" text NOT NULL CHECK ("traffic" IN ('live', 'estimate')),
  "weather" text NOT NULL CHECK ("weather" IN ('available', 'unavailable', 'not_needed'))
);

COMMIT;
