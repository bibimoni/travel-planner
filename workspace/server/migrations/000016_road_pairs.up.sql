BEGIN;

-- Road time and distance between two places of one điểm đến, computed ahead by the road job (docs/adr/0004).
-- minutes and km are empty when the router found no road: computed, but nobody may travel it.
CREATE TABLE "road_pairs" (
  "from_place_id" uuid NOT NULL REFERENCES "places" ("place_id") ON DELETE CASCADE,
  "to_place_id" uuid NOT NULL REFERENCES "places" ("place_id") ON DELETE CASCADE,
  "mode" text NOT NULL,
  "minutes" double precision,
  "km" double precision,
  "map_version" text NOT NULL,
  "computed_at" timestamptz NOT NULL,
  PRIMARY KEY ("from_place_id", "to_place_id", "mode"),
  CONSTRAINT "road_pairs_two_places" CHECK ("from_place_id" <> "to_place_id"),
  CONSTRAINT "road_pairs_mode_check" CHECK ("mode" IN ('walk', 'motorbike', 'car')),
  CONSTRAINT "road_pairs_road_check" CHECK (
    ("minutes" IS NULL AND "km" IS NULL) OR ("minutes" >= 0 AND "km" >= 0 AND "minutes" IS NOT NULL AND "km" IS NOT NULL))
);

CREATE INDEX "road_pairs_to_place_idx" ON "road_pairs" ("to_place_id");

-- A place that moved has no road times until the job ran again, instead of those of its old position.
CREATE FUNCTION "forget_road_pairs"() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  DELETE FROM "road_pairs" WHERE "from_place_id" = NEW."place_id" OR "to_place_id" = NEW."place_id";
  RETURN NULL;
END $$;

CREATE TRIGGER "places_moved_forget_roads" AFTER UPDATE OF "location" ON "places"
  FOR EACH ROW WHEN (ST_AsBinary(OLD."location") IS DISTINCT FROM ST_AsBinary(NEW."location"))
  EXECUTE FUNCTION "forget_road_pairs"();

COMMIT;
