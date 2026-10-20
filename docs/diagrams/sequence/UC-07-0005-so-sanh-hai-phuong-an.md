# UC-07-0005: So sánh hai phương án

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

    KDL->>UI: Chọn hai phương án để so sánh
    UI->>API: Yêu cầu so sánh hai phương án
    API->>DB: Đọc hai phương án
    DB-->>API: Trả dữ liệu hai phương án
    API->>API: So sánh địa điểm, thời gian, chi phí dự kiến, mức đáp ứng trong phạm vi chia sẻ
    API-->>UI: Trả kết quả so sánh
    UI-->>KDL: Hiển thị hai phương án song song theo từng ngày
```
