# UC-01-0001: Đăng ký tài khoản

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
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    Khach->>UI: Nhập email và mật khẩu
    UI->>API: Gửi yêu cầu đăng ký
    API->>DB: Kiểm tra email đã có tài khoản
    alt Email đã tồn tại
    DB-->>API: Email đã tồn tại
    API-->>UI: Báo lỗi email đã đăng ký
    UI-->>Khach: Hiển thị lỗi và yêu cầu nhập lại
    else Email chưa tồn tại
    API->>API: Kiểm tra mật khẩu đạt yêu cầu
    alt Mật khẩu không hợp lệ
    API-->>UI: Báo lỗi mật khẩu không đạt yêu cầu
    UI-->>Khach: Hiển thị lỗi và yêu cầu nhập lại
    else Mật khẩu hợp lệ
    API->>DB: Tạo tài khoản và phiên đăng nhập
    DB-->>API: Xác nhận tạo tài khoản
    API-->>UI: Trả về phiên đăng nhập
    opt Bắt đầu từ lời mời
    UI-->>Khach: Quay lại context lời mời
    end
    UI-->>Khach: Mở màn hình chính
    end
    end
```
