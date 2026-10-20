# UC-10-0004: Gỡ chuyến đi tham khảo vi phạm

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
    actor QTV as Quản trị viên
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    QTV->>UI: Chọn chuyến đi tham khảo vi phạm quy định và xác nhận gỡ
    UI->>API: Gửi yêu cầu gỡ
    API->>DB: Gỡ chuyến đi tham khảo khỏi mục cộng đồng
    API->>DB: Ghi nhận hành động quản trị
    API-->>UI: Xác nhận đã gỡ
    UI-->>QTV: Hiển thị kết quả
```
