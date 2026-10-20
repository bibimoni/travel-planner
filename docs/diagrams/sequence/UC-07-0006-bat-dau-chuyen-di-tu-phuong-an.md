# UC-07-0006: Bắt đầu chuyến đi từ phương án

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

    TN->>UI: Chọn phương án đã giữ để bắt đầu chuyến đi và xác nhận
    UI->>API: Gửi yêu cầu bắt đầu chuyến đi
    API->>DB: Kiểm tra người dùng là Trưởng nhóm
    alt Không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được bắt đầu chuyến đi
    UI-->>TN: Hiển thị lý do
    else Là Trưởng nhóm
    API->>DB: Biến phương án thành lịch trình đang có hiệu lực
    API->>DB: Chuyển hội thoại sang trạng thái chuyến đi đang diễn ra
    API-->>UI: Xác nhận chuyến đi đã bắt đầu
    UI-->>TN: Hiển thị trạng thái chuyến đi
    end
```
