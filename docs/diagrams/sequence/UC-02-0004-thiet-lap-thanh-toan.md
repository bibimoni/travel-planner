# UC-02-0004: Thiết lập thanh toán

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
    participant Link as "Link"
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Chọn thiết lập thanh toán
    UI->>Link: Chuyển hướng kết nối phương thức thanh toán
    alt Người dùng hủy hoặc Link lỗi
    Link-->>UI: Kết nối không hoàn tất
    UI-->>KDL: Kết thúc luồng thiết lập
    else Kết nối thành công
    Link-->>UI: Trả xác nhận phương thức thanh toán
    UI->>API: Gửi xác nhận từ Link
    API->>DB: Lưu phương thức thanh toán đã kết nối, không lưu dữ liệu thẻ
    DB-->>API: Xác nhận đã lưu
    API-->>UI: Xác nhận đã thiết lập thanh toán
    UI-->>KDL: Hiển thị trạng thái đã thiết lập
    end
```
