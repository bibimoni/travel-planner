# UC-01-0007: Hủy liên kết tài khoản Google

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
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Chọn hủy liên kết tài khoản Google
    UI->>API: Gửi yêu cầu hủy liên kết
    API->>DB: Kiểm tra tài khoản còn cách đăng nhập khác
    alt Không còn cách đăng nhập nào
    API-->>UI: Từ chối: sẽ không còn cách đăng nhập
    UI-->>KDL: Hiển thị lý do từ chối
    else Còn cách đăng nhập khác
    API->>DB: Hủy liên kết Google
    DB-->>API: Xác nhận đã hủy liên kết
    API-->>UI: Xác nhận hủy liên kết thành công
    UI-->>KDL: Hiển thị trạng thái đã hủy
    end
```
