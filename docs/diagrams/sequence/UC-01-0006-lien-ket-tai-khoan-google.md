# UC-01-0006: Liên kết tài khoản Google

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
    actor KDL as Khách du lịch
    participant Google as Google
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Chọn liên kết tài khoản Google
    UI->>Google: Chuyển hướng xác thực Google
    alt Người dùng hủy hoặc Google lỗi
    Google-->>UI: Xác thực không hoàn tất
    UI-->>KDL: Kết thúc luồng liên kết
    else Xác thực Google thành công
    Google-->>UI: Trả định danh Google
    UI->>API: Gửi định danh Google
    API->>DB: Kiểm tra email Google có thuộc tài khoản ứng dụng khác
    alt Email thuộc tài khoản khác
    API-->>UI: Từ chối và báo email đã thuộc tài khoản khác
    UI-->>KDL: Hiển thị lỗi
    else Email không thuộc tài khoản khác
    API->>DB: Liên kết Google với tài khoản đang đăng nhập
    DB-->>API: Xác nhận đã liên kết
    API-->>UI: Xác nhận liên kết thành công
    UI-->>KDL: Hiển thị trạng thái đã liên kết
    end
    end
```
