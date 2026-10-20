# UC-05-0013: Đóng bình chọn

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
    participant Notif as Dịch vụ thông báo

    PN->>UI: Chọn bình chọn cần đóng và xác nhận
    UI->>API: Gửi yêu cầu đóng bình chọn
    API->>DB: Kiểm tra người dùng là người tạo hoặc Phó nhóm
    alt Không có quyền đóng
    API-->>UI: Từ chối: không có quyền đóng
    UI-->>PN: Hiển thị lý do
    else Có quyền đóng
    API->>DB: Đóng bình chọn, không nhận thêm phiếu
    API->>DB: Tính kết quả bình chọn
    API->>Notif: Đăng kết quả cho mọi thành viên
    API-->>UI: Trả kết quả bình chọn
    UI-->>PN: Hiển thị kết quả mang tính tham khảo, Trưởng nhóm quyết định
    end
```
