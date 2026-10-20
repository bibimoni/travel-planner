# UC-08-0003: Gửi đề xuất điều chỉnh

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
    participant AI as "Dịch vụ AI"
    participant Solver as "Bộ giải"
    participant Checker as "Bộ kiểm độc lập"
    participant DB as Cơ sở dữ liệu
    participant Notif as Dịch vụ thông báo

    KDL->>UI: Gửi đề xuất điều chỉnh qua yêu cầu hệ thống
    UI->>API: Gửi đề xuất điều chỉnh
    API->>AI: Xác định phạm vi ảnh hưởng của điều chỉnh
    AI-->>API: Trả phạm vi ảnh hưởng
    API->>Solver: Lập phương án điều chỉnh cho phần chuyến còn lại
    Solver-->>API: Trả phương án điều chỉnh
    API->>Checker: Kiểm tra độc lập phương án điều chỉnh
    Checker-->>API: Trả kết quả kiểm tra
    API->>DB: Lưu đề xuất điều chỉnh đã kiểm tra
    API->>Notif: Đăng đề xuất thành tin nhắn hệ thống cho cả nhóm kèm nút cho Trưởng nhóm
    API-->>UI: Xác nhận đề xuất đã công bố
    UI-->>KDL: Hiển thị đề xuất cho cả nhóm
    API->>DB: Giữ lịch đang có hiệu lực không tự thay đổi
```
