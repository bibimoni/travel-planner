# UC-05-0011: Tạo bình chọn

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
    participant Notif as Dịch vụ thông báo

    KDL->>UI: Tạo bình chọn qua yêu cầu hệ thống
    KDL->>UI: Nhập câu hỏi và các lựa chọn
    opt Thêm tham chiếu người/phương án/địa điểm
    KDL->>UI: Gắn tham chiếu vào bình chọn
    end
    UI->>API: Gửi bình chọn
    API->>API: Kiểm tra bình chọn hợp lệ
    alt Không hợp lệ
    API-->>UI: Báo lỗi
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Hợp lệ
    API->>DB: Tạo bình chọn cho hội thoại
    API->>Notif: Công bố bình chọn mang tính tham khảo cho mọi thành viên
    API-->>UI: Xác nhận bình chọn đã tạo
    UI-->>KDL: Hiển thị bình chọn
    end
```
