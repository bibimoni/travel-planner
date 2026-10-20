# UC-05-0001: Bắt đầu hội thoại nhanh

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

    KDL->>UI: Nhập nội dung vào thanh tìm kiếm
    UI->>API: Gửi yêu cầu bắt đầu hội thoại nhanh
    API->>DB: Tạo hội thoại ngay lập tức
    API->>DB: Gán người tạo làm Trưởng nhóm
    DB-->>API: Xác nhận hội thoại và vai trò
    API-->>UI: Trả hội thoại mới
    UI-->>KDL: Mở hội thoại để trao đổi
    API->>DB: Giữ metadata và lời mời để bổ sung sau
```
