# UC-05-0006: Đọc lịch sử hội thoại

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

    KDL->>UI: Mở lịch sử hội thoại
    UI->>API: Yêu cầu lịch sử hội thoại
    API->>DB: Kiểm tra thành viên có quyền đọc
    alt Không có quyền đọc
    API-->>UI: Từ chối truy cập
    UI-->>KDL: Hiển thị lỗi truy cập
    else Có quyền đọc
    API->>DB: Đọc tin nhắn nhóm và kết quả đã công bố
    DB-->>API: Trả lịch sử hội thoại
    API->>API: Lọc nội dung riêng tư để chỉ hiển thị cho chính chủ nhân
    API-->>UI: Trả lịch sử hợp lệ
    UI-->>KDL: Hiển thị lịch sử hội thoại
    end
```
