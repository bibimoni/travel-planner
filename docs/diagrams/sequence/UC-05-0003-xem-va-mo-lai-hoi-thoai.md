# UC-05-0003: Xem và mở lại hội thoại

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

    KDL->>UI: Mở danh sách hội thoại của mình
    UI->>API: Yêu cầu danh sách hội thoại
    API->>DB: Đọc hội thoại người dùng là thành viên
    DB-->>API: Trả danh sách
    API-->>UI: Trả danh sách hội thoại
    KDL->>UI: Chọn hội thoại cần mở lại
    UI->>API: Yêu cầu mở hội thoại
    API->>DB: Đọc trạng thái hội thoại
    alt Hội thoại đã lưu trữ
    API-->>UI: Trả chế độ chỉ đọc
    UI-->>KDL: Mở ở chế độ chỉ đọc
    else Hội thoại đang hoạt động
    API-->>UI: Trả hội thoại đang hoạt động
    UI-->>KDL: Mở để tiếp tục trao đổi và lập kế hoạch
    end
```
