BEGIN;

-- The shape of a road, an encoded polyline of precision 6. Empty until the road job asked for it.
ALTER TABLE "road_pairs" ADD COLUMN "path" text,
  ADD CONSTRAINT "road_pairs_path_check" CHECK ("path" IS NULL OR "minutes" IS NOT NULL);

COMMIT;
