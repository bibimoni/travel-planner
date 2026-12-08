-- Smoke test for 000001_init_schema.up.sql. Runs in one transaction, then ROLLBACK.
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f smoke.sql
-- The database must reject each expect_fail call. If it does not, the script stops with an error.
\o /dev/null
BEGIN;

CREATE FUNCTION pg_temp.expect_fail(label text, stmt text) RETURNS void AS $$
BEGIN
  BEGIN
    EXECUTE stmt;
  EXCEPTION WHEN others THEN
    RAISE NOTICE 'ok (rejected): % [%]', label, SQLERRM;
    RETURN;
  END;
  RAISE EXCEPTION 'NOT rejected: %', label;
END $$ LANGUAGE plpgsql;

-- ── Page 1: two travelers, one seeded system admin, one business admin ──
INSERT INTO reference_objects (ref_id) VALUES
  ('a0000000-0000-0000-0000-000000000001'), ('b0000000-0000-0000-0000-000000000001'),
  ('c0000000-0000-0000-0000-000000000001'), ('d0000000-0000-0000-0000-000000000001');
INSERT INTO users (user_id, email, type, password_hash, google_sub, google_linked_at) VALUES
  ('a0000000-0000-0000-0000-000000000000', 'an@example.com',      'traveler', 'hash', NULL,         NULL),
  ('b0000000-0000-0000-0000-000000000000', 'binh@example.com',  'traveler', NULL,   'google-binh', now()),  -- Google-only
  ('50000000-0000-0000-0000-000000000000', 'sys@example.com',    'admin',    'hash', NULL,         NULL),
  ('5b000000-0000-0000-0000-000000000000', 'biz@example.com',    'admin',    'hash', NULL,         NULL);
INSERT INTO travelers (user_id, ref_id, display_name) VALUES
  ('a0000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000001', 'An'),
  ('b0000000-0000-0000-0000-000000000000', 'b0000000-0000-0000-0000-000000000001', 'Bình');
INSERT INTO admins (user_id, role, created_by) VALUES
  ('50000000-0000-0000-0000-000000000000', 'system', NULL);            -- seeded: no creator
INSERT INTO system_admins (user_id, seeded_at) VALUES ('50000000-0000-0000-0000-000000000000', now());
INSERT INTO admins (user_id, role, created_by) VALUES
  ('5b000000-0000-0000-0000-000000000000', 'business', '50000000-0000-0000-0000-000000000000');
INSERT INTO business_admins (user_id) VALUES ('5b000000-0000-0000-0000-000000000000');

SELECT pg_temp.expect_fail('duplicate email (case-insensitive)',
  $q$INSERT INTO users (email, type, password_hash) VALUES ('AN@example.com', 'traveler', 'hash')$q$);
SELECT pg_temp.expect_fail('neither password nor Google identity',
  $q$INSERT INTO users (email, type) VALUES ('cuong@example.com', 'traveler')$q$);
SELECT pg_temp.expect_fail('duplicate google_sub',
  $q$INSERT INTO users (email, type, google_sub) VALUES ('dung@example.com', 'traveler', 'google-binh')$q$);
SELECT pg_temp.expect_fail('tạo bởi must point to a SYSTEM ADMIN',
  $q$UPDATE admins SET created_by = '5b000000-0000-0000-0000-000000000000' WHERE user_id = '5b000000-0000-0000-0000-000000000000'$q$);
SELECT pg_temp.expect_fail('kết bạn with oneself',
  $q$INSERT INTO friendships (requester_id, addressee_id) VALUES ('a0000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000')$q$);

-- ── Page 2: group + conversation + trip, members, invitation ──
INSERT INTO groups (group_id) VALUES ('90000000-0000-0000-0000-000000000000');
INSERT INTO conversations (conversation_id, group_id) VALUES ('!room:harmotrek', '90000000-0000-0000-0000-000000000000');
INSERT INTO trips (trip_id, group_id, name) VALUES ('70000000-0000-0000-0000-000000000000', '90000000-0000-0000-0000-000000000000', 'Đà Lạt');
INSERT INTO group_members (group_id, user_id, joined_at, role) VALUES
  ('90000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', '2026-01-01', 'leader'),
  ('90000000-0000-0000-0000-000000000000', 'b0000000-0000-0000-0000-000000000000', '2026-01-02', 'member');

SELECT pg_temp.expect_fail('second conversation for one group',
  $q$INSERT INTO conversations (conversation_id, group_id) VALUES ('!room2:harmotrek', '90000000-0000-0000-0000-000000000000')$q$);
SELECT pg_temp.expect_fail('two active stints for one member',
  $q$INSERT INTO group_members (group_id, user_id, joined_at) VALUES ('90000000-0000-0000-0000-000000000000', 'b0000000-0000-0000-0000-000000000000', '2026-01-05')$q$);
-- Leave, then rejoin: a new stint, the old one is kept.
UPDATE group_members SET left_at = '2026-01-03' WHERE user_id = 'b0000000-0000-0000-0000-000000000000';
INSERT INTO group_members (group_id, user_id, joined_at) VALUES
  ('90000000-0000-0000-0000-000000000000', 'b0000000-0000-0000-0000-000000000000', '2026-01-05');

INSERT INTO invitations (invite_id, group_id, sender_id, type, token) VALUES
  ('11000000-0000-0000-0000-000000000000', '90000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', 'direct', 'tok-1');
INSERT INTO invitation_recipients (invite_id, user_id, response_status, responded_at) VALUES
  ('11000000-0000-0000-0000-000000000000', 'b0000000-0000-0000-0000-000000000000', 'declined', now());
SELECT pg_temp.expect_fail('nhận: an admin is not a Khách du lịch',
  $q$INSERT INTO invitation_recipients (invite_id, user_id) VALUES ('11000000-0000-0000-0000-000000000000', '50000000-0000-0000-0000-000000000000')$q$);

-- ── Page 3: member message with reply, AI message with a tool call ──
INSERT INTO messages (message_id, conversation_id, type, sent_at) VALUES
  ('$e1', '!room:harmotrek', 'member', now()), ('$e2', '!room:harmotrek', 'system', now());
UPDATE messages SET reply_to_id = '$e1' WHERE message_id = '$e2';
INSERT INTO member_messages (message_id, author_id) VALUES ('$e1', 'a0000000-0000-0000-0000-000000000000');
INSERT INTO system_messages (message_id, type) VALUES ('$e2', 'ai');
INSERT INTO ai_messages (message_id, agui_message_id) VALUES ('$e2', 'msg-1');
INSERT INTO tool_calls (message_id, tool_call_id, tool_name, status) VALUES ('$e2', 'call-1', 'search_places', 'done');
INSERT INTO message_references (message_id, ref_id) VALUES ('$e1', 'b0000000-0000-0000-0000-000000000001');
INSERT INTO system_requests (request_id, sender_id, conversation_id, visibility, kind, source_message_id, result_message_id) VALUES
  ('1a000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', '!room:harmotrek', 'public', 'gợi ý phương án', '$e1', '$e2');
INSERT INTO context_summaries (conversation_id, sender_id, summary, last_folded_request_id) VALUES
  ('!room:harmotrek', 'a0000000-0000-0000-0000-000000000000', '## Mục tiêu\n- Lên lịch 2 ngày', '1a000000-0000-0000-0000-000000000000');
SELECT pg_temp.expect_fail('context summary revision must stay positive',
  $q$UPDATE context_summaries SET revision = 0 WHERE conversation_id = '!room:harmotrek'$q$);
SELECT pg_temp.expect_fail('one context summary per sender and hội thoại',
  $q$INSERT INTO context_summaries (conversation_id, sender_id, summary, last_folded_request_id) VALUES ('!room:harmotrek', 'a0000000-0000-0000-0000-000000000000', 'duplicate', '1a000000-0000-0000-0000-000000000000')$q$);

-- ── Pages 5–6: place, plan as the trip schedule, reference trip ──
INSERT INTO places (place_id, ref_id, name, location) VALUES
  ('e0000000-0000-0000-0000-000000000000', 'c0000000-0000-0000-0000-000000000001', 'Hồ Xuân Hương',
   ST_SetSRID(ST_MakePoint(108.4419, 11.9404), 4326)::geography);
INSERT INTO itineraries (itinerary_id, type) VALUES
  ('12000000-0000-0000-0000-000000000000', 'plan'),
  ('13000000-0000-0000-0000-000000000000', 'reference_trip'),
  ('14000000-0000-0000-0000-000000000000', 'reference_trip');
INSERT INTO itinerary_items (itinerary_id, day_no, seq_no, place_id) VALUES
  ('12000000-0000-0000-0000-000000000000', 1, 1, 'e0000000-0000-0000-0000-000000000000');
INSERT INTO itinerary_plans (itinerary_id, ref_id, trip_id, status, solve_status) VALUES
  ('12000000-0000-0000-0000-000000000000', 'd0000000-0000-0000-0000-000000000001', '70000000-0000-0000-0000-000000000000', 'kept', 'solved');
SELECT pg_temp.expect_fail('a queued solve is never kept',
  $q$UPDATE itinerary_plans SET solve_status = 'queued'$q$);
SELECT pg_temp.expect_fail('kept_by without kept_at',
  $q$UPDATE itinerary_plans SET kept_by = 'a0000000-0000-0000-0000-000000000000'$q$);
UPDATE trips SET schedule_id = '12000000-0000-0000-0000-000000000000', status = 'not_started';
INSERT INTO reference_trips (itinerary_id, source_trip_id, author_id) VALUES
  ('13000000-0000-0000-0000-000000000000', '70000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000');
SELECT pg_temp.expect_fail('second public reference trip for one trip',
  $q$INSERT INTO reference_trips (itinerary_id, source_trip_id, author_id) VALUES ('14000000-0000-0000-0000-000000000000', '70000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000')$q$);
INSERT INTO reference_trips (itinerary_id, source_trip_id, author_id, status) VALUES
  ('14000000-0000-0000-0000-000000000000', '70000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', 'unpublished_by_author');

-- ── Pages 7–8: ledger, fund, expenses, transfer ──
INSERT INTO ledgers (ledger_id, trip_id) VALUES ('15000000-0000-0000-0000-000000000000', '70000000-0000-0000-0000-000000000000');
INSERT INTO funds (fund_id, ledger_id, holder_id) VALUES
  ('16000000-0000-0000-0000-000000000000', '15000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000');
SELECT pg_temp.expect_fail('chi từ quỹ without fund_amount',
  $q$INSERT INTO expenses (ledger_id, recorder_id, fund_id, amount, category, split_method, spent_at) VALUES ('15000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', '16000000-0000-0000-0000-000000000000', 100000, 'food', 'equal', now())$q$);
INSERT INTO expenses (ledger_id, recorder_id, fund_id, fund_amount, amount, category, split_method, spent_at) VALUES
  ('15000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', '16000000-0000-0000-0000-000000000000', 60000, 100000, 'food', 'equal', now());
SELECT pg_temp.expect_fail('debt to oneself',
  $q$INSERT INTO debts (ledger_id, debtor_id, creditor_id, amount) VALUES ('15000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', 1)$q$);
INSERT INTO transfers (transfer_id, type, sender_id, receiver_id, amount, reference_code, method) VALUES
  ('17000000-0000-0000-0000-000000000000', 'fund_contribution', 'b0000000-0000-0000-0000-000000000000', 'a0000000-0000-0000-0000-000000000000', 50000, 'HT-0001', 'bank_transfer');
INSERT INTO fund_contributions (transfer_id, fund_id) VALUES ('17000000-0000-0000-0000-000000000000', '16000000-0000-0000-0000-000000000000');

DO $$ BEGIN RAISE NOTICE 'smoke test passed'; END $$;
ROLLBACK;
