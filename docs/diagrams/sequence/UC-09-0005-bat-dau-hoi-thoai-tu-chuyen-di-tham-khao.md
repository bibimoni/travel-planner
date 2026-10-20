# UC-09-0005: Bắt đầu hội thoại từ chuyến đi tham khảo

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

    KDL->>UI: Chọn chuyến đi tham khảo để lập kế hoạch
    UI->>API: Gửi yêu cầu bắt đầu hội thoại từ chuyến đi tham khảo
    API->>DB: Tạo hội thoại mới
    API->>DB: Nạp hành trình tham khảo làm điểm khởi đầu lập kế hoạch
    API->>DB: Gán người tạo làm Trưởng nhóm
    DB-->>API: Xác nhận hội thoại và vai trò
    API-->>UI: Trả hội thoại mới
    UI-->>KDL: Mở hội thoại với hành trình tham khảo làm điểm khởi đầu
```
