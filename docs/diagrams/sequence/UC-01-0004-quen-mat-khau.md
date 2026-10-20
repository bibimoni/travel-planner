# UC-01-0004: Quên mật khẩu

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
    participant Notif as Dịch vụ thông báo

    Khach->>UI: Nhập email đã đăng ký
    UI->>API: Gửi yêu cầu đặt lại mật khẩu
    API->>DB: Tạo mã đặt lại mật khẩu
    API->>Notif: Gửi email đặt lại mật khẩu
    Notif-->>API: Đã gửi email
    API-->>UI: Phản hồi không tiết lộ email có tồn tại hay không
    UI-->>Khach: Thông báo kiểm tra email
    Khach->>UI: Mở liên kết trong email
    UI->>API: Gửi mã từ liên kết
    API->>DB: Kiểm tra liên kết còn hiệu lực và chưa dùng
    alt Liên kết hết hạn hoặc đã dùng
    API-->>UI: Báo liên kết không hợp lệ
    UI-->>Khach: Hiển thị lỗi
    else Liên kết hợp lệ
    Khach->>UI: Nhập và xác nhận mật khẩu mới
    UI->>API: Gửi mật khẩu mới
    API->>API: Kiểm tra mật khẩu mới hợp lệ
    alt Mật khẩu không hợp lệ
    API-->>UI: Báo lỗi mật khẩu
    UI-->>Khach: Hiển thị lỗi và yêu cầu nhập lại
    else Mật khẩu hợp lệ
    API->>DB: Cập nhật mật khẩu mới
    DB-->>API: Xác nhận cập nhật
    API-->>UI: Xác nhận đặt lại thành công
    end
    end
```
