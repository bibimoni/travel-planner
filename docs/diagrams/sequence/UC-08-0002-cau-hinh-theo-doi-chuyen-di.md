# UC-08-0002: Cấu hình theo dõi chuyến đi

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

    KDL->>UI: Mở cấu hình theo dõi cá nhân
    KDL->>UI: Điều chỉnh GPS bật/tắt, hiển thị gợi ý, thời gian nhắc trước, bán kính chấp nhận
    UI->>API: Yêu cầu cấp quyền vị trí nếu cần
    API-->>UI: Trả trạng thái quyền vị trí
    KDL->>UI: Xử lý yêu cầu cấp quyền vị trí và lưu cấu hình
    UI->>API: Gửi cấu hình theo dõi
    API->>DB: Lưu cấu hình theo dõi riêng của người dùng
    DB-->>API: Xác nhận đã lưu
    API->>DB: Giữ vị trí không chia sẻ với người khác trừ khi người dùng tường minh cho phép
    API-->>UI: Xác nhận đã lưu cấu hình
    UI-->>KDL: Hiển thị cấu hình hiện tại
```
