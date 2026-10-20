# UC-03-0008: Xóa nhóm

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
    actor TN as Trưởng nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    TN->>UI: Chọn nhóm/hội thoại cần xóa và xác nhận
    UI->>API: Gửi yêu cầu xóa
    API->>DB: Kiểm tra người dùng là Trưởng nhóm
    alt Không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được xóa
    UI-->>TN: Hiển thị lý do từ chối
    else Là Trưởng nhóm
    API->>DB: Kiểm tra mục tiêu có gắn với chuyến đi không thể xóa
    alt Có gắn chuyến đi không thể xóa
    API-->>UI: Từ chối: hãy lưu trữ thay vì xóa
    UI-->>TN: Hiển thị gợi ý lưu trữ
    else Có thể xóa
    API->>DB: Gỡ mục tiêu khỏi danh sách của mọi thành viên
    API-->>UI: Xác nhận đã xóa
    UI-->>TN: Hiển thị kết quả
    end
    end
```
