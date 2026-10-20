# UC-05-0017: Trả lời tin nhắn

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
    participant DB as Cơ sở dữ liệu
    participant Notif as Dịch vụ thông báo

    KDL->>UI: Chọn tin nhắn cần trả lời và soạn nội dung
    UI->>API: Gửi trả lời
    API->>DB: Kiểm tra tin nhắn gốc chưa bị xóa
    alt Tin nhắn gốc đã bị xóa
    API-->>UI: Từ chối: không thể trả lời tin nhắn đã bị xóa
    UI-->>KDL: Hiển thị lý do
    else Tin nhắn gốc chưa bị xóa
    API->>DB: Đăng trả lời kèm trích dẫn tin nhắn gốc
    API->>Notif: Thông báo cho tác giả tin nhắn gốc
    API-->>UI: Xác nhận đã trả lời
    UI-->>KDL: Hiển thị tin nhắn trả lời
    end
```
