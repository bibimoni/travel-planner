# UC-05-0014: Xem thông báo trong ứng dụng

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

    KDL->>UI: Mở danh sách thông báo trong ứng dụng
    UI->>API: Yêu cầu danh sách thông báo
    API->>DB: Đọc thông báo của người dùng
    DB-->>API: Trả danh sách thông báo
    API-->>UI: Trả danh sách
    KDL->>UI: Chọn một thông báo
    UI->>API: Yêu cầu nội dung thông báo
    API->>DB: Đọc nội dung thông báo và đánh dấu đã đọc
    API-->>UI: Trả nội dung thông báo
    UI-->>KDL: Hiển thị nội dung lời mời, kết quả hoặc nhắc nhở
```
