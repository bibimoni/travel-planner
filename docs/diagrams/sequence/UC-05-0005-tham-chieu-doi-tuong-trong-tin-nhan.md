# UC-05-0005: Tham chiếu đối tượng trong tin nhắn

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

    KDL->>UI: Trong khi soạn tin nhắn, thêm tham chiếu @người, !phương án hoặc #địa điểm
    UI->>API: Yêu cầu kiểm tra đối tượng tham chiếu
    API->>DB: Kiểm tra đối tượng tham chiếu tồn tại
    alt Đối tượng không tồn tại
    API-->>UI: Báo lỗi tham chiếu không hợp lệ
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa tham chiếu
    else Đối tượng tồn tại
    API-->>UI: Trả tham chiếu hợp lệ
    UI->>API: Gắn tham chiếu vào tin nhắn
    API->>DB: Đăng tin nhắn có tham chiếu lên hội thoại
    API-->>UI: Xác nhận gửi thành công
    UI-->>KDL: Hiển thị tin nhắn với tham chiếu
    end
```
