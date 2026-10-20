# UC-07-0002: Giữ phương án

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
    participant Notif as Dịch vụ thông báo

    KDL->>UI: Chọn phương án muốn giữ và xác nhận
    UI->>API: Gửi yêu cầu giữ phương án
    API->>DB: Lưu phương án vào hội thoại với chủ sở hữu là người giữ
    DB-->>API: Xác nhận đã lưu
    API->>Notif: Đăng tin nhắn hệ thống một phương án từ người giữ đã được lưu
    API-->>UI: Xác nhận đã giữ phương án
    UI-->>KDL: Hiển thị phương án trong danh sách đã giữ
    API->>DB: Giữ phương án không biến nó thành lịch đang có hiệu lực
```
