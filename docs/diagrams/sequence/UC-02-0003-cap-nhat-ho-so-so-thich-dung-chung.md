# UC-02-0003: Cập nhật hồ sơ sở thích dùng chung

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

    KDL->>UI: Mở hồ sơ sở thích dùng chung
    KDL->>UI: Sửa các trường sở thích
    UI->>API: Gửi cập nhật hồ sơ
    API->>DB: Lưu hồ sơ sở thích dùng chung
    DB-->>API: Xác nhận đã lưu
    API->>DB: Giữ nguyên yêu cầu cá nhân đã xác nhận của các hội thoại hiện có
    API-->>UI: Xác nhận đã cập nhật
    UI-->>KDL: Hiển thị xác nhận
```
