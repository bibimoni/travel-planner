# UC-04-0003: Xác nhận lời mời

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

    KDL->>UI: Mở lời mời từ thông báo, liên kết hoặc mã QR
    UI->>API: Gửi thông tin lời mời
    API->>DB: Kiểm tra lời mời còn hiệu lực, chưa thu hồi và chưa hết hạn
    alt Lời mời không hợp lệ
    API-->>UI: Báo lỗi: lời mời hết hạn hoặc đã thu hồi
    UI-->>KDL: Hiển thị lý do không thể tham gia
    else Lời mời hợp lệ
    API->>DB: Kiểm tra người dùng đã đăng nhập
    alt Chưa đăng nhập
    API-->>UI: Yêu cầu đăng ký hoặc đăng nhập
    KDL->>UI: Đăng ký hoặc đăng nhập
    UI->>API: Quay lại context lời mời
    end
    API->>DB: Kiểm tra người dùng đã là thành viên
    alt Đã là thành viên
    API-->>UI: Báo đã là thành viên
    UI-->>KDL: Hiển thị trạng thái
    else Chưa là thành viên
    KDL->>UI: Chọn chấp nhận hoặc từ chối
    UI->>API: Gửi lựa chọn
    alt Từ chối
    API->>DB: Ghi nhận từ chối, không cấp tư cách thành viên
    else Chấp nhận
    API->>DB: Thêm người được mời làm thành viên của nhóm/hội thoại
    end
    API-->>UI: Xác nhận kết quả
    UI-->>KDL: Hiển thị kết quả
    end
    end
```
