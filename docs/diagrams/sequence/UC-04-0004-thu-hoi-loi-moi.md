# UC-04-0004: Thu hồi lời mời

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

    PN->>UI: Chọn lời mời đang chờ cần thu hồi và xác nhận
    UI->>API: Gửi yêu cầu thu hồi
    API->>DB: Kiểm tra lời mời vẫn đang chờ
    alt Đã chấp nhận hoặc hết hạn
    API-->>UI: Báo lỗi: không thể thu hồi lời mời này
    UI-->>PN: Hiển thị lý do
    else Vẫn đang chờ
    API->>DB: Đánh dấu lời mời đã thu hồi
    API->>DB: Vô hiệu hóa liên kết/QR và quyền trở thành thành viên
    API-->>UI: Xác nhận đã thu hồi
    UI-->>PN: Hiển thị kết quả
    end
```
