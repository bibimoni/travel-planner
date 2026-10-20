# UC-06-0002: Xem chi tiết địa điểm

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

    KDL->>UI: Chọn một địa điểm để xem chi tiết
    UI->>API: Yêu cầu chi tiết địa điểm
    API->>DB: Đọc dữ liệu địa điểm
    DB-->>API: Trả vị trí, giờ hoạt động, chi phí, liên hệ, đánh giá và mức tin cậy
    API->>API: Ghi rõ trường thiếu hoặc chưa xác minh
    API-->>UI: Trả chi tiết địa điểm
    UI-->>KDL: Hiển thị chi tiết và trạng thái xác minh
```
