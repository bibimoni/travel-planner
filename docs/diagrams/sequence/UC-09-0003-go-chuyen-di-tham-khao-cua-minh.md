# UC-09-0003: Gỡ chuyến đi tham khảo của mình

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

    TN->>UI: Chọn chuyến đi tham khảo của mình cần gỡ và xác nhận
    UI->>API: Gửi yêu cầu gỡ
    API->>DB: Kiểm tra người dùng là chủ sở hữu
    alt Không phải chủ sở hữu
    API-->>UI: Từ chối: chỉ chủ sở hữu được gỡ
    UI-->>TN: Hiển thị lý do
    else Là chủ sở hữu
    API->>DB: Gỡ chuyến đi tham khảo khỏi mục cộng đồng
    API-->>UI: Xác nhận đã gỡ
    UI-->>TN: Hiển thị kết quả
    end
```
