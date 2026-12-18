# Dùng Harness (Pi) và bộ điều phối TypeScript để gọi mô hình ngôn ngữ

Trạng thái: chấp nhận (2026-10-22).

## Bối cảnh

HarmoTrek dùng mô hình ngôn ngữ cho ba việc: trích xuất ràng buộc từ yêu cầu của thành viên, tóm tắt đánh giá và diễn giải thay đổi. Backend gồm Gin API (Go) và Rust worker. Cách đơn giản nhất là Gin API gọi API của nhà cung cấp LLM trực tiếp bằng Go.

## Quyết định

Thêm một tiến trình riêng, bộ điều phối, viết bằng TypeScript. Harness là Pi 1.10.0; với mỗi run, bộ điều phối khởi động một tiến trình Pi ở chế độ RPC với `--no-session`. Vì OpenShell không có ingress vào sandbox, bộ điều phối chủ động claim run và đăng lô sự kiện AG-UI lên Gin API bằng HTTP; Gin API không gọi vào bộ điều phối và chuyển sự kiện tới trình duyệt bằng SSE. Mọi tác động của Harness lên hệ thống đi qua tool của Pi. Mỗi tool gọi vào Gin API bằng token có phạm vi hẹp. Bộ điều phối và Harness chạy trong sandbox OpenShell và chỉ kết nối tới nhà cung cấp LLM và Gin API.

Backend vì vậy dùng ba ngôn ngữ: Go, Rust và TypeScript. Lý do chọn TypeScript: Pi viết bằng TypeScript.

## Phương án đã cân nhắc

- **Gin API gọi API nhà cung cấp trực tiếp bằng Go.** Ít thành phần hơn và hai ngôn ngữ. Gin API phải tự viết vòng lặp gọi tool, quản lý ngữ cảnh, thử lại khi lỗi và xử lý API riêng của từng nhà cung cấp. Không có sandbox.
- **Dify (1.19.0).** Dify chỉ thay được Harness: nhóm, hội thoại, bộ giải và sổ chi tiêu không dùng mô hình, nên dù dùng Dify từ đầu vẫn cần Gin API, Synapse, PostgreSQL và Rust worker. Có sẵn vòng lặp agent và xử lý lỗi. Dify là ứng dụng hoàn chỉnh, có người dùng, bộ nhớ hội thoại, cơ sở dữ liệu và giao diện quản trị riêng; cấu hình mặc định chạy 16 dịch vụ. HarmoTrek đã có các phần này ở Gin API, Synapse và PostgreSQL, nên dùng Dify là chạy hai ứng dụng song song. Tool của Dify chỉ gọi được Gin API sau khi mở SSRF proxy cho địa chỉ nội bộ. Logic AI nằm trong cơ sở dữ liệu của Dify, không nằm trong Git. Ba việc AI của HarmoTrek không dùng RAG hay workflow trực quan, hai tính năng chính của Dify.

## Hệ quả

- Thêm một tiến trình phải vận hành, và thêm một ngôn ngữ.
- Pi không hỗ trợ AG-UI sẵn. Nhóm tự viết lớp chuyển sự kiện Pi thành sự kiện AG-UI.
- Tài liệu Pi không cam kết về độ ổn định. Pi ở phiên bản 1.7.0 và OpenShell ở phiên bản 0.1.11 (dưới 1.0). Cả hai được ghim phiên bản; 0.1.5 không có image gateway được công bố, nên 0.1.11 được chấp nhận.
- Bộ điều phối claim bằng `HARNESS_SERVICE_TOKEN`, còn events/status chỉ dùng token của đúng run. Token dịch vụ không thể đăng events hay gọi tool, token run không thể claim.
- Quyết định transport được bổ sung 2026-12-04 do giới hạn không thể kết nối vào sandbox; cách chọn TypeScript và Pi không đổi.
- Chưa có bằng chứng so sánh trực tiếp với gọi API thuần. Nhóm đo bằng thí nghiệm ở Bảng "Các đại lượng đo" trong báo cáo (chi phí phát triển, độ ổn định khi gây lỗi, số token). Nếu kết quả cho thấy Harness không có lợi thế, xem lại quyết định này.
