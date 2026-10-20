# UC-09-0004: Xem chuyến đi tham khảo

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

    KDL->>UI: Mở mục khám phá chuyến đi tham khảo
    UI->>API: Yêu cầu danh sách chuyến đi tham khảo
    API->>DB: Đọc các chuyến đi tham khảo công khai
    DB-->>API: Trả danh sách
    API-->>UI: Trả danh sách
    KDL->>UI: Duyệt và chọn một chuyến đi tham khảo
    UI->>API: Yêu cầu chi tiết chuyến đi tham khảo
    API->>DB: Đọc địa điểm, thứ tự và thời gian của chuyến đi tham khảo
    API-->>UI: Trả chi tiết công khai
    UI-->>KDL: Hiển thị hành trình tham khảo
```
