--
-- PostgreSQL database dump
--

\restrict ohUAknu8q3FdaQ8FohM7Gw0GJDbbjBseYAdheadVal6visBwFjvfe6XkjrVnJ50

-- Dumped from database version 19.0 (Debian 19.0-2.pgdg13+1)
-- Dumped by pg_dump version 19.0 (Debian 19.0-2.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: public; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA public;


--
-- Name: SCHEMA public; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON SCHEMA public IS 'standard public schema';


--
-- Name: adjustment_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.adjustment_status AS ENUM (
    'pending',
    'applied',
    'expired'
);


--
-- Name: admin_role; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.admin_role AS ENUM (
    'system',
    'business'
);


--
-- Name: ai_message_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.ai_message_status AS ENUM (
    'streaming',
    'completed',
    'failed',
    'cancelled'
);


--
-- Name: debt_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.debt_status AS ENUM (
    'unpaid',
    'awaiting_confirmation',
    'settled'
);


--
-- Name: expense_action; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.expense_action AS ENUM (
    'update',
    'delete',
    'restore'
);


--
-- Name: expense_category; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.expense_category AS ENUM (
    'food',
    'transport',
    'lodging',
    'tickets',
    'shopping',
    'other'
);


--
-- Name: friendship_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.friendship_status AS ENUM (
    'pending',
    'accepted'
);


--
-- Name: geo_point; Type: DOMAIN; Schema: public; Owner: -
--

CREATE DOMAIN public.geo_point AS public.geography(Point,4326);


--
-- Name: invite_response; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.invite_response AS ENUM (
    'pending',
    'accepted',
    'declined'
);


--
-- Name: invite_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.invite_status AS ENUM (
    'active',
    'expired',
    'revoked'
);


--
-- Name: invite_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.invite_type AS ENUM (
    'link',
    'qr',
    'direct'
);


--
-- Name: itinerary_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.itinerary_type AS ENUM (
    'plan',
    'reference_trip'
);


--
-- Name: ledger_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.ledger_status AS ENUM (
    'open',
    'settled'
);


--
-- Name: member_role; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.member_role AS ENUM (
    'leader',
    'deputy',
    'member'
);


--
-- Name: message_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.message_type AS ENUM (
    'member',
    'system'
);


--
-- Name: notify_channel; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.notify_channel AS ENUM (
    'in_app',
    'email'
);


--
-- Name: operating_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.operating_status AS ENUM (
    'active',
    'closed'
);


--
-- Name: place_choice_level; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.place_choice_level AS ENUM (
    'preferred',
    'required'
);


--
-- Name: place_source_name; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.place_source_name AS ENUM (
    'openstreetmap',
    'google_places',
    'tripadvisor',
    'proposer'
);


--
-- Name: plan_feasibility; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.plan_feasibility AS ENUM (
    'feasible',
    'invalidated'
);


--
-- Name: plan_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.plan_status AS ENUM (
    'suggested',
    'kept'
);


--
-- Name: poll_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.poll_status AS ENUM (
    'draft',
    'open',
    'closed'
);


--
-- Name: proposal_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.proposal_status AS ENUM (
    'pending',
    'needs_info',
    'accepted',
    'rejected'
);


--
-- Name: reference_trip_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.reference_trip_status AS ENUM (
    'public',
    'unpublished_by_author',
    'removed_for_violation'
);


--
-- Name: request_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.request_status AS ENUM (
    'processing',
    'needs_clarification',
    'completed',
    'cancelled',
    'failed'
);


--
-- Name: request_visibility; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.request_visibility AS ENUM (
    'private',
    'public'
);


--
-- Name: requirement_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.requirement_status AS ENUM (
    'draft',
    'confirmed'
);


--
-- Name: solve_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.solve_status AS ENUM (
    'queued',
    'solved',
    'no_plan',
    'failed'
);


--
-- Name: split_method; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.split_method AS ENUM (
    'equal',
    'by_amount',
    'by_shares',
    'by_item'
);


--
-- Name: system_message_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.system_message_type AS ENUM (
    'event',
    'ai'
);


--
-- Name: transfer_method; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.transfer_method AS ENUM (
    'bank_transfer',
    'cash'
);


--
-- Name: transfer_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.transfer_status AS ENUM (
    'unpaid',
    'awaiting_confirmation',
    'received'
);


--
-- Name: transfer_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.transfer_type AS ENUM (
    'fund_contribution',
    'fund_handover',
    'debt_repayment'
);


--
-- Name: trip_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.trip_status AS ENUM (
    'planning',
    'not_started',
    'in_progress',
    'ended'
);


--
-- Name: user_type; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.user_type AS ENUM (
    'traveler',
    'admin'
);


--
-- Name: verification_status; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.verification_status AS ENUM (
    'verified',
    'unverified'
);


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: adjustments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.adjustments (
    adjustment_id uuid DEFAULT gen_random_uuid() NOT NULL,
    trip_id uuid NOT NULL,
    plan_id uuid NOT NULL,
    applied_by uuid,
    applied_at timestamptz,
    reason text,
    diff_summary text,
    status public.adjustment_status DEFAULT 'pending'::public.adjustment_status NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT adjustments_applied_pair CHECK (((applied_by IS NULL) = (applied_at IS NULL)))
);


--
-- Name: TABLE adjustments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.adjustments IS 'ĐỀ XUẤT ĐIỀU CHỈNH; cho: CHUYẾN ĐI 1 : N; đề xuất: PHƯƠNG ÁN 1 : N; áp dụng: KHÁCH DU LỊCH 1 : N';


--
-- Name: COLUMN adjustments.trip_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.adjustments.trip_id IS 'cho';


--
-- Name: COLUMN adjustments.plan_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.adjustments.plan_id IS 'đề xuất';


--
-- Name: COLUMN adjustments.applied_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.adjustments.applied_by IS 'áp dụng';


--
-- Name: COLUMN adjustments.applied_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.adjustments.applied_at IS 'áp dụng';


--
-- Name: admins; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.admins (
    user_id uuid NOT NULL,
    role public.admin_role NOT NULL,
    created_by uuid
);


--
-- Name: TABLE admins; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.admins IS 'ADMIN (lớp con của NGƯỜI DÙNG; chuyên biệt hóa d theo role)';


--
-- Name: COLUMN admins.role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.admins.role IS 'thuộc tính phân biệt của d';


--
-- Name: COLUMN admins.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.admins.created_by IS 'tạo bởi: SYSTEM ADMIN 1 : N ADMIN; NULL ⇔ được seed';


--
-- Name: ai_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_messages (
    message_id text NOT NULL,
    agui_message_id text NOT NULL,
    model text,
    status public.ai_message_status DEFAULT 'streaming'::public.ai_message_status NOT NULL,
    finished_at timestamptz
);


--
-- Name: TABLE ai_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.ai_messages IS 'TIN NHẮN AI (AssistantMessage của AG-UI)';


--
-- Name: COLUMN ai_messages.agui_message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.ai_messages.agui_message_id IS 'messageId của AG-UI';


--
-- Name: attachments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attachments (
    message_id text NOT NULL,
    file_no integer NOT NULL,
    object_key text NOT NULL,
    file_name text NOT NULL,
    mime_type text,
    size_bytes bigint,
    CONSTRAINT attachments_size_nonneg CHECK (((size_bytes IS NULL) OR (size_bytes >= 0)))
);


--
-- Name: TABLE attachments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.attachments IS 'TỆP ĐÍNH KÈM (thực thể yếu; đính kèm ← TIN NHẮN THÀNH VIÊN; khóa riêng phần file_no)';


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    log_id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid,
    category text NOT NULL,
    event_type text NOT NULL,
    action text NOT NULL,
    target_type text,
    summary text,
    reason text,
    detail jsonb,
    result text NOT NULL,
    ip_address inet,
    user_agent text,
    occurred_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE audit_logs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.audit_logs IS 'AUDIT LOG; ghi: NGƯỜI DÙNG 1 : N, AUDIT LOG tham gia một phần';


--
-- Name: COLUMN audit_logs.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.user_id IS 'NULL: đăng nhập thất bại không gắn với tài khoản';


--
-- Name: business_admins; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.business_admins (
    user_id uuid NOT NULL,
    granted_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE business_admins; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.business_admins IS 'BUSINESS ADMIN';


--
-- Name: context_summaries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.context_summaries (
    conversation_id text NOT NULL,
    sender_id uuid NOT NULL,
    summary text NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    last_folded_request_id uuid NOT NULL,
    updated_at timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT context_summaries_revision_positive CHECK ((revision > 0))
);


--
-- Name: TABLE context_summaries; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.context_summaries IS 'TÓM TẮT NGỮ CẢNH bằng Pi; mỗi KHÁCH DU LỊCH trong mỗi HỘI THOẠI có một checkpoint';


--
-- Name: COLUMN context_summaries.revision; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.context_summaries.revision IS 'chỉ chấp nhận cập nhật nối tiếp đúng revision đã gửi cho run';


--
-- Name: COLUMN context_summaries.last_folded_request_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.context_summaries.last_folded_request_id IS 'request cuối đã đưa vào bản tóm tắt';


--
-- Name: conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.conversations (
    conversation_id text NOT NULL,
    group_id uuid NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE conversations; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.conversations IS 'HỘI THOẠI; có: NHÓM 1 : 1 HỘI THOẠI, tham gia toàn phần cả hai phía';


--
-- Name: COLUMN conversations.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.conversations.conversation_id IS 'room_id của Matrix';


--
-- Name: debt_repayments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.debt_repayments (
    transfer_id uuid NOT NULL,
    debt_id uuid NOT NULL
);


--
-- Name: TABLE debt_repayments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.debt_repayments IS 'TRẢ NỢ; trả cho: KHOẢN NỢ 1 : N';


--
-- Name: debts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.debts (
    debt_id uuid DEFAULT gen_random_uuid() NOT NULL,
    ledger_id uuid NOT NULL,
    debtor_id uuid NOT NULL,
    creditor_id uuid NOT NULL,
    amount bigint NOT NULL,
    status public.debt_status DEFAULT 'unpaid'::public.debt_status NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT debts_amount_positive CHECK ((amount > 0)),
    CONSTRAINT debts_distinct_parties CHECK ((debtor_id <> creditor_id))
);


--
-- Name: TABLE debts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.debts IS 'KHOẢN NỢ; sinh ra: SỔ 1 : N; nợ, được nhận: KHÁCH DU LỊCH 1 : N; paid_amount dẫn xuất';


--
-- Name: COLUMN debts.ledger_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.debts.ledger_id IS 'sinh ra';


--
-- Name: COLUMN debts.debtor_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.debts.debtor_id IS 'nợ';


--
-- Name: COLUMN debts.creditor_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.debts.creditor_id IS 'được nhận';


--
-- Name: event_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.event_messages (
    message_id text NOT NULL,
    event_type text NOT NULL
);


--
-- Name: TABLE event_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.event_messages IS 'TIN NHẮN SỰ KIỆN';


--
-- Name: expense_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_history (
    expense_id uuid NOT NULL,
    version_no integer NOT NULL,
    actor_id uuid NOT NULL,
    action public.expense_action NOT NULL,
    snapshot jsonb NOT NULL,
    changed_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE expense_history; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expense_history IS 'LỊCH SỬ KHOẢN CHI (thực thể yếu; có lịch sử ← KHOẢN CHI; khóa riêng phần version_no); thực hiện: KHÁCH DU LỊCH 1 : N';


--
-- Name: expense_item_assignees; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_item_assignees (
    expense_id uuid NOT NULL,
    item_no integer NOT NULL,
    user_id uuid NOT NULL,
    shares integer DEFAULT 1 NOT NULL
);


--
-- Name: TABLE expense_item_assignees; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expense_item_assignees IS 'gán cho: MÓN M : N KHÁCH DU LỊCH';


--
-- Name: expense_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_items (
    expense_id uuid NOT NULL,
    item_no integer NOT NULL,
    name text NOT NULL,
    unit_price bigint NOT NULL,
    quantity integer DEFAULT 1 NOT NULL,
    CONSTRAINT expense_items_positive CHECK (((unit_price >= 0) AND (quantity > 0)))
);


--
-- Name: TABLE expense_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expense_items IS 'MÓN (thực thể yếu; gồm ← KHOẢN CHI THEO MÓN; khóa riêng phần item_no)';


--
-- Name: expense_payers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_payers (
    expense_id uuid NOT NULL,
    user_id uuid NOT NULL,
    paid_amount bigint NOT NULL,
    CONSTRAINT expense_payers_positive CHECK ((paid_amount > 0))
);


--
-- Name: TABLE expense_payers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expense_payers IS 'trả: KHOẢN CHI M : N KHÁCH DU LỊCH';


--
-- Name: expense_shares; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expense_shares (
    expense_id uuid NOT NULL,
    user_id uuid NOT NULL,
    share_amount bigint NOT NULL,
    shares integer,
    CONSTRAINT expense_shares_nonneg CHECK ((share_amount >= 0))
);


--
-- Name: TABLE expense_shares; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expense_shares IS 'chịu phần: KHOẢN CHI M : N KHÁCH DU LỊCH';


--
-- Name: expenses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expenses (
    expense_id uuid DEFAULT gen_random_uuid() NOT NULL,
    ledger_id uuid NOT NULL,
    recorder_id uuid NOT NULL,
    place_id uuid,
    fund_id uuid,
    fund_amount bigint,
    amount bigint NOT NULL,
    description text,
    category public.expense_category NOT NULL,
    split_method public.split_method NOT NULL,
    free_place_name text,
    spent_at timestamptz NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    deleted_at timestamptz,
    CONSTRAINT expenses_amount_positive CHECK ((amount > 0)),
    CONSTRAINT expenses_fund_amount_range CHECK (((fund_amount IS NULL) OR ((fund_amount >= 0) AND (fund_amount <= amount)))),
    CONSTRAINT expenses_fund_pair CHECK (((fund_id IS NULL) = (fund_amount IS NULL)))
);


--
-- Name: TABLE expenses; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.expenses IS 'KHOẢN CHI (d theo split_method: KHOẢN CHI THEO MÓN); gồm: SỔ 1 : N; ghi, gắn, chi từ quỹ: 1 : N';


--
-- Name: COLUMN expenses.ledger_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.ledger_id IS 'gồm';


--
-- Name: COLUMN expenses.recorder_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.recorder_id IS 'ghi';


--
-- Name: COLUMN expenses.place_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.place_id IS 'gắn';


--
-- Name: COLUMN expenses.fund_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.fund_id IS 'chi từ quỹ';


--
-- Name: COLUMN expenses.fund_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.fund_amount IS 'chi từ quỹ.fund_amount';


--
-- Name: COLUMN expenses.split_method; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.expenses.split_method IS 'thuộc tính định nghĩa lớp con';


--
-- Name: friendships; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.friendships (
    requester_id uuid NOT NULL,
    addressee_id uuid NOT NULL,
    status public.friendship_status DEFAULT 'pending'::public.friendship_status NOT NULL,
    requested_at timestamptz DEFAULT now() NOT NULL,
    accepted_at timestamptz,
    CONSTRAINT friendships_not_self CHECK ((requester_id <> addressee_id))
);


--
-- Name: TABLE friendships; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.friendships IS 'kết bạn: KHÁCH DU LỊCH (người gửi, M) : KHÁCH DU LỊCH (người nhận, N)';


--
-- Name: fund_contributions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.fund_contributions (
    transfer_id uuid NOT NULL,
    fund_id uuid NOT NULL
);


--
-- Name: TABLE fund_contributions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.fund_contributions IS 'GÓP QUỸ; góp vào: QUỸ NHÓM 1 : N';


--
-- Name: fund_custom_contributions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.fund_custom_contributions (
    fund_id uuid NOT NULL,
    user_id uuid NOT NULL,
    amount bigint NOT NULL,
    CONSTRAINT fund_custom_contributions_nonneg CHECK ((amount >= 0))
);


--
-- Name: TABLE fund_custom_contributions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.fund_custom_contributions IS 'mức góp riêng: QUỸ NHÓM M : N KHÁCH DU LỊCH';


--
-- Name: fund_handovers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.fund_handovers (
    transfer_id uuid NOT NULL,
    fund_id uuid NOT NULL
);


--
-- Name: TABLE fund_handovers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.fund_handovers IS 'BÀN GIAO QUỸ; bàn giao: QUỸ NHÓM 1 : N';


--
-- Name: funds; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.funds (
    fund_id uuid DEFAULT gen_random_uuid() NOT NULL,
    ledger_id uuid NOT NULL,
    holder_id uuid NOT NULL,
    suggested_amount bigint,
    due_date date,
    created_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE funds; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.funds IS 'QUỸ NHÓM; có: SỔ CHI TIÊU 1 : 1; giữ quỹ: KHÁCH DU LỊCH 1 : N; balance dẫn xuất';


--
-- Name: COLUMN funds.holder_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.funds.holder_id IS 'giữ quỹ';


--
-- Name: group_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_members (
    group_id uuid NOT NULL,
    user_id uuid NOT NULL,
    joined_at timestamptz NOT NULL,
    role public.member_role DEFAULT 'member'::public.member_role NOT NULL,
    left_at timestamptz,
    CONSTRAINT group_members_left_after_join CHECK (((left_at IS NULL) OR (left_at >= joined_at)))
);


--
-- Name: TABLE group_members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.group_members IS 'THÀNH VIÊN NHÓM (thực thể yếu; gồm ← NHÓM, tham gia ← KHÁCH DU LỊCH; khóa riêng phần joined_at)';


--
-- Name: groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.groups (
    group_id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE groups; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.groups IS 'NHÓM; tạo: CHUYẾN ĐI 1 : 1 NHÓM (khóa ngoại đặt ở trips.group_id)';


--
-- Name: invitation_recipients; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.invitation_recipients (
    invite_id uuid NOT NULL,
    user_id uuid NOT NULL,
    response_status public.invite_response DEFAULT 'pending'::public.invite_response NOT NULL,
    responded_at timestamptz,
    channel public.notify_channel
);


--
-- Name: TABLE invitation_recipients; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.invitation_recipients IS 'nhận: LỜI MỜI M : N KHÁCH DU LỊCH';


--
-- Name: COLUMN invitation_recipients.responded_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.invitation_recipients.responded_at IS 'ghi cả lúc từ chối';


--
-- Name: invitations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.invitations (
    invite_id uuid DEFAULT gen_random_uuid() NOT NULL,
    group_id uuid NOT NULL,
    sender_id uuid NOT NULL,
    type public.invite_type NOT NULL,
    token text NOT NULL,
    status public.invite_status DEFAULT 'active'::public.invite_status NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    expires_at timestamptz
);


--
-- Name: TABLE invitations; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.invitations IS 'LỜI MỜI; mời vào: NHÓM 1 : N; gửi: KHÁCH DU LỊCH 1 : N';


--
-- Name: itemized_expenses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.itemized_expenses (
    expense_id uuid NOT NULL,
    tax bigint DEFAULT 0 NOT NULL,
    service_fee bigint DEFAULT 0 NOT NULL,
    discount bigint DEFAULT 0 NOT NULL
);


--
-- Name: TABLE itemized_expenses; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.itemized_expenses IS 'KHOẢN CHI THEO MÓN';


--
-- Name: itineraries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.itineraries (
    itinerary_id uuid DEFAULT gen_random_uuid() NOT NULL,
    type public.itinerary_type NOT NULL,
    title text,
    start_date date,
    end_date date,
    created_at timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT itineraries_dates_ordered CHECK (((end_date IS NULL) OR (start_date IS NULL) OR (end_date >= start_date)))
);


--
-- Name: TABLE itineraries; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.itineraries IS 'LỊCH TRÌNH (lớp cha, d: PHƯƠNG ÁN LỊCH TRÌNH, CHUYẾN ĐI THAM KHẢO); total_cost dẫn xuất';


--
-- Name: COLUMN itineraries.type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itineraries.type IS 'thuộc tính phân biệt của d';


--
-- Name: itinerary_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.itinerary_items (
    itinerary_id uuid NOT NULL,
    day_no integer NOT NULL,
    seq_no integer NOT NULL,
    place_id uuid NOT NULL,
    depart_at timestamptz,
    arrive_at timestamptz,
    travel_mode text,
    est_cost bigint
);


--
-- Name: TABLE itinerary_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.itinerary_items IS 'MỤC LỊCH TRÌNH (thực thể yếu; gồm ← LỊCH TRÌNH; khóa riêng phần day_seq_no{day_no, seq_no}); tại: ĐỊA ĐIỂM 1 : N';


--
-- Name: itinerary_plans; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.itinerary_plans (
    itinerary_id uuid NOT NULL,
    ref_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    request_id uuid,
    kept_by uuid,
    kept_at timestamptz,
    status public.plan_status DEFAULT 'suggested'::public.plan_status NOT NULL,
    feasibility public.plan_feasibility DEFAULT 'feasible'::public.plan_feasibility NOT NULL,
    input_snapshot jsonb,
    deleted_at timestamptz,
    title text,
    kept_seq integer,
    solve_status public.solve_status NOT NULL,
    solve_deadline_at timestamptz,
    solve_reason text,
    solve_output jsonb,
    solve_finished_at timestamptz,
    CONSTRAINT itinerary_plans_kept_pair CHECK (((kept_by IS NULL) = (kept_at IS NULL))),
    CONSTRAINT itinerary_plans_queued_unseen CHECK (((solve_status <> 'queued'::public.solve_status) OR ((kept_by IS NULL) AND (status = 'suggested'::public.plan_status))))
);


--
-- Name: TABLE itinerary_plans; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.itinerary_plans IS 'PHƯƠNG ÁN LỊCH TRÌNH (lớp con của LỊCH TRÌNH; thành viên của hợp U); thuộc: CHUYẾN ĐI 1 : N; tạo ra: YÊU CẦU HỆ THỐNG 1 : N; giữ: KHÁCH DU LỊCH 1 : N';


--
-- Name: COLUMN itinerary_plans.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itinerary_plans.title IS 'tên người giữ đặt; trống thì "Phương án N" theo thứ tự trong chuyến đi';


--
-- Name: COLUMN itinerary_plans.solve_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itinerary_plans.solve_status IS 'bộ giải nền không ghi CSDL: API giữ trạng thái lần giải trên chính phương án; không có mặc định, mỗi nơi tạo phương án tự ghi (phương án không qua bộ giải ghi solved)';


--
-- Name: COLUMN itinerary_plans.solve_deadline_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itinerary_plans.solve_deadline_at IS 'hạn chờ kết quả; quá hạn thì lần giải thành failed';


--
-- Name: COLUMN itinerary_plans.solve_reason; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itinerary_plans.solve_reason IS 'lý do không lập được phương án, hoặc lỗi';


--
-- Name: COLUMN itinerary_plans.solve_output; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.itinerary_plans.solve_output IS 'kết quả bộ giải trả về, để đối chiếu sau';


--
-- Name: ledgers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ledgers (
    ledger_id uuid DEFAULT gen_random_uuid() NOT NULL,
    trip_id uuid NOT NULL,
    status public.ledger_status DEFAULT 'open'::public.ledger_status NOT NULL,
    settled_at timestamptz
);


--
-- Name: TABLE ledgers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.ledgers IS 'SỔ CHI TIÊU; có: CHUYẾN ĐI 1 : 1';


--
-- Name: login_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.login_sessions (
    session_id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    refresh_token_hash text NOT NULL,
    device_info text,
    created_at timestamptz DEFAULT now() NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);


--
-- Name: TABLE login_sessions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.login_sessions IS 'PHIÊN ĐĂNG NHẬP; mở: NGƯỜI DÙNG 1 : N';


--
-- Name: member_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.member_messages (
    message_id text NOT NULL,
    author_id uuid NOT NULL,
    edited_at timestamptz,
    deleted_at timestamptz
);


--
-- Name: TABLE member_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.member_messages IS 'TIN NHẮN THÀNH VIÊN; viết: KHÁCH DU LỊCH 1 : N';


--
-- Name: message_references; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.message_references (
    message_id text NOT NULL,
    ref_id uuid NOT NULL
);


--
-- Name: TABLE message_references; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.message_references IS 'tham chiếu: TIN NHẮN M : N ĐỐI TƯỢNG THAM CHIẾU; kind (@ ! #) dẫn xuất từ loại đối tượng';


--
-- Name: messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.messages (
    message_id text NOT NULL,
    conversation_id text NOT NULL,
    type public.message_type NOT NULL,
    reply_to_id text,
    body text,
    sent_at timestamptz NOT NULL
);


--
-- Name: TABLE messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.messages IS 'TIN NHẮN (lớp cha, d: THÀNH VIÊN, HỆ THỐNG); chứa: HỘI THOẠI 1 : N; nội dung ở Synapse';


--
-- Name: COLUMN messages.message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.messages.message_id IS 'event_id của Matrix';


--
-- Name: COLUMN messages.type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.messages.type IS 'thuộc tính phân biệt của d';


--
-- Name: COLUMN messages.reply_to_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.messages.reply_to_id IS 'trả lời: gốc 1 : N trả lời';


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    notification_id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    type text NOT NULL,
    title text NOT NULL,
    body text,
    channel public.notify_channel NOT NULL,
    link text,
    read_at timestamptz,
    created_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE notifications; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.notifications IS 'THÔNG BÁO; nhận: NGƯỜI DÙNG 1 : N';


--
-- Name: personal_requirement_activities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_activities (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    activity text NOT NULL
);


--
-- Name: TABLE personal_requirement_activities; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_activities IS 'YÊU CẦU CÁ NHÂN.activities (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';


--
-- Name: personal_requirement_avoid_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_avoid_items (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    avoid_item text NOT NULL
);


--
-- Name: TABLE personal_requirement_avoid_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_avoid_items IS 'YÊU CẦU CÁ NHÂN.avoid_list (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';


--
-- Name: personal_requirement_date_ranges; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_date_ranges (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    start_date date NOT NULL,
    end_date date NOT NULL,
    CONSTRAINT date_ranges_ordered CHECK ((end_date >= start_date))
);


--
-- Name: TABLE personal_requirement_date_ranges; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_date_ranges IS 'YÊU CẦU CÁ NHÂN.date_range (đa trị, phức hợp)';


--
-- Name: personal_requirement_place_types; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_place_types (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    place_type text NOT NULL
);


--
-- Name: TABLE personal_requirement_place_types; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_place_types IS 'YÊU CẦU CÁ NHÂN.place_types (đa trị); nạp sẵn từ HỒ SƠ SỞ THÍCH';


--
-- Name: personal_requirement_places; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_places (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    place_id uuid NOT NULL,
    level public.place_choice_level NOT NULL,
    chosen_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE personal_requirement_places; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_places IS 'chọn: YÊU CẦU CÁ NHÂN M : N ĐỊA ĐIỂM';


--
-- Name: personal_requirement_shared_fields; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirement_shared_fields (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    field_name text NOT NULL
);


--
-- Name: TABLE personal_requirement_shared_fields; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirement_shared_fields IS 'YÊU CẦU CÁ NHÂN.shared_fields (đa trị); mặc định rỗng';


--
-- Name: personal_requirements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_requirements (
    user_id uuid NOT NULL,
    trip_id uuid NOT NULL,
    budget_max bigint,
    energy_limit text,
    travel_pace text,
    constraints text,
    status public.requirement_status DEFAULT 'draft'::public.requirement_status NOT NULL,
    confirmed_at timestamptz,
    condition_text text,
    embedding_tags jsonb DEFAULT '{}'::jsonb NOT NULL,
    embedding public.vector(1024),
    embedding_model text,
    CONSTRAINT personal_requirements_budget_nonneg CHECK (((budget_max IS NULL) OR (budget_max >= 0))),
    CONSTRAINT personal_requirements_embedding_model_match CHECK (((embedding IS NULL) = (embedding_model IS NULL)))
);


--
-- Name: TABLE personal_requirements; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_requirements IS 'YÊU CẦU CÁ NHÂN (thực thể yếu; khai ← KHÁCH DU LỊCH, cho ← CHUYẾN ĐI)';


--
-- Name: COLUMN personal_requirements.travel_pace; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.personal_requirements.travel_pace IS 'nạp sẵn từ HỒ SƠ SỞ THÍCH.travel_pace';


--
-- Name: place_cover_photos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.place_cover_photos (
    place_id uuid NOT NULL,
    object_key text NOT NULL,
    name text,
    mime_type text,
    size_bytes bigint
);


--
-- Name: TABLE place_cover_photos; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.place_cover_photos IS 'ĐỊA ĐIỂM.cover_photo (đa trị, phức hợp)';


--
-- Name: place_proposal_cover_photos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.place_proposal_cover_photos (
    proposal_id uuid NOT NULL,
    object_key text NOT NULL,
    name text,
    mime_type text,
    size_bytes bigint
);


--
-- Name: TABLE place_proposal_cover_photos; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.place_proposal_cover_photos IS 'ĐỀ XUẤT ĐỊA ĐIỂM.cover_photo (đa trị, phức hợp)';


--
-- Name: place_proposals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.place_proposals (
    proposal_id uuid DEFAULT gen_random_uuid() NOT NULL,
    proposer_id uuid NOT NULL,
    reviewer_id uuid,
    place_id uuid,
    name text NOT NULL,
    description text,
    address text,
    category text,
    location public.geo_point,
    opening_hours jsonb,
    cost bigint,
    info_source text,
    status public.proposal_status DEFAULT 'pending'::public.proposal_status NOT NULL,
    reason text,
    created_at timestamptz DEFAULT now() NOT NULL,
    reviewed_at timestamptz
);


--
-- Name: TABLE place_proposals; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.place_proposals IS 'ĐỀ XUẤT ĐỊA ĐIỂM; đề xuất: KHÁCH DU LỊCH 1 : N; duyệt: BUSINESS ADMIN 1 : N; tạo thành: 1 : 1 ĐỊA ĐIỂM';


--
-- Name: COLUMN place_proposals.place_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.place_proposals.place_id IS 'tạo thành';


--
-- Name: place_revisions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.place_revisions (
    place_id uuid NOT NULL,
    revision_no integer NOT NULL,
    editor_id uuid,
    changes jsonb NOT NULL,
    source text,
    reason text,
    edited_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE place_revisions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.place_revisions IS 'PHIÊN BẢN ĐỊA ĐIỂM (thực thể yếu; có phiên bản ← ĐỊA ĐIỂM; khóa riêng phần revision_no); là tác giả: BUSINESS ADMIN 1 : N';


--
-- Name: place_sources; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.place_sources (
    place_id uuid NOT NULL,
    source_name public.place_source_name NOT NULL,
    external_id text,
    rating numeric(4,2),
    rating_scale numeric(4,2),
    rating_count integer,
    fetched_at timestamptz,
    CONSTRAINT place_sources_rating_complete CHECK ((((rating IS NULL) = (rating_scale IS NULL)) AND ((rating IS NULL) = (rating_count IS NULL))))
);


--
-- Name: TABLE place_sources; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.place_sources IS 'NGUỒN DỮ LIỆU (thực thể yếu; có nguồn ← ĐỊA ĐIỂM; khóa riêng phần source_name)';


--
-- Name: places; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.places (
    place_id uuid DEFAULT gen_random_uuid() NOT NULL,
    ref_id uuid NOT NULL,
    name text NOT NULL,
    description text,
    address text,
    category text,
    location public.geo_point NOT NULL,
    opening_hours jsonb,
    osm_tags jsonb,
    cost bigint,
    visit_duration_min integer,
    contact text,
    website text,
    verification_status public.verification_status DEFAULT 'unverified'::public.verification_status NOT NULL,
    operating_status public.operating_status DEFAULT 'active'::public.operating_status NOT NULL,
    current_revision_no integer,
    updated_at timestamptz DEFAULT now() NOT NULL,
    tags jsonb DEFAULT '[]'::jsonb NOT NULL,
    embedding public.vector(1024),
    embedding_model text,
    CONSTRAINT places_embedding_model_match CHECK (((embedding IS NULL) = (embedding_model IS NULL)))
);


--
-- Name: TABLE places; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.places IS 'ĐỊA ĐIỂM (thành viên của hợp U: ĐỐI TƯỢNG THAM CHIẾU)';


--
-- Name: COLUMN places.location; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.places.location IS 'location{lat, lon}, PostGIS';


--
-- Name: COLUMN places.opening_hours; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.places.opening_hours IS 'đa trị; lưu JSONB theo ràng buộc trang 5';


--
-- Name: COLUMN places.current_revision_no; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.places.current_revision_no IS 'số phiên bản hiện tại (không phải mối liên kết)';


--
-- Name: poll_option_references; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.poll_option_references (
    poll_id uuid NOT NULL,
    option_no integer NOT NULL,
    ref_id uuid NOT NULL
);


--
-- Name: TABLE poll_option_references; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.poll_option_references IS 'gắn: LỰA CHỌN M : N ĐỐI TƯỢNG THAM CHIẾU';


--
-- Name: poll_options; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.poll_options (
    poll_id uuid NOT NULL,
    option_no integer NOT NULL,
    label text NOT NULL,
    added_by uuid,
    added_at timestamptz
);


--
-- Name: TABLE poll_options; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.poll_options IS 'LỰA CHỌN (thực thể yếu; gồm ← BÌNH CHỌN; khóa riêng phần option_no); thêm: KHÁCH DU LỊCH 1 : N';


--
-- Name: poll_references; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.poll_references (
    poll_id uuid NOT NULL,
    ref_id uuid NOT NULL
);


--
-- Name: TABLE poll_references; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.poll_references IS 'gắn: BÌNH CHỌN M : N ĐỐI TƯỢNG THAM CHIẾU';


--
-- Name: polls; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.polls (
    poll_id uuid DEFAULT gen_random_uuid() NOT NULL,
    creator_id uuid NOT NULL,
    conversation_id text NOT NULL,
    question text NOT NULL,
    status public.poll_status DEFAULT 'draft'::public.poll_status NOT NULL,
    allow_multiple boolean DEFAULT false NOT NULL,
    close_at timestamptz,
    closed_at timestamptz,
    created_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE polls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.polls IS 'BÌNH CHỌN; tạo: KHÁCH DU LỊCH 1 : N; có: HỘI THOẠI 1 : N';


--
-- Name: preference_activities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preference_activities (
    user_id uuid NOT NULL,
    activity text NOT NULL
);


--
-- Name: TABLE preference_activities; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.preference_activities IS 'HỒ SƠ SỞ THÍCH.activities (đa trị)';


--
-- Name: preference_avoid_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preference_avoid_items (
    user_id uuid NOT NULL,
    avoid_item text NOT NULL
);


--
-- Name: TABLE preference_avoid_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.preference_avoid_items IS 'HỒ SƠ SỞ THÍCH.avoid_list (đa trị)';


--
-- Name: preference_place_types; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preference_place_types (
    user_id uuid NOT NULL,
    place_type text NOT NULL
);


--
-- Name: TABLE preference_place_types; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.preference_place_types IS 'HỒ SƠ SỞ THÍCH.place_types (đa trị)';


--
-- Name: preference_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preference_profiles (
    user_id uuid NOT NULL,
    responded_at timestamptz,
    personal_limits text,
    travel_pace text,
    updated_at timestamptz DEFAULT now() NOT NULL,
    preference_text text,
    embedding_tags jsonb DEFAULT '{}'::jsonb NOT NULL,
    embedding public.vector(1024),
    embedding_model text,
    CONSTRAINT preference_profiles_embedding_model_match CHECK (((embedding IS NULL) = (embedding_model IS NULL)))
);


--
-- Name: TABLE preference_profiles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.preference_profiles IS 'HỒ SƠ SỞ THÍCH (thực thể yếu, chọn 1:1 với KHÁCH DU LỊCH)';


--
-- Name: receipt_photos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.receipt_photos (
    expense_id uuid NOT NULL,
    photo_no integer NOT NULL,
    object_key text NOT NULL,
    ocr_suggestion jsonb,
    uploaded_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE receipt_photos; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.receipt_photos IS 'ẢNH HÓA ĐƠN (thực thể yếu; đính kèm ← KHOẢN CHI; khóa riêng phần photo_no)';


--
-- Name: reference_objects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.reference_objects (
    ref_id uuid DEFAULT gen_random_uuid() NOT NULL
);


--
-- Name: TABLE reference_objects; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.reference_objects IS 'ĐỐI TƯỢNG THAM CHIẾU (hợp U của KHÁCH DU LỊCH, PHƯƠNG ÁN LỊCH TRÌNH, ĐỊA ĐIỂM); ref_id là khóa thay thế';


--
-- Name: reference_trip_tags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.reference_trip_tags (
    itinerary_id uuid NOT NULL,
    tag text NOT NULL
);


--
-- Name: TABLE reference_trip_tags; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.reference_trip_tags IS 'CHUYẾN ĐI THAM KHẢO.tags (đa trị)';


--
-- Name: reference_trips; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.reference_trips (
    itinerary_id uuid NOT NULL,
    source_trip_id uuid NOT NULL,
    author_id uuid NOT NULL,
    description text,
    status public.reference_trip_status DEFAULT 'public'::public.reference_trip_status NOT NULL,
    published_at timestamptz DEFAULT now() NOT NULL,
    unpublished_at timestamptz,
    removed_by uuid,
    reason_code text,
    note text,
    removed_at timestamptz
);


--
-- Name: TABLE reference_trips; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.reference_trips IS 'CHUYẾN ĐI THAM KHẢO (lớp con của LỊCH TRÌNH); đăng thành: CHUYẾN ĐI 1 : N; là tác giả: KHÁCH DU LỊCH 1 : N; gỡ vi phạm: BUSINESS ADMIN 1 : N';


--
-- Name: COLUMN reference_trips.source_trip_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.reference_trips.source_trip_id IS 'đăng thành';


--
-- Name: COLUMN reference_trips.removed_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.reference_trips.removed_by IS 'gỡ vi phạm';


--
-- Name: COLUMN reference_trips.reason_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.reference_trips.reason_code IS 'gỡ vi phạm; theo FR-99';


--
-- Name: COLUMN reference_trips.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.reference_trips.note IS 'gỡ vi phạm';


--
-- Name: COLUMN reference_trips.removed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.reference_trips.removed_at IS 'gỡ vi phạm';


--
-- Name: review_summaries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.review_summaries (
    place_id uuid NOT NULL,
    highlights text,
    pros_cons text,
    tips text,
    review_count integer,
    period text,
    generated_at timestamptz NOT NULL
);


--
-- Name: TABLE review_summaries; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.review_summaries IS 'TÓM TẮT ĐÁNH GIÁ (thực thể yếu; có ← ĐỊA ĐIỂM, 1 : 1)';


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


--
-- Name: system_admins; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_admins (
    user_id uuid NOT NULL,
    seeded_at timestamptz
);


--
-- Name: TABLE system_admins; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.system_admins IS 'SYSTEM ADMIN';


--
-- Name: system_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_messages (
    message_id text NOT NULL,
    type public.system_message_type NOT NULL
);


--
-- Name: TABLE system_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.system_messages IS 'TIN NHẮN HỆ THỐNG (d: SỰ KIỆN, AI)';


--
-- Name: COLUMN system_messages.type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_messages.type IS 'thuộc tính phân biệt của d';


--
-- Name: system_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_requests (
    request_id uuid DEFAULT gen_random_uuid() NOT NULL,
    sender_id uuid NOT NULL,
    conversation_id text,
    retry_of_id uuid,
    source_message_id text,
    result_message_id text,
    visibility public.request_visibility NOT NULL,
    kind text NOT NULL,
    body text,
    input_messages jsonb DEFAULT '[]'::jsonb NOT NULL,
    run_context jsonb DEFAULT '{}'::jsonb NOT NULL,
    status public.request_status DEFAULT 'processing'::public.request_status NOT NULL,
    result jsonb,
    itinerary_id uuid,
    created_at timestamptz DEFAULT now() NOT NULL,
    finished_at timestamptz
);


--
-- Name: TABLE system_requests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.system_requests IS 'YÊU CẦU HỆ THỐNG; gửi: KHÁCH DU LỊCH 1 : N; trong: HỘI THOẠI 1 : N';


--
-- Name: COLUMN system_requests.request_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.request_id IS 'runId của AG-UI';


--
-- Name: COLUMN system_requests.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.conversation_id IS 'threadId của AG-UI';


--
-- Name: COLUMN system_requests.retry_of_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.retry_of_id IS 'thử lại: bản gốc 1 : N lần thử lại';


--
-- Name: COLUMN system_requests.source_message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.source_message_id IS 'xuất phát từ: 1 : 1';


--
-- Name: COLUMN system_requests.result_message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.result_message_id IS 'đăng kết quả: 1 : 1';


--
-- Name: COLUMN system_requests.input_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.input_messages IS 'lịch sử riêng gửi cho Harness; thử lại phát lại nguyên văn, không tin client lần nữa';


--
-- Name: COLUMN system_requests.run_context; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.run_context IS 'snapshot summary/fold/recent của run; retry dùng lại đúng summary của run gốc';


--
-- Name: COLUMN system_requests.itinerary_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_requests.itinerary_id IS 'phương án yêu cầu này lập ra';


--
-- Name: terms; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.terms (
    version text NOT NULL,
    content text NOT NULL
);


--
-- Name: TABLE terms; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.terms IS 'ĐIỀU KHOẢN';


--
-- Name: terms_acceptances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.terms_acceptances (
    user_id uuid NOT NULL,
    terms_version text NOT NULL,
    accepted_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE terms_acceptances; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.terms_acceptances IS 'chấp nhận: KHÁCH DU LỊCH M : N ĐIỀU KHOẢN';


--
-- Name: tool_calls; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tool_calls (
    message_id text NOT NULL,
    tool_call_id text NOT NULL,
    tool_name text NOT NULL,
    args jsonb,
    result text,
    status text NOT NULL
);


--
-- Name: TABLE tool_calls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.tool_calls IS 'LỆNH GỌI CÔNG CỤ (thực thể yếu; gọi ← TIN NHẮN AI; khóa riêng phần tool_call_id)';


--
-- Name: COLUMN tool_calls.tool_call_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.tool_calls.tool_call_id IS 'toolCallId của AG-UI';


--
-- Name: COLUMN tool_calls.result; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.tool_calls.result IS 'nội dung ToolMessage';


--
-- Name: transfers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.transfers (
    transfer_id uuid DEFAULT gen_random_uuid() NOT NULL,
    type public.transfer_type NOT NULL,
    sender_id uuid NOT NULL,
    receiver_id uuid NOT NULL,
    amount bigint NOT NULL,
    received_amount bigint,
    reference_code text NOT NULL,
    method public.transfer_method NOT NULL,
    status public.transfer_status DEFAULT 'unpaid'::public.transfer_status NOT NULL,
    marked_at timestamptz,
    confirmed_at timestamptz,
    CONSTRAINT transfers_amount_positive CHECK ((amount > 0)),
    CONSTRAINT transfers_received_nonneg CHECK (((received_amount IS NULL) OR (received_amount >= 0)))
);


--
-- Name: TABLE transfers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.transfers IS 'KHOẢN CHUYỂN (d: GÓP QUỸ, BÀN GIAO QUỸ, TRẢ NỢ); chuyển, nhận: KHÁCH DU LỊCH 1 : N';


--
-- Name: COLUMN transfers.type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.transfers.type IS 'thuộc tính phân biệt của d';


--
-- Name: COLUMN transfers.sender_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.transfers.sender_id IS 'chuyển';


--
-- Name: COLUMN transfers.receiver_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.transfers.receiver_id IS 'nhận';


--
-- Name: travelers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.travelers (
    user_id uuid NOT NULL,
    ref_id uuid NOT NULL,
    display_name text NOT NULL,
    avatar_url text,
    gps_enabled boolean DEFAULT false NOT NULL,
    show_hints boolean DEFAULT true NOT NULL,
    remind_before_min integer,
    radius_m integer,
    bank_bin text,
    bank_account_number text,
    bank_account_holder text,
    bank_updated_at timestamptz,
    confirm_plan_parameters boolean DEFAULT true NOT NULL
);


--
-- Name: TABLE travelers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.travelers IS 'KHÁCH DU LỊCH (lớp con của NGƯỜI DÙNG; thành viên của hợp U: ĐỐI TƯỢNG THAM CHIẾU)';


--
-- Name: COLUMN travelers.ref_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.ref_id IS 'khóa thay thế của hợp U';


--
-- Name: COLUMN travelers.gps_enabled; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.gps_enabled IS 'tracking_settings';


--
-- Name: COLUMN travelers.show_hints; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.show_hints IS 'tracking_settings';


--
-- Name: COLUMN travelers.remind_before_min; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.remind_before_min IS 'tracking_settings';


--
-- Name: COLUMN travelers.radius_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.radius_m IS 'tracking_settings';


--
-- Name: COLUMN travelers.bank_bin; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.bank_bin IS 'bank_account';


--
-- Name: COLUMN travelers.bank_account_number; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.bank_account_number IS 'bank_account';


--
-- Name: COLUMN travelers.bank_account_holder; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.bank_account_holder IS 'bank_account';


--
-- Name: COLUMN travelers.bank_updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.travelers.bank_updated_at IS 'bank_account.updated_at';


--
-- Name: trips; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.trips (
    trip_id uuid DEFAULT gen_random_uuid() NOT NULL,
    group_id uuid NOT NULL,
    schedule_id uuid,
    origin_id uuid,
    name text NOT NULL,
    description text,
    status public.trip_status DEFAULT 'planning'::public.trip_status NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    start_date date,
    end_date date,
    confirmed_at timestamptz,
    started_at timestamptz,
    ended_at timestamptz,
    archived_at timestamptz
);


--
-- Name: TABLE trips; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.trips IS 'CHUYẾN ĐI; tạo: 1 : 1 NHÓM; theo lịch: 1 : 1 PHƯƠNG ÁN; bắt đầu từ: CHUYẾN ĐI THAM KHẢO 1 : N';


--
-- Name: COLUMN trips.group_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.trips.group_id IS 'tạo';


--
-- Name: COLUMN trips.schedule_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.trips.schedule_id IS 'theo lịch';


--
-- Name: COLUMN trips.origin_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.trips.origin_id IS 'bắt đầu từ';


--
-- Name: COLUMN trips.start_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.trips.start_date IS 'khoảng thời gian của chuyến đi; phương án đặt giờ vào các ngày này';


--
-- Name: COLUMN trips.end_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.trips.end_date IS 'khoảng thời gian của chuyến đi; phương án đặt giờ vào các ngày này';


--
-- Name: used_refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.used_refresh_tokens (
    refresh_token_hash text NOT NULL,
    session_id uuid NOT NULL,
    rotated_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    user_id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    password_hash text,
    phone text,
    type public.user_type NOT NULL,
    is_locked boolean DEFAULT false NOT NULL,
    email_verified_at timestamptz,
    google_sub text,
    google_linked_at timestamptz,
    created_at timestamptz DEFAULT now() NOT NULL,
    credential_version integer DEFAULT 0 NOT NULL,
    CONSTRAINT users_has_credential CHECK (((password_hash IS NOT NULL) OR (google_sub IS NOT NULL)))
);


--
-- Name: TABLE users; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.users IS 'NGƯỜI DÙNG (lớp cha, chuyên biệt hóa d: KHÁCH DU LỊCH, ADMIN)';


--
-- Name: COLUMN users.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.email IS 'duy nhất không phân biệt hoa thường (users_email_lower_unique, extras.sql)';


--
-- Name: COLUMN users.type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.type IS 'thuộc tính phân biệt của d';


--
-- Name: COLUMN users.google_sub; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.google_sub IS 'mã định danh Google (claim sub)';


--
-- Name: votes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.votes (
    user_id uuid NOT NULL,
    poll_id uuid NOT NULL,
    option_no integer NOT NULL,
    voted_at timestamptz DEFAULT now() NOT NULL
);


--
-- Name: TABLE votes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.votes IS 'bỏ phiếu: KHÁCH DU LỊCH M : N LỰA CHỌN';


--
-- Name: adjustments adjustments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.adjustments
    ADD CONSTRAINT adjustments_pkey PRIMARY KEY (adjustment_id);


--
-- Name: admins admins_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.admins
    ADD CONSTRAINT admins_pkey PRIMARY KEY (user_id);


--
-- Name: ai_messages ai_messages_agui_message_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_messages
    ADD CONSTRAINT ai_messages_agui_message_id_key UNIQUE (agui_message_id);


--
-- Name: ai_messages ai_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_messages
    ADD CONSTRAINT ai_messages_pkey PRIMARY KEY (message_id);


--
-- Name: attachments attachments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (message_id, file_no);


--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (log_id);


--
-- Name: business_admins business_admins_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.business_admins
    ADD CONSTRAINT business_admins_pkey PRIMARY KEY (user_id);


--
-- Name: context_summaries context_summaries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.context_summaries
    ADD CONSTRAINT context_summaries_pkey PRIMARY KEY (conversation_id, sender_id);


--
-- Name: conversations conversations_group_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_group_id_key UNIQUE (group_id);


--
-- Name: conversations conversations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_pkey PRIMARY KEY (conversation_id);


--
-- Name: debt_repayments debt_repayments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debt_repayments
    ADD CONSTRAINT debt_repayments_pkey PRIMARY KEY (transfer_id);


--
-- Name: debts debts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debts
    ADD CONSTRAINT debts_pkey PRIMARY KEY (debt_id);


--
-- Name: event_messages event_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_messages
    ADD CONSTRAINT event_messages_pkey PRIMARY KEY (message_id);


--
-- Name: expense_history expense_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_history
    ADD CONSTRAINT expense_history_pkey PRIMARY KEY (expense_id, version_no);


--
-- Name: expense_item_assignees expense_item_assignees_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_item_assignees
    ADD CONSTRAINT expense_item_assignees_pkey PRIMARY KEY (expense_id, item_no, user_id);


--
-- Name: expense_items expense_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_items
    ADD CONSTRAINT expense_items_pkey PRIMARY KEY (expense_id, item_no);


--
-- Name: expense_payers expense_payers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_payers
    ADD CONSTRAINT expense_payers_pkey PRIMARY KEY (expense_id, user_id);


--
-- Name: expense_shares expense_shares_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_shares
    ADD CONSTRAINT expense_shares_pkey PRIMARY KEY (expense_id, user_id);


--
-- Name: expenses expenses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_pkey PRIMARY KEY (expense_id);


--
-- Name: friendships friendships_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.friendships
    ADD CONSTRAINT friendships_pkey PRIMARY KEY (requester_id, addressee_id);


--
-- Name: fund_contributions fund_contributions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_contributions
    ADD CONSTRAINT fund_contributions_pkey PRIMARY KEY (transfer_id);


--
-- Name: fund_custom_contributions fund_custom_contributions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_custom_contributions
    ADD CONSTRAINT fund_custom_contributions_pkey PRIMARY KEY (fund_id, user_id);


--
-- Name: fund_handovers fund_handovers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_handovers
    ADD CONSTRAINT fund_handovers_pkey PRIMARY KEY (transfer_id);


--
-- Name: funds funds_ledger_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.funds
    ADD CONSTRAINT funds_ledger_id_key UNIQUE (ledger_id);


--
-- Name: funds funds_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.funds
    ADD CONSTRAINT funds_pkey PRIMARY KEY (fund_id);


--
-- Name: group_members group_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_pkey PRIMARY KEY (group_id, user_id, joined_at);


--
-- Name: groups groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_pkey PRIMARY KEY (group_id);


--
-- Name: invitation_recipients invitation_recipients_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitation_recipients
    ADD CONSTRAINT invitation_recipients_pkey PRIMARY KEY (invite_id, user_id);


--
-- Name: invitations invitations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitations
    ADD CONSTRAINT invitations_pkey PRIMARY KEY (invite_id);


--
-- Name: invitations invitations_token_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitations
    ADD CONSTRAINT invitations_token_key UNIQUE (token);


--
-- Name: itemized_expenses itemized_expenses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itemized_expenses
    ADD CONSTRAINT itemized_expenses_pkey PRIMARY KEY (expense_id);


--
-- Name: itineraries itineraries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itineraries
    ADD CONSTRAINT itineraries_pkey PRIMARY KEY (itinerary_id);


--
-- Name: itinerary_items itinerary_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_items
    ADD CONSTRAINT itinerary_items_pkey PRIMARY KEY (itinerary_id, day_no, seq_no);


--
-- Name: itinerary_plans itinerary_plans_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_pkey PRIMARY KEY (itinerary_id);


--
-- Name: itinerary_plans itinerary_plans_ref_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_ref_id_key UNIQUE (ref_id);


--
-- Name: ledgers ledgers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ledgers
    ADD CONSTRAINT ledgers_pkey PRIMARY KEY (ledger_id);


--
-- Name: ledgers ledgers_trip_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ledgers
    ADD CONSTRAINT ledgers_trip_id_key UNIQUE (trip_id);


--
-- Name: login_sessions login_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_sessions
    ADD CONSTRAINT login_sessions_pkey PRIMARY KEY (session_id);


--
-- Name: member_messages member_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.member_messages
    ADD CONSTRAINT member_messages_pkey PRIMARY KEY (message_id);


--
-- Name: message_references message_references_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_references
    ADD CONSTRAINT message_references_pkey PRIMARY KEY (message_id, ref_id);


--
-- Name: messages messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_pkey PRIMARY KEY (message_id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (notification_id);


--
-- Name: personal_requirement_activities personal_requirement_activities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_activities
    ADD CONSTRAINT personal_requirement_activities_pkey PRIMARY KEY (user_id, trip_id, activity);


--
-- Name: personal_requirement_avoid_items personal_requirement_avoid_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_avoid_items
    ADD CONSTRAINT personal_requirement_avoid_items_pkey PRIMARY KEY (user_id, trip_id, avoid_item);


--
-- Name: personal_requirement_date_ranges personal_requirement_date_ranges_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_date_ranges
    ADD CONSTRAINT personal_requirement_date_ranges_pkey PRIMARY KEY (user_id, trip_id, start_date, end_date);


--
-- Name: personal_requirement_place_types personal_requirement_place_types_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_place_types
    ADD CONSTRAINT personal_requirement_place_types_pkey PRIMARY KEY (user_id, trip_id, place_type);


--
-- Name: personal_requirement_places personal_requirement_places_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_places
    ADD CONSTRAINT personal_requirement_places_pkey PRIMARY KEY (user_id, trip_id, place_id);


--
-- Name: personal_requirement_shared_fields personal_requirement_shared_fields_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_shared_fields
    ADD CONSTRAINT personal_requirement_shared_fields_pkey PRIMARY KEY (user_id, trip_id, field_name);


--
-- Name: personal_requirements personal_requirements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirements
    ADD CONSTRAINT personal_requirements_pkey PRIMARY KEY (user_id, trip_id);


--
-- Name: place_cover_photos place_cover_photos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_cover_photos
    ADD CONSTRAINT place_cover_photos_pkey PRIMARY KEY (place_id, object_key);


--
-- Name: place_proposal_cover_photos place_proposal_cover_photos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposal_cover_photos
    ADD CONSTRAINT place_proposal_cover_photos_pkey PRIMARY KEY (proposal_id, object_key);


--
-- Name: place_proposals place_proposals_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposals
    ADD CONSTRAINT place_proposals_pkey PRIMARY KEY (proposal_id);


--
-- Name: place_proposals place_proposals_place_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposals
    ADD CONSTRAINT place_proposals_place_id_key UNIQUE (place_id);


--
-- Name: place_revisions place_revisions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_revisions
    ADD CONSTRAINT place_revisions_pkey PRIMARY KEY (place_id, revision_no);


--
-- Name: place_sources place_sources_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_sources
    ADD CONSTRAINT place_sources_pkey PRIMARY KEY (place_id, source_name);


--
-- Name: places places_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.places
    ADD CONSTRAINT places_pkey PRIMARY KEY (place_id);


--
-- Name: places places_ref_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.places
    ADD CONSTRAINT places_ref_id_key UNIQUE (ref_id);


--
-- Name: poll_option_references poll_option_references_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_option_references
    ADD CONSTRAINT poll_option_references_pkey PRIMARY KEY (poll_id, option_no, ref_id);


--
-- Name: poll_options poll_options_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_options
    ADD CONSTRAINT poll_options_pkey PRIMARY KEY (poll_id, option_no);


--
-- Name: poll_references poll_references_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_references
    ADD CONSTRAINT poll_references_pkey PRIMARY KEY (poll_id, ref_id);


--
-- Name: polls polls_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.polls
    ADD CONSTRAINT polls_pkey PRIMARY KEY (poll_id);


--
-- Name: preference_activities preference_activities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_activities
    ADD CONSTRAINT preference_activities_pkey PRIMARY KEY (user_id, activity);


--
-- Name: preference_avoid_items preference_avoid_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_avoid_items
    ADD CONSTRAINT preference_avoid_items_pkey PRIMARY KEY (user_id, avoid_item);


--
-- Name: preference_place_types preference_place_types_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_place_types
    ADD CONSTRAINT preference_place_types_pkey PRIMARY KEY (user_id, place_type);


--
-- Name: preference_profiles preference_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_profiles
    ADD CONSTRAINT preference_profiles_pkey PRIMARY KEY (user_id);


--
-- Name: receipt_photos receipt_photos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.receipt_photos
    ADD CONSTRAINT receipt_photos_pkey PRIMARY KEY (expense_id, photo_no);


--
-- Name: reference_objects reference_objects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_objects
    ADD CONSTRAINT reference_objects_pkey PRIMARY KEY (ref_id);


--
-- Name: reference_trip_tags reference_trip_tags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trip_tags
    ADD CONSTRAINT reference_trip_tags_pkey PRIMARY KEY (itinerary_id, tag);


--
-- Name: reference_trips reference_trips_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trips
    ADD CONSTRAINT reference_trips_pkey PRIMARY KEY (itinerary_id);


--
-- Name: review_summaries review_summaries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.review_summaries
    ADD CONSTRAINT review_summaries_pkey PRIMARY KEY (place_id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: system_admins system_admins_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_admins
    ADD CONSTRAINT system_admins_pkey PRIMARY KEY (user_id);


--
-- Name: system_messages system_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_messages
    ADD CONSTRAINT system_messages_pkey PRIMARY KEY (message_id);


--
-- Name: system_requests system_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_pkey PRIMARY KEY (request_id);


--
-- Name: system_requests system_requests_result_message_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_result_message_id_key UNIQUE (result_message_id);


--
-- Name: system_requests system_requests_source_message_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_source_message_id_key UNIQUE (source_message_id);


--
-- Name: terms_acceptances terms_acceptances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.terms_acceptances
    ADD CONSTRAINT terms_acceptances_pkey PRIMARY KEY (user_id, terms_version);


--
-- Name: terms terms_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.terms
    ADD CONSTRAINT terms_pkey PRIMARY KEY (version);


--
-- Name: tool_calls tool_calls_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tool_calls
    ADD CONSTRAINT tool_calls_pkey PRIMARY KEY (message_id, tool_call_id);


--
-- Name: transfers transfers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transfers
    ADD CONSTRAINT transfers_pkey PRIMARY KEY (transfer_id);


--
-- Name: transfers transfers_reference_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transfers
    ADD CONSTRAINT transfers_reference_code_key UNIQUE (reference_code);


--
-- Name: travelers travelers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.travelers
    ADD CONSTRAINT travelers_pkey PRIMARY KEY (user_id);


--
-- Name: travelers travelers_ref_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.travelers
    ADD CONSTRAINT travelers_ref_id_key UNIQUE (ref_id);


--
-- Name: trips trips_group_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_group_id_key UNIQUE (group_id);


--
-- Name: trips trips_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_pkey PRIMARY KEY (trip_id);


--
-- Name: trips trips_schedule_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_schedule_id_key UNIQUE (schedule_id);


--
-- Name: used_refresh_tokens used_refresh_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.used_refresh_tokens
    ADD CONSTRAINT used_refresh_tokens_pkey PRIMARY KEY (refresh_token_hash);


--
-- Name: users users_google_sub_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_google_sub_key UNIQUE (google_sub);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (user_id);


--
-- Name: votes votes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.votes
    ADD CONSTRAINT votes_pkey PRIMARY KEY (user_id, poll_id, option_no);


--
-- Name: audit_logs_user_id_occurred_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX audit_logs_user_id_occurred_at_idx ON public.audit_logs USING btree (user_id, occurred_at);


--
-- Name: friendships_addressee_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX friendships_addressee_status_idx ON public.friendships USING btree (addressee_id, status);


--
-- Name: friendships_pair_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX friendships_pair_unique ON public.friendships USING btree (LEAST(requester_id, addressee_id), GREATEST(requester_id, addressee_id));


--
-- Name: friendships_requester_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX friendships_requester_status_idx ON public.friendships USING btree (requester_id, status);


--
-- Name: group_members_one_active_stint; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX group_members_one_active_stint ON public.group_members USING btree (group_id, user_id) WHERE (left_at IS NULL);


--
-- Name: itinerary_plans_kept_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX itinerary_plans_kept_idx ON public.itinerary_plans USING btree (trip_id, kept_at) WHERE (kept_by IS NOT NULL);


--
-- Name: itinerary_plans_kept_seq_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX itinerary_plans_kept_seq_unique ON public.itinerary_plans USING btree (trip_id, kept_seq) WHERE (kept_seq IS NOT NULL);


--
-- Name: itinerary_plans_pending_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX itinerary_plans_pending_idx ON public.itinerary_plans USING btree (solve_deadline_at) WHERE (solve_status = 'queued'::public.solve_status);


--
-- Name: itinerary_plans_request_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX itinerary_plans_request_idx ON public.itinerary_plans USING btree (request_id);


--
-- Name: login_sessions_refresh_token_hash_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX login_sessions_refresh_token_hash_idx ON public.login_sessions USING btree (refresh_token_hash);


--
-- Name: login_sessions_user_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX login_sessions_user_idx ON public.login_sessions USING btree (user_id);


--
-- Name: messages_conversation_id_sent_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX messages_conversation_id_sent_at_idx ON public.messages USING btree (conversation_id, sent_at);


--
-- Name: notifications_user_id_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notifications_user_id_created_at_idx ON public.notifications USING btree (user_id, created_at);


--
-- Name: place_sources_source_name_external_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX place_sources_source_name_external_id_idx ON public.place_sources USING btree (source_name, external_id);


--
-- Name: places_location_gist; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX places_location_gist ON public.places USING gist (location);


--
-- Name: reference_trips_one_public_per_trip; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX reference_trips_one_public_per_trip ON public.reference_trips USING btree (source_trip_id) WHERE (status = 'public'::public.reference_trip_status);


--
-- Name: system_requests_one_plan; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX system_requests_one_plan ON public.system_requests USING btree (itinerary_id) WHERE (itinerary_id IS NOT NULL);


--
-- Name: used_refresh_tokens_session_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX used_refresh_tokens_session_idx ON public.used_refresh_tokens USING btree (session_id);


--
-- Name: users_email_lower_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX users_email_lower_unique ON public.users USING btree (lower(email));


--
-- Name: votes_poll_id_option_no_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX votes_poll_id_option_no_idx ON public.votes USING btree (poll_id, option_no);


--
-- Name: adjustments adjustments_applied_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.adjustments
    ADD CONSTRAINT adjustments_applied_by_fkey FOREIGN KEY (applied_by) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: adjustments adjustments_plan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.adjustments
    ADD CONSTRAINT adjustments_plan_id_fkey FOREIGN KEY (plan_id) REFERENCES public.itinerary_plans(itinerary_id) DEFERRABLE;


--
-- Name: adjustments adjustments_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.adjustments
    ADD CONSTRAINT adjustments_trip_id_fkey FOREIGN KEY (trip_id) REFERENCES public.trips(trip_id) DEFERRABLE;


--
-- Name: admins admins_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.admins
    ADD CONSTRAINT admins_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.system_admins(user_id) DEFERRABLE;


--
-- Name: admins admins_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.admins
    ADD CONSTRAINT admins_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(user_id) DEFERRABLE;


--
-- Name: ai_messages ai_messages_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_messages
    ADD CONSTRAINT ai_messages_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.system_messages(message_id) DEFERRABLE;


--
-- Name: attachments attachments_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.member_messages(message_id) DEFERRABLE;


--
-- Name: audit_logs audit_logs_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(user_id) DEFERRABLE;


--
-- Name: business_admins business_admins_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.business_admins
    ADD CONSTRAINT business_admins_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.admins(user_id) DEFERRABLE;


--
-- Name: context_summaries context_summaries_conversation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.context_summaries
    ADD CONSTRAINT context_summaries_conversation_id_fkey FOREIGN KEY (conversation_id) REFERENCES public.conversations(conversation_id) DEFERRABLE;


--
-- Name: context_summaries context_summaries_last_folded_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.context_summaries
    ADD CONSTRAINT context_summaries_last_folded_request_id_fkey FOREIGN KEY (last_folded_request_id) REFERENCES public.system_requests(request_id) DEFERRABLE;


--
-- Name: context_summaries context_summaries_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.context_summaries
    ADD CONSTRAINT context_summaries_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: conversations conversations_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(group_id) DEFERRABLE;


--
-- Name: debt_repayments debt_repayments_debt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debt_repayments
    ADD CONSTRAINT debt_repayments_debt_id_fkey FOREIGN KEY (debt_id) REFERENCES public.debts(debt_id) DEFERRABLE;


--
-- Name: debt_repayments debt_repayments_transfer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debt_repayments
    ADD CONSTRAINT debt_repayments_transfer_id_fkey FOREIGN KEY (transfer_id) REFERENCES public.transfers(transfer_id) DEFERRABLE;


--
-- Name: debts debts_creditor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debts
    ADD CONSTRAINT debts_creditor_id_fkey FOREIGN KEY (creditor_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: debts debts_debtor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debts
    ADD CONSTRAINT debts_debtor_id_fkey FOREIGN KEY (debtor_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: debts debts_ledger_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.debts
    ADD CONSTRAINT debts_ledger_id_fkey FOREIGN KEY (ledger_id) REFERENCES public.ledgers(ledger_id) DEFERRABLE;


--
-- Name: event_messages event_messages_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.event_messages
    ADD CONSTRAINT event_messages_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.system_messages(message_id) DEFERRABLE;


--
-- Name: expense_history expense_history_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_history
    ADD CONSTRAINT expense_history_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: expense_history expense_history_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_history
    ADD CONSTRAINT expense_history_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.expenses(expense_id) DEFERRABLE;


--
-- Name: expense_item_assignees expense_item_assignees_expense_id_item_no_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_item_assignees
    ADD CONSTRAINT expense_item_assignees_expense_id_item_no_fkey FOREIGN KEY (expense_id, item_no) REFERENCES public.expense_items(expense_id, item_no) DEFERRABLE;


--
-- Name: expense_item_assignees expense_item_assignees_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_item_assignees
    ADD CONSTRAINT expense_item_assignees_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: expense_items expense_items_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_items
    ADD CONSTRAINT expense_items_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.itemized_expenses(expense_id) DEFERRABLE;


--
-- Name: expense_payers expense_payers_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_payers
    ADD CONSTRAINT expense_payers_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.expenses(expense_id) DEFERRABLE;


--
-- Name: expense_payers expense_payers_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_payers
    ADD CONSTRAINT expense_payers_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: expense_shares expense_shares_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_shares
    ADD CONSTRAINT expense_shares_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.expenses(expense_id) DEFERRABLE;


--
-- Name: expense_shares expense_shares_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expense_shares
    ADD CONSTRAINT expense_shares_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: expenses expenses_fund_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_fund_id_fkey FOREIGN KEY (fund_id) REFERENCES public.funds(fund_id) DEFERRABLE;


--
-- Name: expenses expenses_ledger_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_ledger_id_fkey FOREIGN KEY (ledger_id) REFERENCES public.ledgers(ledger_id) DEFERRABLE;


--
-- Name: expenses expenses_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: expenses expenses_recorder_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_recorder_id_fkey FOREIGN KEY (recorder_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: friendships friendships_addressee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.friendships
    ADD CONSTRAINT friendships_addressee_id_fkey FOREIGN KEY (addressee_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: friendships friendships_requester_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.friendships
    ADD CONSTRAINT friendships_requester_id_fkey FOREIGN KEY (requester_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: fund_contributions fund_contributions_fund_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_contributions
    ADD CONSTRAINT fund_contributions_fund_id_fkey FOREIGN KEY (fund_id) REFERENCES public.funds(fund_id) DEFERRABLE;


--
-- Name: fund_contributions fund_contributions_transfer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_contributions
    ADD CONSTRAINT fund_contributions_transfer_id_fkey FOREIGN KEY (transfer_id) REFERENCES public.transfers(transfer_id) DEFERRABLE;


--
-- Name: fund_custom_contributions fund_custom_contributions_fund_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_custom_contributions
    ADD CONSTRAINT fund_custom_contributions_fund_id_fkey FOREIGN KEY (fund_id) REFERENCES public.funds(fund_id) DEFERRABLE;


--
-- Name: fund_custom_contributions fund_custom_contributions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_custom_contributions
    ADD CONSTRAINT fund_custom_contributions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: fund_handovers fund_handovers_fund_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_handovers
    ADD CONSTRAINT fund_handovers_fund_id_fkey FOREIGN KEY (fund_id) REFERENCES public.funds(fund_id) DEFERRABLE;


--
-- Name: fund_handovers fund_handovers_transfer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.fund_handovers
    ADD CONSTRAINT fund_handovers_transfer_id_fkey FOREIGN KEY (transfer_id) REFERENCES public.transfers(transfer_id) DEFERRABLE;


--
-- Name: funds funds_holder_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.funds
    ADD CONSTRAINT funds_holder_id_fkey FOREIGN KEY (holder_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: funds funds_ledger_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.funds
    ADD CONSTRAINT funds_ledger_id_fkey FOREIGN KEY (ledger_id) REFERENCES public.ledgers(ledger_id) DEFERRABLE;


--
-- Name: group_members group_members_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(group_id) DEFERRABLE;


--
-- Name: group_members group_members_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: invitation_recipients invitation_recipients_invite_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitation_recipients
    ADD CONSTRAINT invitation_recipients_invite_id_fkey FOREIGN KEY (invite_id) REFERENCES public.invitations(invite_id) DEFERRABLE;


--
-- Name: invitation_recipients invitation_recipients_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitation_recipients
    ADD CONSTRAINT invitation_recipients_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: invitations invitations_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitations
    ADD CONSTRAINT invitations_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(group_id) DEFERRABLE;


--
-- Name: invitations invitations_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.invitations
    ADD CONSTRAINT invitations_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: itemized_expenses itemized_expenses_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itemized_expenses
    ADD CONSTRAINT itemized_expenses_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.expenses(expense_id) DEFERRABLE;


--
-- Name: itinerary_items itinerary_items_itinerary_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_items
    ADD CONSTRAINT itinerary_items_itinerary_id_fkey FOREIGN KEY (itinerary_id) REFERENCES public.itineraries(itinerary_id) DEFERRABLE;


--
-- Name: itinerary_items itinerary_items_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_items
    ADD CONSTRAINT itinerary_items_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: itinerary_plans itinerary_plans_itinerary_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_itinerary_id_fkey FOREIGN KEY (itinerary_id) REFERENCES public.itineraries(itinerary_id) DEFERRABLE;


--
-- Name: itinerary_plans itinerary_plans_kept_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_kept_by_fkey FOREIGN KEY (kept_by) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: itinerary_plans itinerary_plans_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: itinerary_plans itinerary_plans_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.system_requests(request_id) DEFERRABLE;


--
-- Name: itinerary_plans itinerary_plans_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.itinerary_plans
    ADD CONSTRAINT itinerary_plans_trip_id_fkey FOREIGN KEY (trip_id) REFERENCES public.trips(trip_id) DEFERRABLE;


--
-- Name: ledgers ledgers_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ledgers
    ADD CONSTRAINT ledgers_trip_id_fkey FOREIGN KEY (trip_id) REFERENCES public.trips(trip_id) DEFERRABLE;


--
-- Name: login_sessions login_sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_sessions
    ADD CONSTRAINT login_sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(user_id) DEFERRABLE;


--
-- Name: member_messages member_messages_author_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.member_messages
    ADD CONSTRAINT member_messages_author_id_fkey FOREIGN KEY (author_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: member_messages member_messages_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.member_messages
    ADD CONSTRAINT member_messages_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.messages(message_id) DEFERRABLE;


--
-- Name: message_references message_references_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_references
    ADD CONSTRAINT message_references_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.messages(message_id) DEFERRABLE;


--
-- Name: message_references message_references_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_references
    ADD CONSTRAINT message_references_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: messages messages_conversation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_conversation_id_fkey FOREIGN KEY (conversation_id) REFERENCES public.conversations(conversation_id) DEFERRABLE;


--
-- Name: messages messages_reply_to_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_reply_to_id_fkey FOREIGN KEY (reply_to_id) REFERENCES public.messages(message_id) DEFERRABLE;


--
-- Name: notifications notifications_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(user_id) DEFERRABLE;


--
-- Name: personal_requirement_activities personal_requirement_activities_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_activities
    ADD CONSTRAINT personal_requirement_activities_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirement_avoid_items personal_requirement_avoid_items_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_avoid_items
    ADD CONSTRAINT personal_requirement_avoid_items_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirement_date_ranges personal_requirement_date_ranges_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_date_ranges
    ADD CONSTRAINT personal_requirement_date_ranges_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirement_place_types personal_requirement_place_types_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_place_types
    ADD CONSTRAINT personal_requirement_place_types_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirement_places personal_requirement_places_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_places
    ADD CONSTRAINT personal_requirement_places_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: personal_requirement_places personal_requirement_places_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_places
    ADD CONSTRAINT personal_requirement_places_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirement_shared_fields personal_requirement_shared_fields_user_id_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirement_shared_fields
    ADD CONSTRAINT personal_requirement_shared_fields_user_id_trip_id_fkey FOREIGN KEY (user_id, trip_id) REFERENCES public.personal_requirements(user_id, trip_id) DEFERRABLE;


--
-- Name: personal_requirements personal_requirements_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirements
    ADD CONSTRAINT personal_requirements_trip_id_fkey FOREIGN KEY (trip_id) REFERENCES public.trips(trip_id) DEFERRABLE;


--
-- Name: personal_requirements personal_requirements_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_requirements
    ADD CONSTRAINT personal_requirements_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: place_cover_photos place_cover_photos_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_cover_photos
    ADD CONSTRAINT place_cover_photos_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: place_proposal_cover_photos place_proposal_cover_photos_proposal_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposal_cover_photos
    ADD CONSTRAINT place_proposal_cover_photos_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES public.place_proposals(proposal_id) DEFERRABLE;


--
-- Name: place_proposals place_proposals_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposals
    ADD CONSTRAINT place_proposals_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: place_proposals place_proposals_proposer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposals
    ADD CONSTRAINT place_proposals_proposer_id_fkey FOREIGN KEY (proposer_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: place_proposals place_proposals_reviewer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_proposals
    ADD CONSTRAINT place_proposals_reviewer_id_fkey FOREIGN KEY (reviewer_id) REFERENCES public.business_admins(user_id) DEFERRABLE;


--
-- Name: place_revisions place_revisions_editor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_revisions
    ADD CONSTRAINT place_revisions_editor_id_fkey FOREIGN KEY (editor_id) REFERENCES public.business_admins(user_id) DEFERRABLE;


--
-- Name: place_revisions place_revisions_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_revisions
    ADD CONSTRAINT place_revisions_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: place_sources place_sources_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.place_sources
    ADD CONSTRAINT place_sources_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: places places_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.places
    ADD CONSTRAINT places_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: poll_option_references poll_option_references_poll_id_option_no_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_option_references
    ADD CONSTRAINT poll_option_references_poll_id_option_no_fkey FOREIGN KEY (poll_id, option_no) REFERENCES public.poll_options(poll_id, option_no) DEFERRABLE;


--
-- Name: poll_option_references poll_option_references_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_option_references
    ADD CONSTRAINT poll_option_references_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: poll_options poll_options_added_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_options
    ADD CONSTRAINT poll_options_added_by_fkey FOREIGN KEY (added_by) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: poll_options poll_options_poll_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_options
    ADD CONSTRAINT poll_options_poll_id_fkey FOREIGN KEY (poll_id) REFERENCES public.polls(poll_id) DEFERRABLE;


--
-- Name: poll_references poll_references_poll_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_references
    ADD CONSTRAINT poll_references_poll_id_fkey FOREIGN KEY (poll_id) REFERENCES public.polls(poll_id) DEFERRABLE;


--
-- Name: poll_references poll_references_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.poll_references
    ADD CONSTRAINT poll_references_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: polls polls_conversation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.polls
    ADD CONSTRAINT polls_conversation_id_fkey FOREIGN KEY (conversation_id) REFERENCES public.conversations(conversation_id) DEFERRABLE;


--
-- Name: polls polls_creator_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.polls
    ADD CONSTRAINT polls_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: preference_activities preference_activities_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_activities
    ADD CONSTRAINT preference_activities_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.preference_profiles(user_id) DEFERRABLE;


--
-- Name: preference_avoid_items preference_avoid_items_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_avoid_items
    ADD CONSTRAINT preference_avoid_items_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.preference_profiles(user_id) DEFERRABLE;


--
-- Name: preference_place_types preference_place_types_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_place_types
    ADD CONSTRAINT preference_place_types_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.preference_profiles(user_id) DEFERRABLE;


--
-- Name: preference_profiles preference_profiles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preference_profiles
    ADD CONSTRAINT preference_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: receipt_photos receipt_photos_expense_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.receipt_photos
    ADD CONSTRAINT receipt_photos_expense_id_fkey FOREIGN KEY (expense_id) REFERENCES public.expenses(expense_id) DEFERRABLE;


--
-- Name: reference_trip_tags reference_trip_tags_itinerary_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trip_tags
    ADD CONSTRAINT reference_trip_tags_itinerary_id_fkey FOREIGN KEY (itinerary_id) REFERENCES public.reference_trips(itinerary_id) DEFERRABLE;


--
-- Name: reference_trips reference_trips_author_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trips
    ADD CONSTRAINT reference_trips_author_id_fkey FOREIGN KEY (author_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: reference_trips reference_trips_itinerary_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trips
    ADD CONSTRAINT reference_trips_itinerary_id_fkey FOREIGN KEY (itinerary_id) REFERENCES public.itineraries(itinerary_id) DEFERRABLE;


--
-- Name: reference_trips reference_trips_removed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trips
    ADD CONSTRAINT reference_trips_removed_by_fkey FOREIGN KEY (removed_by) REFERENCES public.business_admins(user_id) DEFERRABLE;


--
-- Name: reference_trips reference_trips_source_trip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reference_trips
    ADD CONSTRAINT reference_trips_source_trip_id_fkey FOREIGN KEY (source_trip_id) REFERENCES public.trips(trip_id) DEFERRABLE;


--
-- Name: review_summaries review_summaries_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.review_summaries
    ADD CONSTRAINT review_summaries_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.places(place_id) DEFERRABLE;


--
-- Name: system_admins system_admins_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_admins
    ADD CONSTRAINT system_admins_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.admins(user_id) DEFERRABLE;


--
-- Name: system_messages system_messages_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_messages
    ADD CONSTRAINT system_messages_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.messages(message_id) DEFERRABLE;


--
-- Name: system_requests system_requests_conversation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_conversation_id_fkey FOREIGN KEY (conversation_id) REFERENCES public.conversations(conversation_id) DEFERRABLE;


--
-- Name: system_requests system_requests_itinerary_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_itinerary_id_fkey FOREIGN KEY (itinerary_id) REFERENCES public.itinerary_plans(itinerary_id) DEFERRABLE;


--
-- Name: system_requests system_requests_result_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_result_message_id_fkey FOREIGN KEY (result_message_id) REFERENCES public.system_messages(message_id) DEFERRABLE;


--
-- Name: system_requests system_requests_retry_of_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_retry_of_id_fkey FOREIGN KEY (retry_of_id) REFERENCES public.system_requests(request_id) DEFERRABLE;


--
-- Name: system_requests system_requests_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: system_requests system_requests_source_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_requests
    ADD CONSTRAINT system_requests_source_message_id_fkey FOREIGN KEY (source_message_id) REFERENCES public.member_messages(message_id) DEFERRABLE;


--
-- Name: terms_acceptances terms_acceptances_terms_version_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.terms_acceptances
    ADD CONSTRAINT terms_acceptances_terms_version_fkey FOREIGN KEY (terms_version) REFERENCES public.terms(version) DEFERRABLE;


--
-- Name: terms_acceptances terms_acceptances_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.terms_acceptances
    ADD CONSTRAINT terms_acceptances_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: tool_calls tool_calls_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tool_calls
    ADD CONSTRAINT tool_calls_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.ai_messages(message_id) DEFERRABLE;


--
-- Name: transfers transfers_receiver_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transfers
    ADD CONSTRAINT transfers_receiver_id_fkey FOREIGN KEY (receiver_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: transfers transfers_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transfers
    ADD CONSTRAINT transfers_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- Name: travelers travelers_ref_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.travelers
    ADD CONSTRAINT travelers_ref_id_fkey FOREIGN KEY (ref_id) REFERENCES public.reference_objects(ref_id) DEFERRABLE;


--
-- Name: travelers travelers_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.travelers
    ADD CONSTRAINT travelers_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(user_id) DEFERRABLE;


--
-- Name: trips trips_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(group_id) DEFERRABLE;


--
-- Name: trips trips_origin_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_origin_id_fkey FOREIGN KEY (origin_id) REFERENCES public.reference_trips(itinerary_id) DEFERRABLE;


--
-- Name: trips trips_schedule_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.trips
    ADD CONSTRAINT trips_schedule_id_fkey FOREIGN KEY (schedule_id) REFERENCES public.itinerary_plans(itinerary_id) DEFERRABLE;


--
-- Name: used_refresh_tokens used_refresh_tokens_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.used_refresh_tokens
    ADD CONSTRAINT used_refresh_tokens_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.login_sessions(session_id) ON DELETE CASCADE;


--
-- Name: votes votes_poll_id_option_no_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.votes
    ADD CONSTRAINT votes_poll_id_option_no_fkey FOREIGN KEY (poll_id, option_no) REFERENCES public.poll_options(poll_id, option_no) DEFERRABLE;


--
-- Name: votes votes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.votes
    ADD CONSTRAINT votes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.travelers(user_id) DEFERRABLE;


--
-- PostgreSQL database dump complete
--

\unrestrict ohUAknu8q3FdaQ8FohM7Gw0GJDbbjBseYAdheadVal6visBwFjvfe6XkjrVnJ50

