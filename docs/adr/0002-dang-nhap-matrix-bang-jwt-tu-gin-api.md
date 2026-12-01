# Đăng nhập Matrix bằng JWT do Gin API ký

Trạng thái: chấp nhận (2026-11-05).

## Bối cảnh

Chat thời gian thực chạy trên Synapse. Ứng dụng web (Next.js) dùng matrix-js-sdk nên cần một phiên Matrix (user ID, device ID, access token) cho mỗi người dùng. Danh tính người dùng đã do Gin API quản lý: đăng nhập bằng mật khẩu, Google, và liên kết tài khoản.

## Quyết định

Gin API là hệ thống danh tính duy nhất. Synapse bật `jwt_config` và tin JWT do Gin API ký.

1. Ứng dụng web gọi `POST /api/v1/matrix/login-token`. Gin API trả về một JWT sống khoảng 60 giây (`sub` là localpart Matrix).
2. Ứng dụng web gọi `POST /_matrix/client/v3/login` với `type: org.matrix.login.jwt`, `device_id` đã lưu và `refresh_token: true`. Synapse trả về access token, refresh token và một device thật.
3. Ứng dụng web tự làm mới access token qua `POST /_matrix/client/v3/refresh` trước khi hết hạn (`refreshable_access_token_lifetime`). Nếu làm mới thất bại thì quay lại bước 1.
4. Gin API tạo người dùng Matrix và phòng bằng Synapse Admin API. Token quản trị không bao giờ ra trình duyệt.

## Phương án đã cân nhắc

- **Gin API dùng Admin API "login as user" rồi đưa token cho trình duyệt.** Không tạo device, token không hết hạn theo mặc định, không dùng được mã hóa đầu cuối. Chỉ hợp cho thao tác phía máy chủ.
- **SSO của Synapse (`oidc_providers` với Google).** Tạo hệ thống đăng nhập thứ hai, không khớp với đăng nhập bằng mật khẩu và liên kết tài khoản của Gin API.
- **Matrix Authentication Service (xác thực OIDC gốc).** Là hướng đi của Matrix, nhưng Gin API phải trở thành nhà cung cấp OIDC. Quá nặng cho dự án.

## Hệ quả

- Gin API và Synapse dùng chung khóa ký JWT (HS256), hoặc Gin giữ khóa riêng RS256 và Synapse giữ khóa công khai.
- matrix-js-sdk v45 chỉ tự làm mới token cho phiên OAuth gốc. Ứng dụng web phải tự viết vòng làm mới cho refresh token của Synapse (`src/shared/lib/matrix.ts`).
- Token chỉ nằm trong bộ nhớ. Tải lại trang thì đăng nhập Matrix lại qua bước 1, dùng lại `device_id` đã lưu.
- Nếu sau này chuyển sang Matrix Authentication Service thì thay bước 1–3; Synapse hỗ trợ chuyển đổi.
