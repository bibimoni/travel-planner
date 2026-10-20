# UC-03-0006: Chuyển vai trò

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
    actor TN as Trưởng nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    TN->>UI: Chọn thành viên và vai trò mới
    UI->>API: Gửi thay đổi vai trò
    API->>DB: Kiểm tra thay đổi có giữ đúng một Trưởng nhóm
    alt Không giữ đúng một Trưởng nhóm
    API-->>UI: Từ chối: nhóm phải luôn có đúng một Trưởng nhóm
    UI-->>TN: Hiển thị lý do từ chối
    else Thay đổi hợp lệ
    API->>DB: Cập nhật vai trò của thành viên
    DB-->>API: Xác nhận đã cập nhật
    API->>DB: Giữ nguyên yêu cầu cá nhân của từng thành viên
    API-->>UI: Xác nhận đổi vai trò
    UI-->>TN: Hiển thị vai trò đã cập nhật
    end
```
