# UC-07-0004: Xem chi tiết phương án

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

    KDL->>UI: Chọn một phương án để xem chi tiết
    UI->>API: Yêu cầu chi tiết phương án
    API->>DB: Đọc phương án theo từng ngày
    DB-->>API: Trả lịch trình từng ngày và tọa độ địa điểm
    API-->>UI: Trả chi tiết phương án
    UI-->>KDL: Hiển thị phương án theo từng ngày trên bản đồ
```
