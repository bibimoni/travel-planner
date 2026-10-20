# UC-03-0002: Chỉnh sửa thông tin nhóm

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

    TN->>UI: Chọn nhóm hoặc hội thoại cần chỉnh sửa
    TN->>UI: Sửa tên hoặc mô tả
    UI->>API: Gửi thay đổi
    API->>DB: Kiểm tra vai trò Trưởng nhóm với mục tiêu
    alt Người dùng không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được chỉnh sửa
    UI-->>TN: Hiển thị lý do từ chối
    else Người dùng là Trưởng nhóm
    API->>DB: Lưu thông tin mới
    DB-->>API: Xác nhận đã lưu
    API-->>UI: Trả thông tin đã cập nhật
    UI-->>TN: Hiển thị cho mọi thành viên, không đổi thành viên, yêu cầu hay lịch trình
    end
```
