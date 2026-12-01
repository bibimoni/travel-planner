BEGIN;

ALTER TYPE "member_role" ADD VALUE 'deputy' AFTER 'leader';

-- Declining deletes a request, so its former rows are removed before the label disappears.
DELETE FROM "friendships" WHERE "status" = 'declined';
ALTER TABLE "friendships" ALTER COLUMN "status" DROP DEFAULT;
ALTER TYPE "friendship_status" RENAME TO "friendship_status_old";
CREATE TYPE "friendship_status" AS ENUM (
  'pending',
  'accepted'
);
ALTER TABLE "friendships"
  ALTER COLUMN "status" TYPE "friendship_status"
  USING "status"::text::"friendship_status";
ALTER TABLE "friendships" ALTER COLUMN "status" SET DEFAULT 'pending';
DROP TYPE "friendship_status_old";

CREATE UNIQUE INDEX "users_username_lower_unique" ON "users" (lower(username));

COMMIT;
