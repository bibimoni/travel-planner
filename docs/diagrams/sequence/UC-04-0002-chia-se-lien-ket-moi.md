# UC-04-0002: Chia sẻ liên kết mời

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
    actor PN as Phó nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    PN->>UI: Chọn lời mời cần chia sẻ
    PN->>UI: Chọn định dạng liên kết hoặc mã QR
    UI->>API: Yêu cầu tạo liên kết/mã QR
    API->>DB: Kiểm tra lời mời còn hiệu lực và chưa hết hạn
    alt Hết hạn hoặc không hợp lệ
    API-->>UI: Báo lỗi: không thể chia sẻ lời mời không hợp lệ
    UI-->>PN: Hiển thị lỗi
    else Lời mời hợp lệ
    API->>API: Tạo liên kết hoặc mã QR của lời mời
    API-->>UI: Trả liên kết hoặc mã QR
    UI-->>PN: Cung cấp để sao chép hoặc chia sẻ
    end
```
