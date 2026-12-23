BEGIN;

-- Last values the seed import wrote for each row it owns. A field changed by a person no longer
-- matches this snapshot, so the next import keeps the person's value instead of overwriting it.
CREATE TABLE "import_snapshots" (
  "entity" text NOT NULL,
  "entity_id" uuid NOT NULL,
  "values" jsonb NOT NULL DEFAULT '{}'::jsonb,
  PRIMARY KEY ("entity", "entity_id"),
  CONSTRAINT "import_snapshots_entity_check" CHECK ("entity" IN ('place', 'destination'))
);

COMMIT;
