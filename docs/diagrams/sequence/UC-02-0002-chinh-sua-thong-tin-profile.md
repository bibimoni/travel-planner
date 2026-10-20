# UC-02-0002: Chỉnh sửa thông tin profile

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

    KDL->>UI: Mở chỉnh sửa thông tin profile
    KDL->>UI: Sửa tên hoặc số điện thoại
    UI->>API: Gửi thay đổi
    API->>API: Kiểm tra thông tin hợp lệ
    alt Thông tin không hợp lệ
    API-->>UI: Báo lỗi trường nhập
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Thông tin hợp lệ
    API->>DB: Lưu thông tin profile
    DB-->>API: Xác nhận đã lưu
    API-->>UI: Trả thông tin đã cập nhật
    UI-->>KDL: Hiển thị thông tin đã cập nhật
    end
```
