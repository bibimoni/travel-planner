# UC-05-0018: Đính kèm tệp vào tin nhắn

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

    KDL->>UI: Chọn tệp ảnh/tài liệu để đính kèm vào tin nhắn
    UI->>API: Gửi tệp đính kèm
    API->>API: Kiểm tra loại tệp được phép
    alt Loại tệp không được phép
    API-->>UI: Từ chối: loại tệp không được phép
    UI-->>KDL: Hiển thị lý do
    else Loại tệp được phép
    API->>API: Kiểm tra kích thước trong giới hạn cấu hình
    alt Tệp quá lớn
    API-->>UI: Từ chối: tệp quá lớn
    UI-->>KDL: Hiển thị lý do
    else Tệp hợp lệ
    API->>DB: Lưu tệp và gắn vào tin nhắn
    API->>DB: Đăng tin nhắn có tệp đính kèm lên hội thoại
    API-->>UI: Xác nhận gửi thành công
    UI-->>KDL: Hiển thị tin nhắn với tệp đính kèm
    end
    end
```
