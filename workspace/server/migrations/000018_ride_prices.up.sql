BEGIN;

-- What members really paid for one ride. Neither the person nor the chuyến đi is stored, and no exact time either.
CREATE TABLE "ride_prices" (
  "ride_price_id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "destination_id" uuid NOT NULL REFERENCES "destinations" ("destination_id") ON DELETE CASCADE,
  "mode" text NOT NULL,
  "km" double precision NOT NULL CHECK ("km" > 0),
  "hour" smallint NOT NULL CHECK ("hour" BETWEEN 0 AND 23),
  "price" bigint NOT NULL CHECK ("price" > 0),
  CONSTRAINT "ride_prices_mode_check" CHECK ("mode" IN ('motorbike', 'car'))
);

CREATE INDEX "ride_prices_destination_idx" ON "ride_prices" ("destination_id");

COMMIT;
