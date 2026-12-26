BEGIN;

DROP TRIGGER IF EXISTS "places_moved_forget_roads" ON "places";
DROP FUNCTION IF EXISTS "forget_road_pairs"();
DROP TABLE IF EXISTS "road_pairs";

COMMIT;
