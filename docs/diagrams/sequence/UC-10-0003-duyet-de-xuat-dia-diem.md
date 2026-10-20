# UC-10-0003: Duyệt đề xuất địa điểm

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
    actor QTV as Quản trị viên
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu
    participant Notif as Dịch vụ thông báo

    QTV->>UI: Chọn đề xuất địa điểm cần xử lý
    UI->>API: Yêu cầu chi tiết đề xuất
    API->>DB: Đọc đề xuất địa điểm
    API-->>UI: Trả chi tiết đề xuất
    QTV->>UI: Đưa ra quyết định duyệt hoặc từ chối
    UI->>API: Gửi quyết định
    alt Duyệt
    API->>DB: Thêm địa điểm đã xác minh vào dữ liệu hệ thống
    else Từ chối
    API->>DB: Đánh dấu đề xuất bị từ chối
    end
    API->>Notif: Thông báo người đề xuất kết quả duyệt
    API-->>UI: Xác nhận đã xử lý
    UI-->>QTV: Hiển thị kết quả xử lý
```
