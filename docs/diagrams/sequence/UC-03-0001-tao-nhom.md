# UC-03-0001: Tạo nhóm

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

    KDL->>UI: Chọn tạo nhóm và nhập tên, mô tả
    UI->>API: Gửi yêu cầu tạo nhóm
    API->>API: Kiểm tra thông tin hợp lệ
    alt Thông tin không hợp lệ
    API-->>UI: Báo lỗi trường nhập
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Thông tin hợp lệ
    API->>DB: Tạo nhóm mới
    API->>DB: Gán người tạo làm Trưởng nhóm
    DB-->>API: Xác nhận nhóm và vai trò
    API-->>UI: Trả nhóm mới
    UI-->>KDL: Mở nhóm mới
    end
```
