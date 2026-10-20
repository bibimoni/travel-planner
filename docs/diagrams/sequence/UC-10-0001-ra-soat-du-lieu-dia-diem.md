# UC-10-0001: Rà soát dữ liệu địa điểm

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

    QTV->>UI: Mở danh sách dữ liệu địa điểm
    UI->>API: Yêu cầu danh sách địa điểm
    API->>DB: Đọc dữ liệu địa điểm theo mức tin cậy/trạng thái
    DB-->>API: Trả danh sách
    API-->>UI: Trả danh sách
    QTV->>UI: Lọc theo mức tin cậy/trạng thái và rà soát từng địa điểm
    UI->>API: Yêu cầu chi tiết từng địa điểm
    API->>DB: Đọc nguồn, mức tin cậy và trạng thái từng trường
    API-->>UI: Trả chi tiết
    UI-->>QTV: Hiển thị thông tin và cho phép cập nhật trạng thái đánh dấu chỗ cần sửa
```
