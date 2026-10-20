# UC-05-0009: Cập nhật yêu cầu cá nhân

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
    participant AI as "Dịch vụ AI"
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Mở cập nhật yêu cầu cá nhân qua yêu cầu hệ thống
    UI->>API: Gửi yêu cầu cập nhật
    API->>DB: Nạp giá trị đã khai để không khai lại từ đầu
    DB-->>API: Trả giá trị hiện tại
    API->>AI: Diễn giải các thay đổi
    AI-->>API: Trả các thay đổi đã chuẩn hóa
    API-->>UI: Hiển thị bản cập nhật để xác nhận
    KDL->>UI: Sửa yêu cầu và lựa chọn chia sẻ từng trường, xác nhận gửi
    UI->>API: Gửi bản cập nhật
    API->>API: Kiểm tra bản cập nhật hợp lệ
    alt Không hợp lệ
    API-->>UI: Báo lỗi
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Hợp lệ
    API->>DB: Lưu yêu cầu cá nhân cập nhật
    API->>DB: Giữ nguyên hồ sơ sở thích dùng chung và lịch trình đang có hiệu lực
    API-->>UI: Xác nhận cập nhật thành công
    UI-->>KDL: Hiển thị xác nhận
    end
```
