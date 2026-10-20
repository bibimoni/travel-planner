# UC-03-0005: Loại thành viên khỏi nhóm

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
    actor PN as Phó nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    PN->>UI: Chọn thành viên cần loại và xác nhận
    UI->>API: Gửi yêu cầu loại thành viên
    API->>DB: Kiểm tra người bị loại có phải Phó nhóm hoặc Trưởng nhóm
    alt Người bị loại là Phó nhóm hoặc Trưởng nhóm
    API-->>UI: Từ chối: Phó nhóm không loại Phó nhóm khác hoặc Trưởng nhóm
    UI-->>PN: Hiển thị lý do từ chối
    else Người bị loại là thành viên thường
    API->>DB: Loại thành viên khỏi nhóm/hội thoại
    API->>DB: Đánh dấu đầu vào chung bị ảnh hưởng để nhóm rà soát
    API->>DB: Giữ nguyên lịch trình đang có hiệu lực
    API-->>UI: Xác nhận đã loại
    UI-->>PN: Hiển thị kết quả
    end
```
