# UC-04-0001: Mời người dùng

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
    participant Notif as Dịch vụ thông báo

    PN->>UI: Chọn nhóm/hội thoại cần mời
    alt Chọn từ nhóm
    PN->>UI: Chọn người từ nhóm và bỏ tích người không muốn mời
    else Tìm kiếm
    PN->>UI: Tìm kiếm người dùng
    end
    UI->>API: Gửi danh sách người được mời
    API->>DB: Kiểm tra tài khoản, tư cách thành viên và giới hạn thành viên
    alt Có người không hợp lệ
    API-->>UI: Báo lỗi cho từng người không hợp lệ
    UI-->>PN: Hiển thị lỗi
    else Mọi người hợp lệ
    API->>DB: Kiểm tra lời mời trùng đang chờ cho cùng người và mục tiêu
    alt Đã có lời mời đang chờ
    API-->>UI: Báo lỗi lời mời trùng đang chờ xử lý
    UI-->>PN: Hiển thị lỗi
    else Chưa có lời mời trùng
    API->>DB: Tạo lời mời
    API->>Notif: Gửi thông báo hoặc email mời
    API-->>UI: Xác nhận đã gửi lời mời
    UI-->>PN: Hiển thị kết quả
    end
    end
```
