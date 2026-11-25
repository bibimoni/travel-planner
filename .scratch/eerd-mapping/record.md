# Ánh xạ EERD → quan hệ và migration PostgreSQL

Status: done (2026-11-25)

## Nguồn và công cụ

- **Nguồn:** `eerd/dacn-eerd.drawio` trang 1–8, bản đồng bộ từ Drive sau commit `1e2f597` (`nhận` nối LỜI MỜI với Khách du lịch).
- **Công cụ:** `@dbml/cli` 11.1.0 (`dbml2sql`, giấy phép Apache-2.0). Phiên bản được ghim trong `eerd/mapping/build.sh`. Bản 11.1.0 phát hành ngày 2026-11-06; không dùng 13.0.0 vì bản này mới phát hành hôm trước.
- **Đã bỏ brModelo:** đã xóa toàn bộ (jar, mã nguồn, thư mục chạy, `config.chc`). Mọi tệp của nó chỉ nằm trong scratchpad; Java (`openjdk`) có sẵn trên máy từ trước nên giữ nguyên.

Chưa có công cụ dòng lệnh nào tự chuyển EERD (chuyên biệt hóa, hợp U, thực thể yếu) sang quan hệ. Vì vậy bước ánh xạ được làm tay theo 9 bước của Elmasri–Navathe và ghi thành DBML, một định dạng văn bản đọc và diff được. Bước DBML → SQL do `dbml2sql` thực hiện.

```text
EERD (draw.io, trang 1–8)
  └─ ánh xạ tay, 9 bước Elmasri–Navathe ──► eerd/mapping/schema.dbml
        prelude.sql ┐
        dbml2sql    ├─ build.sh ──► migrations/000001_init_schema.up.sql / .down.sql
        extras.sql  ┘
```

## Lựa chọn ánh xạ

| Cấu trúc EERD | Cách ánh xạ | Ví dụ |
|---|---|---|
| Thực thể mạnh | Một bảng; khóa chính `uuid` | `trips`, `polls` |
| Khóa từ Matrix | Giữ khóa tự nhiên kiểu `text` | `conversations.conversation_id` = room_id, `messages.message_id` = event_id |
| Thực thể yếu | Khóa chính = khóa chủ + khóa riêng phần | `group_members (group_id, user_id, joined_at)`, `tool_calls (message_id, tool_call_id)` |
| Thực thể yếu 1 : 1 | Khóa chính = khóa chủ | `preference_profiles`, `review_summaries` |
| 1 : 1 | Khóa ngoại `UNIQUE` ở phía tham gia toàn phần | `conversations.group_id`, `trips.group_id`, `ledgers.trip_id` |
| 1 : N | Khóa ngoại ở phía N; `NOT NULL` khi phía N tham gia toàn phần | `invitations.group_id`, `audit_logs.user_id` (nullable) |
| M : N | Bảng nối, khóa chính ghép | `invitation_recipients`, `votes`, `expense_payers` |
| Thuộc tính của mối liên kết | Đặt vào bảng nối, hoặc vào bảng phía N | `invitation_recipients.response_status`; `itinerary_plans.kept_at` |
| Đệ quy | Khóa ngoại tới chính bảng | `messages.reply_to_id`, `system_requests.retry_of_id`, `friendships` |
| Đa trị | Bảng riêng | `preference_activities`, `reference_trip_tags`, `place_cover_photos` |
| Phức hợp | Làm phẳng thành cột | `bank_account` → `bank_*`; `tracking_settings` → `gps_enabled`, … |
| Dẫn xuất | Không lưu | `qr_code`, `kind`, `trust_level`, `total_cost`, `fit_score`, `balance`, `paid_amount` |
| Chuyên biệt hóa `d` | Một bảng cho lớp cha và một bảng cho mỗi lớp con, dùng chung khóa chính; lớp cha có cột phân biệt | `users.type` → `travelers`, `admins`; `transfers.type` → `fund_contributions`, … |
| Hợp U (ĐỐI TƯỢNG THAM CHIẾU) | Bảng `reference_objects (ref_id)` làm khóa thay thế; mỗi lớp thành phần có `ref_id UNIQUE NOT NULL` | `travelers.ref_id`, `itinerary_plans.ref_id`, `places.ref_id` |

Các quyết định riêng:

- **`tạo bởi`** → `admins.created_by` → `system_admins`. NULL nghĩa là tài khoản được seed.
- **`nhận` (lời mời)** → `invitation_recipients.user_id` → `travelers`, không trỏ tới `users`.
- **THÀNH VIÊN NHÓM:** mỗi lần tham gia là một dòng. Chỉ mục một phần `group_members_one_active_stint` bảo đảm mỗi người chỉ có một lần tham gia đang hiệu lực trong một nhóm.
- **Đăng thành / bắt đầu từ:** dùng hai khóa ngoại riêng, `reference_trips.source_trip_id` và `trips.origin_id`. Chỉ mục một phần bảo đảm mỗi chuyến đi có tối đa một chuyến đi tham khảo đang công khai.
- **ĐỀ XUẤT ĐIỀU CHỈNH:** không lưu người đề xuất, theo quyết định review ngày 2026-11-24.
- **`opening_hours`:** là thuộc tính đa trị, nhưng lưu JSONB theo ràng buộc ghi ở trang 5.
- **`location`:** dùng domain `geo_point = geography(Point, 4326)` (PostGIS), khai báo trong `prelude.sql` vì `dbml2sql` đặt kiểu PostGIS trong ngoặc kép.
- **Enum:** nhãn tiếng Anh; nhãn tiếng Việt ghi trong `note` của DBML.
- **Số tiền:** `bigint`, đơn vị VND.

## Giới hạn

Các ràng buộc sau không biểu diễn được bằng DDL tĩnh. Chúng thuộc trách nhiệm của Gin API, hoặc của trigger viết sau:

- Tổng `paid_amount` cộng `fund_amount` bằng `amount`; tổng `share_amount` bằng `amount` (FR-75).
- Người trả, người chịu phần và người khai yêu cầu phải là thành viên, hoặc đã từng là thành viên, của nhóm của chuyến đi.
- Ràng buộc tách rời và toàn phần của chuyên biệt hóa: cột phân biệt không bảo đảm có đúng một dòng ở đúng bảng lớp con.
- Khi `allow_multiple = false`, mỗi người chỉ được chọn một lựa chọn; một bình chọn có ít nhất hai lựa chọn.
- `split_method = by_item` khi và chỉ khi có dòng trong `itemized_expenses`.
- Trạng thái quyết toán khóa mọi khoản chi.

## So với các trang Mapping 1–8 vẽ tay

Các trang Mapping trong `dacn-eerd-mapping-sitemap.drawio` được vẽ trước đợt review ngày 2026-11-24. Bảng dưới liệt kê những chỗ cần sửa khi vẽ lại trong draw.io:

| Trang | Mapping vẽ tay | Lược đồ mới |
|---|---|---|
| 1 | `email_verified_at`, `google_linked_at`, `phone` ở Khách du lịch | Chuyển sang `users` |
| 1 | `terms_accepted_at`, `terms_accepted_version` ở Khách du lịch | Thêm bảng `terms` và `terms_acceptances` (chấp nhận, M : N) |
| 1 | Chưa có | Thêm `friendships` (kết bạn) |
| 1 | `Business admin.created_by` | `admins.created_by` → `system_admins` |
| 1 | `Audit log.target_id` | Bỏ, vì EERD không có |
| 2 | `Nhóm.name`, `description`, `status`, `archived_at` | Bỏ; `name`, `description`, `archived_at` chuyển sang `trips` |
| 2 | `Hội thoại.matrix_room_id` tách khỏi `conversation_id` | Gộp: `conversation_id` chính là room_id |
| 2 | Là thành viên, khóa `(group_id, user_id)` | `group_members`, khóa `(group_id, user_id, joined_at)` |
| 2 | `Nhận.is_accepted` | `response_status` (enum) |
| 3 | `matrix_event_id` | `message_id` |
| 3 | `Tin nhắn hệ thống.event_type` | Tách thành `system_messages` → `event_messages`, `ai_messages`, thêm `tool_calls` |
| 4 | `Yêu cầu hệ thống.stage`, `job_id`, `trace_id` | Bỏ, vì EERD không có |
| 4 | `Bình chọn.ref_id`, `Lựa chọn.ref_id` (1 : N) | Bảng nối `poll_references`, `poll_option_references` (gắn, M : N) |
| 5 | `lat`, `lon` | `location geo_point` |
| 5 | `cover_*` là một bộ cột | Bảng `place_cover_photos`, `place_proposal_cover_photos` (đa trị) |
| 5 | Bảng `opening_hours` riêng | Cột JSONB |
| 6 | `Chuyến đi.source_group_id` (được tạo từ) | Bỏ, vì nhóm không tồn tại độc lập |
| 6 | Chưa có | Thêm `trips.name`, `description`, `archived_at` |
| 6 | `Chuyến đi tham khảo.trip_id` | `source_trip_id` (đăng thành) |
| 6 | `Đề xuất điều chỉnh.sender_id` | Bỏ |

## Kiểm chứng

Kiểm chứng trên PostgreSQL 16.16 + PostGIS 3.7, chạy trong container tạm:

```text
up    → 69 bảng, 115 khóa ngoại, 21 CHECK, 34 enum, 126 comment
down  → không còn bảng, enum hay domain nào (chỉ còn hai view của PostGIS)
up    → chạy lại thành công
smoke → chuỗi từ người dùng → nhóm → chuyến đi → phương án → quỹ chèn thành công;
        10/10 trường hợp sai bị từ chối, trong đó có "nhận: admin không phải Khách du lịch"
build.sh chạy hai lần → cùng sha256 (484de4d5cdd3f2a8…)
```

## Tái lập

```sh
eerd/mapping/build.sh
docker run -d --name ht-pg -e POSTGRES_PASSWORD=x -p 55432:5432 postgis/postgis:17-3.5
psql postgresql://postgres:x@localhost:55432/postgres -v ON_ERROR_STOP=1 -f eerd/mapping/migrations/000001_init_schema.up.sql
psql postgresql://postgres:x@localhost:55432/postgres -v ON_ERROR_STOP=1 -f eerd/mapping/smoke.sql
```
