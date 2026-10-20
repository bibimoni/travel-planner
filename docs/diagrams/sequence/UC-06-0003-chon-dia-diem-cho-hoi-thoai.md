# UC-06-0003: Chọn địa điểm cho hội thoại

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

    KDL->>UI: Chọn địa điểm cho hội thoại
    KDL->>UI: Chọn hoặc đổi mức ưu tiên/bắt buộc
    UI->>API: Gửi lựa chọn địa điểm
    API->>API: Kiểm tra mức đã chọn hợp lệ
    alt Mức đã chọn không hợp lệ
    API-->>UI: Báo lỗi
    UI-->>KDL: Hiển thị lỗi và yêu cầu chọn lại
    else Mức đã chọn hợp lệ
    API->>DB: Thêm hoặc cập nhật địa điểm trong yêu cầu cá nhân của thành viên
    DB-->>API: Xác nhận đã lưu
    API->>DB: Giữ nguyên lịch trình đang có hiệu lực
    API-->>UI: Xác nhận đã chọn
    UI-->>KDL: Hiển thị địa điểm đã chọn trong yêu cầu cá nhân
    end
```
