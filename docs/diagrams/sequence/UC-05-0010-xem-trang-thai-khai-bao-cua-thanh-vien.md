# UC-05-0010: Xem trạng thái khai báo của thành viên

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

    KDL->>UI: Xem trạng thái khai báo của thành viên trong UI hoặc hỏi hệ thống
    UI->>API: Yêu cầu trạng thái khai báo
    API->>DB: Đọc trạng thái khai báo của từng thành viên
    DB-->>API: Trả trạng thái
    API->>API: Lọc chỉ các trường chủ sở hữu chọn chia sẻ
    API-->>UI: Trả trạng thái khai báo hợp lệ
    UI-->>KDL: Hiển thị trạng thái khai báo và các trường được chia sẻ
```
