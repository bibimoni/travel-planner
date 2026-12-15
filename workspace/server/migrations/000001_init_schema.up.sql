-- Sinh bởi eerd/mapping/build.sh từ schema.dbml (@dbml/cli 11.1.0). Không sửa tay.
BEGIN;

-- Phần đầu migration, viết tay: extension và kiểu mà dbml2sql không sinh được.
CREATE EXTENSION IF NOT EXISTS postgis;

-- location{lat, lon} của ĐỊA ĐIỂM và ĐỀ XUẤT ĐỊA ĐIỂM.
CREATE DOMAIN geo_point AS geography(Point, 4326);

CREATE TYPE "user_type" AS ENUM (
  'traveler',
  'admin'
);

CREATE TYPE "admin_role" AS ENUM (
  'system',
  'business'
);

CREATE TYPE "friendship_status" AS ENUM (
  'pending',
  'accepted',
  'declined'
);

CREATE TYPE "member_role" AS ENUM (
  'leader',
  'member'
);

CREATE TYPE "invite_type" AS ENUM (
  'link',
  'qr',
  'direct'
);

CREATE TYPE "invite_status" AS ENUM (
  'active',
  'expired',
  'revoked'
);

CREATE TYPE "invite_response" AS ENUM (
  'pending',
  'accepted',
  'declined'
);

CREATE TYPE "notify_channel" AS ENUM (
  'in_app',
  'email'
);

CREATE TYPE "message_type" AS ENUM (
  'member',
  'system'
);

CREATE TYPE "system_message_type" AS ENUM (
  'event',
  'ai'
);

CREATE TYPE "ai_message_status" AS ENUM (
  'streaming',
  'completed',
  'failed',
  'cancelled'
);

CREATE TYPE "request_visibility" AS ENUM (
  'private',
  'public'
);

CREATE TYPE "request_status" AS ENUM (
  'processing',
  'needs_clarification',
  'completed',
  'cancelled',
  'failed'
);

CREATE TYPE "requirement_status" AS ENUM (
  'draft',
  'confirmed'
);

CREATE TYPE "place_choice_level" AS ENUM (
  'preferred',
  'required'
);

CREATE TYPE "poll_status" AS ENUM (
  'draft',
  'open',
  'closed'
);

CREATE TYPE "verification_status" AS ENUM (
  'verified',
  'unverified'
);

CREATE TYPE "operating_status" AS ENUM (
  'active',
  'closed'
);

CREATE TYPE "place_source_name" AS ENUM (
  'openstreetmap',
  'google_places',
  'tripadvisor',
  'proposer'
);

CREATE TYPE "proposal_status" AS ENUM (
  'pending',
  'needs_info',
  'accepted',
  'rejected'
);

CREATE TYPE "itinerary_type" AS ENUM (
  'plan',
  'reference_trip'
);

CREATE TYPE "plan_status" AS ENUM (
  'suggested',
  'kept'
);

CREATE TYPE "solve_status" AS ENUM (
  'queued',
  'solved',
  'no_plan',
  'failed'
);

CREATE TYPE "plan_feasibility" AS ENUM (
  'feasible',
  'invalidated'
);

CREATE TYPE "reference_trip_status" AS ENUM (
  'public',
  'unpublished_by_author',
  'removed_for_violation'
);

CREATE TYPE "trip_status" AS ENUM (
  'planning',
  'not_started',
  'in_progress',
  'ended'
);

CREATE TYPE "adjustment_status" AS ENUM (
  'pending',
  'applied',
  'expired'
);

CREATE TYPE "ledger_status" AS ENUM (
  'open',
  'settled'
);

CREATE TYPE "split_method" AS ENUM (
  'equal',
  'by_amount',
  'by_shares',
  'by_item'
);

CREATE TYPE "expense_category" AS ENUM (
  'food',
  'transport',
  'lodging',
  'tickets',
  'shopping',
  'other'
);

CREATE TYPE "expense_action" AS ENUM (
  'update',
  'delete',
  'restore'
);

CREATE TYPE "debt_status" AS ENUM (
  'unpaid',
  'awaiting_confirmation',
  'settled'
);

CREATE TYPE "transfer_type" AS ENUM (
  'fund_contribution',
  'fund_handover',
  'debt_repayment'
);

CREATE TYPE "transfer_status" AS ENUM (
  'unpaid',
  'awaiting_confirmation',
  'received'
);

CREATE TYPE "transfer_method" AS ENUM (
  'bank_transfer',
  'cash'
);

CREATE TABLE "users" (
  "user_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "email" text NOT NULL,
  "password_hash" text,
  "phone" text,
  "type" user_type NOT NULL,
  "is_locked" boolean NOT NULL DEFAULT false,
  "email_verified_at" timestamptz,
  "google_sub" text UNIQUE,
  "google_linked_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  CONSTRAINT "users_has_credential" CHECK (password_hash IS NOT NULL OR google_sub IS NOT NULL)
);

CREATE TABLE "travelers" (
  "user_id" uuid PRIMARY KEY,
  "ref_id" uuid UNIQUE NOT NULL,
  "display_name" text NOT NULL,
  "avatar_url" text,
  "gps_enabled" boolean NOT NULL DEFAULT false,
  "show_hints" boolean NOT NULL DEFAULT true,
  "remind_before_min" int,
  "radius_m" int,
  "bank_bin" text,
  "bank_account_number" text,
  "bank_account_holder" text,
  "bank_updated_at" timestamptz
);

CREATE TABLE "preference_profiles" (
  "user_id" uuid PRIMARY KEY,
  "responded_at" timestamptz,
  "personal_limits" text,
  "travel_pace" text,
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "preference_place_types" (
  "user_id" uuid,
  "place_type" text,
  PRIMARY KEY ("user_id", "place_type")
);

CREATE TABLE "preference_activities" (
  "user_id" uuid,
  "activity" text,
  PRIMARY KEY ("user_id", "activity")
);

CREATE TABLE "preference_avoid_items" (
  "user_id" uuid,
  "avoid_item" text,
  PRIMARY KEY ("user_id", "avoid_item")
);

CREATE TABLE "login_sessions" (
  "session_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "user_id" uuid NOT NULL,
  "refresh_token_hash" text NOT NULL,
  "device_info" text,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "expires_at" timestamptz NOT NULL,
  "revoked_at" timestamptz
);

CREATE TABLE "admins" (
  "user_id" uuid PRIMARY KEY,
  "role" admin_role NOT NULL,
  "created_by" uuid
);

CREATE TABLE "system_admins" (
  "user_id" uuid PRIMARY KEY,
  "seeded_at" timestamptz
);

CREATE TABLE "business_admins" (
  "user_id" uuid PRIMARY KEY,
  "granted_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "audit_logs" (
  "log_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "user_id" uuid,
  "category" text NOT NULL,
  "event_type" text NOT NULL,
  "action" text NOT NULL,
  "target_type" text,
  "summary" text,
  "reason" text,
  "detail" jsonb,
  "result" text NOT NULL,
  "ip_address" inet,
  "user_agent" text,
  "occurred_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "terms" (
  "version" text PRIMARY KEY,
  "content" text NOT NULL
);

CREATE TABLE "terms_acceptances" (
  "user_id" uuid,
  "terms_version" text,
  "accepted_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "terms_version")
);

CREATE TABLE "friendships" (
  "requester_id" uuid,
  "addressee_id" uuid,
  "status" friendship_status NOT NULL DEFAULT 'pending',
  "requested_at" timestamptz NOT NULL DEFAULT (now()),
  "accepted_at" timestamptz,
  CONSTRAINT "friendships_not_self" CHECK (requester_id <> addressee_id),
  PRIMARY KEY ("requester_id", "addressee_id")
);

CREATE TABLE "groups" (
  "group_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "conversations" (
  "conversation_id" text PRIMARY KEY,
  "group_id" uuid UNIQUE NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "group_members" (
  "group_id" uuid,
  "user_id" uuid,
  "joined_at" timestamptz,
  "role" member_role NOT NULL DEFAULT 'member',
  "left_at" timestamptz,
  CONSTRAINT "group_members_left_after_join" CHECK (left_at IS NULL OR left_at >= joined_at),
  PRIMARY KEY ("group_id", "user_id", "joined_at")
);

CREATE TABLE "invitations" (
  "invite_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "group_id" uuid NOT NULL,
  "sender_id" uuid NOT NULL,
  "type" invite_type NOT NULL,
  "token" text UNIQUE NOT NULL,
  "status" invite_status NOT NULL DEFAULT 'active',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "expires_at" timestamptz
);

CREATE TABLE "invitation_recipients" (
  "invite_id" uuid,
  "user_id" uuid,
  "response_status" invite_response NOT NULL DEFAULT 'pending',
  "responded_at" timestamptz,
  "channel" notify_channel,
  PRIMARY KEY ("invite_id", "user_id")
);

CREATE TABLE "messages" (
  "message_id" text PRIMARY KEY,
  "conversation_id" text NOT NULL,
  "type" message_type NOT NULL,
  "reply_to_id" text,
  "body" text,
  "sent_at" timestamptz NOT NULL
);

CREATE TABLE "member_messages" (
  "message_id" text PRIMARY KEY,
  "author_id" uuid NOT NULL,
  "edited_at" timestamptz,
  "deleted_at" timestamptz
);

CREATE TABLE "system_messages" (
  "message_id" text PRIMARY KEY,
  "type" system_message_type NOT NULL
);

CREATE TABLE "event_messages" (
  "message_id" text PRIMARY KEY,
  "event_type" text NOT NULL
);

CREATE TABLE "ai_messages" (
  "message_id" text PRIMARY KEY,
  "agui_message_id" text UNIQUE NOT NULL,
  "model" text,
  "status" ai_message_status NOT NULL DEFAULT 'streaming',
  "finished_at" timestamptz
);

CREATE TABLE "tool_calls" (
  "message_id" text,
  "tool_call_id" text,
  "tool_name" text NOT NULL,
  "args" jsonb,
  "result" text,
  "status" text NOT NULL,
  PRIMARY KEY ("message_id", "tool_call_id")
);

CREATE TABLE "attachments" (
  "message_id" text,
  "file_no" int,
  "object_key" text NOT NULL,
  "file_name" text NOT NULL,
  "mime_type" text,
  "size_bytes" bigint,
  CONSTRAINT "attachments_size_nonneg" CHECK (size_bytes IS NULL OR size_bytes >= 0),
  PRIMARY KEY ("message_id", "file_no")
);

CREATE TABLE "reference_objects" (
  "ref_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid())
);

CREATE TABLE "message_references" (
  "message_id" text,
  "ref_id" uuid,
  PRIMARY KEY ("message_id", "ref_id")
);

CREATE TABLE "notifications" (
  "notification_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "user_id" uuid NOT NULL,
  "type" text NOT NULL,
  "title" text NOT NULL,
  "body" text,
  "channel" notify_channel NOT NULL,
  "link" text,
  "read_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "system_requests" (
  "request_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "sender_id" uuid NOT NULL,
  "conversation_id" text,
  "retry_of_id" uuid,
  "source_message_id" text UNIQUE,
  "result_message_id" text UNIQUE,
  "visibility" request_visibility NOT NULL,
  "kind" text NOT NULL,
  "body" text,
  "input_messages" jsonb NOT NULL DEFAULT ('[]'::jsonb),
  "run_context" jsonb NOT NULL DEFAULT ('{}'::jsonb),
  "status" request_status NOT NULL DEFAULT 'processing',
  "result" jsonb,
  "itinerary_id" uuid,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "finished_at" timestamptz
);

CREATE TABLE "context_summaries" (
  "conversation_id" text,
  "sender_id" uuid,
  "summary" text NOT NULL,
  "revision" bigint NOT NULL DEFAULT 1,
  "last_folded_request_id" uuid NOT NULL,
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  CONSTRAINT "context_summaries_revision_positive" CHECK (revision > 0),
  PRIMARY KEY ("conversation_id", "sender_id")
);

CREATE TABLE "personal_requirements" (
  "user_id" uuid,
  "trip_id" uuid,
  "budget_max" bigint,
  "energy_limit" text,
  "travel_pace" text,
  "constraints" text,
  "status" requirement_status NOT NULL DEFAULT 'draft',
  "confirmed_at" timestamptz,
  CONSTRAINT "personal_requirements_budget_nonneg" CHECK (budget_max IS NULL OR budget_max >= 0),
  PRIMARY KEY ("user_id", "trip_id")
);

CREATE TABLE "personal_requirement_date_ranges" (
  "user_id" uuid,
  "trip_id" uuid,
  "start_date" date,
  "end_date" date,
  CONSTRAINT "date_ranges_ordered" CHECK (end_date >= start_date),
  PRIMARY KEY ("user_id", "trip_id", "start_date", "end_date")
);

CREATE TABLE "personal_requirement_shared_fields" (
  "user_id" uuid,
  "trip_id" uuid,
  "field_name" text,
  PRIMARY KEY ("user_id", "trip_id", "field_name")
);

CREATE TABLE "personal_requirement_place_types" (
  "user_id" uuid,
  "trip_id" uuid,
  "place_type" text,
  PRIMARY KEY ("user_id", "trip_id", "place_type")
);

CREATE TABLE "personal_requirement_activities" (
  "user_id" uuid,
  "trip_id" uuid,
  "activity" text,
  PRIMARY KEY ("user_id", "trip_id", "activity")
);

CREATE TABLE "personal_requirement_avoid_items" (
  "user_id" uuid,
  "trip_id" uuid,
  "avoid_item" text,
  PRIMARY KEY ("user_id", "trip_id", "avoid_item")
);

CREATE TABLE "personal_requirement_places" (
  "user_id" uuid,
  "trip_id" uuid,
  "place_id" uuid,
  "level" place_choice_level NOT NULL,
  "chosen_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "trip_id", "place_id")
);

CREATE TABLE "polls" (
  "poll_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "creator_id" uuid NOT NULL,
  "conversation_id" text NOT NULL,
  "question" text NOT NULL,
  "status" poll_status NOT NULL DEFAULT 'draft',
  "allow_multiple" boolean NOT NULL DEFAULT false,
  "close_at" timestamptz,
  "closed_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "poll_references" (
  "poll_id" uuid,
  "ref_id" uuid,
  PRIMARY KEY ("poll_id", "ref_id")
);

CREATE TABLE "poll_options" (
  "poll_id" uuid,
  "option_no" int,
  "label" text NOT NULL,
  "added_by" uuid,
  "added_at" timestamptz,
  PRIMARY KEY ("poll_id", "option_no")
);

CREATE TABLE "poll_option_references" (
  "poll_id" uuid,
  "option_no" int,
  "ref_id" uuid,
  PRIMARY KEY ("poll_id", "option_no", "ref_id")
);

CREATE TABLE "votes" (
  "user_id" uuid,
  "poll_id" uuid,
  "option_no" int,
  "voted_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "poll_id", "option_no")
);

CREATE TABLE "places" (
  "place_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "ref_id" uuid UNIQUE NOT NULL,
  "name" text NOT NULL,
  "description" text,
  "address" text,
  "category" text,
  "location" geo_point NOT NULL,
  "opening_hours" jsonb,
  "osm_tags" jsonb,
  "cost" bigint,
  "visit_duration_min" int,
  "contact" text,
  "website" text,
  "verification_status" verification_status NOT NULL DEFAULT 'unverified',
  "operating_status" operating_status NOT NULL DEFAULT 'active',
  "current_revision_no" int,
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "place_cover_photos" (
  "place_id" uuid,
  "object_key" text,
  "name" text,
  "mime_type" text,
  "size_bytes" bigint,
  PRIMARY KEY ("place_id", "object_key")
);

CREATE TABLE "place_sources" (
  "place_id" uuid,
  "source_name" place_source_name,
  "external_id" text,
  "rating" numeric(4,2),
  "rating_scale" numeric(4,2),
  "rating_count" int,
  "fetched_at" timestamptz,
  CONSTRAINT "place_sources_rating_complete" CHECK ((rating IS NULL) = (rating_scale IS NULL) AND (rating IS NULL) = (rating_count IS NULL)),
  PRIMARY KEY ("place_id", "source_name")
);

CREATE TABLE "review_summaries" (
  "place_id" uuid PRIMARY KEY,
  "highlights" text,
  "pros_cons" text,
  "tips" text,
  "review_count" int,
  "period" text,
  "generated_at" timestamptz NOT NULL
);

CREATE TABLE "place_revisions" (
  "place_id" uuid,
  "revision_no" int,
  "editor_id" uuid,
  "changes" jsonb NOT NULL,
  "source" text,
  "reason" text,
  "edited_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("place_id", "revision_no")
);

CREATE TABLE "place_proposals" (
  "proposal_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "proposer_id" uuid NOT NULL,
  "reviewer_id" uuid,
  "place_id" uuid UNIQUE,
  "name" text NOT NULL,
  "description" text,
  "address" text,
  "category" text,
  "location" geo_point,
  "opening_hours" jsonb,
  "cost" bigint,
  "info_source" text,
  "status" proposal_status NOT NULL DEFAULT 'pending',
  "reason" text,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "reviewed_at" timestamptz
);

CREATE TABLE "place_proposal_cover_photos" (
  "proposal_id" uuid,
  "object_key" text,
  "name" text,
  "mime_type" text,
  "size_bytes" bigint,
  PRIMARY KEY ("proposal_id", "object_key")
);

CREATE TABLE "itineraries" (
  "itinerary_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "type" itinerary_type NOT NULL,
  "title" text,
  "start_date" date,
  "end_date" date,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  CONSTRAINT "itineraries_dates_ordered" CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date)
);

CREATE TABLE "itinerary_items" (
  "itinerary_id" uuid,
  "day_no" int,
  "seq_no" int,
  "place_id" uuid NOT NULL,
  "depart_at" timestamptz,
  "arrive_at" timestamptz,
  "travel_mode" text,
  "est_cost" bigint,
  PRIMARY KEY ("itinerary_id", "day_no", "seq_no")
);

CREATE TABLE "itinerary_plans" (
  "itinerary_id" uuid PRIMARY KEY,
  "ref_id" uuid UNIQUE NOT NULL,
  "trip_id" uuid NOT NULL,
  "request_id" uuid,
  "kept_by" uuid,
  "kept_at" timestamptz,
  "status" plan_status NOT NULL DEFAULT 'suggested',
  "feasibility" plan_feasibility NOT NULL DEFAULT 'feasible',
  "input_snapshot" jsonb,
  "deleted_at" timestamptz,
  "title" text,
  "kept_seq" int,
  "solve_status" solve_status NOT NULL,
  "solve_deadline_at" timestamptz,
  "solve_reason" text,
  "solve_output" jsonb,
  "solve_finished_at" timestamptz,
  CONSTRAINT "itinerary_plans_kept_pair" CHECK ((kept_by IS NULL) = (kept_at IS NULL)),
  CONSTRAINT "itinerary_plans_queued_unseen" CHECK (solve_status <> 'queued' OR (kept_by IS NULL AND status = 'suggested'))
);

CREATE TABLE "reference_trips" (
  "itinerary_id" uuid PRIMARY KEY,
  "source_trip_id" uuid NOT NULL,
  "author_id" uuid NOT NULL,
  "description" text,
  "status" reference_trip_status NOT NULL DEFAULT 'public',
  "published_at" timestamptz NOT NULL DEFAULT (now()),
  "unpublished_at" timestamptz,
  "removed_by" uuid,
  "reason_code" text,
  "note" text,
  "removed_at" timestamptz
);

CREATE TABLE "reference_trip_tags" (
  "itinerary_id" uuid,
  "tag" text,
  PRIMARY KEY ("itinerary_id", "tag")
);

CREATE TABLE "trips" (
  "trip_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "group_id" uuid UNIQUE NOT NULL,
  "schedule_id" uuid UNIQUE,
  "origin_id" uuid,
  "name" text NOT NULL,
  "description" text,
  "status" trip_status NOT NULL DEFAULT 'planning',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "start_date" date,
  "end_date" date,
  "confirmed_at" timestamptz,
  "started_at" timestamptz,
  "ended_at" timestamptz,
  "archived_at" timestamptz
);

CREATE TABLE "adjustments" (
  "adjustment_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "trip_id" uuid NOT NULL,
  "plan_id" uuid NOT NULL,
  "applied_by" uuid,
  "applied_at" timestamptz,
  "reason" text,
  "diff_summary" text,
  "status" adjustment_status NOT NULL DEFAULT 'pending',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  CONSTRAINT "adjustments_applied_pair" CHECK ((applied_by IS NULL) = (applied_at IS NULL))
);

CREATE TABLE "ledgers" (
  "ledger_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "trip_id" uuid UNIQUE NOT NULL,
  "status" ledger_status NOT NULL DEFAULT 'open',
  "settled_at" timestamptz
);

CREATE TABLE "expenses" (
  "expense_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "ledger_id" uuid NOT NULL,
  "recorder_id" uuid NOT NULL,
  "place_id" uuid,
  "fund_id" uuid,
  "fund_amount" bigint,
  "amount" bigint NOT NULL,
  "description" text,
  "category" expense_category NOT NULL,
  "split_method" split_method NOT NULL,
  "free_place_name" text,
  "spent_at" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz,
  CONSTRAINT "expenses_amount_positive" CHECK (amount > 0),
  CONSTRAINT "expenses_fund_pair" CHECK ((fund_id IS NULL) = (fund_amount IS NULL)),
  CONSTRAINT "expenses_fund_amount_range" CHECK (fund_amount IS NULL OR (fund_amount >= 0 AND fund_amount <= amount))
);

CREATE TABLE "itemized_expenses" (
  "expense_id" uuid PRIMARY KEY,
  "tax" bigint NOT NULL DEFAULT 0,
  "service_fee" bigint NOT NULL DEFAULT 0,
  "discount" bigint NOT NULL DEFAULT 0
);

CREATE TABLE "expense_items" (
  "expense_id" uuid,
  "item_no" int,
  "name" text NOT NULL,
  "unit_price" bigint NOT NULL,
  "quantity" int NOT NULL DEFAULT 1,
  CONSTRAINT "expense_items_positive" CHECK (unit_price >= 0 AND quantity > 0),
  PRIMARY KEY ("expense_id", "item_no")
);

CREATE TABLE "expense_item_assignees" (
  "expense_id" uuid,
  "item_no" int,
  "user_id" uuid,
  "shares" int NOT NULL DEFAULT 1,
  PRIMARY KEY ("expense_id", "item_no", "user_id")
);

CREATE TABLE "expense_payers" (
  "expense_id" uuid,
  "user_id" uuid,
  "paid_amount" bigint NOT NULL,
  CONSTRAINT "expense_payers_positive" CHECK (paid_amount > 0),
  PRIMARY KEY ("expense_id", "user_id")
);

CREATE TABLE "expense_shares" (
  "expense_id" uuid,
  "user_id" uuid,
  "share_amount" bigint NOT NULL,
  "shares" int,
  CONSTRAINT "expense_shares_nonneg" CHECK (share_amount >= 0),
  PRIMARY KEY ("expense_id", "user_id")
);

CREATE TABLE "expense_history" (
  "expense_id" uuid,
  "version_no" int,
  "actor_id" uuid NOT NULL,
  "action" expense_action NOT NULL,
  "snapshot" jsonb NOT NULL,
  "changed_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("expense_id", "version_no")
);

CREATE TABLE "receipt_photos" (
  "expense_id" uuid,
  "photo_no" int,
  "object_key" text NOT NULL,
  "ocr_suggestion" jsonb,
  "uploaded_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("expense_id", "photo_no")
);

CREATE TABLE "funds" (
  "fund_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "ledger_id" uuid UNIQUE NOT NULL,
  "holder_id" uuid NOT NULL,
  "suggested_amount" bigint,
  "due_date" date,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "fund_custom_contributions" (
  "fund_id" uuid,
  "user_id" uuid,
  "amount" bigint NOT NULL,
  CONSTRAINT "fund_custom_contributions_nonneg" CHECK (amount >= 0),
  PRIMARY KEY ("fund_id", "user_id")
);

CREATE TABLE "debts" (
  "debt_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "ledger_id" uuid NOT NULL,
  "debtor_id" uuid NOT NULL,
  "creditor_id" uuid NOT NULL,
  "amount" bigint NOT NULL,
  "status" debt_status NOT NULL DEFAULT 'unpaid',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  CONSTRAINT "debts_amount_positive" CHECK (amount > 0),
  CONSTRAINT "debts_distinct_parties" CHECK (debtor_id <> creditor_id)
);

CREATE TABLE "transfers" (
  "transfer_id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "type" transfer_type NOT NULL,
  "sender_id" uuid NOT NULL,
  "receiver_id" uuid NOT NULL,
  "amount" bigint NOT NULL,
  "received_amount" bigint,
  "reference_code" text UNIQUE NOT NULL,
  "method" transfer_method NOT NULL,
  "status" transfer_status NOT NULL DEFAULT 'unpaid',
  "marked_at" timestamptz,
  "confirmed_at" timestamptz,
  CONSTRAINT "transfers_amount_positive" CHECK (amount > 0),
  CONSTRAINT "transfers_received_nonneg" CHECK (received_amount IS NULL OR received_amount >= 0)
);

CREATE TABLE "fund_contributions" (
  "transfer_id" uuid PRIMARY KEY,
  "fund_id" uuid NOT NULL
);

CREATE TABLE "fund_handovers" (
  "transfer_id" uuid PRIMARY KEY,
  "fund_id" uuid NOT NULL
);

CREATE TABLE "debt_repayments" (
  "transfer_id" uuid PRIMARY KEY,
  "debt_id" uuid NOT NULL
);

CREATE INDEX ON "audit_logs" ("user_id", "occurred_at");

CREATE INDEX ON "messages" ("conversation_id", "sent_at");

CREATE INDEX ON "notifications" ("user_id", "created_at");

CREATE INDEX ON "votes" ("poll_id", "option_no");

CREATE UNIQUE INDEX ON "place_sources" ("source_name", "external_id");

COMMENT ON TABLE "users" IS 'NGƯỜI DÙNG (lớp cha, chuyên biệt hóa d: KHÁCH DU LỊCH, ADMIN)';

COMMENT ON COLUMN "users"."email" IS 'duy nhất không phân biệt hoa thường (users_email_lower_unique, extras.sql)';

COMMENT ON COLUMN "users"."type" IS 'thuộc tính phân biệt của d';

COMMENT ON COLUMN "users"."google_sub" IS 'mã định danh Google (claim sub)';

COMMENT ON TABLE "travelers" IS 'KHÁCH DU LỊCH (lớp con của NGƯỜI DÙNG; thành viên của hợp U: ĐỐI TƯỢNG THAM CHIẾU)';

COMMENT ON COLUMN "travelers"."ref_id" IS 'khóa thay thế của hợp U';

COMMENT ON COLUMN "travelers"."gps_enabled" IS 'tracking_settings';

COMMENT ON COLUMN "travelers"."show_hints" IS 'tracking_settings';

COMMENT ON COLUMN "travelers"."remind_before_min" IS 'tracking_settings';

COMMENT ON COLUMN "travelers"."radius_m" IS 'tracking_settings';

COMMENT ON COLUMN "travelers"."bank_bin" IS 'bank_account';

COMMENT ON COLUMN "travelers"."bank_account_number" IS 'bank_account';

COMMENT ON COLUMN "travelers"."bank_account_holder" IS 'bank_account';

COMMENT ON COLUMN "travelers"."bank_updated_at" IS 'bank_account.updated_at';

COMMENT ON TABLE "preference_profiles" IS 'HỒ SƠ SỞ THÍCH (thực thể yếu, chọn 1:1 với KHÁCH DU LỊCH)';

COMMENT ON TABLE "preference_place_types" IS 'HỒ SƠ SỞ THÍCH.place_types (đa trị)';

COMMENT ON TABLE "preference_activities" IS 'HỒ SƠ SỞ THÍCH.activities (đa trị)';

COMMENT ON TABLE "preference_avoid_items" IS 'HỒ SƠ SỞ THÍCH.avoid_list (đa trị)';

COMMENT ON TABLE "login_sessions" IS 'PHIÊN ĐĂNG NHẬP; mở: NGƯỜI DÙNG 1 : N';

COMMENT ON TABLE "admins" IS 'ADMIN (lớp con của NGƯỜI DÙNG; chuyên biệt hóa d theo role)';

COMMENT ON COLUMN "admins"."role" IS 'thuộc tính phân biệt của d';

COMMENT ON COLUMN "admins"."created_by" IS 'tạo bởi: SYSTEM ADMIN 1 : N ADMIN; NULL ⇔ được seed';

COMMENT ON TABLE "system_admins" IS 'SYSTEM ADMIN';

COMMENT ON TABLE "business_admins" IS 'BUSINESS ADMIN';

COMMENT ON TABLE "audit_logs" IS 'AUDIT LOG; ghi: NGƯỜI DÙNG 1 : N, AUDIT LOG tham gia một phần';

COMMENT ON COLUMN "audit_logs"."user_id" IS 'NULL: đăng nhập thất bại không gắn với tài khoản';

COMMENT ON TABLE "terms" IS 'ĐIỀU KHOẢN';

COMMENT ON TABLE "terms_acceptances" IS 'chấp nhận: KHÁCH DU LỊCH M : N ĐIỀU KHOẢN';

COMMENT ON TABLE "friendships" IS 'kết bạn: KHÁCH DU LỊCH (người gửi, M) : KHÁCH DU LỊCH (người nhận, N)';

COMMENT ON TABLE "groups" IS 'NHÓM; tạo: CHUYẾN ĐI 1 : 1 NHÓM (khóa ngoại đặt ở trips.group_id)';

COMMENT ON TABLE "conversations" IS 'HỘI THOẠI; có: NHÓM 1 : 1 HỘI THOẠI, tham gia toàn phần cả hai phía';

COMMENT ON COLUMN "conversations"."conversation_id" IS 'room_id của Matrix';

COMMENT ON TABLE "group_members" IS 'THÀNH VIÊN NHÓM (thực thể yếu; gồm ← NHÓM, tham gia ← KHÁCH DU LỊCH; khóa riêng phần joined_at)';

COMMENT ON TABLE "invitations" IS 'LỜI MỜI; mời vào: NHÓM 1 : N; gửi: KHÁCH DU LỊCH 1 : N';

COMMENT ON TABLE "invitation_recipients" IS 'nhận: LỜI MỜI M : N KHÁCH DU LỊCH';

COMMENT ON COLUMN "invitation_recipients"."responded_at" IS 'ghi cả lúc từ chối';

COMMENT ON TABLE "messages" IS 'TIN NHẮN (lớp cha, d: THÀNH VIÊN, HỆ THỐNG); chứa: HỘI THOẠI 1 : N; nội dung ở Synapse';

COMMENT ON COLUMN "messages"."message_id" IS 'event_id của Matrix';

COMMENT ON COLUMN "messages"."type" IS 'thuộc tính phân biệt của d';

COMMENT ON COLUMN "messages"."reply_to_id" IS 'trả lời: gốc 1 : N trả lời';

COMMENT ON TABLE "member_messages" IS 'TIN NHẮN THÀNH VIÊN; viết: KHÁCH DU LỊCH 1 : N';

COMMENT ON TABLE "system_messages" IS 'TIN NHẮN HỆ THỐNG (d: SỰ KIỆN, AI)';

COMMENT ON COLUMN "system_messages"."type" IS 'thuộc tính phân biệt của d';

COMMENT ON TABLE "event_messages" IS 'TIN NHẮN SỰ KIỆN';

COMMENT ON TABLE "ai_messages" IS 'TIN NHẮN AI (AssistantMessage của AG-UI)';

COMMENT ON COLUMN "ai_messages"."agui_message_id" IS 'messageId của AG-UI';

COMMENT ON TABLE "tool_calls" IS 'LỆNH GỌI CÔNG CỤ (thực thể yếu; gọi ← TIN NHẮN AI; khóa riêng phần tool_call_id)';

COMMENT ON COLUMN "tool_calls"."tool_call_id" IS 'toolCallId của AG-UI';

COMMENT ON COLUMN "tool_calls"."result" IS 'nội dung ToolMessage';

COMMENT ON TABLE "attachments" IS 'TỆP ĐÍNH KÈM (thực thể yếu; đính kèm ← TIN NHẮN THÀNH VIÊN; khóa riêng phần file_no)';

COMMENT ON TABLE "reference_objects" IS 'ĐỐI TƯỢNG THAM CHIẾU (hợp U của KHÁCH DU LỊCH, PHƯƠNG ÁN LỊCH TRÌNH, ĐỊA ĐIỂM); ref_id là khóa thay thế';

COMMENT ON TABLE "message_references" IS 'tham chiếu: TIN NHẮN M : N ĐỐI TƯỢNG THAM CHIẾU; kind (@ ! #) dẫn xuất từ loại đối tượng';

COMMENT ON TABLE "notifications" IS 'THÔNG BÁO; nhận: NGƯỜI DÙNG 1 : N';

COMMENT ON TABLE "system_requests" IS 'YÊU CẦU HỆ THỐNG; gửi: KHÁCH DU LỊCH 1 : N; trong: HỘI THOẠI 1 : N';

COMMENT ON COLUMN "system_requests"."request_id" IS 'runId của AG-UI';

COMMENT ON COLUMN "system_requests"."conversation_id" IS 'threadId của AG-UI';

COMMENT ON COLUMN "system_requests"."retry_of_id" IS 'thử lại: bản gốc 1 : N lần thử lại';

COMMENT ON COLUMN "system_requests"."source_message_id" IS 'xuất phát từ: 1 : 1';

COMMENT ON COLUMN "system_requests"."result_message_id" IS 'đăng kết quả: 1 : 1';

COMMENT ON COLUMN "system_requests"."input_messages" IS 'lịch sử riêng gửi cho Harness; thử lại phát lại nguyên văn, không tin client lần nữa';

COMMENT ON COLUMN "system_requests"."run_context" IS 'snapshot summary/fold/recent của run; retry dùng lại đúng summary của run gốc';

COMMENT ON COLUMN "system_requests"."itinerary_id" IS 'phương án yêu cầu này lập ra';

COMMENT ON TABLE "context_summaries" IS 'TÓM TẮT NGỮ CẢNH bằng Pi; mỗi KHÁCH DU LỊCH trong mỗi HỘI THOẠI có một checkpoint';

COMMENT ON COLUMN "context_summaries"."revision" IS 'chỉ chấp nhận cập nhật nối tiếp đúng revision đã gửi cho run';

COMMENT ON COLUMN "context_summaries"."last_folded_request_id" IS 'request cuối đã đưa vào bản tóm tắt';

COMMENT ON TABLE "personal_requirements" IS 'YÊU CẦU CÁ NHÂN (thực thể yếu; khai ← KHÁCH DU LỊCH, cho ← CHUYẾN ĐI)';

COMMENT ON COLUMN "personal_requirements"."travel_pace" IS 'nạp sẵn từ HỒ SƠ SỞ THÍCH.travel_pace';

COMMENT ON TABLE "personal_requirement_date_ranges" IS 'YÊU CẦU CÁ NHÂN.date_range (đa trị, phức hợp)';

COMMENT ON TABLE "personal_requirement_shared_fields" IS 'YÊU CẦU CÁ NHÂN.shared_fields (đa trị); mặc định rỗng';

COMMENT ON TABLE "personal_requirement_place_types" IS 'YÊU CẦU CÁ NHÂN.place_types (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';

COMMENT ON TABLE "personal_requirement_activities" IS 'YÊU CẦU CÁ NHÂN.activities (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';

COMMENT ON TABLE "personal_requirement_avoid_items" IS 'YÊU CẦU CÁ NHÂN.avoid_list (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';

COMMENT ON TABLE "personal_requirement_places" IS 'chọn: YÊU CẦU CÁ NHÂN M : N ĐỊA ĐIỂM';

COMMENT ON TABLE "polls" IS 'BÌNH CHỌN; tạo: KHÁCH DU LỊCH 1 : N; có: HỘI THOẠI 1 : N';

COMMENT ON TABLE "poll_references" IS 'gắn: BÌNH CHỌN M : N ĐỐI TƯỢNG THAM CHIẾU';

COMMENT ON TABLE "poll_options" IS 'LỰA CHỌN (thực thể yếu; gồm ← BÌNH CHỌN; khóa riêng phần option_no); thêm: KHÁCH DU LỊCH 1 : N';

COMMENT ON TABLE "poll_option_references" IS 'gắn: LỰA CHỌN M : N ĐỐI TƯỢNG THAM CHIẾU';

COMMENT ON TABLE "votes" IS 'bỏ phiếu: KHÁCH DU LỊCH M : N LỰA CHỌN';

COMMENT ON TABLE "places" IS 'ĐỊA ĐIỂM (thành viên của hợp U: ĐỐI TƯỢNG THAM CHIẾU)';

COMMENT ON COLUMN "places"."location" IS 'location{lat, lon}, PostGIS';

COMMENT ON COLUMN "places"."opening_hours" IS 'đa trị; lưu JSONB theo ràng buộc trang 5';

COMMENT ON COLUMN "places"."current_revision_no" IS 'số phiên bản hiện tại (không phải mối liên kết)';

COMMENT ON TABLE "place_cover_photos" IS 'ĐỊA ĐIỂM.cover_photo (đa trị, phức hợp)';

COMMENT ON TABLE "place_sources" IS 'NGUỒN DỮ LIỆU (thực thể yếu; có nguồn ← ĐỊA ĐIỂM; khóa riêng phần source_name)';

COMMENT ON TABLE "review_summaries" IS 'TÓM TẮT ĐÁNH GIÁ (thực thể yếu; có ← ĐỊA ĐIỂM, 1 : 1)';

COMMENT ON TABLE "place_revisions" IS 'PHIÊN BẢN ĐỊA ĐIỂM (thực thể yếu; có phiên bản ← ĐỊA ĐIỂM; khóa riêng phần revision_no); là tác giả: BUSINESS ADMIN 1 : N';

COMMENT ON TABLE "place_proposals" IS 'ĐỀ XUẤT ĐỊA ĐIỂM; đề xuất: KHÁCH DU LỊCH 1 : N; duyệt: BUSINESS ADMIN 1 : N; tạo thành: 1 : 1 ĐỊA ĐIỂM';

COMMENT ON COLUMN "place_proposals"."place_id" IS 'tạo thành';

COMMENT ON TABLE "place_proposal_cover_photos" IS 'ĐỀ XUẤT ĐỊA ĐIỂM.cover_photo (đa trị, phức hợp)';

COMMENT ON TABLE "itineraries" IS 'LỊCH TRÌNH (lớp cha, d: PHƯƠNG ÁN LỊCH TRÌNH, CHUYẾN ĐI THAM KHẢO); total_cost dẫn xuất';

COMMENT ON COLUMN "itineraries"."type" IS 'thuộc tính phân biệt của d';

COMMENT ON TABLE "itinerary_items" IS 'MỤC LỊCH TRÌNH (thực thể yếu; gồm ← LỊCH TRÌNH; khóa riêng phần day_seq_no{day_no, seq_no}); tại: ĐỊA ĐIỂM 1 : N';

COMMENT ON TABLE "itinerary_plans" IS 'PHƯƠNG ÁN LỊCH TRÌNH (lớp con của LỊCH TRÌNH; thành viên của hợp U); thuộc: CHUYẾN ĐI 1 : N; tạo ra: YÊU CẦU HỆ THỐNG 1 : N; giữ: KHÁCH DU LỊCH 1 : N';

COMMENT ON COLUMN "itinerary_plans"."title" IS 'tên người giữ đặt; trống thì "Phương án N" theo thứ tự trong chuyến đi';

COMMENT ON COLUMN "itinerary_plans"."solve_status" IS 'bộ giải nền không ghi CSDL: API giữ trạng thái lần giải trên chính phương án; không có mặc định, mỗi nơi tạo phương án tự ghi (phương án không qua bộ giải ghi solved)';

COMMENT ON COLUMN "itinerary_plans"."solve_deadline_at" IS 'hạn chờ kết quả; quá hạn thì lần giải thành failed';

COMMENT ON COLUMN "itinerary_plans"."solve_reason" IS 'lý do không lập được phương án, hoặc lỗi';

COMMENT ON COLUMN "itinerary_plans"."solve_output" IS 'kết quả bộ giải trả về, để đối chiếu sau';

COMMENT ON TABLE "reference_trips" IS 'CHUYẾN ĐI THAM KHẢO (lớp con của LỊCH TRÌNH); đăng thành: CHUYẾN ĐI 1 : N; là tác giả: KHÁCH DU LỊCH 1 : N; gỡ vi phạm: BUSINESS ADMIN 1 : N';

COMMENT ON COLUMN "reference_trips"."source_trip_id" IS 'đăng thành';

COMMENT ON COLUMN "reference_trips"."removed_by" IS 'gỡ vi phạm';

COMMENT ON COLUMN "reference_trips"."reason_code" IS 'gỡ vi phạm; theo FR-99';

COMMENT ON COLUMN "reference_trips"."note" IS 'gỡ vi phạm';

COMMENT ON COLUMN "reference_trips"."removed_at" IS 'gỡ vi phạm';

COMMENT ON TABLE "reference_trip_tags" IS 'CHUYẾN ĐI THAM KHẢO.tags (đa trị)';

COMMENT ON TABLE "trips" IS 'CHUYẾN ĐI; tạo: 1 : 1 NHÓM; theo lịch: 1 : 1 PHƯƠNG ÁN; bắt đầu từ: CHUYẾN ĐI THAM KHẢO 1 : N';

COMMENT ON COLUMN "trips"."group_id" IS 'tạo';

COMMENT ON COLUMN "trips"."schedule_id" IS 'theo lịch';

COMMENT ON COLUMN "trips"."origin_id" IS 'bắt đầu từ';

COMMENT ON COLUMN "trips"."start_date" IS 'khoảng thời gian của chuyến đi; phương án đặt giờ vào các ngày này';

COMMENT ON COLUMN "trips"."end_date" IS 'khoảng thời gian của chuyến đi; phương án đặt giờ vào các ngày này';

COMMENT ON TABLE "adjustments" IS 'ĐỀ XUẤT ĐIỀU CHỈNH; cho: CHUYẾN ĐI 1 : N; đề xuất: PHƯƠNG ÁN 1 : N; áp dụng: KHÁCH DU LỊCH 1 : N';

COMMENT ON COLUMN "adjustments"."trip_id" IS 'cho';

COMMENT ON COLUMN "adjustments"."plan_id" IS 'đề xuất';

COMMENT ON COLUMN "adjustments"."applied_by" IS 'áp dụng';

COMMENT ON COLUMN "adjustments"."applied_at" IS 'áp dụng';

COMMENT ON TABLE "ledgers" IS 'SỔ CHI TIÊU; có: CHUYẾN ĐI 1 : 1';

COMMENT ON TABLE "expenses" IS 'KHOẢN CHI (d theo split_method: KHOẢN CHI THEO MÓN); gồm: SỔ 1 : N; ghi, gắn, chi từ quỹ: 1 : N';

COMMENT ON COLUMN "expenses"."ledger_id" IS 'gồm';

COMMENT ON COLUMN "expenses"."recorder_id" IS 'ghi';

COMMENT ON COLUMN "expenses"."place_id" IS 'gắn';

COMMENT ON COLUMN "expenses"."fund_id" IS 'chi từ quỹ';

COMMENT ON COLUMN "expenses"."fund_amount" IS 'chi từ quỹ.fund_amount';

COMMENT ON COLUMN "expenses"."split_method" IS 'thuộc tính định nghĩa lớp con';

COMMENT ON TABLE "itemized_expenses" IS 'KHOẢN CHI THEO MÓN';

COMMENT ON TABLE "expense_items" IS 'MÓN (thực thể yếu; gồm ← KHOẢN CHI THEO MÓN; khóa riêng phần item_no)';

COMMENT ON TABLE "expense_item_assignees" IS 'gán cho: MÓN M : N KHÁCH DU LỊCH';

COMMENT ON TABLE "expense_payers" IS 'trả: KHOẢN CHI M : N KHÁCH DU LỊCH';

COMMENT ON TABLE "expense_shares" IS 'chịu phần: KHOẢN CHI M : N KHÁCH DU LỊCH';

COMMENT ON TABLE "expense_history" IS 'LỊCH SỬ KHOẢN CHI (thực thể yếu; có lịch sử ← KHOẢN CHI; khóa riêng phần version_no); thực hiện: KHÁCH DU LỊCH 1 : N';

COMMENT ON TABLE "receipt_photos" IS 'ẢNH HÓA ĐƠN (thực thể yếu; đính kèm ← KHOẢN CHI; khóa riêng phần photo_no)';

COMMENT ON TABLE "funds" IS 'QUỸ NHÓM; có: SỔ CHI TIÊU 1 : 1; giữ quỹ: KHÁCH DU LỊCH 1 : N; balance dẫn xuất';

COMMENT ON COLUMN "funds"."holder_id" IS 'giữ quỹ';

COMMENT ON TABLE "fund_custom_contributions" IS 'mức góp riêng: QUỸ NHÓM M : N KHÁCH DU LỊCH';

COMMENT ON TABLE "debts" IS 'KHOẢN NỢ; sinh ra: SỔ 1 : N; nợ, được nhận: KHÁCH DU LỊCH 1 : N; paid_amount dẫn xuất';

COMMENT ON COLUMN "debts"."ledger_id" IS 'sinh ra';

COMMENT ON COLUMN "debts"."debtor_id" IS 'nợ';

COMMENT ON COLUMN "debts"."creditor_id" IS 'được nhận';

COMMENT ON TABLE "transfers" IS 'KHOẢN CHUYỂN (d: GÓP QUỸ, BÀN GIAO QUỸ, TRẢ NỢ); chuyển, nhận: KHÁCH DU LỊCH 1 : N';

COMMENT ON COLUMN "transfers"."type" IS 'thuộc tính phân biệt của d';

COMMENT ON COLUMN "transfers"."sender_id" IS 'chuyển';

COMMENT ON COLUMN "transfers"."receiver_id" IS 'nhận';

COMMENT ON TABLE "fund_contributions" IS 'GÓP QUỸ; góp vào: QUỸ NHÓM 1 : N';

COMMENT ON TABLE "fund_handovers" IS 'BÀN GIAO QUỸ; bàn giao: QUỸ NHÓM 1 : N';

COMMENT ON TABLE "debt_repayments" IS 'TRẢ NỢ; trả cho: KHOẢN NỢ 1 : N';

ALTER TABLE "travelers" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "travelers" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "preference_profiles" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "preference_place_types" ADD FOREIGN KEY ("user_id") REFERENCES "preference_profiles" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "preference_activities" ADD FOREIGN KEY ("user_id") REFERENCES "preference_profiles" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "preference_avoid_items" ADD FOREIGN KEY ("user_id") REFERENCES "preference_profiles" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "login_sessions" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "admins" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "admins" ADD FOREIGN KEY ("created_by") REFERENCES "system_admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_admins" ADD FOREIGN KEY ("user_id") REFERENCES "admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "business_admins" ADD FOREIGN KEY ("user_id") REFERENCES "admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "audit_logs" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "terms_acceptances" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "terms_acceptances" ADD FOREIGN KEY ("terms_version") REFERENCES "terms" ("version") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "friendships" ADD FOREIGN KEY ("requester_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "friendships" ADD FOREIGN KEY ("addressee_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "conversations" ADD FOREIGN KEY ("group_id") REFERENCES "groups" ("group_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "group_members" ADD FOREIGN KEY ("group_id") REFERENCES "groups" ("group_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "group_members" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "invitations" ADD FOREIGN KEY ("group_id") REFERENCES "groups" ("group_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "invitations" ADD FOREIGN KEY ("sender_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "invitation_recipients" ADD FOREIGN KEY ("invite_id") REFERENCES "invitations" ("invite_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "invitation_recipients" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "messages" ADD FOREIGN KEY ("conversation_id") REFERENCES "conversations" ("conversation_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "messages" ADD FOREIGN KEY ("reply_to_id") REFERENCES "messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "member_messages" ADD FOREIGN KEY ("message_id") REFERENCES "messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "member_messages" ADD FOREIGN KEY ("author_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_messages" ADD FOREIGN KEY ("message_id") REFERENCES "messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "event_messages" ADD FOREIGN KEY ("message_id") REFERENCES "system_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "ai_messages" ADD FOREIGN KEY ("message_id") REFERENCES "system_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "tool_calls" ADD FOREIGN KEY ("message_id") REFERENCES "ai_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "attachments" ADD FOREIGN KEY ("message_id") REFERENCES "member_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "message_references" ADD FOREIGN KEY ("message_id") REFERENCES "messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "message_references" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "notifications" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("sender_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("conversation_id") REFERENCES "conversations" ("conversation_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("retry_of_id") REFERENCES "system_requests" ("request_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("source_message_id") REFERENCES "member_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("result_message_id") REFERENCES "system_messages" ("message_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "system_requests" ADD FOREIGN KEY ("itinerary_id") REFERENCES "itinerary_plans" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "context_summaries" ADD FOREIGN KEY ("conversation_id") REFERENCES "conversations" ("conversation_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "context_summaries" ADD FOREIGN KEY ("sender_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "context_summaries" ADD FOREIGN KEY ("last_folded_request_id") REFERENCES "system_requests" ("request_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirements" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirements" ADD FOREIGN KEY ("trip_id") REFERENCES "trips" ("trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_places" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "polls" ADD FOREIGN KEY ("creator_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "polls" ADD FOREIGN KEY ("conversation_id") REFERENCES "conversations" ("conversation_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_references" ADD FOREIGN KEY ("poll_id") REFERENCES "polls" ("poll_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_references" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_options" ADD FOREIGN KEY ("poll_id") REFERENCES "polls" ("poll_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_options" ADD FOREIGN KEY ("added_by") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_option_references" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "votes" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "places" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_cover_photos" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_sources" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "review_summaries" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_revisions" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_revisions" ADD FOREIGN KEY ("editor_id") REFERENCES "business_admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_proposals" ADD FOREIGN KEY ("proposer_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_proposals" ADD FOREIGN KEY ("reviewer_id") REFERENCES "business_admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_proposals" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "place_proposal_cover_photos" ADD FOREIGN KEY ("proposal_id") REFERENCES "place_proposals" ("proposal_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_items" ADD FOREIGN KEY ("itinerary_id") REFERENCES "itineraries" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_items" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_plans" ADD FOREIGN KEY ("itinerary_id") REFERENCES "itineraries" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_plans" ADD FOREIGN KEY ("ref_id") REFERENCES "reference_objects" ("ref_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_plans" ADD FOREIGN KEY ("trip_id") REFERENCES "trips" ("trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_plans" ADD FOREIGN KEY ("request_id") REFERENCES "system_requests" ("request_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itinerary_plans" ADD FOREIGN KEY ("kept_by") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "reference_trips" ADD FOREIGN KEY ("itinerary_id") REFERENCES "itineraries" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "reference_trips" ADD FOREIGN KEY ("source_trip_id") REFERENCES "trips" ("trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "reference_trips" ADD FOREIGN KEY ("author_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "reference_trips" ADD FOREIGN KEY ("removed_by") REFERENCES "business_admins" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "reference_trip_tags" ADD FOREIGN KEY ("itinerary_id") REFERENCES "reference_trips" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "trips" ADD FOREIGN KEY ("group_id") REFERENCES "groups" ("group_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "trips" ADD FOREIGN KEY ("schedule_id") REFERENCES "itinerary_plans" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "trips" ADD FOREIGN KEY ("origin_id") REFERENCES "reference_trips" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "adjustments" ADD FOREIGN KEY ("trip_id") REFERENCES "trips" ("trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "adjustments" ADD FOREIGN KEY ("plan_id") REFERENCES "itinerary_plans" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "adjustments" ADD FOREIGN KEY ("applied_by") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "ledgers" ADD FOREIGN KEY ("trip_id") REFERENCES "trips" ("trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expenses" ADD FOREIGN KEY ("ledger_id") REFERENCES "ledgers" ("ledger_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expenses" ADD FOREIGN KEY ("recorder_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expenses" ADD FOREIGN KEY ("place_id") REFERENCES "places" ("place_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expenses" ADD FOREIGN KEY ("fund_id") REFERENCES "funds" ("fund_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "itemized_expenses" ADD FOREIGN KEY ("expense_id") REFERENCES "expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_items" ADD FOREIGN KEY ("expense_id") REFERENCES "itemized_expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_item_assignees" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_payers" ADD FOREIGN KEY ("expense_id") REFERENCES "expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_payers" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_shares" ADD FOREIGN KEY ("expense_id") REFERENCES "expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_shares" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_history" ADD FOREIGN KEY ("expense_id") REFERENCES "expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_history" ADD FOREIGN KEY ("actor_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "receipt_photos" ADD FOREIGN KEY ("expense_id") REFERENCES "expenses" ("expense_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "funds" ADD FOREIGN KEY ("ledger_id") REFERENCES "ledgers" ("ledger_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "funds" ADD FOREIGN KEY ("holder_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_custom_contributions" ADD FOREIGN KEY ("fund_id") REFERENCES "funds" ("fund_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_custom_contributions" ADD FOREIGN KEY ("user_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "debts" ADD FOREIGN KEY ("ledger_id") REFERENCES "ledgers" ("ledger_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "debts" ADD FOREIGN KEY ("debtor_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "debts" ADD FOREIGN KEY ("creditor_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "transfers" ADD FOREIGN KEY ("sender_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "transfers" ADD FOREIGN KEY ("receiver_id") REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_contributions" ADD FOREIGN KEY ("transfer_id") REFERENCES "transfers" ("transfer_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_contributions" ADD FOREIGN KEY ("fund_id") REFERENCES "funds" ("fund_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_handovers" ADD FOREIGN KEY ("transfer_id") REFERENCES "transfers" ("transfer_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "fund_handovers" ADD FOREIGN KEY ("fund_id") REFERENCES "funds" ("fund_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "debt_repayments" ADD FOREIGN KEY ("transfer_id") REFERENCES "transfers" ("transfer_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "debt_repayments" ADD FOREIGN KEY ("debt_id") REFERENCES "debts" ("debt_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_date_ranges" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_shared_fields" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_places" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_place_types" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_activities" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "personal_requirement_avoid_items" ADD FOREIGN KEY ("user_id", "trip_id") REFERENCES "personal_requirements" ("user_id", "trip_id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "poll_option_references" ADD FOREIGN KEY ("poll_id", "option_no") REFERENCES "poll_options" ("poll_id", "option_no") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "votes" ADD FOREIGN KEY ("poll_id", "option_no") REFERENCES "poll_options" ("poll_id", "option_no") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "expense_item_assignees" ADD FOREIGN KEY ("expense_id", "item_no") REFERENCES "expense_items" ("expense_id", "item_no") DEFERRABLE INITIALLY IMMEDIATE;

-- Phần cuối migration, viết tay: ràng buộc DBML không diễn đạt được (chỉ mục một phần).

-- NGƯỜI DÙNG: email duy nhất không phân biệt hoa thường.
CREATE UNIQUE INDEX "users_email_lower_unique" ON "users" (lower("email"));

-- THÀNH VIÊN NHÓM: mỗi người chỉ có một lần tham gia đang hiệu lực trong một nhóm.
CREATE UNIQUE INDEX group_members_one_active_stint
  ON group_members (group_id, user_id) WHERE left_at IS NULL;

-- Mỗi chuyến đi có tối đa một chuyến đi tham khảo đang công khai (theo đăng thành).
CREATE UNIQUE INDEX reference_trips_one_public_per_trip
  ON reference_trips (source_trip_id) WHERE status = 'public';

-- Truy vấn không gian theo vị trí địa điểm.
CREATE INDEX places_location_gist ON places USING gist (location);

COMMIT;
