# UC-05-0004: Gửi tin nhắn cho hội thoại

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

    KDL->>UI: Soạn tin nhắn cho hội thoại
    UI->>API: Gửi tin nhắn
    API->>DB: Kiểm tra người dùng là thành viên của hội thoại
    alt Không phải thành viên
    API-->>UI: Từ chối gửi
    UI-->>KDL: Hiển thị lỗi
    else Là thành viên
    API->>DB: Đăng tin nhắn lên hội thoại chung
    DB-->>API: Xác nhận tin nhắn đã đăng
    API->>DB: Giữ nguyên yêu cầu và không kích hoạt bộ giải
    API-->>UI: Xác nhận gửi thành công
    UI-->>KDL: Hiển thị tin nhắn trong hội thoại
    end
```
