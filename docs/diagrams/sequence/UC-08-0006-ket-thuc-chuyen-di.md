# UC-08-0006: Kết thúc chuyến đi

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
    participant Notif as Dịch vụ thông báo

    TN->>UI: Chọn kết thúc chuyến đi đang diễn ra và xác nhận
    UI->>API: Gửi yêu cầu kết thúc
    API->>DB: Kiểm tra người dùng là Trưởng nhóm
    alt Không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được kết thúc
    UI-->>TN: Hiển thị lý do
    else Là Trưởng nhóm
    API->>DB: Chuyển chuyến đi sang trạng thái đã kết thúc
    API->>DB: Dừng theo dõi chuyến đi
    API->>Notif: Thông báo kết thúc cho các thành viên
    API-->>UI: Xác nhận đã kết thúc
    UI-->>TN: Hiển thị trạng thái đã kết thúc
    end
```
