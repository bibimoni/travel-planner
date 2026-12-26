BEGIN;

-- The khung of a long chuyến đi. It is read and written as a whole; version refuses a write based on an older one.
CREATE TABLE "trip_outlines" (
  "trip_id" uuid PRIMARY KEY REFERENCES "trips" ("trip_id") ON DELETE CASCADE,
  "version" int NOT NULL CHECK ("version" >= 1),
  "status" text NOT NULL CHECK ("status" IN ('draft', 'confirmed')),
  "content" jsonb NOT NULL,
  "updated_by" uuid REFERENCES "travelers" ("user_id"),
  "updated_at" timestamptz NOT NULL DEFAULT now()
);

-- A stop is always a place, so the transfers and ngày nghỉ of a phương án are kept beside its stops: the copy of the
-- khung it was planned from. Empty for a phương án in one điểm đến without a khung.
ALTER TABLE "itinerary_plans" ADD COLUMN "outline" jsonb;

COMMIT;
