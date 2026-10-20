# UC-05-0012: Bỏ phiếu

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

    KDL->>UI: Mở bình chọn và chọn một phương án
    UI->>API: Gửi phiếu
    API->>DB: Kiểm tra bình chọn còn mở
    alt Bình chọn đã đóng
    API-->>UI: Từ chối: bình chọn đã đóng
    UI-->>KDL: Hiển thị lý do
    else Bình chọn đang mở
    API->>DB: Kiểm tra người dùng đã bỏ phiếu lần nào chưa
    alt Đã bỏ phiếu
    API->>DB: Ghi nhận đổi phiếu
    else Chưa bỏ phiếu
    API->>DB: Ghi nhận phiếu đầu tiên
    end
    API->>DB: Đảm bảo mỗi người chỉ có một phiếu hiện hành
    API-->>UI: Xác nhận phiếu đã ghi nhận
    UI-->>KDL: Hiển thị kết quả bỏ phiếu cá nhân
    end
```
