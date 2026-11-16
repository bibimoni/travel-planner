# Dùng Harness TypeScript (Pi) để gọi mô hình ngôn ngữ

Trạng thái: chấp nhận (2026-10-22).

## Bối cảnh

HarmoTrek dùng mô hình ngôn ngữ cho ba việc: trích xuất ràng buộc từ yêu cầu của thành viên, tóm tắt đánh giá và diễn giải thay đổi. Backend gồm Gin API (Go) và Rust worker. Cách đơn giản nhất là Gin API gọi API của nhà cung cấp LLM trực tiếp bằng Go.

## Quyết định

Thêm một tiến trình riêng, Harness, viết bằng TypeScript trên Pi. Gin API gọi Harness qua HTTP và nhận kết quả theo luồng SSE. Mọi tác động của Harness lên hệ thống đi qua tool của Pi. Mỗi tool gọi vào Gin API bằng token có phạm vi hẹp. Harness chạy trong sandbox OpenShell và chỉ kết nối tới nhà cung cấp LLM và Gin API.

Backend vì vậy dùng ba ngôn ngữ: Go, Rust và TypeScript. Lý do chọn TypeScript: Pi viết bằng TypeScript.

## Phương án đã cân nhắc

- **Gin API gọi API nhà cung cấp trực tiếp bằng Go.** Ít thành phần hơn và hai ngôn ngữ. Gin API phải tự viết vòng lặp gọi tool, quản lý ngữ cảnh, thử lại khi lỗi và xử lý API riêng của từng nhà cung cấp. Không có sandbox.

## Hệ quả

- Thêm một tiến trình phải vận hành, và thêm một ngôn ngữ.
- Pi không hỗ trợ AG-UI sẵn. Nhóm tự viết lớp chuyển sự kiện Pi thành sự kiện AG-UI.
- Tài liệu Pi không cam kết về độ ổn định. Pi ở phiên bản 1.3.0 và OpenShell ở phiên bản 0.1.5 (dưới 1.0). Cả hai cần được ghim phiên bản.
- Chưa có bằng chứng so sánh trực tiếp với gọi API thuần. Nhóm đo bằng thí nghiệm ở Bảng "Các đại lượng đo" trong báo cáo (chi phí phát triển, độ ổn định khi gây lỗi, số token). Nếu kết quả cho thấy Harness không có lợi thế, xem lại quyết định này.
