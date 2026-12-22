BEGIN;

CREATE TABLE "used_refresh_tokens" (
  "refresh_token_hash" text PRIMARY KEY,
  "session_id" uuid NOT NULL REFERENCES "login_sessions" ("session_id") ON DELETE CASCADE,
  "rotated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE INDEX "used_refresh_tokens_session_idx" ON "used_refresh_tokens" ("session_id");

COMMIT;
