# EERD: sửa theo buổi review 2026-11-24 và đồng bộ repo

Status: resolved

Chốt trong buổi review và grilling EERD ngày 2026-11-24. Nguồn sự thật là file draw.io trên Google Drive `dacn-eerd-mapping-sitemap.drawio` (19 trang: 9 trang EERD, 8 trang Mapping, 2 trang Sitemap), mở trên app.diagrams.net qua drawio MCP. Repo chỉ giữ bản export: hai file drawio trong thư mục `eerd/` và 9 ảnh PNG trong `report/Pictures/eerd/`.

## Problem Statement

EERD đang lệch ở ba chỗ:

1. **Repo lệch Drive.** Nhánh `fix/eerd` có bản drawio và PNG cũ, thiếu các thay đổi đã làm trên Drive (kết bạn, ĐIỀU KHOẢN, `tạo` thay cho `có nhóm riêng` và `được tạo từ`, `response_status`, …). Lần sync ngày 2026-11-24 đã kéo bản Drive về nhưng chưa commit.
2. **Trang tổng quan lệch trang chi tiết.** Trang 0 thiếu thực thể AG-UI của trang 3 và phần bổ sung của trang 1. Nó còn quan hệ `gửi` đã bỏ ở trang 6, đặt tên `thuộc` trong khi trang 2 dùng `tạo`, và vẽ ngược `tạo bởi`.
3. **Mô hình mâu thuẫn với CONTEXT.md và với chính nó.** Còn sót thuộc tính từ thời nhóm độc lập. CHUYẾN ĐI THAM KHẢO không biết nó được đăng từ chuyến đi nào, trong khi ràng buộc vẫn cần điều đó. Người nhận lời mời nối vào vai trò trong nhóm thay vì tài khoản. Lịch sử thành viên bị ghi đè khi rời rồi vào lại. Vai trò quản trị không khớp glossary. Một số ràng buộc viết sai (visibility, Synapse).

Người đọc báo cáo và người làm schema vì vậy không tin được EERD.

## Solution

Sửa file draw.io trên Drive theo các quyết định đã chốt, cập nhật CONTEXT.md cho khớp, rồi sync lại hai file drawio và 9 PNG về repo. Sau khi sửa:

- Trang 0 khớp từng trang chi tiết.
- Mọi ràng buộc trong ô "Ràng buộc" diễn đạt được bằng quan hệ có trên sơ đồ.
- CONTEXT.md và EERD dùng cùng thuật ngữ và cùng tập vai trò.

## User Stories

1. As a người đọc báo cáo, I want trang tổng quan khớp từng trang chi tiết, so that tôi không phải đoán trang nào đúng.
2. As a người đọc báo cáo, I want ảnh EERD trong báo cáo là bản mới nhất trên Drive, so that báo cáo không mô tả mô hình cũ.
3. As a người làm schema, I want CHUYẾN ĐI giữ `name`, `description` và `archived_at`, so that thông tin của chuyến đi nằm đúng thực thể được lưu trữ.
4. As a người làm schema, I want NHÓM chỉ còn `group_id`, `created_at` và các quan hệ, so that không có trạng thái thừa trùng với trạng thái chuyến đi.
5. As a người làm schema, I want NHÓM và CHUYẾN ĐI nối bằng `tạo` 1:1, tham gia toàn phần hai phía, ở cả trang 0 và trang 2, so that không có nhóm nào tồn tại thiếu chuyến đi.
6. As a người làm schema, I want HỘI THOẠI không có `conversation_type`, so that mô hình không ngầm có hội thoại riêng giữa bạn bè.
7. As a Trưởng nhóm, I want lời mời gửi tới tài khoản (NGƯỜI DÙNG), so that người chưa là thành viên vẫn nhận được lời mời.
8. As a người làm schema, I want `LỜI MỜI.status` chỉ gồm {còn hiệu lực, hết hạn, đã thu hồi}, so that trạng thái lời mời không trùng với chấp nhận hay từ chối của từng người.
9. As a người làm schema, I want `nhận` giữ `response_status`, `responded_at` và `channel`, so that mỗi người nhận có câu trả lời riêng, kể cả thời điểm từ chối.
10. As a Trưởng nhóm, I want mỗi lần tham gia nhóm là một bản ghi THÀNH VIÊN NHÓM riêng, so that người rời rồi vào lại vẫn còn lịch sử lần trước.
11. As a người làm schema, I want THÀNH VIÊN NHÓM là thực thể yếu, định danh bởi NHÓM và KHÁCH DU LỊCH, khóa riêng phần `joined_at`, có `role` và `left_at`, so that bảng thành viên có khóa rõ ràng.
12. As a người làm schema, I want ràng buộc "khi chấp nhận lời mời: joined_at = responded_at", so that hai thuộc tính trùng nhau có quy tắc rõ.
13. As a người làm schema, I want đổi vai trò trong một lần tham gia thì cập nhật `role` tại chỗ, so that không phải lưu lịch sử vai trò mà không use case nào cần.
14. As a Trưởng nhóm, I want chuyến đi tham khảo biết nó được đăng từ chuyến đi nào (`đăng thành`), so that hệ thống kiểm được "chỉ đăng khi đã có lịch" và "tối đa một chuyến đi tham khảo đang công khai".
15. As a Khách du lịch, I want bắt đầu một chuyến đi mới từ một chuyến đi tham khảo (`bắt đầu từ`), so that tôi dùng lại lịch trình người khác đã công khai.
16. As a người làm schema, I want `đăng thành` và `bắt đầu từ` là hai quan hệ 1:N riêng, so that "nguồn đăng" và "bản sao" không bị lẫn.
17. As a người làm schema, I want đề xuất điều chỉnh không lưu người gửi, so that mô hình đúng với quyết định đã chốt và trang 0 không còn `gửi`.
18. As a người làm schema, I want PHƯƠNG ÁN 1 : N ĐỀ XUẤT ĐIỀU CHỈNH, so that đề xuất cộng dồn trên cùng một phương án.
19. As a Business Admin, I want phiên bản hiện tại của địa điểm lưu ở `current_revision_no`, so that không cần quan hệ `áp dụng hiện tại` vẽ sai thành quan hệ định danh.
20. As a System Admin, I want tạo cả System Admin lẫn Business Admin, so that hệ thống có thêm quản trị viên mà không phải seed lại.
21. As a người làm schema, I want `tạo bởi` là SYSTEM ADMIN 1 : N ADMIN, tham gia một phần phía ADMIN, so that admin được seed không cần người tạo.
22. As a người làm schema, I want ràng buộc "không có người tạo ⇔ được seed", với `seeded_at` trên SYSTEM ADMIN, so that biết admin nào sinh từ seed.
23. As a System Admin, I want không có quyền duyệt, sửa hay gỡ nội dung, so that hai vai trò quản trị tách bạch.
24. As a Business Admin, I want giữ `duyệt`, `là tác giả` (phiên bản địa điểm) và `gỡ vi phạm`, so that phần nội dung có người chịu trách nhiệm.
25. As a người đọc CONTEXT.md, I want glossary chỉ có hai vai trò quản trị, so that không còn "Siêu quản trị viên" mâu thuẫn với EERD.
26. As a người làm schema, I want `email_verified_at` và `google_linked_at` nằm ở NGƯỜI DÙNG, so that admin cũng có trạng thái xác minh và liên kết tài khoản.
27. As a System Admin, I want AUDIT LOG tham gia một phần vào `ghi`, so that ghi được cả đăng nhập thất bại không gắn với tài khoản nào.
28. As a người làm schema, I want trang 3 vẫn có `body`, `edited_at`, `deleted_at` và `object_key`, so that EERD thể hiện đủ yêu cầu dữ liệu, kể cả dữ liệu lưu ở Synapse.
29. As a người làm schema, I want ràng buộc Synapse ở trang 3 viết thành ghi chú lưu trữ, dùng thống nhất `message_id`, so that ràng buộc không phủ định thuộc tính trên sơ đồ.
30. As a Khách du lịch, I want lệnh `/` là yêu cầu riêng tư và `@HarmoTrek` là yêu cầu công khai, so that tôi biết ai thấy câu hỏi của mình.
31. As a người làm schema, I want ràng buộc trang 4 ghi "visibility ∈ {riêng tư, công khai}", so that ràng buộc không còn nói mọi yêu cầu hệ thống đều riêng tư.
32. As a người đọc báo cáo, I want mọi quan hệ đặt tên tiếng Việt (`update` → `thêm`), so that sơ đồ nhất quán.
33. As a người đọc báo cáo, I want thứ tự trạng thái CHUYẾN ĐI là đang lên kế hoạch → chưa bắt đầu → đang diễn ra → đã kết thúc, so that khớp CONTEXT.md.
34. As a người đọc báo cáo, I want ghi chú "conversation_id = room_id" ở trang 2 không bị cắt mép, so that đọc được trong ảnh xuất.
35. As a người đọc báo cáo, I want trang 0 có ĐIỀU KHOẢN, `chấp nhận`, `kết bạn`, TIN NHẮN SỰ KIỆN, TIN NHẮN AI, LỆNH GỌI CÔNG CỤ và THÀNH VIÊN NHÓM, so that tổng quan đủ thực thể.
36. As a người review, I want repo có bản drawio và PNG khớp Drive sau khi sửa, so that review trên GitHub đúng thứ sẽ vào báo cáo.

## Implementation Decisions

**Quy trình**
- Sửa trực tiếp file draw.io trên Drive qua drawio MCP. Trang 0 sửa sau cùng, chép theo các trang chi tiết.
- Sau khi sửa: export XML toàn bộ 19 trang ra file mapping-sitemap trong `eerd/`. Tách 9 trang EERD ra file EERD 9 trang, dùng parser XML chứ không dùng regex. Export lại 9 PNG cùng tên file như hiện tại.
- Không commit trừ khi người dùng yêu cầu.

**Trang 1 – Tài khoản**
- Chỉ hai lớp con của ADMIN: SYSTEM ADMIN và BUSINESS ADMIN, rời nhau.
- `tạo bởi`: SYSTEM ADMIN 1 : N ADMIN, phía ADMIN tham gia một phần. Thêm ràng buộc "không có người tạo ⇔ được seed".
- Chuyển `email_verified_at` và `google_linked_at` lên NGƯỜI DÙNG.
- AUDIT LOG tham gia một phần trong `ghi`.

**Trang 2 – Nhóm, hội thoại, lời mời**
- NHÓM bỏ `name`, `description`, `status` và `archived_at`.
- Bỏ `conversation_type`.
- `nhận` nối LỜI MỜI với NGƯỜI DÙNG (M:N), thuộc tính `channel`, `responded_at`, `response_status`.
- `LỜI MỜI.status` ∈ {còn hiệu lực, hết hạn, đã thu hồi}.
- Thay `là thành viên` bằng thực thể yếu THÀNH VIÊN NHÓM: hai quan hệ định danh tới NHÓM và KHÁCH DU LỊCH, khóa riêng phần `joined_at`, thuộc tính `role` và `left_at`.
- Thêm ràng buộc "khi chấp nhận lời mời: joined_at = responded_at" và "đổi vai trò cập nhật role tại chỗ".
- Sửa ghi chú bị cắt.

**Trang 3 – Tin nhắn**
- Giữ nguyên thuộc tính.
- Viết lại ràng buộc lưu trữ: "nội dung tin nhắn và tệp lưu ở Synapse; message_id là event_id của Matrix". Bỏ cách nói "PostgreSQL chỉ lưu…", bỏ tên `matrix_event_id`.
- Câu về nhóm độc lập giữ nguyên (người dùng xác nhận là đúng).

**Trang 4 – Yêu cầu**
- Đổi `update` → `thêm`.
- Ràng buộc: "visibility ∈ {riêng tư, công khai}: lệnh / là riêng tư (chỉ người gửi thấy), @HarmoTrek là công khai".
- `THÔNG BÁO.type` giữ nguyên.

**Trang 5 – Địa điểm**
- Bỏ quan hệ `áp dụng hiện tại`, giữ `current_revision_no`.

**Trang 6 – Lịch trình**
- Thêm lại `đăng thành`: CHUYẾN ĐI 1 : N CHUYẾN ĐI THAM KHẢO, toàn phần phía tham khảo.
- Giữ `bắt đầu từ`: CHUYẾN ĐI THAM KHẢO 1 : N CHUYẾN ĐI.
- Giữ PHƯƠNG ÁN 1 : N ĐỀ XUẤT ĐIỀU CHỈNH. Không có quan hệ người gửi.
- CHUYẾN ĐI nhận `name`, `description` và `archived_at`.
- Sửa thứ tự `CD.status`.

**Trang 0 – Tổng quan**
- Đồng bộ toàn bộ với các trang 1–8 theo các mục trên.
- Bỏ `gửi` (KHÁCH DU LỊCH–ĐỀ XUẤT ĐIỀU CHỈNH) và `áp dụng hiện tại`.
- Đổi `thuộc` → `tạo`.
- Sửa chiều `tạo bởi`.

**CONTEXT.md**
- Mục People and roles: hai vai trò quản trị. System Admin được seed hoặc do System Admin khác tạo; cấp và thu hồi vai trò quản trị; khóa tài khoản; theo dõi lỗi, log, số đo; không sửa dữ liệu nghiệp vụ. Business Admin quản lý dữ liệu địa điểm, đề xuất địa điểm và chuyến đi tham khảo. Bỏ Siêu quản trị viên.
- Thêm ghi chú: tư cách thành viên nhóm tính theo từng lần tham gia.

**Thay thế quyết định cũ.** Quyết định 7 trong spec `harmotrek-trip-model` ("PostgreSQL chỉ lưu matrix_event_id…") được thay bằng nguyên tắc: EERD thể hiện mọi yêu cầu dữ liệu, nơi lưu chỉ là ghi chú.

## Testing Decisions

- Không có code nên không có unit test. Chỉ dùng một seam kiểm tra: **file drawio 9 trang trong repo sau khi sync**. Kiểm cái người đọc thấy (thực thể, thuộc tính, quan hệ, bản số, nét đơn hay đôi), không kiểm id ô hay toạ độ.
- Kiểm bằng script đọc XML, liệt kê theo từng trang thực thể, thuộc tính và quan hệ kèm thực thể hai đầu. Rồi đối chiếu:
  - Trang 0 có đúng các quan hệ của trang 1–8, cùng tên và cùng bản số.
  - Mỗi user story ở trên có phần tử tương ứng, hoặc phần tử đã bị bỏ.
  - Không còn cạnh nào hở đầu (thiếu source hoặc target).
- Kiểm bằng mắt: mở 9 PNG xem đủ trang, không bị cắt, chữ đọc được.
- Tiền lệ: các script tạm dùng trong buổi review 2026-11-24 (liệt kê thực thể và quan hệ, gán nhãn bản số theo khoảng cách tới cạnh). Lưu ý: gán bản số theo khoảng cách dễ sai khi nhãn dày, nên bản số phải đối chiếu bằng ảnh.

## Out of Scope

- 8 trang Mapping và 2 trang Sitemap (chỉ sync, không review).
- Sửa use case, inventory hay nội dung báo cáo ngoài ảnh EERD.
- Lịch sử đổi vai trò trong một lần tham gia.
- Ghi người gửi đề xuất điều chỉnh.
- Hội thoại riêng giữa bạn bè.
- Commit và tạo PR.

## Further Notes

- Các quyết định cũng ghi trong memory `eerd-review-decisions`.
- Spec trước, `harmotrek-trip-model` (2026-11-13…15), còn nhắc nhóm độc lập. CONTEXT.md đã bỏ nhóm độc lập từ 2026-11-18. Người dùng xác nhận nhóm phải đi cùng chuyến đi.
- Lúc export PNG, trang 0 rất rộng: scale ≥ 1 vượt giới hạn 16384 px. Lần sync trước dùng scale khoảng 0.22 để giữ bề ngang khoảng 6380 px.

## Comments

- 2026-11-24 (sau PR #41): theo yêu cầu người dùng, hoàn tác quyết định về lời mời. `nhận` lại nối LỜI MỜI với **Khách du lịch** (không phải NGƯỜI DÙNG) ở trang 2 và trang 0; xóa ô NGƯỜI DÙNG phụ ở trang 2. Story 7 và gạch đầu dòng tương ứng trong Implementation Decisions không còn áp dụng.
