# UC-03-0007: Lưu trữ nhóm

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

    TN->>UI: Chọn nhóm/hội thoại cần lưu trữ và xác nhận
    UI->>API: Gửi yêu cầu lưu trữ
    API->>DB: Kiểm tra người dùng là Trưởng nhóm
    alt Không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được lưu trữ
    UI-->>TN: Hiển thị lý do từ chối
    else Là Trưởng nhóm
    API->>DB: Chuyển nhóm/hội thoại sang chế độ chỉ đọc
    API->>DB: Đưa mục tiêu ra khỏi danh sách đang hoạt động của mọi thành viên
    API->>DB: Giữ nguyên dữ liệu để thành viên hiện hữu xem lại
    API-->>UI: Xác nhận đã lưu trữ
    UI-->>TN: Hiển thị xác nhận
    end
```
