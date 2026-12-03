BEGIN;

ALTER TABLE "system_requests" DROP COLUMN "input_messages";

COMMIT;
