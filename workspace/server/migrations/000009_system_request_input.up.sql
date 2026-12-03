BEGIN;

-- The history a retry replays. The DBML schema has no column for it, and keeping it
-- beside the request is what lets a retry resend the original context without trusting
-- the client again.
ALTER TABLE "system_requests" ADD COLUMN "input_messages" jsonb NOT NULL DEFAULT '[]'::jsonb;

COMMIT;
