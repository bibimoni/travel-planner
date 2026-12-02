BEGIN;

DROP INDEX "friendships_addressee_status_idx";
DROP INDEX "friendships_requester_status_idx";
DROP INDEX "users_email_lower_idx";
DROP INDEX "login_sessions_user_idx";
DROP INDEX "login_sessions_refresh_token_hash_idx";

COMMIT;
