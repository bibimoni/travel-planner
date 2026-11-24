# Sửa các trang chi tiết EERD 1–6 trên Drive

Status: resolved
Blocked by: —

Áp dụng mục **Implementation Decisions** của `../spec.md` cho trang 1, 2, 3, 4, 5, 6 của file draw.io trên Drive (document `dacn-eerd-mapping-sitemap.drawio`, qua drawio MCP). Trang 7 và 8 không cần sửa.

Giữ đúng ký hiệu đang dùng: thực thể yếu viền đôi, quan hệ định danh hình thoi đôi, nét đôi cho tham gia toàn phần, gạch chân nét đứt cho khóa riêng phần, nhãn bản số đặt sát đầu thực thể. Vẽ phần mới không đè lên phần cũ, và lưu document sau khi sửa xong.

## Done khi
- Mỗi gạch đầu dòng của trang 1–6 trong spec đã có trên Drive.
- Export PNG từng trang đã sửa và xem lại: không chồng chéo, không bị cắt mép.

## Comments

Đã sửa trực tiếp trên Drive qua drawio MCP (2026-11-24), đã gọi `save-document` (mode google, không có prompt). Đã export PNG từng trang và xem lại.

- **Trang 1:** `tạo bởi` nối SYSTEM ADMIN (1) với ADMIN (N), nét đơn phía ADMIN, hình thoi dời sang phải ADMIN. Hai lớp con giữ nguyên (SYSTEM ADMIN, BUSINESS ADMIN, d). `email_verified_at`, `google_linked_at` chuyển lên NGƯỜI DÙNG (sắp lại các thuộc tính phía trên NGƯỜI DÙNG). Cạnh `ghi`–AUDIT LOG thành nét đơn. Thêm ô "Ràng buộc" (trang này trước chưa có): hai lớp con rời nhau, "không có người tạo ⇔ được seed", AUDIT LOG tham gia một phần. Dời `granted_at` và đường `ghi` cho khỏi chồng.
- **Trang 2:** bỏ `name`, `description`, `status`, `archived_at` của NHÓM và `conversation_type`. Thêm NGƯỜI DÙNG (viền nét đứt, tham chiếu trang 1); `nhận` nối NGƯỜI DÙNG (M) – LỜI MỜI (N), giữ `channel`, `responded_at`, `response_status`. `là thành viên` thay bằng thực thể yếu THÀNH VIÊN NHÓM với hai quan hệ định danh `gồm` (NHÓM 1 : N) và `tham gia` (Khách du lịch 1 : N), khóa riêng phần `joined_at` (gạch chân nét đứt), `role`, `left_at`. Thêm ô "Ràng buộc" (LỜI MỜI.status, nhận, mỗi lần tham gia một bản ghi, joined_at = responded_at, đổi role tại chỗ). Ghi chú conversation_id dời xuống dưới HỘI THOẠI, ghi "conversation_id = room_id của Matrix".
- **Trang 3:** viết lại hai dòng đầu ràng buộc: "Nội dung tin nhắn và tệp lưu ở Synapse; message_id là event_id của Matrix" và câu thứ tự dùng `message_id`/`sent_at`. Bỏ "PostgreSQL chỉ lưu…" và `matrix_event_id`. Câu về nhóm độc lập giữ nguyên. Thuộc tính không đổi.
- **Trang 4:** `update` → `thêm`. Ràng buộc YCHT: "visibility ∈ {riêng tư, công khai}: lệnh / là riêng tư (chỉ người gửi thấy), @HarmoTrek là công khai". THÔNG BÁO.type giữ nguyên.
- **Trang 5:** xóa `áp dụng hiện tại` cùng hai cạnh và hai nhãn "1" còn sót. `current_revision_no` giữ nguyên.
- **Trang 6:** thêm `đăng thành` CHUYẾN ĐI (1) – CHUYẾN ĐI THAM KHẢO (N), nét đôi phía tham khảo. `bắt đầu từ`, `đề xuất` (PA 1 : N DXDC) giữ nguyên, không có quan hệ người gửi. CHUYẾN ĐI thêm `name`, `description`, `archived_at`. Ràng buộc: CD.status theo thứ tự đang lên kế hoạch → chưa bắt đầu → đang diễn ra → đã kết thúc; gắn hai câu "chỉ đăng khi đã có lịch" và "tối đa một CDTK công khai" với `đăng thành`, thêm câu phân biệt `bắt đầu từ`.

Khác với dự kiến:
- Nhãn bản số mới là ô text tự do (cùng font và cỡ với edgeLabel), không phải con của cạnh. Nhãn cũ trên các trang này hay gắn nhầm cạnh rồi dịch bằng offset, nên sửa cạnh sẽ kéo lệch chúng. Nhãn trên các cạnh bị đổi đã xóa rồi thay.
- Ô "Ràng buộc" trên trang 1–4 và 6 thêm `spacingRight=16` (trang 3, 4 nới rộng hoặc cao thêm), vì khi export chữ chạm mép phải.
- Thuộc tính mới của CHUYẾN ĐI (trang 6) xếp tiếp cột bên phải nên đường nối dài và đi sát các đường cũ, nhưng không đè chữ.
- Lưu ý khi export: `export-diagram` (size page) cắt mép trái khoảng bằng x nhỏ nhất của trang. Trang 1 cần ô Ràng buộc đặt ở x=20 mới không bị cắt.

Chưa làm: trang 0 (ticket sau).
