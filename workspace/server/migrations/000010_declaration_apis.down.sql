BEGIN;

ALTER TABLE "travelers" DROP COLUMN IF EXISTS "confirm_plan_parameters";
ALTER TABLE "preference_profiles" DROP COLUMN IF EXISTS "preference_text";
ALTER TABLE "personal_requirements" DROP COLUMN IF EXISTS "condition_text";

COMMIT;
