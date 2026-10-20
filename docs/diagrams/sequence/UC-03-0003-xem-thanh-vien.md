# UC-03-0003: Xem thành viên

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

    KDL->>UI: Mở danh sách thành viên của nhóm/hội thoại
    UI->>API: Yêu cầu danh sách thành viên
    API->>DB: Kiểm tra người dùng là thành viên
    alt Không phải thành viên
    API-->>UI: Từ chối truy cập
    UI-->>KDL: Hiển thị lỗi truy cập
    else Là thành viên
    API->>DB: Đọc danh sách thành viên và vai trò
    DB-->>API: Trả danh sách
    API-->>UI: Trả danh sách thành viên và vai trò
    UI-->>KDL: Hiển thị thêm các trường chủ sở hữu chọn chia sẻ nếu có
    end
```
