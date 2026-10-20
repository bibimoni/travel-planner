# UC-06-0004: Bỏ địa điểm đã chọn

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

    KDL->>UI: Chọn địa điểm đã chọn cần bỏ và xác nhận
    UI->>API: Gửi yêu cầu bỏ địa điểm
    API->>DB: Bỏ địa điểm khỏi yêu cầu cá nhân của thành viên
    DB-->>API: Xác nhận đã bỏ
    API->>DB: Giữ thay đổi áp dụng cho đầu vào lập kế hoạch tiếp theo, không sửa lịch đang có hiệu lực
    API-->>UI: Xác nhận đã bỏ
    UI-->>KDL: Hiển thị kết quả
```
