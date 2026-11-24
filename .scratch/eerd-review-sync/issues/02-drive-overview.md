# Đồng bộ trang 0 (Tổng quan) với trang 1–8

Status: resolved
Blocked by: 01

Theo mục "Trang 0 – Tổng quan" trong `../spec.md`. Thêm các thực thể còn thiếu: ĐIỀU KHOẢN, `chấp nhận`, `kết bạn`, TIN NHẮN SỰ KIỆN, TIN NHẮN AI, LỆNH GỌI CÔNG CỤ, THÀNH VIÊN NHÓM. Bỏ `gửi` (KHÁCH DU LỊCH–ĐỀ XUẤT ĐIỀU CHỈNH) và `áp dụng hiện tại`. Đổi `thuộc` → `tạo`. Sửa chiều `tạo bởi`. Đổi `nhận` (lời mời) sang NGƯỜI DÙNG. Thêm lại `đăng thành`. Lưu document.

## Done khi
- Mọi quan hệ của trang 1–8 có trên trang 0, cùng tên và cùng bản số.
- Trang 0 không có quan hệ nào mà trang chi tiết không có.

## Comments

Đã sửa trang 0 trực tiếp trên Drive qua drawio MCP (2026-11-24), đã gọi `save-document` (mode google, không có prompt). Đã export PNG trang 0 và xem lại từng vùng.

- **Đổi tên/nét:** `thuộc` (NHÓM–CHUYẾN ĐI) → `tạo`. Cạnh `ghi`–AUDIT LOG thành nét đơn. Cạnh ADMIN–vòng `d` (SYSTEM/BUSINESS ADMIN) thành nét đôi như trang 1.
- **`tạo bởi`:** nối SYSTEM ADMIN (1) – ADMIN (N), hình thoi dời xuống giữa SYSTEM ADMIN và ADMIN.
- **`nhận` (lời mời):** nối LỜI MỜI (N) – NGƯỜI DÙNG (M). Hình thoi nâng lên y≈1455, đường đi ngang giữa hai thanh CHUYẾN ĐI/KHÁCH DU LỊCH rồi vào cạnh trên NGƯỜI DÙNG. Đường dài, cắt các đường dọc xuống thanh KHÁCH DU LỊCH nhưng không đè chữ hay thực thể.
- **THÀNH VIÊN NHÓM:** `là thành viên` thay bằng thực thể yếu THÀNH VIÊN NHÓM, `gồm` (định danh, NHÓM 1 nét đôi : N nét đôi) và `tham gia` (định danh, Khách du lịch 1 : N nét đôi), đặt dọc dưới NHÓM.
- **Thêm:** ĐIỀU KHOẢN + `chấp nhận` (KDL M : N) và `kết bạn` (KDL–KDL, người gửi (M) / người nhận (N)), cả hai nằm dưới thanh KHÁCH DU LỊCH bên trái. Vòng `d` dưới TIN NHẮN HỆ THỐNG (nét đôi) với TIN NHẮN SỰ KIỆN, TIN NHẮN AI (có dấu ∪), `gọi` định danh TIN NHẮN AI 1 : N LỆNH GỌI CÔNG CỤ. `đăng thành` CHUYẾN ĐI 1 : N CHUYẾN ĐI THAM KHẢO (nét đôi phía tham khảo).
- **Xóa:** `gửi` KHÁCH DU LỊCH–ĐỀ XUẤT ĐIỀU CHỈNH (hình thoi, hai cạnh, nhãn). `áp dụng hiện tại` không có trên trang 0 từ trước.
- **Bản số:** `đề xuất` PA 1 : N DXDC (trước ghi 1:1). `bắt đầu từ` CDTK 1 : N CHUYẾN ĐI (trước 1:1). Cả hai `gắn` (BÌNH CHỌN / LỰA CHỌN – ĐỐI TƯỢNG THAM CHIẾU) đổi phía ĐTTC từ 1 → N cho khớp trang 4 (N:N), ticket không nêu nhưng là lệch thật.

Khác với dự kiến:
- `import-diagram` mode add đổi id của ô, nên cạnh mới thêm bằng `add-edge`. Nhãn bản số của các quan hệ mới là ô text tự do (như ticket 01), không phải con của cạnh. Nhãn của các cạnh cũ được giữ, chỉ sửa chữ.

**Kết quả diff cuối** (script đọc XML: thực thể, quan hệ kèm thực thể hai đầu, nét đơn/đôi, quan hệ định danh, vòng chuyên biệt hóa): không còn khác biệt về thực thể, quan hệ hay chuyên biệt hóa giữa trang 0 và trang 1–8, không có cạnh hở đầu. Bản số so bằng hình học nên còn nhiễu ở phía trang chi tiết (nhãn gắn nhầm cạnh). Không còn chỗ nào trang chi tiết ghi một giá trị trái với trang 0. Các quan hệ mới hoặc bị sửa đã được đối chiếu bằng ảnh trang 1, 2, 4, 6.

Ngoài phạm vi, ghi lại: trang 1 có một nhóm cạnh "halfCircle" hở đầu (R8u-uC5C0wMy326qhZ5O-3/-5) quanh ô ellipse rỗng ẩn, sót từ thao tác cũ.
