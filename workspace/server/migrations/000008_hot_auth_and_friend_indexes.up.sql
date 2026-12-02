BEGIN;

CREATE INDEX "login_sessions_refresh_token_hash_idx" ON "login_sessions" ("refresh_token_hash");
CREATE INDEX "login_sessions_user_idx" ON "login_sessions" ("user_id");
CREATE INDEX "friendships_requester_status_idx" ON "friendships" ("requester_id", "status");
CREATE INDEX "friendships_addressee_status_idx" ON "friendships" ("addressee_id", "status");

COMMIT;
