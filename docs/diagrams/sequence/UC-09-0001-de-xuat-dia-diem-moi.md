# UC-09-0001: Đề xuất địa điểm mới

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

    KDL->>UI: Nhập thông tin địa điểm mới đề xuất
    UI->>API: Gửi đề xuất địa điểm mới
    API->>API: Kiểm tra đề xuất hợp lệ
    alt Không hợp lệ
    API-->>UI: Báo lỗi
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Hợp lệ
    API->>DB: Ghi nhận đề xuất địa điểm mới
    API->>DB: Chuyển đề xuất sang trạng thái chờ Quản trị viên duyệt, không tiền kiểm duyệt
    API-->>UI: Xác nhận đã ghi nhận đề xuất
    UI-->>KDL: Hiển thị trạng thái chờ duyệt
    end
```
