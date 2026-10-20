# UC-05-0015: Chỉnh sửa tin nhắn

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

    KDL->>UI: Chọn tin nhắn của mình để chỉnh sửa và sửa nội dung
    UI->>API: Gửi bản chỉnh sửa
    API->>DB: Kiểm tra người dùng là tác giả và tin nhắn không phải của hệ thống/riêng tư
    alt Không có quyền chỉnh sửa
    API-->>UI: Từ chối: không có quyền chỉnh sửa
    UI-->>KDL: Hiển thị lý do
    else Có quyền chỉnh sửa
    API->>DB: Lưu nội dung mới
    API->>DB: Đánh dấu tin nhắn đã chỉnh sửa
    API-->>UI: Xác nhận đã chỉnh sửa
    UI-->>KDL: Hiển thị tin nhắn đã chỉnh sửa
    end
```
