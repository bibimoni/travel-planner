# UC-01-0003: Đăng nhập bằng Google

```mermaid
---
config:
  theme: redux
  look: classic
  fontFamily: '''Open Sans Variable'', sans-serif'
  themeVariables:
    fontFamily: '''Open Sans Variable'', sans-serif'
---
sequenceDiagram
    actor Khach as Khách
    participant Google as Google
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    Khach->>UI: Chọn đăng nhập bằng Google
    UI->>Google: Chuyển hướng xác thực Google
    alt Người dùng hủy hoặc Google lỗi
    Google-->>UI: Xác thực không hoàn tất
    UI-->>Khach: Kết thúc luồng đăng nhập Google
    else Xác thực Google thành công
    Google-->>UI: Trả định danh Google
    UI->>API: Gửi định danh Google
    API->>DB: Tra cứu email Google trong tài khoản ứng dụng
    alt Email Google chưa có tài khoản
    API->>DB: Tạo tài khoản mới gắn với Google
    else Email Google đã có tài khoản
    API->>DB: Liên kết Google với tài khoản hiện có nếu chưa liên kết
    end
    API->>DB: Tạo phiên đăng nhập
    API-->>UI: Trả về phiên đăng nhập
    opt Có original context cần quay lại
    UI-->>Khach: Trả về original context
    end
    UI-->>Khach: Mở màn hình chính
    end
```
