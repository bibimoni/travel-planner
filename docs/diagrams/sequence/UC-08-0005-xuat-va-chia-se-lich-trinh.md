# UC-08-0005: Xuất và chia sẻ lịch trình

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

    KDL->>UI: Chọn xuất hoặc chia sẻ lịch trình
    KDL->>UI: Chọn định dạng iCalendar
    UI->>API: Yêu cầu xuất iCalendar
    API->>DB: Đọc lịch trình đã chốt
    DB-->>API: Trả lịch trình
    API->>API: Tạo bản xuất iCalendar
    API-->>UI: Trả tệp iCalendar
    UI-->>KDL: Cung cấp tệp để lưu hoặc chia sẻ
```
