BEGIN;

ALTER TABLE "personal_requirements" ADD COLUMN "condition_text" text;
ALTER TABLE "preference_profiles" ADD COLUMN "preference_text" text;
ALTER TABLE "travelers" ADD COLUMN "confirm_plan_parameters" boolean NOT NULL DEFAULT true;

COMMIT;
