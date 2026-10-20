# UC-01-0005: Đăng xuất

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

    KDL->>UI: Chọn đăng xuất
    UI->>API: Gửi yêu cầu đăng xuất
    API->>DB: Vô hiệu hóa phiên hiện tại
    DB-->>API: Xác nhận phiên đã kết thúc
    API-->>UI: Xác nhận đăng xuất
    UI->>UI: Xóa trạng thái phiên ở giao diện
    UI-->>KDL: Chuyển về trạng thái chưa đăng nhập
```
