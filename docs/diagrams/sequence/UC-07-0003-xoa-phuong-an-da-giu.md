# UC-07-0003: Xóa phương án đã giữ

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
    actor ACTOR as "Khách du lịch / Phó nhóm"
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    ACTOR->>UI: Chọn phương án đã giữ cần xóa và xác nhận
    UI->>API: Gửi yêu cầu xóa
    API->>DB: Kiểm tra quyền xóa theo chủ sở hữu hoặc vai trò Phó nhóm/Trưởng nhóm
    alt Không có quyền xóa
    API-->>UI: Từ chối xóa
    UI-->>ACTOR: Hiển thị lý do
    else Có quyền xóa
    API->>DB: Xóa phương án khỏi danh sách đã giữ
    API-->>UI: Xác nhận đã xóa
    UI-->>ACTOR: Hiển thị kết quả
    end
```
