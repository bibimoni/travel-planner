BEGIN;

DROP INDEX "users_username_lower_unique";

ALTER TABLE "friendships" ALTER COLUMN "status" DROP DEFAULT;
ALTER TYPE "friendship_status" RENAME TO "friendship_status_old";
CREATE TYPE "friendship_status" AS ENUM (
  'pending',
  'accepted',
  'declined'
);
ALTER TABLE "friendships"
  ALTER COLUMN "status" TYPE "friendship_status"
  USING "status"::text::"friendship_status";
ALTER TABLE "friendships" ALTER COLUMN "status" SET DEFAULT 'pending';
DROP TYPE "friendship_status_old";

-- Downgrading a deputy to member avoids silently granting leader privileges.
UPDATE "group_members" SET "role" = 'member' WHERE "role" = 'deputy';
ALTER TABLE "group_members" ALTER COLUMN "role" DROP DEFAULT;
ALTER TYPE "member_role" RENAME TO "member_role_old";
CREATE TYPE "member_role" AS ENUM (
  'leader',
  'member'
);
ALTER TABLE "group_members"
  ALTER COLUMN "role" TYPE "member_role"
  USING "role"::text::"member_role";
ALTER TABLE "group_members" ALTER COLUMN "role" SET DEFAULT 'member';
DROP TYPE "member_role_old";

COMMIT;
