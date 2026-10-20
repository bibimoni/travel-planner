# UC-05-0002: Tạo hội thoại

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

    KDL->>UI: Mở biểu mẫu tạo hội thoại và nhập metadata
    opt Muốn mời thành viên ngay
    KDL->>UI: Thực hiện bước mời người dùng
    UI-->>KDL: Đã chọn người được mời
    end
    UI->>API: Gửi yêu cầu tạo hội thoại
    API->>API: Kiểm tra metadata hợp lệ
    alt Metadata không hợp lệ
    API-->>UI: Báo lỗi metadata
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Metadata hợp lệ
    API->>DB: Tạo hội thoại
    API->>DB: Gán người tạo làm Trưởng nhóm
    opt Có người được mời
    API->>DB: Tạo lời mời cho những người đã chọn
    end
    API-->>UI: Trả hội thoại mới
    UI-->>KDL: Mở hội thoại mới
    end
```
